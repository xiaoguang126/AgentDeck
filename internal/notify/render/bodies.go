package render

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/xiaoguang126/agentdeck/internal/domain"
	"github.com/xiaoguang126/agentdeck/internal/pricing"
)

// startedBody is the text of every session dispatch, for every agent kind
// and every tracker kind alike: a business reader of the issue needs only
// that a session started, not an internal integration name or a dispatch
// counter.
const startedBody = "AgentDeck 会话开始。"

// completionBody returns the text for a normal exit. RetryScheduled
// distinguishes "completed (re-queuing)" from "completed". The text carries
// no session identifier: a reader of the issue cannot act on it, and a
// public issue would publish it.
func completionBody(f domain.SessionCompletedFacts) string {
	headline := "AgentDeck 会话完成。"
	if f.RetryScheduled {
		headline = "AgentDeck 会话完成（已重新排队）。"
	}
	return fmt.Sprintf("%s\n用时：%s\n轮次：%d",
		headline, f.Elapsed.Truncate(time.Second).String(), f.Turns)
}

// failureBody returns the text for an error exit. It carries neither the
// error text nor the session identifier: the issue may be public, and the
// cause stays in the log, the run history, and the dashboard.
func failureBody(f domain.SessionFailedFacts) string {
	retryLine := "不会重试（不可重试的错误）"
	if f.RetryScheduled {
		retryLine = fmt.Sprintf("将重试（第 %d 次）", f.NextAttempt)
	}
	return fmt.Sprintf("AgentDeck 会话失败。\n用时：%s\n%s",
		f.Elapsed.Truncate(time.Second).String(), retryLine)
}

// softStopBody returns the text for an exit triggered by a recognized A2O
// status signal.
func softStopBody(f domain.SessionStoppedFacts) string {
	return fmt.Sprintf("AgentDeck 会话结束（agent 报告：%s）。\n用时：%s\n轮次：%d",
		softStopReason(f.Reason), f.Elapsed.Truncate(time.Second).String(), f.Turns)
}

func softStopReason(reason string) string {
	switch reason {
	case "blocked":
		return "阻塞，需要人工介入"
	case "needs-human-review":
		return "需要人工评审"
	case "no-change-needed":
		return "无需改动"
	default:
		return reason
	}
}

// ciEscalationBody returns the plain-text escalation for CI failures that
// exceeded the retry budget.
func ciEscalationBody(f domain.CIFailureFacts) string {
	var b strings.Builder
	fmt.Fprintf(&b, "CI 修复次数已用尽\n\n")
	fmt.Fprintf(&b, "已尝试 %d 次 CI 修复，%s 上的 CI 仍然失败。\n\n", f.Attempts, f.Ref)

	if f.FailingCount > 0 {
		fmt.Fprintf(&b, "失败检查：%d\n", f.FailingCount)
	}

	for _, check := range f.Checks {
		if !check.Failing {
			continue
		}
		fmt.Fprintf(&b, "- %s: %s", check.Name, check.Conclusion)
		if check.DetailsURL != "" {
			fmt.Fprintf(&b, "（详情：%s）", check.DetailsURL)
		}
		b.WriteString("\n")
	}

	b.WriteString("\n需要人工介入。")
	return b.String()
}

// triageEscalationBody returns the operator-facing text for an escalation a
// triage command requested. The subject
// is the short phrase naming what was triaged: "ref <head sha>" for CI, and
// "PR #<number>" for the three pull-request kinds, the same subjects the
// budget escalations name.
func triageEscalationBody(eventType domain.EventType, f domain.TriageEscalationFacts) string {
	kind, subject := triageKind(eventType), "PR #"+strconv.Itoa(f.PRNumber)
	if eventType == domain.EventEscalationCIFailure {
		subject = "ref " + f.Ref
	}
	return fmt.Sprintf(
		"%s 分流命令要求人工处理 %s。\n\n"+
			"AgentDeck 在派发修复前运行了配置的分流命令，命令返回 \"escalate\"，"+
			"因此没有派发修复，也没有消耗重试或修复预算。需要人工介入。",
		kind, subject)
}

