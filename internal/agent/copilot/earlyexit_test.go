package copilot

import (
	"testing"

	"github.com/xiaoguang126/agentdeck/internal/agent/agenttest/credentialtest"
	"github.com/xiaoguang126/agentdeck/internal/domain"
)

func TestEarlyExitConformance(t *testing.T) {
	// Not parallel: AssertEarlyExitReport sets PATH through t.Setenv.
	adapter, err := NewCopilotAdapter()
	if err != nil {
		t.Fatalf("NewCopilotAdapter() error = %v", err)
	}

	credentialtest.AssertEarlyExitReport(t, "copilot-cli", adapter, domain.AgentConfig{})
}
