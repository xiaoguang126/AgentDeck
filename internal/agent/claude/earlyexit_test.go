package claude

import (
	"testing"

	"github.com/xiaoguang126/agentdeck/internal/agent/agenttest/credentialtest"
	"github.com/xiaoguang126/agentdeck/internal/domain"
)

func TestEarlyExitConformance(t *testing.T) {
	// Not parallel: AssertEarlyExitReport sets PATH through t.Setenv.
	adapter, err := NewClaudeCodeAdapter()
	if err != nil {
		t.Fatalf("NewClaudeCodeAdapter() error = %v", err)
	}

	credentialtest.AssertEarlyExitReport(t, "claude-code", adapter, domain.AgentConfig{})
}
