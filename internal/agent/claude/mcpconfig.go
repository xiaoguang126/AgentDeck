package claude

import (
	"path/filepath"

	"github.com/xiaoguang126/agentdeck/internal/agent/agentcore"
	"github.com/xiaoguang126/agentdeck/internal/agent/mcpconfig"
	"github.com/xiaoguang126/agentdeck/internal/agent/sshutil"
	"github.com/xiaoguang126/agentdeck/internal/workspacekit"
)

const mcpConfigName = "claude-mcp.json"

// writeDerivedConfig returns the path a local launch hands to --mcp-config.
func writeDerivedConfig(workspacePath string, tools *agentcore.ToolSession) (string, error) {
	doc := tools.Delivery(sshutil.ForwardOutcome{}).Document
	if err := workspacekit.WriteAgentDeckFile(workspacePath, mcpConfigName, doc); err != nil {
		return "", err
	}
	return filepath.Join(workspacePath, workspacekit.AgentDeckDir, mcpConfigName), nil
}

// placeMCPConfig passes the delivery inline: a host path names nothing on the
// remote host.
func placeMCPConfig(d mcpconfig.Delivery) sshutil.LatePreamble {
	if len(d.Document) == 0 {
		return sshutil.LatePreamble{}
	}
	return sshutil.LatePreamble{Args: []string{"--mcp-config", string(d.Document)}}
}
