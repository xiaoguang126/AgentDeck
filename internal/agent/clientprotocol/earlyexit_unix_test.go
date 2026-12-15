//go:build unix

package clientprotocol

import (
	"testing"

	"github.com/xiaoguang126/agentdeck/internal/agent/agenttest/credentialtest"
	"github.com/xiaoguang126/agentdeck/internal/domain"
)

func TestEarlyExitConformance(t *testing.T) {
	// Not parallel: AssertEarlyExitReport sets PATH through t.Setenv.
	adapter, err := NewClientProtocolAdapter()
	if err != nil {
		t.Fatalf("NewClientProtocolAdapter() error = %v", err)
	}

	credentialtest.AssertEarlyExitReport(t, "agent-client-protocol", adapter, domain.AgentConfig{ReadTimeoutMS: 5000})
}
