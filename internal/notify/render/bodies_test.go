package render

import (
	"strings"
	"testing"
	"time"

	"github.com/xiaoguang126/agentdeck/internal/domain"
)

func TestStartedBody_IsTheFixedHeadline(t *testing.T) {
	t.Parallel()

	const want = "AgentDeck 会话开始。"
	if startedBody != want {
		t.Errorf("startedBody = %q, want %q", startedBody, want)
	}
	for _, forbidden := range []string{"Session:", "Workspace:", "Attempt:", "Agent:"} {
		if strings.Contains(startedBody, forbidden) {
			t.Errorf("startedBody = %q, must not contain %q", startedBody, forbidden)
		}
	}
}

func TestCompletionBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		facts domain.SessionCompletedFacts
		want  string
	}{
		{
			name:  "completed no retry",
			facts: domain.SessionCompletedFacts{Elapsed: 90 * time.Second, Turns: 5},
			want:  "AgentDeck 会话完成。\n用时：1m30s\n轮次：5",
		},
		{
			name:  "completed with re-queuing",
			facts: domain.SessionCompletedFacts{Elapsed: 90 * time.Second, Turns: 3, RetryScheduled: true},
			want:  "AgentDeck 会话完成（已重新排队）。\n用时：1m30s\n轮次：3",
		},
		{
			name:  "sub-second elapsed truncated to zero",
			facts: domain.SessionCompletedFacts{Elapsed: 500 * time.Millisecond},
			want:  "AgentDeck 会话完成。\n用时：0s\n轮次：0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := completionBody(tt.facts)

			if got != tt.want {
				t.Errorf("completionBody(%+v) = %q, want %q", tt.facts, got, tt.want)
			}
		})
	}
}

func TestCompletionBody_NeverCarriesASessionIdentifier(t *testing.T) {
	t.Parallel()

	got := completionBody(domain.SessionCompletedFacts{Elapsed: 90 * time.Second, Turns: 5})

	if strings.Contains(got, "Session") {
		t.Errorf("completionBody() = %q, want no session-identifier line", got)
	}
}

func TestFailureBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		facts domain.SessionFailedFacts
		want  string
	}{
		{
			name:  "failure with retry scheduled",
			facts: domain.SessionFailedFacts{Elapsed: 45 * time.Second, RetryScheduled: true, NextAttempt: 2},
			want:  "AgentDeck 会话失败。\n用时：45s\n将重试（第 2 次）",
		},
		{
			name:  "failure no retry",
			facts: domain.SessionFailedFacts{Elapsed: 30 * time.Second},
			want:  "AgentDeck 会话失败。\n用时：30s\n不会重试（不可重试的错误）",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := failureBody(tt.facts)

			if got != tt.want {
				t.Errorf("failureBody(%+v) = %q, want %q", tt.facts, got, tt.want)
			}
		})
	}
}

func TestFailureBody_NeverCarriesErrorTextOrSessionIdentifier(t *testing.T) {
	t.Parallel()

	got := failureBody(domain.SessionFailedFacts{Elapsed: 45 * time.Second, RetryScheduled: true, NextAttempt: 2})

	for _, forbidden := range []string{"Error:", "Session", "process killed", "unknown error"} {
		if strings.Contains(got, forbidden) {
			t.Errorf("failureBody() = %q, must not contain %q", got, forbidden)
		}
	}
}

func TestSoftStopBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		facts domain.SessionStoppedFacts
		want  string
	}{
		{
			name:  "blocked reason",
			facts: domain.SessionStoppedFacts{Elapsed: 60 * time.Second, Turns: 3, Reason: "blocked"},
			want:  "AgentDeck 会话结束（agent 报告：阻塞，需要人工介入）。\n用时：1m0s\n轮次：3",
		},
		{
			name:  "needs-human-review reason",
			facts: domain.SessionStoppedFacts{Elapsed: 90 * time.Second, Turns: 5, Reason: "needs-human-review"},
			want:  "AgentDeck 会话结束（agent 报告：需要人工评审）。\n用时：1m30s\n轮次：5",
		},
		{
			name:  "sub-second elapsed truncated",
			facts: domain.SessionStoppedFacts{Elapsed: 500 * time.Millisecond, Reason: "blocked"},
			want:  "AgentDeck 会话结束（agent 报告：阻塞，需要人工介入）。\n用时：0s\n轮次：0",
		},
		{
			name:  "not re-queuing",
			facts: domain.SessionStoppedFacts{Elapsed: 30 * time.Second, Turns: 2, Reason: "blocked"},
			want:  "AgentDeck 会话结束（agent 报告：阻塞，需要人工介入）。\n用时：30s\n轮次：2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := softStopBody(tt.facts)

			if got != tt.want {
				t.Errorf("softStopBody(%+v) = %q, want %q", tt.facts, got, tt.want)
			}
		})
	}
}