func triageKind(eventType domain.EventType) string {
	switch eventType {
	case domain.EventEscalationCIFailure:
		return "CI"
	case domain.EventEscalationReviewComments:
		return "评审"
	case domain.EventEscalationBotReview:
		return "机器人评审"
	case domain.EventEscalationMergeConflicts:
		return "合并冲突"
	default:
		return string(eventType)
	}
}

// reviewEscalationBody returns the plain-text escalation for review fixes
// that exceeded the turn budget.
func reviewEscalationBody(f domain.ReviewEscalationFacts) string {
	var b strings.Builder
	fmt.Fprintf(&b, "PR #%d（分支 %s）的自动修复次数已用尽。\n", f.PRNumber, f.Branch)
	fmt.Fprintf(&b, "已尝试 %d 轮，剩余评审意见需要人工处理。", f.Turns)
	return b.String()
}

// botReviewEscalationBody returns the escalation used when the bot review
// continuation turn budget is exhausted.
func botReviewEscalationBody(f domain.BotReviewEscalationFacts) string {
	return fmt.Sprintf(
		"已尝试 %d 轮机器人评审修复，仍无法解决 PR #%d 的自动评审意见。剩余意见需要人工处理。",
		f.Turns,
		f.PRNumber,
	)
}

// mergeConflictEscalationBody returns the plain-text escalation used when
// the per-episode retry budget is exhausted.
func mergeConflictEscalationBody(f domain.MergeConflictFacts) string {
	// The observation that trips the retry cap dispatches no continuation, so
	// the number of resolution turns actually dispatched is attempts-1. At
	// max_retries 0 this is 0: the reaction escalates on first detection
	// without attempting a rebase.
	dispatched := f.Attempts - 1
	return fmt.Sprintf(
		"已尝试 %d 轮冲突修复，仍无法解决 PR #%d 的冲突。需要人工 rebase。",
		dispatched,
		f.PRNumber,
	)
}

// autoMergeEscalationBody returns the escalation used when MaxRetries is
// exhausted.
func autoMergeEscalationBody(f domain.AutoMergeEscalationFacts) string {
	return fmt.Sprintf(
		"自动合并已尝试 %d 次，仍无法完成 PR #%d 的合并。需要人工合并。",
		f.Turns,
		f.PRNumber,
	)
}

// autoMergedBody returns the text used on a successful auto-merge. The
// merge-commit line appears only when the merge result carries a commit
// identifier.
func autoMergedBody(f domain.AutoMergedFacts) string {
	var b strings.Builder
	fmt.Fprintf(&b, "AgentDeck 已自动合并 PR #%d（%s/%s）。\n", f.PRNumber, f.Owner, f.Repo)
	fmt.Fprintf(&b, "策略：%s。", string(f.Strategy))
	if f.SHA != "" {
		fmt.Fprintf(&b, "\n合并提交：%s。", f.SHA)
	}
	return b.String()
}

// mergeCompletionBody returns the plain-text escalation used when a
// merge-completion transition cannot be performed. It names the pull
// request number, repository, configured target state, and the number of
// transition calls made, and no internal symbol, table, or file path.
func mergeCompletionBody(f domain.MergeCompletionFacts) string {
	return fmt.Sprintf(
		"已尝试 %d 次，仍无法在 PR #%d（%s/%s）合并后把 issue 切换到 %q。需要人工切换。",
		f.Attempts,
		f.PRNumber,
		f.Owner,
		f.Repo,
		f.TargetState,
	)
}

// mergeCompletionMissingSHABody returns the operator-facing explanation
// used after the missing-SHA grace period. It includes the affected
// repository and pull request, elapsed wait, escalation reason, and the
// manual follow-up.
func mergeCompletionMissingSHABody(f domain.MergeCompletionMissingSHAFacts) string {
	return fmt.Sprintf(
		"已等待 %s：%s/%s 的 PR #%d 报告已合并，但没有提供合并提交标识。AgentDeck 会继续观察，如果 forge 返回该提交就把 issue 切换到 %q。请在 forge 中确认合并结果，必要时手动切换。",
		f.Waited.Round(time.Second),
		f.Owner,
		f.Repo,
		f.PRNumber,
		f.TargetState,
	)
}

