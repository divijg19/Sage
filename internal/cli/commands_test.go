package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/divijg19/sage/internal/event"
)

func TestCommandConstructors(t *testing.T) {
	constructors := map[string]func() *cobra.Command{
		"add":      newAddCmd,
		"doctor":   newDoctorCmd,
		"editor":   newEditorCmd,
		"hook":     newHookCmd,
		"hooks":    newHooksCmd,
		"projects": newProjectsCmd,
		"state":    newStateCmd,
		"tag":      newTagCmd,
		"timeline": newTimelineCmd,
		"tui":      newTUICmd,
		"view":     newViewCmd,
	}

	for name, newCmd := range constructors {
		t.Run(name, func(t *testing.T) {
			cmd := newCmd()
			cmd.SetArgs([]string{"--help"})
			out := captureStdout(t, func() {
				if err := cmd.Execute(); err != nil {
					t.Fatalf("--help: %v", err)
				}
			})
			if !strings.Contains(strings.ToLower(out), name) {
				t.Fatalf("expected help to mention %q, got:\n%s", name, out)
			}
		})
	}
}

func TestProjectsActivateDeactivateOutput(t *testing.T) {
	activate := captureStdout(t, func() {
		if err := runProjectsActivate(&projectsOptions{shell: "fish"}, "My App"); err != nil {
			t.Fatalf("activate: %v", err)
		}
	})
	if !strings.Contains(activate, `set -gx SAGE_PROJECT "my-app"`) {
		t.Fatalf("unexpected fish activation: %q", activate)
	}

	activate = captureStdout(t, func() {
		if err := runProjectsActivate(&projectsOptions{}, "My App"); err != nil {
			t.Fatalf("activate: %v", err)
		}
	})
	if !strings.Contains(activate, `export SAGE_PROJECT="my-app"`) {
		t.Fatalf("unexpected sh activation: %q", activate)
	}

	deactivate := captureStdout(t, func() {
		if err := runProjectsDeactivate(&projectsOptions{shell: "fish"}); err != nil {
			t.Fatalf("deactivate: %v", err)
		}
	})
	if !strings.Contains(deactivate, "set -e SAGE_PROJECT") {
		t.Fatalf("unexpected fish deactivation: %q", deactivate)
	}

	if err := runProjectsActivate(&projectsOptions{shell: "powershell"}, "x"); err == nil {
		t.Fatalf("expected unsupported shell error")
	}
}

func TestTimelineJSONOutput(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	s, err := openGlobalStore()
	if err != nil {
		t.Fatalf("openGlobalStore: %v", err)
	}
	if _, err := s.Append(event.Event{
		ID:        "evt-json",
		Timestamp: time.Date(2026, 4, 20, 9, 0, 0, 0, time.UTC),
		Project:   "alpha",
		Kind:      event.DecisionKind,
		Title:     "JSON output",
		Tags:      []string{"api"},
	}); err != nil {
		t.Fatalf("Append: %v", err)
	}
	_ = s.Close()

	out := captureStdout(t, func() {
		if err := runTimeline(&timelineOptions{json: true}); err != nil {
			t.Fatalf("runTimeline: %v", err)
		}
	})

	var decoded []eventJSON
	if err := json.Unmarshal([]byte(out), &decoded); err != nil {
		t.Fatalf("unmarshal timeline JSON: %v\n%s", err, out)
	}
	if len(decoded) != 1 || decoded[0].Seq != 1 || decoded[0].Kind != "decision" || decoded[0].Title != "JSON output" {
		t.Fatalf("unexpected JSON timeline: %#v", decoded)
	}
}

func TestHooksCommandsAgainstRepo(t *testing.T) {
	if !hasGit() {
		t.Skip("git not available")
	}

	repo := t.TempDir()
	runGit(t, repo, "init")

	run := func(args ...string) string {
		t.Helper()
		cmd := newHooksCmd()
		cmd.SetArgs(append(args, "--repo", repo))
		out := captureStdout(t, func() {
			if err := cmd.Execute(); err != nil {
				t.Fatalf("hooks %v: %v", args, err)
			}
		})
		return out
	}

	if out := run("status"); !strings.Contains(out, "not installed") {
		t.Fatalf("unexpected status output: %q", out)
	}

	if out := run("install", "--dry-run"); !strings.Contains(out, "Would write") {
		t.Fatalf("unexpected dry-run output: %q", out)
	}
	if _, err := os.Stat(filepath.Join(repo, ".git", "hooks", "post-commit")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dry-run must not create the hook, stat err: %v", err)
	}

	if out := run("uninstall"); !strings.Contains(out, "not installed") {
		t.Fatalf("unexpected uninstall output: %q", out)
	}
}

func TestGlobalStorePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix file modes")
	}

	home := t.TempDir()
	t.Setenv("HOME", home)

	s, err := openGlobalStore()
	if err != nil {
		t.Fatalf("openGlobalStore: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	dirInfo, err := os.Stat(filepath.Join(home, ".sage"))
	if err != nil {
		t.Fatalf("stat dir: %v", err)
	}
	if got := dirInfo.Mode().Perm(); got != 0o700 {
		t.Fatalf("expected Sage directory mode 0700, got %04o", got)
	}

	dbInfo, err := os.Stat(filepath.Join(home, ".sage", "sage.db"))
	if err != nil {
		t.Fatalf("stat db: %v", err)
	}
	if got := dbInfo.Mode().Perm(); got != 0o600 {
		t.Fatalf("expected database mode 0600, got %04o", got)
	}
}

func TestRunTimeline_ValidatesFlags(t *testing.T) {
	cases := []timelineOptions{
		{limit: -1},
		{since: "2026-02-01", until: "2026-01-01"},
		{since: "not-a-date"},
		{until: "not-a-date"},
	}
	for _, opts := range cases {
		opts := opts
		if err := runTimeline(&opts); err == nil {
			t.Fatalf("expected validation error for %+v", opts)
		}
	}
}

func TestRunAdd_BodySkipsEditor(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	out := captureStdout(t, func() {
		if err := runAdd(&addOptions{
			title:   "Scripted entry",
			body:    "Wrote this from a script.",
			bodySet: true,
			yes:     true,
		}, nil); err != nil {
			t.Fatalf("runAdd: %v", err)
		}
	})
	if !strings.Contains(out, "entry recorded") {
		t.Fatalf("unexpected output: %q", out)
	}

	s, err := openGlobalStore()
	if err != nil {
		t.Fatalf("openGlobalStore: %v", err)
	}
	defer func() { _ = s.Close() }()
	latest, err := s.Latest(event.Filter{})
	if err != nil || latest == nil {
		t.Fatalf("Latest: %v %#v", err, latest)
	}
	if latest.Title != "Scripted entry" || !strings.Contains(latest.Content, "Wrote this from a script.") {
		t.Fatalf("unexpected saved event: %#v", latest)
	}
}

func TestVersionCommandAndFlag(t *testing.T) {
	old := Version
	Version = "v9.9.9"
	defer func() { Version = old }()

	out := captureStdout(t, func() {
		if err := newVersionCmd().Execute(); err != nil {
			t.Fatalf("version: %v", err)
		}
	})
	if !strings.Contains(out, "v9.9.9") {
		t.Fatalf("unexpected version output: %q", out)
	}

	out = captureStdout(t, func() {
		root := newRootCmd()
		root.SetArgs([]string{"--version"})
		if err := root.Execute(); err != nil {
			t.Fatalf("--version: %v", err)
		}
	})
	if !strings.Contains(out, "v9.9.9") {
		t.Fatalf("unexpected --version output: %q", out)
	}
}

func TestSageDirOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SAGE_DIR", " "+dir+" ")

	if got := sageDir(); got != dir {
		t.Fatalf("expected SAGE_DIR override %q, got %q", dir, got)
	}
	if got := configPath(); got != filepath.Join(dir, "config.json") {
		t.Fatalf("unexpected config path: %q", got)
	}
}

func TestDryRunHookMessage(t *testing.T) {
	cases := map[string]string{
		"restored legacy hook": "would restore legacy hook",
		"removed Sage hook":    "would remove Sage hook",
		"not installed":        "not installed",
	}
	for in, want := range cases {
		if got := dryRunHookMessage(in, true); got != want {
			t.Fatalf("dryRunHookMessage(%q) = %q, want %q", in, got, want)
		}
		if got := dryRunHookMessage(in, false); got != in {
			t.Fatalf("non-dry-run message changed: %q", got)
		}
	}
}

func TestDoctorCommandJSON(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("EDITOR", "")
	t.Setenv("SAGE_EDITOR", "")

	var err error
	out := captureStdout(t, func() {
		cmd := newDoctorCmd()
		cmd.SetArgs([]string{"--json"})
		err = cmd.Execute()
	})
	if err != nil {
		t.Fatalf("doctor --json: %v", err)
	}

	var report struct {
		OK     bool          `json:"ok"`
		Checks []doctorCheck `json:"checks"`
	}
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("unmarshal doctor JSON: %v\n%s", err, out)
	}
	if !report.OK || len(report.Checks) == 0 {
		t.Fatalf("unexpected doctor report: %#v", report)
	}
}
