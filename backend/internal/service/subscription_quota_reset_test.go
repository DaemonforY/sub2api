//go:build unit

package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/stretchr/testify/require"
)

func quotaResetTestGroup(platform string) *Group {
	d, w, m := 40.0, 350.0, 800.0
	return &Group{ID: 2, Name: "Codex-Pro", Platform: platform, DailyLimitUSD: &d, WeeklyLimitUSD: &w, MonthlyLimitUSD: &m}
}

func quotaResetTestSub(now time.Time, daily, weekly, monthly float64) *UserSubscription {
	today := timezone.StartOfDay(now)
	start := now.Add(-3 * 24 * time.Hour)
	return &UserSubscription{
		ID: 87, UserID: 84, GroupID: 2, Status: SubscriptionStatusActive,
		StartsAt: start, ExpiresAt: now.Add(20 * 24 * time.Hour),
		DailyWindowStart: &today, WeeklyWindowStart: &start, MonthlyWindowStart: &start,
		DailyUsageUSD: daily, WeeklyUsageUSD: weekly, MonthlyUsageUSD: monthly,
	}
}

func TestBuildQuotaResetQuote(t *testing.T) {
	now := time.Now()
	cfg := &PaymentConfig{Enabled: true, BalanceRechargeMultiplier: 1}
	settings := DefaultQuotaResetSettings()
	group := quotaResetTestGroup(PlatformOpenAI)
	until := timezone.StartOfDay(now).AddDate(0, 0, 1)

	t.Run("daily used up can buy at daily limit x rate", func(t *testing.T) {
		q := buildQuotaResetQuote(quotaResetTestSub(now, 40.47, 78, 258), group, settings, cfg, now, nil)
		require.True(t, q.CanBuy)
		require.True(t, q.Blocked)
		require.Equal(t, "", q.Reason)
		require.Equal(t, 20.0, q.Price)
		require.Equal(t, 20.0, q.BalancePrice)
		require.Equal(t, 40.0, q.DailyLimitUSD)
	})
	t.Run("usable subscription is offered later", func(t *testing.T) {
		q := buildQuotaResetQuote(quotaResetTestSub(now, 10, 78, 258), group, settings, cfg, now, nil)
		require.False(t, q.CanBuy)
		require.True(t, q.Available)
		require.Equal(t, QuotaResetReasonNotBlocked, q.Reason)
	})
	t.Run("weekly used up also unblocks with a reset", func(t *testing.T) {
		q := buildQuotaResetQuote(quotaResetTestSub(now, 5, 350, 400), group, settings, cfg, now, nil)
		require.True(t, q.CanBuy)
	})
	t.Run("reset day ignores weekly and monthly limits", func(t *testing.T) {
		sub := quotaResetTestSub(now, 5, 400, 900)
		sub.DailyResetUntil, sub.DailyResetCount = &until, 1
		q := buildQuotaResetQuote(sub, group, settings, cfg, now, nil)
		require.False(t, q.Blocked)
		require.True(t, q.ResetActive)
		require.Equal(t, 1, q.ResetsToday)
		require.Equal(t, QuotaResetReasonMaxReached, q.Reason)
	})
	t.Run("second reset allowed when max per day is 2", func(t *testing.T) {
		sub := quotaResetTestSub(now, 40, 400, 900)
		sub.DailyResetUntil, sub.DailyResetCount = &until, 1
		two := *settings
		two.MaxPerDay = 2
		q := buildQuotaResetQuote(sub, group, &two, cfg, now, nil)
		require.True(t, q.CanBuy)
	})
	t.Run("expired reset day counts as no resets", func(t *testing.T) {
		sub := quotaResetTestSub(now, 40, 100, 100)
		past := now.Add(-time.Hour)
		sub.DailyResetUntil, sub.DailyResetCount = &past, 3
		q := buildQuotaResetQuote(sub, group, settings, cfg, now, nil)
		require.True(t, q.CanBuy)
		require.Equal(t, 0, q.ResetsToday)
		require.False(t, q.ResetActive)
	})
	t.Run("platform not sold", func(t *testing.T) {
		q := buildQuotaResetQuote(quotaResetTestSub(now, 50, 100, 100), quotaResetTestGroup(PlatformAnthropic), settings, cfg, now, nil)
		require.False(t, q.Available)
		require.Equal(t, QuotaResetReasonNotSupported, q.Reason)
	})
	t.Run("disabled", func(t *testing.T) {
		off := *settings
		off.Enabled = false
		q := buildQuotaResetQuote(quotaResetTestSub(now, 50, 100, 100), group, &off, cfg, now, nil)
		require.Equal(t, QuotaResetReasonDisabled, q.Reason)
		require.False(t, q.CanBuy)
	})
	t.Run("one-day trial excluded", func(t *testing.T) {
		sub := quotaResetTestSub(now, 50, 50, 50)
		sub.StartsAt = now.Add(-time.Hour)
		sub.ExpiresAt = now.Add(23 * time.Hour)
		q := buildQuotaResetQuote(sub, group, settings, cfg, now, nil)
		require.Equal(t, QuotaResetReasonOneTime, q.Reason)
	})
	t.Run("yesterday's usage does not block today", func(t *testing.T) {
		sub := quotaResetTestSub(now, 45, 100, 100)
		yesterday := timezone.StartOfDay(now).AddDate(0, 0, -1)
		sub.DailyWindowStart = &yesterday
		q := buildQuotaResetQuote(sub, group, settings, cfg, now, nil)
		require.False(t, q.Blocked)
	})
}

