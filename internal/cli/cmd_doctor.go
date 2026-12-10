package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/divijg19/sage/internal/store"
	"github.com/divijg19/sage/internal/template"
)

type doctorStatus string

const (
	doctorOK   doctorStatus = "ok"
	doctorWarn doctorStatus = "warn"
	doctorFail doctorStatus = "fail"
)

type doctorCheck struct {
	Name   string       `json:"name"`
	Status doctorStatus `json:"status"`
	Detail string       `json:"detail"`
}

type doctorOptions struct {
	repo string
	json bool
}

func newDoctorCmd() *cobra.Command {
	opts := &doctorOptions{}
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check local Sage configuration and storage health",
		Long: "Run read-only health checks for the Sage directory, config, database,\n" +
			"templates, editor, and Git hooks.\n\n" +
			"Exits non-zero if a check fails.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDoctor(opts)
		},
	}
	cmd.Flags().StringVar(&opts.repo, "repo", "", "path to repo for the hooks check (defaults to current directory)")
	cmd.Flags().BoolVar(&opts.json, "json", false, "print machine-readable JSON")
	return cmd
}

func runDoctor(opts *doctorOptions) error {
	checks := runDoctorChecks(opts.repo)

	failed := 0
	for _, check := range checks {
		if !opts.json {
			fmt.Printf("%-5s %-10s %s\n", strings.ToUpper(string(check.Status)), check.Name, check.Detail)
		}
		if check.Status == doctorFail {
			failed++
		}
	}

	if opts.json {
		if err := writeJSON(struct {
			OK     bool          `json:"ok"`
			Checks []doctorCheck `json:"checks"`
		}{OK: failed == 0, Checks: checks}); err != nil {
			return err
		}
	}

	if failed > 0 {
		return fmt.Errorf("doctor found %d problem(s)", failed)
	}
	return nil
}

func runDoctorChecks(repo string) []doctorCheck {
	dir := sageDir()
	if dir == "" {
		return []doctorCheck{{Name: "directory", Status: doctorFail, Detail: "could not determine the Sage directory (is HOME set?)"}}
	}

	checks := []doctorCheck{doctorDirectoryCheck(dir)}
	checks = append(checks, doctorConfigCheck(dir))

	checks = append(checks, doctorDatabaseCheck(dir))
	checks = append(checks, doctorTemplatesCheck(dir))
	checks = append(checks, doctorEditorCheck())
	checks = append(checks, doctorHooksCheck(repo))
	return checks
}

func doctorDirectoryCheck(dir string) doctorCheck {
	st, err := os.Stat(dir)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return doctorCheck{Name: "directory", Status: doctorWarn, Detail: dir + " (not created yet; created on first use)"}
	case err != nil:
		return doctorCheck{Name: "directory", Status: doctorFail, Detail: err.Error()}
	case !st.IsDir():
		return doctorCheck{Name: "directory", Status: doctorFail, Detail: dir + " is not a directory"}
	default:
		return doctorCheck{Name: "directory", Status: doctorOK, Detail: dir}
	}
}

func doctorConfigCheck(dir string) doctorCheck {
	path := filepath.Join(dir, "config.json")
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return doctorCheck{Name: "config", Status: doctorOK, Detail: "not configured (defaults apply)"}
	}
	if err != nil {
		return doctorCheck{Name: "config", Status: doctorFail, Detail: err.Error()}
	}

	var cfg userConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		return doctorCheck{Name: "config", Status: doctorFail, Detail: fmt.Sprintf("invalid JSON in %s: %v", path, err)}
	}

	detail := path + fmt.Sprintf(" · tags=%d", len(cfg.Tags))
	if strings.TrimSpace(cfg.Editor) != "" {
		detail += " · editor=" + cfg.Editor
	}
	return doctorCheck{Name: "config", Status: doctorOK, Detail: detail}
}