// budgetHoldCeilingWords names each budget-hold reason in the words the
// notice uses. A reason absent from this map renders no Ceiling: line at
// all, rather than a machine value or an invented phrase.
var budgetHoldCeilingWords = map[string]string{
	domain.BudgetHoldReasonSession: "会话预算",
	domain.BudgetHoldReasonToken:   "token 预算",
	domain.BudgetHoldReasonMoney:   "费用预算",
}

// budgetHoldTokenSpend words the token sum for the notice: unknown spend is
// never printed as zero, and a sum that leaves spend out is marked as a
// lower bound. UsedTokens must be non-nil.
func budgetHoldTokenSpend(f domain.BudgetHeldFacts) string {
	used := *f.UsedTokens
	switch {
	case f.TokensComplete:
		return strconv.FormatInt(used, 10)
	case used == 0:
		return "未统计"
	default:
		return fmt.Sprintf("至少 %d", used)
	}
}

// budgetHoldMoneySpend renders the estimated cost: exact when the figure is
// complete, else a lower bound, or unknown when nothing priced. UsedUSD must
// be non-nil.
func budgetHoldMoneySpend(f domain.BudgetHeldFacts) string {
	used := *f.UsedUSD
	switch {
	case f.UsedUSDComplete != nil && *f.UsedUSDComplete:
		return pricing.FormatUSD(used)
	case used == 0:
		return "未知"
	default:
		return "至少 " + pricing.FormatUSD(used)
	}
}

// budgetHeldBody renders the plain-text notice body from the facts alone.
// The body is a past-tense event record and MUST NOT assert a present state, use
// imperative or sufficiency-claiming phrasing, or interpolate the issue's
// identifier, which the comment is already attached to.
func budgetHeldBody(f domain.BudgetHeldFacts) string {
	lines := []string{
		"AgentDeck 已停止调度这个 issue。",
		fmt.Sprintf("记录时间：%s", f.ExhaustedAt.Format(time.RFC3339)),
	}

	word, hasWord := budgetHoldCeilingWords[f.Reason]
	setting := f.CeilingSetting
	hasSetting := setting != ""
	if hasWord && hasSetting {
		lines = append(lines, fmt.Sprintf("上限：%s（%s）", word, setting))
	}

	if f.BudgetUSD > 0 && f.UsedUSD != nil {
		lines = append(lines, fmt.Sprintf("预估费用：%s / %s", budgetHoldMoneySpend(f), pricing.FormatUSD(f.BudgetUSD)))
	}
	if f.BudgetTokens > 0 && f.UsedTokens != nil {
		lines = append(lines, fmt.Sprintf("Token：%s / %d", budgetHoldTokenSpend(f), f.BudgetTokens))
	}
	if f.BudgetSessions > 0 {
		lines = append(lines, fmt.Sprintf("会话：%d / %d", f.UsedSessions, f.BudgetSessions))
	}
	if f.StoppedInFlight != nil && *f.StoppedInFlight > 0 {
		lines = append(lines, fmt.Sprintf("停止时正在进行：%d 个会话", *f.StoppedInFlight))
	}

	if hasSetting {
		lines = append(lines, fmt.Sprintf("调高 %s 可以解除这个上限。", setting))
	}

	return strings.Join(lines, "\n")
}

// stageBody returns the public text of a stage event. It names no error,
// session, or agent, so a tracker comment may post it.
func stageBody(eventType domain.EventType, stage domain.StageTransition) string {
	headline := "AgentDeck 已将 issue 推进到下一阶段。"
	lines := []string{"来源：" + stage.SourceRule, "目标：" + stage.TargetRule}
	if eventType == domain.EventStageNotAdvanced {
		headline = "AgentDeck 未将 issue 推进到下一阶段。"
		lines = append(lines, "原因："+stageNotAdvancedPhrase(stage.Reason))
	}
	lines = append(lines, "阶段跳数："+strconv.Itoa(stage.HopCount), "链路："+stage.ChainID)
	return strings.Join(append([]string{headline}, lines...), "\n")
}

func stageNotAdvancedPhrase(reason string) string {
	if reason == domain.StageReasonCeiling {
		return "issue 已达到连续阶段推进上限（dispatch.max_consecutive_hops）"
	}
	return "无法给 issue 添加下一阶段的标签"
}
