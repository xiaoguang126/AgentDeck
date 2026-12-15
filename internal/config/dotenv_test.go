package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeDotEnvFile creates a temp .env file with the given content and
// returns its absolute path. Shared by dotenv_test.go, envoverride_test.go
// and config_test.go (all in package config).
func writeDotEnvFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writeDotEnvFile: %v", err)
	}
	return path
}

func TestParseDotEnv(t *testing.T) {
	t.Parallel()

	t.Run("empty path returns nil nil", func(t *testing.T) {
		t.Parallel()
		got, err := parseDotEnv("")
		if err != nil {
			t.Fatalf("parseDotEnv(\"\") unexpected error: %v", err)
		}
		if got != nil {
			t.Errorf("parseDotEnv(\"\") = %v, want nil", got)
		}
	})

	t.Run("nonexistent file returns nil nil", func(t *testing.T) {
		t.Parallel()
		path := filepath.Join(t.TempDir(), "does_not_exist.env")
		got, err := parseDotEnv(path)
		if err != nil {
			t.Fatalf("parseDotEnv(nonexistent) unexpected error: %v", err)
		}
		if got != nil {
			t.Errorf("parseDotEnv(nonexistent) = %v, want nil", got)
		}
	})

	tests := []struct {
		name      string
		content   string
		want      map[string]string
		wantErr   bool
		errSubstr string // substring expected in error message
	}{
		{
			name:    "empty file",
			content: "",
			want:    map[string]string{},
		},
		{
			name:    "comment only lines",
			content: "# this is a comment\n  # indented comment\n",
			want:    map[string]string{},
		},
		{
			name:    "blank lines only",
			content: "\n\n   \n",
			want:    map[string]string{},
		},
		{
			name:    "simple key value pair",
			content: "AGENTDECK_FOO=bar\n",
			want:    map[string]string{"AGENTDECK_FOO": "bar"},
		},
		{
			name:    "multiple pairs",
			content: "AGENTDECK_FOO=bar\nAGENTDECK_BAR=baz\n",
			want:    map[string]string{"AGENTDECK_FOO": "bar", "AGENTDECK_BAR": "baz"},
		},
		{
			name:    "non-agentdeck keys silently ignored",
			content: "OTHER=ignored\nAGENTDECK_KEEP=yes\nANOTHER_KEY=also_ignored\n",
			want:    map[string]string{"AGENTDECK_KEEP": "yes"},
		},
		{
			name:    "double-quoted value strips quotes",
			content: "AGENTDECK_KEY=\"my-value\"\n",
			want:    map[string]string{"AGENTDECK_KEY": "my-value"},
		},
		{
			name:    "single-quoted value strips quotes",
			content: "AGENTDECK_KEY='my-value'\n",
			want:    map[string]string{"AGENTDECK_KEY": "my-value"},
		},
		{
			name:    "whitespace trimmed around key and value",
			content: "  AGENTDECK_KEY  =  value  \n",
			want:    map[string]string{"AGENTDECK_KEY": "value"},
		},
		{
			name:    "dollar sign in value not interpolated",
			content: "AGENTDECK_KEY=$FOO_BAR\n",
			want:    map[string]string{"AGENTDECK_KEY": "$FOO_BAR"},
		},
		{
			name:    "blank lines between entries",
			content: "\n\nAGENTDECK_X=1\n\nAGENTDECK_Y=2\n\n",
			want:    map[string]string{"AGENTDECK_X": "1", "AGENTDECK_Y": "2"},
		},
		{
			name:    "embedded equals sign uses first separator",
			content: "AGENTDECK_KEY=val=ue\n",
			want:    map[string]string{"AGENTDECK_KEY": "val=ue"},
		},
		{
			name:    "empty value",
			content: "AGENTDECK_KEY=\n",
			want:    map[string]string{"AGENTDECK_KEY": ""},
		},
		{
			name:    "mixed agentdeck and non-agentdeck keys",
			content: "HOME=/root\nAGENTDECK_A=1\nPATH=/usr/bin\nAGENTDECK_B=2\n",
			want:    map[string]string{"AGENTDECK_A": "1", "AGENTDECK_B": "2"},
		},
		{
			name:    "comment following entries",
			content: "AGENTDECK_A=1\n# trailing comment\n",
			want:    map[string]string{"AGENTDECK_A": "1"},
		},
		{
			name:    "quoted value with spaces inside",
			content: "AGENTDECK_KEY=\"hello world\"\n",
			want:    map[string]string{"AGENTDECK_KEY": "hello world"},
		},
		{
			name:    "unmatched quotes not stripped",
			content: "AGENTDECK_KEY=\"unmatched\n",
			// No closing quote on one line -> quote is not stripped, so value is `"unmatched`
			want: map[string]string{"AGENTDECK_KEY": "\"unmatched"},
		},
		{
			name:      "missing equals at line 1",
			content:   "AGENTDECK_KEY_NO_EQUALS\n",
			wantErr:   true,
			errSubstr: ":1:",
		},
		{
			name:      "missing equals line number counts blank and comment lines",
			content:   "# comment\n\nAGENTDECK_BAD_LINE\n",
			wantErr:   true,
			errSubstr: ":3:",
		},
		{
			name:      "invalid key character dash",
			content:   "AGENTDECK_KEY-INVALID=val\n",
			wantErr:   true,
			errSubstr: "invalid key",
		},
		{
			name:      "invalid key character space",
			content:   "AGENTDECK KEY=val\n",
			wantErr:   true,
			errSubstr: "invalid key",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			path := writeDotEnvFile(t, tt.content)

			got, err := parseDotEnv(path)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseDotEnv(%q) = nil error, want error", path)
				}
				if tt.errSubstr != "" && !strings.Contains(err.Error(), tt.errSubstr) {
					t.Errorf("parseDotEnv(%q) error = %q, want it to contain %q", path, err.Error(), tt.errSubstr)
				}
				return
			}

			if err != nil {
				t.Fatalf("parseDotEnv(%q) unexpected error: %v", path, err)
			}

			if got == nil {
				t.Fatalf("parseDotEnv(%q) = nil, want non-nil map", path)
			}

			for k, wantV := range tt.want {
				if gotV, ok := got[k]; !ok {
					t.Errorf("parseDotEnv(%q): missing key %q", path, k)
				} else if gotV != wantV {
					t.Errorf("parseDotEnv(%q)[%q] = %q, want %q", path, k, gotV, wantV)
				}
			}
			for k := range got {
				if _, ok := tt.want[k]; !ok {
					t.Errorf("parseDotEnv(%q): unexpected key %q = %q", path, k, got[k])
				}
			}
		})
	}
}
