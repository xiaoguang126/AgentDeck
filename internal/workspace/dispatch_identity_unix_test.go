//go:build unix

package workspace

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/xiaoguang126/agentdeck/internal/waittest"
	"github.com/xiaoguang126/agentdeck/internal/workspacekit"
)

func TestReadDispatchSessionID_FIFOAtRecordPath(t *testing.T) {
	t.Parallel()

	ws := t.TempDir()
	if err := os.Mkdir(filepath.Join(ws, workspacekit.AgentDeckDir), 0o750); err != nil {
		t.Fatalf("Mkdir(.agentdeck): %v", err)
	}
	fifoPath := filepath.Join(ws, workspacekit.AgentDeckDir, dispatchIdentityFile)
	if err := unix.Mkfifo(fifoPath, 0o600); err != nil {
		t.Skipf("Mkfifo unavailable in this test environment: %v", err)
	}

	logger, getLog := slogCapture()

	done := make(chan string, 1)
	go func() { done <- ReadDispatchSessionID(ws, "D1", logger) }()

	if got := waittest.Receive(t, done, "ReadDispatchSessionID on a FIFO with no writer"); got != "" {
		t.Errorf("ReadDispatchSessionID(FIFO at record) = %q, want empty", got)
	}

	assertWarnReason(t, getLog(), "not_regular")
}