func TestSoftStopBody_NeverCarriesASessionIdentifier(t *testing.T) {
	t.Parallel()

	got := softStopBody(domain.SessionStoppedFacts{Elapsed: 60 * time.Second, Turns: 3, Reason: "blocked"})

	if strings.Contains(got, "Session") {
		t.Errorf("softStopBody() = %q, want no session-identifier line", got)
	}
}

func TestCIEscalationBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		facts          domain.CIFailureFacts
		wantContains   []string
		wantNotContain []string
	}{
		{
			name: "basic format with failing count and details URL",
			facts: domain.CIFailureFacts{
				Ref:          "abc1234",
				Attempts:     3,
				FailingCount: 2,
				Checks: []domain.CICheckFacts{
					{Name: "test", Conclusion: string(domain.CheckConclusionFailure), DetailsURL: "https://ci.example.com/runs/42", Failing: true},
				},
			},
			wantContains: []string{
				"CI 修复次数已用尽",
				"abc1234",
				"3 次 CI 修复",
				"失败检查：",
				"2",
				"test",
				"https://ci.example.com/runs/42",
				"需要人工介入",
			},
		},
		{
			name:  "zero failing count omits count line",
			facts: domain.CIFailureFacts{Ref: "main", Attempts: 1},
			wantContains: []string{
				"CI 修复次数已用尽",
				"main",
				"1 次 CI 修复",
				"需要人工介入",
			},
			wantNotContain: []string{"失败检查："},
		},
		{
			name: "only failing check runs included",
			facts: domain.CIFailureFacts{
				Ref:          "feature/x",
				Attempts:     2,
				FailingCount: 2,
				Checks: []domain.CICheckFacts{
					{Name: "lint", Conclusion: string(domain.CheckConclusionSuccess)},
					{Name: "test", Conclusion: string(domain.CheckConclusionFailure), Failing: true},
					{Name: "deploy", Conclusion: string(domain.CheckConclusionTimedOut), Failing: true},
					{Name: "e2e", Conclusion: string(domain.CheckConclusionCancelled)},
				},
			},
			wantContains:   []string{"test", "deploy"},
			wantNotContain: []string{"lint", "e2e"},
		},
		{
			name: "check run without details URL omits link",
			facts: domain.CIFailureFacts{
				Ref:          "sha9999",
				Attempts:     1,
				FailingCount: 1,
				Checks:       []domain.CICheckFacts{{Name: "build", Conclusion: string(domain.CheckConclusionFailure), Failing: true}},
			},
			wantContains:   []string{"build"},
			wantNotContain: []string{"详情"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := ciEscalationBody(tt.facts)

			for _, want := range tt.wantContains {
				if !strings.Contains(got, want) {
					t.Errorf("ciEscalationBody(%+v) missing %q\ngot: %s", tt.facts, want, got)
				}
			}
			for _, notWant := range tt.wantNotContain {
				if strings.Contains(got, notWant) {
					t.Errorf("ciEscalationBody(%+v) unexpectedly contains %q\ngot: %s", tt.facts, notWant, got)
				}
			}
		})
	}
}

func TestAutoMergedBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		sha  string
		want string
	}{
		{
			name: "merge commit line follows the strategy",
			sha:  "abc123def",
			want: "AgentDeck 已自动合并 PR #99（myorg/myrepo）。\n策略：squash。\n合并提交：abc123def。",
		},
		{
			name: "empty merge commit omits the line",
			want: "AgentDeck 已自动合并 PR #99（myorg/myrepo）。\n策略：squash。",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			facts := domain.AutoMergedFacts{Owner: "myorg", Repo: "myrepo", PRNumber: 99, Strategy: domain.StrategySquash, SHA: tt.sha}

			got := autoMergedBody(facts)

			if got != tt.want {
				t.Errorf("autoMergedBody(sha %q) = %q, want %q", tt.sha, got, tt.want)
			}
		})
	}
}

func TestMergeConflictEscalationBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		facts domain.MergeConflictFacts
		want  string
	}{
		{
			name:  "one dispatched turn at max_retries 1",
			facts: domain.MergeConflictFacts{PRNumber: 42, Attempts: 2},
			want:  "已尝试 1 轮冲突修复，仍无法解决 PR #42 的冲突。需要人工 rebase。",
		},
		{
			name:  "zero dispatched turns at max_retries 0 (escalates without a rebase)",
			facts: domain.MergeConflictFacts{PRNumber: 7, Attempts: 1},
			want:  "已尝试 0 轮冲突修复，仍无法解决 PR #7 的冲突。需要人工 rebase。",
		},
		{
			name:  "three dispatched turns at max_retries 3",
			facts: domain.MergeConflictFacts{PRNumber: 99, Attempts: 4},
			want:  "已尝试 3 轮冲突修复，仍无法解决 PR #99 的冲突。需要人工 rebase。",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := mergeConflictEscalationBody(tt.facts)

			if got != tt.want {
				t.Errorf("mergeConflictEscalationBody(%+v) =\n  %q\nwant:\n  %q", tt.facts, got, tt.want)
			}
		})
	}
}

func budgetLines(lines ...string) string {
	return strings.Join(lines, "\n")
}