func TestQuotaResetPriceRounding(t *testing.T) {
	require.Equal(t, 12.5, quotaResetPrice(25, 0.5))
	require.Equal(t, 6.67, quotaResetPrice(13.333, 0.5))
	require.Equal(t, "20", formatCNY(20))
	require.Equal(t, "12.5", formatCNY(12.5))
}

func TestSubscriptionLimitsDuringResetDay(t *testing.T) {
	now := time.Now()
	group := quotaResetTestGroup(PlatformOpenAI)
	sub := quotaResetTestSub(now, 10, 400, 900)
	require.False(t, sub.CheckWeeklyLimit(group, 0))
	require.False(t, sub.CheckMonthlyLimit(group, 0))

	until := timezone.StartOfDay(now).AddDate(0, 0, 1)
	sub.DailyResetUntil = &until
	require.True(t, sub.CheckWeeklyLimit(group, 0))
	require.True(t, sub.CheckMonthlyLimit(group, 0))
	require.True(t, sub.CheckDailyLimit(group, 0))
	sub.DailyUsageUSD = 40
	require.False(t, sub.CheckDailyLimit(group, 0), "the daily limit still applies on a reset day")

	cache := &subscriptionCacheData{ResetUntil: until.Unix()}
	require.True(t, cache.dailyResetActive(now))
	require.False(t, cache.dailyResetActive(until.Add(time.Second)))
}

func TestQuotaResetSettingsNormalize(t *testing.T) {
	s := &QuotaResetSettings{MaxPerDay: 0, Platforms: []string{" OpenAI ", "openai", "", "anthropic"}}
	s.normalize()
	require.Equal(t, 1, s.MaxPerDay)
	require.Equal(t, []string{"openai", "anthropic"}, s.Platforms)
}

func TestQuotaResetWeChatText(t *testing.T) {
	now := time.Now()
	group := quotaResetTestGroup(PlatformOpenAI)
	q := QuotaResetQuote{GroupID: 2, Price: 20, DailyLimitUSD: 40}

	text := QuotaResetWeChatText(quotaResetTestSub(now, 41, 100, 100), group, q, now)
	require.Contains(t, text, "今日额度已用完，0 点自动恢复")
	require.Contains(t, text, "¥20")
	require.Contains(t, text, "/purchase?quota_reset=2")
	require.Contains(t, text, "不计入周/月额度")

	weekly := QuotaResetWeChatText(quotaResetTestSub(now, 5, 350, 400), group, q, now)
	require.Contains(t, weekly, "本周额度已用完")
	require.False(t, strings.Contains(weekly, "0 点自动恢复"))
}

func claudeQuotaResetGroup() *Group {
	d, w, m := 50.0, 200.0, 750.0
	return &Group{ID: 9, Name: "Claude", Platform: PlatformAnthropic, SubscriptionType: SubscriptionTypeSubscription, DailyLimitUSD: &d, WeeklyLimitUSD: &w, MonthlyLimitUSD: &m}
}

func claudeQuotaResetSub(now time.Time, daily, weekly, monthly float64) *UserSubscription {
	sub := quotaResetTestSub(now, daily, weekly, monthly)
	sub.GroupID = 9
	return sub
}

