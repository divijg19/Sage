package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/divijg19/sage/internal/event"
	"github.com/divijg19/sage/internal/template"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()

	fn()

	if err := w.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("read pipe: %v", err)
	}
	_ = r.Close()
	return buf.String()
}

func TestParseShellKind(t *testing.T) {
	cases := []struct {
		in      string
		want    shellKind
		wantErr bool
	}{
		{"", shellSh, false},
		{"sh", shellSh, false},
		{"bash", shellSh, false},
		{"zsh", shellSh, false},
		{"fish", shellFish, false},
		{".fish", shellFish, false},
		{"powershell", "", true},
	}
	for _, c := range cases {
		got, err := parseShellKind(c.in)
		if c.wantErr {
			if err == nil {
				t.Fatalf("parseShellKind(%q) expected error", c.in)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Fatalf("parseShellKind(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
}

func TestValidateHookName(t *testing.T) {
	if got, err := validateHookName(""); err != nil || got != "post-commit" {
		t.Fatalf("expected default hook, got %q, %v", got, err)
	}
	if got, err := validateHookName(" post-commit "); err != nil || got != "post-commit" {
		t.Fatalf("expected trimmed hook, got %q, %v", got, err)
	}
	if _, err := validateHookName("pre-commit"); err == nil {
		t.Fatalf("expected unsupported hook error")
	}
}

func TestFormatTagsAndDigits(t *testing.T) {
	if got := formatTags(nil); got != "(none)" {
		t.Fatalf("unexpected empty tags: %q", got)
	}
	if got := formatTags([]string{"auth", "backend"}); got != "#auth #backend" {
		t.Fatalf("unexpected tags: %q", got)
	}
	if !isDigitsOnly(" 42 ") || isDigitsOnly("4a") || isDigitsOnly("") {
		t.Fatalf("unexpected digits detection")
	}
}

func TestEditorHelpers(t *testing.T) {
	args := normalizeEditorArgs([]string{"--", "code", "--wait"})
	if len(args) != 2 || args[0] != "code" {
		t.Fatalf("unexpected normalized args: %#v", args)
	}
	if got := normalizeEditorArgs([]string{"vim"}); len(got) != 1 || got[0] != "vim" {
		t.Fatalf("unexpected normalized args: %#v", got)
	}

	if got := effectiveEditorInvocation(""); got != "vi <file>" {
		t.Fatalf("unexpected empty editor invocation: %q", got)
	}
	if got := effectiveEditorInvocation("code"); !strings.Contains(got, "--wait") {
		t.Fatalf("expected wait flag for code, got %q", got)
	}
	if got := effectiveEditorInvocation("/usr/bin/zed"); !strings.Contains(got, "--wait") {
		t.Fatalf("expected wait flag for absolute zed path, got %q", got)
	}
	if got := effectiveEditorInvocation("vim"); got != "vim <file>" {
		t.Fatalf("unexpected vim invocation: %q", got)
	}
}

func TestChronicleCommandDraftStatus(t *testing.T) {
	if got := chronicleCommandDraftStatus("  "); got != "Type a Sage command" {
		t.Fatalf("unexpected empty draft status: %q", got)
	}
	if got := chronicleCommandDraftStatus(" view 3 "); got != "Command: view 3" {
		t.Fatalf("unexpected draft status: %q", got)
	}
}

func TestTemplateDirCreatesUnderHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir := templateDir()
	if want := filepath.Join(home, ".sage", "templates"); dir != want {
		t.Fatalf("expected %q, got %q", want, dir)
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		t.Fatalf("expected templates directory to exist: %v", err)
	}
}

func TestResolveTitleNonInteractive(t *testing.T) {
	// The test process has no terminal on stdin.
	if _, err := resolveTitle("", ""); err == nil {
		t.Fatalf("expected an error when no title can be prompted for")
	}
	if got, err := resolveTitle("arg", ""); err != nil || got != "arg" {
		t.Fatalf("resolveTitle(arg) = %q, %v", got, err)
	}
	if got, err := resolveTitle("", "flag"); err != nil || got != "flag" {
		t.Fatalf("resolveTitle(flag) = %q, %v", got, err)
	}
}

func TestSelectTemplateInteractivelyNonInteractive(t *testing.T) {
	if got := selectTemplateInteractively(nil); got != nil {
		t.Fatalf("expected nil for no templates")
	}
	templates := []template.Template{{Name: "one"}}
	if got := selectTemplateInteractively(templates); got != nil {
		t.Fatalf("expected nil without a terminal, got %#v", got)
	}
}

func TestPrintHelpers(t *testing.T) {
	e := event.Event{
		Seq:       7,
		Timestamp: time.Date(2026, 1, 9, 10, 0, 0, 0, time.UTC),
		Project:   "alpha",
		Kind:      event.DecisionKind,
		Title:     "A decision",
		Tags:      []string{"z", "a"},
		Content:   "body\n",
	}

	out := captureStdout(t, func() { printEvent(e) })
	if !strings.Contains(out, "[7]") || !strings.Contains(out, "decision") || !strings.Contains(out, "#a #z") {
		t.Fatalf("unexpected timeline line: %q", out)
	}

	full := captureStdout(t, func() { printFullEntry(e) })
	for _, want := range []string{"ID: 7", "Project: alpha", "Kind: decision", "Title: A decision", "Tags: #a #z", "body"} {
		if !strings.Contains(full, want) {
			t.Fatalf("expected %q in full entry:\n%s", want, full)
		}
	}

	state := captureStdout(t, func() { replayState([]event.Event{e}, e.Timestamp) })
	if !strings.Contains(state, "Decisions:") || !strings.Contains(state, "- [7] A decision") {
		t.Fatalf("unexpected state output:\n%s", state)
	}

	empty := captureStdout(t, func() { replayState(nil, e.Timestamp) })
	if strings.Count(empty, "(none)") != 2 {
		t.Fatalf("expected empty sections to be explicit:\n%s", empty)
	}
}
