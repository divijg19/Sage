package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/divijg19/sage/internal/frontmatter"
)

func TestResolveEditorCommand_Precedence_ConfigOverEnv(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("EDITOR", "vim")
	t.Setenv("SAGE_EDITOR", "nano")

	if err := setConfiguredEditor("micro"); err != nil {
		t.Fatalf("setConfiguredEditor: %v", err)
	}

	got, err := resolveEditorCommand()
	if err != nil {
		t.Fatalf("resolveEditorCommand: %v", err)
	}
	if got != "micro" {
		t.Fatalf("expected config editor 'micro', got %q", got)
	}
}

func TestResolveEditorCommand_Precedence_SAGE_EDITOROverEDITOR(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("EDITOR", "vim")
	t.Setenv("SAGE_EDITOR", "nano")

	got, err := resolveEditorCommand()
	if err != nil {
		t.Fatalf("resolveEditorCommand: %v", err)
	}
	if got != "nano" {
		t.Fatalf("expected SAGE_EDITOR 'nano', got %q", got)
	}
}

func TestResolveEditorCommand_Precedence_EDITORFallback(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("EDITOR", "vim")
	t.Setenv("SAGE_EDITOR", "")

	got, err := resolveEditorCommand()
	if err != nil {
		t.Fatalf("resolveEditorCommand: %v", err)
	}
	if got != "vim" {
		t.Fatalf("expected EDITOR 'vim', got %q", got)
	}
}

func TestEnsureFrontMatter_InjectsAndRoundTripsTitle(t *testing.T) {
	body := "# Notes\n\nSomething"
	title := `Title: with "quotes" and: colons`
	out := ensureFrontMatter(body, title, "record")

	if !strings.HasPrefix(out, "---\n") {
		t.Fatalf("expected front matter start, got: %q", out)
	}
	meta, parsedBody, ok := frontmatter.Parse(out)
	if !ok {
		t.Fatalf("expected parseable front matter, got:\n%s", out)
	}
	if meta.Title != title {
		t.Fatalf("expected title %q to round-trip, got %q", title, meta.Title)
	}
	if meta.Kind != "record" {
		t.Fatalf("expected kind record, got %q", meta.Kind)
	}
	if !strings.Contains(parsedBody, "Something") {
		t.Fatalf("expected body to survive, got:\n%s", parsedBody)
	}
}

func TestEnsureFrontMatter_RewritesExistingTitle(t *testing.T) {
	in := "---\ntitle: old\nkind: record\nowner: team\n---\n\n# Notes\n"
	out := ensureFrontMatter(in, "new title", "record")

	meta, _, ok := frontmatter.Parse(out)
	if !ok || meta.Title != "new title" {
		t.Fatalf("expected title rewrite, got:\n%s", out)
	}
	if !strings.Contains(out, "owner: team") {
		t.Fatalf("expected unrelated front matter to be preserved, got:\n%s", out)
	}
}

func TestConfig_SaveLoad_Unset(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if err := setConfiguredEditor("nano"); err != nil {
		t.Fatalf("setConfiguredEditor: %v", err)
	}

	path := configPath()
	if path == "" {
		t.Fatalf("expected configPath")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected config file to exist: %v", err)
	}

	got, err := getConfiguredEditor()
	if err != nil {
		t.Fatalf("getConfiguredEditor: %v", err)
	}
	if got != "nano" {
		t.Fatalf("expected 'nano', got %q", got)
	}

	if err := unsetConfiguredEditor(); err != nil {
		t.Fatalf("unsetConfiguredEditor: %v", err)
	}

	got, err = getConfiguredEditor()
	if err != nil {
		t.Fatalf("getConfiguredEditor: %v", err)
	}
	if got != "" {
		t.Fatalf("expected empty after unset, got %q", got)
	}

	// Ensure file remains inside ~/.sage
	if filepath.Dir(path) != filepath.Join(home, ".sage") {
		t.Fatalf("unexpected config dir: %s", filepath.Dir(path))
	}

	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat config: %v", err)
		}
		if got := info.Mode().Perm(); got != 0o600 {
			t.Fatalf("expected config mode 0600, got %04o", got)
		}
	}
}

func TestHasWaitFlag(t *testing.T) {
	if hasWaitFlag([]string{"--wait"}) != true {
		t.Fatalf("expected true")
	}
	if hasWaitFlag([]string{"-w"}) != true {
		t.Fatalf("expected true")
	}
	if hasWaitFlag([]string{"--foo"}) != false {
		t.Fatalf("expected false")
	}
}

func TestEnsureEditorWaitArgs(t *testing.T) {
	{
		out := ensureEditorWaitArgs("zed", nil)
		if !hasWaitFlag(out) {
			t.Fatalf("expected zed to get --wait, got %v", out)
		}
	}
	{
		out := ensureEditorWaitArgs("code", []string{"--wait"})
		count := 0
		for _, a := range out {
			if a == "--wait" {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("expected a single --wait, got %v", out)
		}
	}
	{
		out := ensureEditorWaitArgs("kate", nil)
		if !hasAnyFlag(out, "--block") {
			t.Fatalf("expected kate to get --block, got %v", out)
		}
	}
	{
		out := ensureEditorWaitArgs("vim", nil)
		if len(out) != 0 {
			t.Fatalf("expected vim args unchanged, got %v", out)
		}
	}
}
