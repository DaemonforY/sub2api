//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestScheduledTestQualityDegradedCount(t *testing.T) {
	ctx := context.Background()
	account := mustCreateAccount(t, integrationEntClient, &service.Account{Name: "quality-probe", Platform: service.PlatformOpenAI})
	t.Cleanup(func() {
		_, err := integrationDB.ExecContext(ctx, `DELETE FROM accounts WHERE id = $1`, account.ID)
		require.NoError(t, err)
	})
	plans := NewScheduledTestPlanRepository(integrationDB)
	results := NewScheduledTestResultRepository(integrationDB)

	next := time.Now().Add(time.Hour)
	plan, err := plans.Create(ctx, &service.ScheduledTestPlan{AccountID: account.ID, ModelID: "gpt-6.1-sol",
		CronExpression: "0 */6 * * *", Enabled: true, MaxResults: 50, QualityCheck: true, NextRunAt: &next})
	require.NoError(t, err)
	require.True(t, plan.QualityCheck)

	add := func(status string, answered bool, want int) {
		t.Helper()
		r := &service.ScheduledTestResult{PlanID: plan.ID, Status: status, StartedAt: time.Now(), FinishedAt: time.Now()}
		if answered {
			correct, total, tokens := 2, 5, 900
			r.QualityCorrect, r.QualityTotal, r.ReasoningTokens = &correct, &total, &tokens
		}
		_, err := results.Create(ctx, r)
		require.NoError(t, err)
		n, err := plans.CountQualityDegradedAccounts(ctx)
		require.NoError(t, err)
		require.Equal(t, want, n)
	}
	add("degraded", true, 0)
	add("failed", false, 0) // an outage neither counts nor breaks the streak
	add("degraded", true, 1)

	list, err := results.ListByPlanID(ctx, plan.ID, 1)
	require.NoError(t, err)
	require.Equal(t, 900, *list[0].ReasoningTokens)

	add("success", true, 0)

	plan.QualityCheck = false
	updated, err := plans.Update(ctx, plan)
	require.NoError(t, err)
	require.False(t, updated.QualityCheck)
}