func doctorDatabaseCheck(dir string) doctorCheck {
	path := filepath.Join(dir, "sage.db")
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return doctorCheck{Name: "database", Status: doctorOK, Detail: "not initialized (created on first use)"}
	} else if err != nil {
		return doctorCheck{Name: "database", Status: doctorFail, Detail: err.Error()}
	}

	s, err := store.OpenForInspection(path)
	if err != nil {
		return doctorCheck{Name: "database", Status: doctorFail, Detail: fmt.Sprintf("open %s: %v", path, err)}
	}
	defer func() { _ = s.Close() }()

	integrity, err := s.IntegrityCheck()
	if err != nil {
		return doctorCheck{Name: "database", Status: doctorFail, Detail: fmt.Sprintf("integrity check: %v", err)}
	}
	if integrity != "ok" {
		return doctorCheck{Name: "database", Status: doctorFail, Detail: "integrity check: " + integrity}
	}

	count, err := s.Count()
	if err != nil {
		return doctorCheck{Name: "database", Status: doctorFail, Detail: fmt.Sprintf("count: %v", err)}
	}
	version, _ := s.SchemaVersion()
	journal, _ := s.JournalMode()

	status := doctorOK
	detail := fmt.Sprintf("%s · %d entries · schema v%d · %s", path, count, version, journal)
	if version != store.CurrentSchemaVersion {
		status = doctorFail
		detail += " (incompatible; move it aside to start fresh)"
	} else if !strings.EqualFold(journal, "wal") {
		status = doctorWarn
		detail += " (WAL not enabled yet)"
	}
	return doctorCheck{Name: "database", Status: status, Detail: detail}
}

func doctorTemplatesCheck(dir string) doctorCheck {
	dir = filepath.Join(dir, "templates")
	templates, err := template.LoadAll(dir)
	if err != nil {
		return doctorCheck{Name: "templates", Status: doctorFail, Detail: err.Error()}
	}
	if len(templates) == 0 {
		return doctorCheck{Name: "templates", Status: doctorOK, Detail: "none in " + dir}
	}
	return doctorCheck{Name: "templates", Status: doctorOK, Detail: fmt.Sprintf("%d in %s", len(templates), dir)}
}

func doctorEditorCheck() doctorCheck {
	selected, source, _, err := resolveSelectedEditorForDisplay()
	if err != nil {
		return doctorCheck{Name: "editor", Status: doctorFail, Detail: err.Error()}
	}
	if selected == "" {
		return doctorCheck{Name: "editor", Status: doctorWarn, Detail: "no editor configured"}
	}

	argv := splitCommandLine(selected)
	if len(argv) == 0 {
		return doctorCheck{Name: "editor", Status: doctorWarn, Detail: "no editor configured"}
	}
	if _, err := exec.LookPath(argv[0]); err != nil {
		return doctorCheck{Name: "editor", Status: doctorWarn, Detail: fmt.Sprintf("%s (from %s) not found on PATH", selected, source)}
	}
	return doctorCheck{Name: "editor", Status: doctorOK, Detail: fmt.Sprintf("%s (from %s)", selected, source)}
}

func doctorHooksCheck(repo string) doctorCheck {
	explicit := strings.TrimSpace(repo) != ""
	root, err := gitRepoRoot(repo)
	if err != nil {
		if explicit {
			return doctorCheck{Name: "hooks", Status: doctorFail, Detail: err.Error()}
		}
		return doctorCheck{Name: "hooks", Status: doctorOK, Detail: "not in a git repository (skipped)"}
	}

	hooksDir, _, err := gitHooksDir(repo)
	if err != nil {
		return doctorCheck{Name: "hooks", Status: doctorFail, Detail: err.Error()}
	}
	ins, err := InspectHook(hooksDir, "post-commit")
	if err != nil {
		return doctorCheck{Name: "hooks", Status: doctorFail, Detail: err.Error()}
	}

	switch {
	case !ins.Exists:
		return doctorCheck{Name: "hooks", Status: doctorOK, Detail: root + ": post-commit not installed"}
	case !ins.SageManaged:
		return doctorCheck{Name: "hooks", Status: doctorWarn, Detail: root + ": post-commit exists but is not Sage-managed"}
	case ins.LegacyHookPath != "":
		return doctorCheck{Name: "hooks", Status: doctorOK, Detail: root + ": post-commit installed (chaining legacy hook)"}
	default:
		return doctorCheck{Name: "hooks", Status: doctorOK, Detail: root + ": post-commit installed"}
	}
}
