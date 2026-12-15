package server

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// promqlMetricRE matches agentdeck_ metric name tokens in PromQL expressions.
var promqlMetricRE = regexp.MustCompile(`\bagentdeck_[a-z_]+`)

// knownAgentDeckMetrics is the canonical list of agentdeck_ metric family names
// registered by NewPromMetrics. Add new entries here when adding metrics
// to metrics.go, and ensure the Grafana dashboard also covers them.
var knownAgentDeckMetrics = []string{
	"agentdeck_build_info",
	"agentdeck_sessions_running",
	"agentdeck_sessions_retrying",
	"agentdeck_slots_available",
	"agentdeck_active_sessions_elapsed_seconds",
	"agentdeck_tokens_total",
	"agentdeck_agent_runtime_seconds_total",
	"agentdeck_dispatches_total",
	"agentdeck_worker_exits_total",
	"agentdeck_retries_total",
	"agentdeck_reconciliation_actions_total",
	"agentdeck_poll_cycles_total",
	"agentdeck_poll_duration_seconds",
	"agentdeck_tracker_requests_total",
	"agentdeck_handoff_transitions_total",
	"agentdeck_dispatch_transitions_total",
	"agentdeck_tracker_comments_total",
	"agentdeck_tool_calls_total",
	"agentdeck_worker_duration_seconds",
	"agentdeck_ssh_host_usage",
	"agentdeck_ci_status_checks_total",
	"agentdeck_ci_escalations_total",
	"agentdeck_review_checks_total",
	"agentdeck_review_escalations_total",
	"agentdeck_reactions_auto_merge_total",
	"agentdeck_dispatch_rule_match_total",
	"agentdeck_candidate_holds_total",
	"agentdeck_budget_exhaustions_total",
	"agentdeck_runs_stopped_by_budget_total",
	"agentdeck_budget_exhausted_issues",
	"agentdeck_self_review_iterations_total",
	"agentdeck_self_review_sessions_total",
	"agentdeck_self_review_verification_duration_seconds",
	"agentdeck_self_review_cap_reached_total",
}

// stripHistogramSuffix removes PromQL-specific histogram suffixes so that
// references like agentdeck_worker_duration_seconds_bucket map back to the
// registered family name agentdeck_worker_duration_seconds.
func stripHistogramSuffix(name string) string {
	for _, sfx := range []string{"_bucket", "_sum", "_count"} {
		if before, ok := strings.CutSuffix(name, sfx); ok {
			return before
		}
	}
	return name
}

// TestGrafanaDashboardCoversAllMetrics parses examples/grafana-dashboard.json
// and verifies that every registered agentdeck_ metric name appears in at least
// one panel's PromQL expression. This guards against metric-to-panel drift
// when new metrics are added to metrics.go.
func TestGrafanaDashboardCoversAllMetrics(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("../../examples/grafana-dashboard.json")
	if err != nil {
		t.Fatalf("reading grafana dashboard: %v", err)
	}

	type panelJSON struct {
		Targets []struct {
			Expr string `json:"expr"`
		} `json:"targets"`
		Panels []panelJSON `json:"panels"` // collapsed rows nest panels here
	}
	var dash struct {
		Panels []panelJSON `json:"panels"`
	}
	if err := json.Unmarshal(raw, &dash); err != nil {
		t.Fatalf("parsing grafana dashboard JSON: %v", err)
	}

	// Collect all agentdeck_ base metric names referenced across all panels,
	// including panels nested inside collapsed rows.
	referenced := make(map[string]bool, len(knownAgentDeckMetrics))
	var walkPanels func([]panelJSON)
	walkPanels = func(panels []panelJSON) {
		for _, panel := range panels {
			for _, target := range panel.Targets {
				for _, match := range promqlMetricRE.FindAllString(target.Expr, -1) {
					referenced[stripHistogramSuffix(match)] = true
				}
			}
			walkPanels(panel.Panels)
		}
	}
	walkPanels(dash.Panels)

	for _, name := range knownAgentDeckMetrics {
		if !referenced[name] {
			t.Errorf("metric %q is not referenced in any Grafana panel", name)
		}
	}
}
