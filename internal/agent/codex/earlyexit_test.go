package codex

import (
	"testing"

	"github.com/xiaoguang126/agentdeck/internal/agent/agenttest/credentialtest"
	"github.com/xiaoguang126/agentdeck/internal/domain"
)

func TestEarlyExitConformance(t *testing.T) {
	// Not parallel: AssertEarlyExitReport sets PATH through t.Setenv.
	adapter, err := NewCodexAdapter()
	if err != nil {
		t.Fatalf("NewCodexAdapter() error = %v", err)
	}

	credentialtest.AssertEarlyExitReport(t, "codex", adapter, domain.AgentConfig{})
}
