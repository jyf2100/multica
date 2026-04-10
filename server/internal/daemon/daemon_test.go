package daemon

import (
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestNormalizeServerBaseURL(t *testing.T) {
	t.Parallel()

	got, err := NormalizeServerBaseURL("ws://localhost:8080/ws")
	if err != nil {
		t.Fatalf("NormalizeServerBaseURL returned error: %v", err)
	}
	if got != "http://localhost:8080" {
		t.Fatalf("expected http://localhost:8080, got %s", got)
	}
}

func TestBuildPromptContainsIssueID(t *testing.T) {
	t.Parallel()

	issueID := "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	prompt := BuildPrompt(Task{
		IssueID: issueID,
		Agent: &AgentData{
			Name: "Local Codex",
			Skills: []SkillData{
				{Name: "Concise", Content: "Be concise."},
			},
		},
	})

	// Prompt should contain the issue ID and CLI hint.
	for _, want := range []string{
		issueID,
		"multica issue get",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt missing %q", want)
		}
	}

	// Skills should NOT be inlined in the prompt (they're in runtime config).
	for _, absent := range []string{"## Agent Skills", "Be concise."} {
		if strings.Contains(prompt, absent) {
			t.Fatalf("prompt should NOT contain %q (skills are in runtime config)", absent)
		}
	}
}

func TestBuildPromptNoIssueDetails(t *testing.T) {
	t.Parallel()

	prompt := BuildPrompt(Task{
		IssueID: "test-id",
		Agent:   &AgentData{Name: "Test"},
	})

	// Prompt should not contain issue title/description (agent fetches via CLI).
	for _, absent := range []string{"**Issue:**", "**Summary:**"} {
		if strings.Contains(prompt, absent) {
			t.Fatalf("prompt should NOT contain %q — agent fetches details via CLI", absent)
		}
	}
}

func TestIsWorkspaceNotFoundError(t *testing.T) {
	t.Parallel()

	err := &requestError{
		Method:     http.MethodPost,
		Path:       "/api/daemon/register",
		StatusCode: http.StatusNotFound,
		Body:       `{"error":"workspace not found"}`,
	}
	if !isWorkspaceNotFoundError(err) {
		t.Fatal("expected workspace not found error to be recognized")
	}

	if isWorkspaceNotFoundError(&requestError{StatusCode: http.StatusInternalServerError, Body: `{"error":"workspace not found"}`}) {
		t.Fatal("did not expect 500 to be treated as workspace not found")
	}
}

func TestAgentReachableServerBaseURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "localhost_http_becomes_ipv4_loopback",
			in:   "http://localhost:8080",
			want: "http://127.0.0.1:8080",
		},
		{
			name: "localhost_https_becomes_ipv4_loopback",
			in:   "https://localhost:8443",
			want: "https://127.0.0.1:8443",
		},
		{
			name: "ipv4_loopback_is_unchanged",
			in:   "http://127.0.0.1:8080",
			want: "http://127.0.0.1:8080",
		},
		{
			name: "remote_host_is_unchanged",
			in:   "https://multica.example.com",
			want: "https://multica.example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := agentReachableServerBaseURL(tt.in); got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestMaybeAddShellIsolationEnvForCodex(t *testing.T) {
	t.Parallel()

	rootDir := t.TempDir()
	env := map[string]string{
		"PATH": "/usr/bin:/bin",
	}

	if err := maybeAddShellIsolationEnv(env, "codex", rootDir); err != nil {
		t.Fatalf("maybeAddShellIsolationEnv returned error: %v", err)
	}

	want := rootDir + "/shell-dotdir"
	if got := env["ZDOTDIR"]; got != want {
		t.Fatalf("expected ZDOTDIR=%q, got %q", want, got)
	}

	if info, err := os.Stat(want); err != nil {
		t.Fatalf("expected shell-dotdir to exist: %v", err)
	} else if !info.IsDir() {
		t.Fatalf("expected %q to be a directory", want)
	}
}

func TestMaybeAddShellIsolationEnvSkipsNonCodex(t *testing.T) {
	t.Parallel()

	env := map[string]string{}
	if err := maybeAddShellIsolationEnv(env, "claude", t.TempDir()); err != nil {
		t.Fatalf("maybeAddShellIsolationEnv returned error: %v", err)
	}
	if _, exists := env["ZDOTDIR"]; exists {
		t.Fatal("did not expect ZDOTDIR for non-codex providers")
	}
}
