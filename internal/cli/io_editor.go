package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/divijg19/sage/internal/entryflow"
)

type editorLaunch struct {
	cmd      *exec.Cmd
	tempPath string
	kept     bool
}

func prepareEditorLaunch(template string) (*editorLaunch, error) {
	editor, err := resolveEditorCommand()
	if err != nil {
		return nil, err
	}
	if editor == "" {
		editor = "vi"
	}

	argv := splitCommandLine(editor)
	if len(argv) == 0 {
		argv = []string{"vi"}
	}
	bin := argv[0]
	extraArgs := argv[1:]

	extraArgs = ensureEditorWaitArgs(bin, extraArgs)

	tmpFile, err := os.CreateTemp("", "sage-*.md")
	if err != nil {
		return nil, err
	}

	if _, err := tmpFile.WriteString(template); err != nil {
		_ = os.Remove(tmpFile.Name())
		return nil, err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpFile.Name())
		return nil, err
	}

	cmd := exec.Command(bin, append(extraArgs, tmpFile.Name())...)

	return &editorLaunch{
		cmd:      cmd,
		tempPath: tmpFile.Name(),
	}, nil
}

func (l *editorLaunch) command() *exec.Cmd {
	if l == nil {
		return nil
	}
	return l.cmd
}

func (l *editorLaunch) result() (string, error) {
	if l == nil {
		return "", fmt.Errorf("editor launch is required")
	}

	content, err := os.ReadFile(l.tempPath)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

func (l *editorLaunch) cleanup() {
	if l == nil || l.kept {
		return
	}
	_ = os.Remove(l.tempPath)
}

func (l *editorLaunch) keep() {
	if l != nil {
		l.kept = true
	}
}

// editorDraft is the edited buffer plus the temp file backing it. The file is
// removed by Cleanup unless Keep was called (for example when saving failed).
type editorDraft struct {
	Content string
	launch  *editorLaunch
}

func (d *editorDraft) Path() string {
	if d == nil || d.launch == nil {
		return ""
	}
	return d.launch.tempPath
}

func (d *editorDraft) Keep() {
	if d != nil {
		d.launch.keep()
	}
}

func (d *editorDraft) Cleanup() {
	if d != nil {
		d.launch.cleanup()
	}
}

// openEditor opens the user's editor with a template and returns the resulting
// content verbatim. If the editor is aborted (Ctrl+C), it returns an empty
// draft and nil error.
func openEditor(template string) (*editorDraft, error) {
	launch, err := prepareEditorLaunch(template)
	if err != nil {
		return nil, err
	}
	draft := &editorDraft{launch: launch}

	cmd := launch.command()
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		draft.Cleanup()
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return &editorDraft{}, nil
		}
		if errors.Is(err, exec.ErrNotFound) {
			return nil, fmt.Errorf("editor not found: %s", cmd.Path)
		}
		return nil, err
	}

	content, err := launch.result()
	if err != nil {
		draft.Cleanup()
		return nil, err
	}
	draft.Content = content
	return draft, nil
}

func resolveEditorCommand() (string, error) {
	configured, err := getConfiguredEditor()
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(configured) != "" {
		return configured, nil
	}
	if v := strings.TrimSpace(os.Getenv("SAGE_EDITOR")); v != "" {
		return v, nil
	}
	return strings.TrimSpace(os.Getenv("EDITOR")), nil
}

func hasWaitFlag(args []string) bool {
	for _, a := range args {
		switch a {
		case "--wait", "-w":
			return true
		}
	}
	return false
}

func hasAnyFlag(args []string, flags ...string) bool {
	if len(args) == 0 || len(flags) == 0 {
		return false
	}
	for _, a := range args {
		for _, f := range flags {
			if a == f {
				return true
			}
		}
	}
	return false
}

// editorBaseName normalizes an editor executable path for capability checks.
func editorBaseName(bin string) string {
	base := filepath.Base(strings.TrimSpace(bin))
	base = strings.TrimSuffix(base, ".exe")
	base = strings.TrimSuffix(base, ".cmd")
	return base
}

func ensureEditorWaitArgs(bin string, extraArgs []string) []string {
	// Some GUI editors return immediately unless told to wait.
	switch editorBaseName(bin) {
	case "code", "code-insiders", "codium", "zed", "subl", "gedit", "gnome-text-editor":
		if !hasWaitFlag(extraArgs) {
			return append(extraArgs, "--wait")
		}
		return extraArgs
	case "kate":
		if !hasAnyFlag(extraArgs, "--block") {
			return append(extraArgs, "--block")
		}
		return extraArgs
	default:
		return extraArgs
	}
}

func ensureFrontMatter(body string, title string, kind string) string {
	return entryflow.EnsureFrontMatter(body, title, kind)
}
