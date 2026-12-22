package service

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// The connection test only proves that an upstream replies. The quality probe
// asks questions whose answers are computed here, so a channel that replies
// fluently but reasons badly shows up as "degraded". Questions are regenerated
// on every run: a fixed set could be answered from a cache.
const (
	scheduledTestStatusSuccess  = "success"
	scheduledTestStatusFailed   = "failed"
	scheduledTestStatusDegraded = "degraded"

	// One wrong answer is tolerated: healthy models slip occasionally.
	accountQualityMaxWrong = 1
	accountQualityEffort   = "medium"

	accountTestReasoningEffortContextKey = "account_test_reasoning_effort"
	accountTestReasoningTokensContextKey = "account_test_reasoning_tokens"
)

type accountQualityQuestion struct {
	text   string
	answer int
}

func newAccountQualityQuestions(r *rand.Rand) []accountQualityQuestion {
	return []accountQualityQuestion{
		qualityRecurrenceQuestion(r),
		qualityDivisibilityQuestion(r),
		qualityLetterQuestion(r),
		qualitySubsequenceQuestion(r),
		qualityGridQuestion(r),
	}
}

func qualityRecurrenceQuestion(r *rand.Rand) accountQualityQuestion {
	x, a, b, m := 11+r.IntN(80), 13+r.IntN(30), 17+r.IntN(60), 211+r.IntN(700)
	text := fmt.Sprintf("Let x0 = %d and x(n+1) = (%d * x(n) + %d) mod %d. What is x10?", x, a, b, m)
	for i := 0; i < 10; i++ {
		x = (a*x + b) % m
	}
	return accountQualityQuestion{text, x}
}

func qualityDivisibilityQuestion(r *rand.Rand) accountQualityQuestion {
	n := 900 + r.IntN(2000)
	divisors := [][3]int{{4, 6, 9}, {6, 10, 15}, {4, 10, 14}, {6, 8, 21}}[r.IntN(4)]
	count := 0
	for i := 1; i <= n; i++ {
		if i%divisors[0] != 0 && i%divisors[1] != 0 && i%divisors[2] != 0 {
			count++
		}
	}
	return accountQualityQuestion{fmt.Sprintf(
		"How many integers from 1 to %d inclusive are divisible by none of %d, %d and %d?",
		n, divisors[0], divisors[1], divisors[2]), count}
}

func qualityLetterQuestion(r *rand.Rand) accountQualityQuestion {
	const letters = "abcde"
	buf := make([]byte, 40)
	for i := range buf {
		buf[i] = letters[r.IntN(len(letters))]
	}
	s, target := string(buf), string(letters[r.IntN(len(letters))])
	return accountQualityQuestion{
		fmt.Sprintf("How many times does the letter %q occur in %q?", target, s), strings.Count(s, target)}
}

func qualitySubsequenceQuestion(r *rand.Rand) accountQualityQuestion {
	values := r.Perm(60)[:14]
	best, lengths := 0, make([]int, len(values))
	for i := range values {
		lengths[i] = 1
		for j := 0; j < i; j++ {
			if values[j] < values[i] {
				lengths[i] = max(lengths[i], lengths[j]+1)
			}
		}
		best = max(best, lengths[i])
	}
	return accountQualityQuestion{fmt.Sprintf(
		"What is the length of the longest strictly increasing subsequence (not necessarily contiguous) of %s?",
		strings.Trim(strings.ReplaceAll(fmt.Sprint(values), " ", ", "), "[]")), best}
}

