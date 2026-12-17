package ai

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robertn/dbx/internal/config"
)

// newFakeCLIStore puts a fake CLI on PATH that logs its args and echoes stdin, and
// exits 1 while the file "fail" exists.
func newFakeCLIStore(t *testing.T, name string, app config.AIAppConfig) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "cache"))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	script := "#!/bin/sh\necho \"$@\" >> " + dir + "/args\nif [ -e " + dir + "/fail ]; then echo boom; exit 1; fi\ncat\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{AI: &config.AIConfig{
		SelectedApp:  name,
		AgentWorkdir: filepath.Join(dir, "work"),
		Apps:         map[string]config.AIAppConfig{name: app},
	}}
	return &Store{Sessions: map[string]*ChatSession{}, Cfg: cfg}, dir
}

func loggedArgs(t *testing.T, dir string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "args"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

var newSessionApp = config.AIAppConfig{
	SessionModeFlag:   "-p",
	NewSessionFlag:    "--session-id",
	ResumeSessionFlag: "--resume",
	PromptViaStdin:    true,
}

func TestAskNewSessionThenResume(t *testing.T) {
	s, dir := newFakeCLIStore(t, "fakeai", newSessionApp)
	// Id left over from another app, saved before App was recorded.
	s.Sessions["c:d"] = &ChatSession{SessionID: "foreign", Messages: []Message{{Role: "user", Content: "old"}}}

	for i := 0; i < 2; i++ {
		got, err := s.Ask("c:d", "hello")
		if err != nil || got != "hello" {
			t.Fatalf("Ask = %q, %v", got, err)
		}
		s = LoadStore(s.Cfg) // state must survive a restart
	}

	chat := s.GetSession("c:d")
	if chat.SessionID == "foreign" || len(chat.Messages) != 1 {
		t.Fatalf("unexpected session: %+v", chat)
	}
	args := loggedArgs(t, dir)
	if args[0] != "-p --session-id "+chat.SessionID || args[1] != "-p --resume "+chat.SessionID {
		t.Fatalf("args = %q", args)
	}
}

func TestAskFailedFirstCallUsesFreshID(t *testing.T) {
	s, dir := newFakeCLIStore(t, "fakeai", newSessionApp)
	fail := filepath.Join(dir, "fail")
	if err := os.WriteFile(fail, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Ask("c:d", "hello"); err == nil || err.Error() != "boom" {
		t.Fatalf("err = %v", err)
	}
	if err := os.Remove(fail); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Ask("c:d", "hello"); err != nil {
		t.Fatal(err)
	}
	args := loggedArgs(t, dir)
	if !strings.HasPrefix(args[1], "-p --session-id ") || args[0] == args[1] {
		t.Fatalf("args = %q", args)
	}
}

func TestAskCreateCommandAppKeepsLegacySession(t *testing.T) {
	s, dir := newFakeCLIStore(t, "fakeai", config.AIAppConfig{
		CreateSessionCommand: "echo created",
		SessionModeFlag:      "--mode ask",
		ResumeSessionFlag:    "--resume",
	})
	s.Sessions["c:d"] = &ChatSession{SessionID: "legacy"}
	for _, key := range []string{"c:d", "c:new"} {
		if _, err := s.Ask(key, "hello"); err != nil {
			t.Fatal(err)
		}
	}
	args := loggedArgs(t, dir)
	if !strings.HasPrefix(args[0], "--mode ask --resume legacy In file ") ||
		!strings.HasPrefix(args[1], "--mode ask --resume created In file ") {
		t.Fatalf("args = %q", args)
	}
}