func TestQuotaResetClaudePlatformRule(t *testing.T) {
	now := time.Now()
	cfg := &PaymentConfig{Enabled: true, BalanceRechargeMultiplier: 1}
	settings := DefaultQuotaResetSettings()
	settings.Platforms = []string{PlatformOpenAI, PlatformAnthropic}
	group := claudeQuotaResetGroup()

	t.Run("claude uses its own price and count", func(t *testing.T) {
		q := buildQuotaResetQuote(claudeQuotaResetSub(now, 50, 120, 300), group, settings, cfg, now, nil)
		require.True(t, q.CanBuy)
		require.Equal(t, 60.0, q.Price, "$50 daily x ¥1.2")
		require.Equal(t, 1.2, q.PricePerUSD)
		require.Equal(t, 1, q.MaxPerDay)
	})
	t.Run("codex keeps the global price", func(t *testing.T) {
		q := buildQuotaResetQuote(quotaResetTestSub(now, 40, 78, 258), quotaResetTestGroup(PlatformOpenAI), settings, cfg, now, nil)
		require.Equal(t, 20.0, q.Price)
		require.Equal(t, 0.5, q.PricePerUSD)
	})
	t.Run("claude weekly window used up is unblocked for the day", func(t *testing.T) {
		q := buildQuotaResetQuote(claudeQuotaResetSub(now, 12, 200, 400), group, settings, cfg, now, nil)
		require.True(t, q.Blocked)
		require.True(t, q.CanBuy)
	})
	t.Run("claude count rule overrides a higher global count", func(t *testing.T) {
		sub := claudeQuotaResetSub(now, 50, 200, 400)
		until := timezone.StartOfDay(now).AddDate(0, 0, 1)
		sub.DailyResetUntil, sub.DailyResetCount = &until, 1
		two := *settings
		two.MaxPerDay = 2
		q := buildQuotaResetQuote(sub, group, &two, cfg, now, nil)
		require.Equal(t, QuotaResetReasonMaxReached, q.Reason)
		codex := buildQuotaResetQuote(func() *UserSubscription {
			s := quotaResetTestSub(now, 40, 400, 900)
			s.DailyResetUntil, s.DailyResetCount = &until, 1
			return s
		}(), quotaResetTestGroup(PlatformOpenAI), &two, cfg, now, nil)
		require.True(t, codex.CanBuy)
	})
	t.Run("capacity check holds sales back", func(t *testing.T) {
		var gotGroup int64
		var gotPercent int
		full := func(groupID int64, pct int) bool { gotGroup, gotPercent = groupID, pct; return false }
		q := buildQuotaResetQuote(claudeQuotaResetSub(now, 50, 120, 300), group, settings, cfg, now, full)
		require.False(t, q.CanBuy)
		require.True(t, q.Available)
		require.Equal(t, QuotaResetReasonCapacity, q.Reason)
		require.Equal(t, int64(9), gotGroup)
		require.Equal(t, 80, gotPercent)
	})
	t.Run("capacity check not run for platforms without it", func(t *testing.T) {
		called := false
		q := buildQuotaResetQuote(quotaResetTestSub(now, 40, 78, 258), quotaResetTestGroup(PlatformOpenAI), settings, cfg, now, func(int64, int) bool { called = true; return false })
		require.True(t, q.CanBuy)
		require.False(t, called)
	})
}

func TestQuotaResetSettingsPlatformRules(t *testing.T) {
	t.Run("stored settings without rules get the claude default", func(t *testing.T) {
		var stored QuotaResetSettings
		require.NoError(t, json.Unmarshal([]byte(`{"enabled":true,"price_per_usd":0.4,"max_per_day":2,"platforms":["openai","anthropic"],"wechat_notice":true}`), &stored))
		stored.normalize()
		terms := stored.termsFor(PlatformAnthropic)
		require.Equal(t, 1.2, terms.PricePerUSD)
		require.Equal(t, 1, terms.MaxPerDay)
		require.Equal(t, 80, terms.MaxAccountUsagePercent)
		codex := stored.termsFor(PlatformOpenAI)
		require.Equal(t, 0.4, codex.PricePerUSD)
		require.Equal(t, 2, codex.MaxPerDay)
		require.Equal(t, 0, codex.MaxAccountUsagePercent)
	})
	t.Run("zero rule fields fall back to global", func(t *testing.T) {
		s := &QuotaResetSettings{PricePerUSD: 0.5, MaxPerDay: 3, PlatformRules: map[string]QuotaResetPlatformRule{" Gemini ": {MaxAccountUsagePercent: 150, MaxPerDay: 99}}}
		s.normalize()
		terms := s.termsFor("gemini")
		require.Equal(t, 0.5, terms.PricePerUSD)
		require.Equal(t, 20, terms.MaxPerDay)
		require.Equal(t, 100, terms.MaxAccountUsagePercent)
		require.Equal(t, 3, s.termsFor("grok").MaxPerDay, "no rule at all")
	})
	t.Run("a cleared claude price takes the claude default, not the codex price", func(t *testing.T) {
		s := &QuotaResetSettings{PricePerUSD: 0.4, MaxPerDay: 2, PlatformRules: map[string]QuotaResetPlatformRule{"anthropic": {}}}
		s.normalize()
		terms := s.termsFor(PlatformAnthropic)
		require.Equal(t, 1.2, terms.PricePerUSD)
		require.Equal(t, 1, terms.MaxPerDay)
		require.Equal(t, 0, terms.MaxAccountUsagePercent, "capacity check may be turned off")
	})
}