func qualityGridQuestion(r *rand.Rand) accountQualityQuestion {
	const size = 6 // points 0..5 on each axis
	b1 := [2]int{1 + r.IntN(2), 1 + r.IntN(4)}
	b2 := [2]int{3 + r.IntN(2), 1 + r.IntN(4)}
	var ways [size][size]int
	for x := 0; x < size; x++ {
		for y := 0; y < size; y++ {
			p := [2]int{x, y}
			switch {
			case p == b1 || p == b2:
				continue
			case x == 0 && y == 0:
				ways[x][y] = 1
				continue
			}
			if x > 0 {
				ways[x][y] += ways[x-1][y]
			}
			if y > 0 {
				ways[x][y] += ways[x][y-1]
			}
		}
	}
	return accountQualityQuestion{fmt.Sprintf(
		"Moving only +1 in x or +1 in y, how many paths go from (0,0) to (5,5) without visiting (%d,%d) or (%d,%d)?",
		b1[0], b1[1], b2[0], b2[1]), ways[size-1][size-1]}
}

func accountQualityPrompt(questions []accountQualityQuestion) string {
	var b strings.Builder
	_, _ = b.WriteString("Solve these problems without using tools. Every answer is an integer.\n\n")
	for i, q := range questions {
		_, _ = fmt.Fprintf(&b, "%d. %s\n", i+1, q.text)
	}
	_, _ = b.WriteString("\nReply with only one line, answers in order, in this format:\nANSWERS: a, b, c, d, e")
	return b.String()
}

var (
	accountQualityAnswerLine = regexp.MustCompile(`(?i)ANSWERS\**\s*[:：]\**([^\r\n]*)`)
	accountQualityInteger    = regexp.MustCompile(`-?\d+`)
)

// gradeAccountQuality counts right answers on the last ANSWERS line. ok is
// false when there is no line with exactly one integer per question.
func gradeAccountQuality(questions []accountQualityQuestion, reply string) (correct int, ok bool) {
	lines := accountQualityAnswerLine.FindAllStringSubmatch(reply, -1)
	if len(lines) == 0 {
		return 0, false
	}
	answers := accountQualityInteger.FindAllString(lines[len(lines)-1][1], -1)
	if len(answers) != len(questions) {
		return 0, false
	}
	for i, q := range questions {
		if v, err := strconv.Atoi(answers[i]); err == nil && v == q.answer {
			correct++
		}
	}
	return correct, true
}

// RunQualityTestBackground sends one quality probe to an OpenAI account. A
// request that fails is "failed", never "degraded": an outage says nothing
// about answer quality.
func (s *AccountTestService) RunQualityTestBackground(ctx context.Context, accountID int64, modelID string) (*ScheduledTestResult, error) {
	startedAt := time.Now()
	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("load account: %w", err)
	}
	if !account.IsOpenAI() || isOpenAIImageModel(account.GetMappedModel(modelID)) {
		return &ScheduledTestResult{
			Status:       scheduledTestStatusFailed,
			ErrorMessage: "质量检测只支持 OpenAI 账号的文本模型 (quality check supports OpenAI text models only)",
			StartedAt:    startedAt,
			FinishedAt:   time.Now(),
		}, nil
	}

	questions := newAccountQualityQuestions(rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = (&http.Request{}).WithContext(ctx)
	c.Set(accountTestReasoningEffortContextKey, accountQualityEffort)

	testErr := s.testOpenAIAccountConnection(c, account, modelID, accountQualityPrompt(questions), AccountTestModeDefault)
	result := accountTestResultFromSSE(w.Body.String(), testErr, startedAt)
	if v, exists := c.Get(accountTestReasoningTokensContextKey); exists {
		if tokens, ok := v.(int); ok {
			result.ReasoningTokens = &tokens
		}
	}
	applyAccountQualityGrade(result, questions)
	return result, nil
}

func applyAccountQualityGrade(result *ScheduledTestResult, questions []accountQualityQuestion) {
	if result.Status != scheduledTestStatusSuccess {
		return
	}
	correct, parsed := gradeAccountQuality(questions, result.ResponseText)
	total := len(questions)
	result.QualityCorrect, result.QualityTotal = &correct, &total
	if !parsed || total-correct > accountQualityMaxWrong {
		result.Status = scheduledTestStatusDegraded
	}
	expected := make([]string, total)
	for i, q := range questions {
		expected[i] = strconv.Itoa(q.answer)
	}
	result.ResponseText += "\nEXPECTED: " + strings.Join(expected, ", ")
}
