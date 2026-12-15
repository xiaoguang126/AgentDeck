package credentialtest

import (
	"testing"

	"github.com/xiaoguang126/agentdeck/internal/agent/agenttest"
)

func TestMain(m *testing.M) {
	agenttest.Main(m, map[string]agenttest.Scenario{})
}
