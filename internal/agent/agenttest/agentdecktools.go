package agenttest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xiaoguang126/agentdeck/internal/workspacekit"
)

const (
	// AgentDeckToolsServer is the server name an MCP config from
	// [NewAgentDeckTools] gives the AgentDeck MCP server, as the orchestrator does.
	AgentDeckToolsServer = "agentdeck-tools"

	// AgentDeckStatusTool is the tool [NewAgentDeckTools] serves: the one AgentDeck
	// tool that needs no tracker, only a workspace.
	AgentDeckStatusTool = "agentdeck_status"
)

// AgentDeckTools is the real AgentDeck MCP server, configured for one workspace
// the way the orchestrator configures a session, with its traffic recorded.
type AgentDeckTools struct {
	Relay      RecordingMCPRelay
	ConfigPath string
	Identity   map[string]string
}

// NewAgentDeckTools builds the agentdeck binary and writes an MCP config at
// workspace/.agentdeck/mcp.json, the path the orchestrator uses, naming one
// server, [AgentDeckToolsServer], which runs "agentdeck mcp-server" behind a
// [RecordingMCPRelay]. The config's env block is [AgentDeckTools].Identity:
// AGENTDECK_WORKSPACE is workspace and AGENTDECK_DISPATCH_ID is random per call, so
// no inherited variable can carry it.
//
// The calling package's TestMain must call [Main]. It runs the go command, so
// it must be called before a test points HOME away from the developer's
// toolchain.
func NewAgentDeckTools(t testing.TB, workspace string) AgentDeckTools {
	t.Helper()

	dir := t.TempDir()
	agentdeck := filepath.Join(dir, "agentdeck")
	build := exec.CommandContext(context.Background(), "go", "build", "-o", agentdeck, "github.com/xiaoguang126/agentdeck/cmd/agentdeck") //nolint:gosec // G204: the output path is the test's own t.TempDir.
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build cmd/agentdeck: %v\n%s", err, out)
	}

	workflow := filepath.Join(dir, "WORKFLOW.md")
	if err := os.WriteFile(workflow, []byte("---\npolling:\n  interval_ms: 30000\n---\nDo something.\n"), 0o600); err != nil {
		t.Fatalf("write %s: %v", workflow, err)
	}

	dispatchID := make([]byte, 16)
	if _, err := rand.Read(dispatchID); err != nil {
		t.Fatalf("read random bytes: %v", err)
	}
	identity := map[string]string{
		"AGENTDECK_WORKSPACE":   workspace,
		"AGENTDECK_DISPATCH_ID": hex.EncodeToString(dispatchID),
	}

	relay := NewRecordingMCPRelay(t, dir, agentdeck, slices.Sorted(maps.Keys(identity))...)
	server := map[string]any{
		"type":    "stdio",
		"command": relay.Command,
		"args":    []string{"mcp-server", "--workflow", workflow},
		"env":     identity,
	}
	doc, err := json.Marshal(map[string]any{"mcpServers": map[string]any{AgentDeckToolsServer: server}})
	if err != nil {
		t.Fatalf("encode MCP config: %v", err)
	}
	agentdeckDir, err := workspacekit.OpenAgentDeckDir(workspace, true)
	if err != nil {
		t.Fatalf("open %s: %v", workspace, err)
	}
	defer agentdeckDir.Close() //nolint:errcheck // the handle is not needed once the config is written
	if err := workspacekit.ReplaceFile(agentdeckDir, "mcp.json", doc); err != nil {
		t.Fatalf("write MCP config in %s: %v", workspace, err)
	}
	return AgentDeckTools{Relay: relay, ConfigPath: filepath.Join(workspace, workspacekit.AgentDeckDir, "mcp.json"), Identity: identity}
}