type quotaResetSettingRepoStub struct {
	SettingRepository
	values map[string]string
}

func (r *quotaResetSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	v, ok := r.values[key]
	if !ok {
		return "", errors.New("not found")
	}
	return v, nil
}

func (r *quotaResetSettingRepoStub) Set(_ context.Context, key, value string) error {
	r.values[key] = value
	return nil
}

func TestSetQuotaResetSettingsValidatesRules(t *testing.T) {
	repo := &quotaResetSettingRepoStub{values: map[string]string{}}
	svc := &PaymentConfigService{settingRepo: repo}
	ctx := context.Background()

	_, err := svc.SetQuotaResetSettings(ctx, &QuotaResetSettings{PricePerUSD: 0.5, PlatformRules: map[string]QuotaResetPlatformRule{"anthropic": {PricePerUSD: 101}}})
	require.Error(t, err)
	_, err = svc.SetQuotaResetSettings(ctx, &QuotaResetSettings{PricePerUSD: 0.5, PlatformRules: map[string]QuotaResetPlatformRule{"anthropic": {PricePerUSD: 1.5, MaxAccountUsagePercent: -1}}})
	require.Error(t, err)

	out, err := svc.SetQuotaResetSettings(ctx, &QuotaResetSettings{Enabled: true, PricePerUSD: 0.5, MaxPerDay: 1, Platforms: []string{"openai", "anthropic"},
		PlatformRules: map[string]QuotaResetPlatformRule{"anthropic": {PricePerUSD: 1.5, MaxPerDay: 1, MaxAccountUsagePercent: 70}}})
	require.NoError(t, err)
	require.Equal(t, 1.5, out.PlatformRules["anthropic"].PricePerUSD)
	got := svc.GetQuotaResetSettings(ctx)
	require.Equal(t, 1.5, got.termsFor("anthropic").PricePerUSD)
	require.Equal(t, 70, got.termsFor("anthropic").MaxAccountUsagePercent)
}

func TestGroupHasResetCapacity(t *testing.T) {
	now := time.Now()
	reset := now.Add(48 * time.Hour).Format(time.RFC3339)
	claude := func(util any, resetAt string) Account {
		extra := map[string]any{"passive_usage_7d_utilization": util}
		if resetAt != "" {
			extra["passive_usage_7d_reset"] = resetAt
		}
		return Account{ID: 6, Platform: PlatformAnthropic, Status: StatusActive, Schedulable: true, Extra: extra}
	}

	require.True(t, groupHasResetCapacity([]Account{claude(0.56, reset)}, 80, now), "56% of the week used")
	require.False(t, groupHasResetCapacity([]Account{claude(0.85, reset)}, 80, now), "85% of the week used")
	require.True(t, groupHasResetCapacity([]Account{claude(0.95, now.Add(-time.Hour).Format(time.RFC3339))}, 80, now), "window already reset")
	require.True(t, groupHasResetCapacity([]Account{claude(nil, "")}, 80, now), "no snapshot yet")
	require.False(t, groupHasResetCapacity(nil, 80, now), "no accounts")

	limited := claude(0.1, reset)
	until := now.Add(2 * time.Hour)
	limited.RateLimitResetAt = &until
	require.False(t, groupHasResetCapacity([]Account{limited}, 80, now), "rate limited account cannot serve")
	require.True(t, groupHasResetCapacity([]Account{limited, claude(0.5, reset)}, 80, now), "another account can")
}

type quotaResetAccountsStub struct {
	accounts []Account
	err      error
}

func (s quotaResetAccountsStub) ListByGroup(context.Context, int64) ([]Account, error) {
	return s.accounts, s.err
}

func TestPaymentServiceQuotaResetCapacity(t *testing.T) {
	now := time.Now()
	require.Nil(t, (&PaymentService{}).quotaResetCapacity(context.Background(), now))

	svc := &PaymentService{}
	svc.SetQuotaResetAccounts(quotaResetAccountsStub{err: errors.New("db down")})
	require.False(t, svc.quotaResetCapacity(context.Background(), now)(9, 80), "a failed lookup does not sell")

	svc.SetQuotaResetAccounts(quotaResetAccountsStub{accounts: []Account{{Platform: PlatformAnthropic, Status: StatusActive, Schedulable: true, Extra: map[string]any{"passive_usage_7d_utilization": 0.3}}}})
	require.True(t, svc.quotaResetCapacity(context.Background(), now)(9, 80))
}
