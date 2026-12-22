//go:build unit

package service

import (
	"context"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func qualityAnswers(questions []accountQualityQuestion, wrong int) string {
	out := make([]string, len(questions))
	for i, q := range questions {
		v := q.answer
		if i < wrong {
			v++
		}
		out[i] = strconv.Itoa(v)
	}
	return "ANSWERS: " + strings.Join(out, ", ")
}

func TestAccountQualityGrade(t *testing.T) {
	questions := newAccountQualityQuestions(rand.New(rand.NewPCG(1, 2)))
	require.Len(t, questions, 5)
	for _, tc := range []struct {
		name, reply, status string
		correct             int
	}{
		{"all right", qualityAnswers(questions, 0), scheduledTestStatusSuccess, 5},
		{"one wrong is tolerated", qualityAnswers(questions, 1), scheduledTestStatusSuccess, 4},
		{"two wrong", qualityAnswers(questions, 2), scheduledTestStatusDegraded, 3},
		{"last line wins", "ANSWERS: 1, 1, 1, 1, 1\n" + qualityAnswers(questions, 0), scheduledTestStatusSuccess, 5},
		{"markdown", "**ANSWERS:** " + strings.TrimPrefix(qualityAnswers(questions, 0), "ANSWERS: "), scheduledTestStatusSuccess, 5},
		{"no answer line", "I cannot do that", scheduledTestStatusDegraded, 0},
		{"missing answer", "ANSWERS: 1, 2", scheduledTestStatusDegraded, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := &ScheduledTestResult{Status: scheduledTestStatusSuccess, ResponseText: tc.reply}
			applyAccountQualityGrade(result, questions)
			require.Equal(t, tc.status, result.Status)
			require.Equal(t, tc.correct, *result.QualityCorrect)
			require.Equal(t, 5, *result.QualityTotal)
		})
	}
}

func TestAccountQualityGradeKeepsFailedRequests(t *testing.T) {
	result := &ScheduledTestResult{Status: scheduledTestStatusFailed, ErrorMessage: "overloaded"}
	applyAccountQualityGrade(result, newAccountQualityQuestions(rand.New(rand.NewPCG(1, 2))))
	require.Equal(t, scheduledTestStatusFailed, result.Status)
	require.Nil(t, result.QualityTotal)
}

func TestProcessOpenAIStreamRecordsReasoningTokens(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
	body := `data: {"type":"response.completed","response":{"usage":{"output_tokens_details":{"reasoning_tokens":321}}}}` + "\n\n"
	require.NoError(t, (&AccountTestService{}).processOpenAIStream(c, io.NopCloser(strings.NewReader(body))))
	require.Equal(t, 321, c.GetInt(accountTestReasoningTokensContextKey))
}

type qualityProbeAccountRepo struct {
	AccountRepository
	account *Account
}

func (r qualityProbeAccountRepo) GetByID(context.Context, int64) (*Account, error) {
	return r.account, nil
}

func TestRunQualityTestBackgroundSendsQuestionsAndGrades(t *testing.T) {
	resp := newJSONResponse(http.StatusOK, "")
	resp.Body = io.NopCloser(strings.NewReader(
		`data: {"type":"response.output_text.delta","delta":"ANSWERS: -1, -1, -1, -1, -1"}` + "\n\n" +
			`data: {"type":"response.completed","response":{"usage":{"output_tokens_details":{"reasoning_tokens":7}}}}` + "\n\n"))
	upstream := &queuedHTTPUpstream{responses: []*http.Response{resp}}
	account := &Account{ID: 5, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Concurrency: 1,
		Credentials: map[string]any{"access_token": "test-token"}}
	svc := &AccountTestService{accountRepo: qualityProbeAccountRepo{account: account}, httpUpstream: upstream}

	result, err := svc.RunQualityTestBackground(context.Background(), account.ID, "gpt-6.1-sol")
	require.NoError(t, err)
	require.Equal(t, scheduledTestStatusDegraded, result.Status, result.ErrorMessage)
	require.Equal(t, 0, *result.QualityCorrect)
	require.Equal(t, 7, *result.ReasoningTokens)

	body, err := io.ReadAll(upstream.requests[0].Body)
	require.NoError(t, err)
	require.Equal(t, "medium", gjson.GetBytes(body, "reasoning.effort").String())
	require.Contains(t, gjson.GetBytes(body, "input.0.content.0.text").String(), "ANSWERS:")
}