func TestBudgetHeldBody(t *testing.T) {
	t.Parallel()

	recordedAt := time.Date(2026, 8, 25, 9, 14, 3, 0, time.UTC)
	usedTokens := int64(128400)
	zeroTokens := int64(0)
	zeroStopped := 0
	oneStopped := 1
	twoStopped := 2
	usedUSD, noSpendUSD := 5.12, 0.0
	complete, incomplete := true, false

	const header = "AgentDeck 已停止调度这个 issue。\n记录时间：2026-08-25T09:14:03Z"

	tests := []struct {
		name     string
		facts    domain.BudgetHeldFacts
		want     string
		wantLine string
	}{
		{
			name: "session-only hold",
			facts: domain.BudgetHeldFacts{
				Reason: domain.BudgetHoldReasonSession, CeilingSetting: "agent.max_sessions",
				UsedSessions: 4, BudgetSessions: 3, TokensComplete: true, ExhaustedAt: recordedAt,
			},
			want: budgetLines(header,
				"上限：会话预算（agent.max_sessions）",
				"会话：4 / 3",
				"调高 agent.max_sessions 可以解除这个上限。"),
		},
		{
			name: "hold exhausted on both axes places Tokens before Sessions",
			facts: domain.BudgetHeldFacts{
				Reason: domain.BudgetHoldReasonToken, CeilingSetting: "agent.max_tokens",
				UsedSessions: 5, BudgetSessions: 3, UsedTokens: &usedTokens, BudgetTokens: 100000,
				TokensComplete: true, ExhaustedAt: recordedAt,
			},
			want: budgetLines(header,
				"上限：token 预算（agent.max_tokens）",
				"Token：128400 / 100000",
				"会话：5 / 3",
				"调高 agent.max_tokens 可以解除这个上限。"),
		},
		{
			name: "no usage reported prints the Tokens line as not measured",
			facts: domain.BudgetHeldFacts{
				Reason: domain.BudgetHoldReasonSession, UsedTokens: &zeroTokens, BudgetTokens: 500000, ExhaustedAt: recordedAt,
			},
			wantLine: "Token：未统计 / 500000",
		},
		{
			name: "measured zero prints the Tokens line as 0",
			facts: domain.BudgetHeldFacts{
				Reason: domain.BudgetHoldReasonSession, UsedTokens: &zeroTokens, BudgetTokens: 500000,
				TokensComplete: true, ExhaustedAt: recordedAt,
			},
			wantLine: "Token：0 / 500000",
		},
		{
			name: "reason without ceiling words omits the Ceiling and closing lines",
			facts: domain.BudgetHeldFacts{
				Reason: "some_future_reason", UsedSessions: 4, BudgetSessions: 3, ExhaustedAt: recordedAt,
			},
			want: budgetLines(header, "会话：4 / 3"),
		},
		{
			name: "one stopped-in-flight session renders the line in singular form",
			facts: domain.BudgetHeldFacts{
				Reason: domain.BudgetHoldReasonToken, CeilingSetting: "agent.max_tokens",
				UsedSessions: 5, BudgetSessions: 3, UsedTokens: &usedTokens, BudgetTokens: 100000,
				TokensComplete: true, StoppedInFlight: &oneStopped, ExhaustedAt: recordedAt,
			},
			want: budgetLines(header,
				"上限：token 预算（agent.max_tokens）",
				"Token：128400 / 100000",
				"会话：5 / 3",
				"停止时正在进行：1 个会话",
				"调高 agent.max_tokens 可以解除这个上限。"),
		},
		{
			name: "two stopped-in-flight sessions render the line in plural form",
			facts: domain.BudgetHeldFacts{
				Reason: domain.BudgetHoldReasonToken, CeilingSetting: "agent.max_tokens",
				UsedSessions: 5, BudgetSessions: 3, UsedTokens: &usedTokens, BudgetTokens: 100000,
				TokensComplete: true, StoppedInFlight: &twoStopped, ExhaustedAt: recordedAt,
			},
			want: budgetLines(header,
				"上限：token 预算（agent.max_tokens）",
				"Token：128400 / 100000",
				"会话：5 / 3",
				"停止时正在进行：2 个会话",
				"调高 agent.max_tokens 可以解除这个上限。"),
		},
		{
			name: "zero stopped-in-flight renders a body byte-identical to the no-stops golden",
			facts: domain.BudgetHeldFacts{
				Reason: domain.BudgetHoldReasonToken, CeilingSetting: "agent.max_tokens",
				UsedSessions: 5, BudgetSessions: 3, UsedTokens: &usedTokens, BudgetTokens: 100000,
				TokensComplete: true, StoppedInFlight: &zeroStopped, ExhaustedAt: recordedAt,
			},
			want: budgetLines(header,
				"上限：token 预算（agent.max_tokens）",
				"Token：128400 / 100000",
				"会话：5 / 3",
				"调高 agent.max_tokens 可以解除这个上限。"),
		},
		{
			name: "unset session ceiling omits the Sessions line and nil StoppedInFlight omits the Stopped in flight line",
			facts: domain.BudgetHeldFacts{
				Reason: domain.BudgetHoldReasonToken, CeilingSetting: "agent.max_tokens",
				UsedSessions: 5, UsedTokens: &usedTokens, BudgetTokens: 100000,
				TokensComplete: true, ExhaustedAt: recordedAt,
			},
			want: budgetLines(header,
				"上限：token 预算（agent.max_tokens）",
				"Token：128400 / 100000",
				"调高 agent.max_tokens 可以解除这个上限。"),
		},
		{
			name: "session-reason hold with stopped-in-flight sessions renders the line too: the gate is data availability, not the firing reason",
			facts: domain.BudgetHeldFacts{
				Reason: domain.BudgetHoldReasonSession, CeilingSetting: "agent.max_sessions",
				UsedSessions: 4, BudgetSessions: 3, TokensComplete: true, StoppedInFlight: &oneStopped, ExhaustedAt: recordedAt,
			},
			want: budgetLines(header,
				"上限：会话预算（agent.max_sessions）",
				"会话：4 / 3",
				"停止时正在进行：1 个会话",
				"调高 agent.max_sessions 可以解除这个上限。"),
		},
		{
			name: "money hold with a complete figure places Estimated cost between Ceiling and Tokens",
			facts: domain.BudgetHeldFacts{
				Reason: domain.BudgetHoldReasonMoney, CeilingSetting: "agent.max_cost_usd",
				UsedSessions: 5, BudgetSessions: 3, UsedTokens: &usedTokens, BudgetTokens: 100000,
				TokensComplete: true, UsedUSD: &usedUSD, UsedUSDComplete: &complete, BudgetUSD: 5, ExhaustedAt: recordedAt,
			},
			want: budgetLines(header,
				"上限：费用预算（agent.max_cost_usd）",
				"预估费用：$5.12 / $5.00",
				"Token：128400 / 100000",
				"会话：5 / 3",
				"调高 agent.max_cost_usd 可以解除这个上限。"),
		},
		{
			name: "an incomplete figure at zero prints the Estimated cost line as unknown",
			facts: domain.BudgetHeldFacts{
				Reason: domain.BudgetHoldReasonSession, UsedUSD: &noSpendUSD, UsedUSDComplete: &incomplete, BudgetUSD: 5, ExhaustedAt: recordedAt,
			},
			wantLine: "预估费用：未知 / $5.00",
		},
		{
			name: "an incomplete figure above zero prints the Estimated cost line as a lower bound",
			facts: domain.BudgetHeldFacts{
				Reason: domain.BudgetHoldReasonSession, UsedUSD: &usedUSD, UsedUSDComplete: &incomplete, BudgetUSD: 5, ExhaustedAt: recordedAt,
			},
			wantLine: "预估费用：至少 $5.12 / $5.00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := budgetHeldBody(tt.facts)

			if tt.wantLine != "" {
				if !strings.Contains(got, tt.wantLine) {
					t.Errorf("budgetHeldBody(%+v) =\n%q\nwant a line %q", tt.facts, got, tt.wantLine)
				}
				return
			}
			if got != tt.want {
				t.Errorf("budgetHeldBody(%+v) =\n%q\nwant\n%q", tt.facts, got, tt.want)
			}
		})
	}
}
