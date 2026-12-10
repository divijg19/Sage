package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

type shellKind string

const (
	shellSh   shellKind = "sh"
	shellFish shellKind = "fish"
)

type projectsOptions struct {
	shell string
	repo  string
}

func newProjectsCmd() *cobra.Command {
	opts := &projectsOptions{}
	cmd := &cobra.Command{
		Use:   "projects",
		Short: "Manage project scope (optional)",
		Long: "Sage stores all entries in one global database (~/.sage/sage.db).\n\n" +
			"Projects are an optional scope: when activated in your shell, `add`, `timeline`,\n" +
			"`state`, and `tag` default to that project. `view <id>` always stays global.\n\n" +
			"Activation prints shell code you should eval (like a Python venv).",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runProjectsList()
		},
	}
	cmd.PersistentFlags().StringVar(&opts.shell, "shell", "sh", "shell type for activation (sh|fish)")

	list := &cobra.Command{
		Use:   "list",
		Short: "List known projects",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runProjectsList()
		},
	}

	current := &cobra.Command{
		Use:   "current",
		Short: "Show current active project (if any)",
		RunE: func(cmd *cobra.Command, args []string) error {
			p := activeProjectFromEnv()
			if p == "" {
				fmt.Println("(none)")
				return nil
			}
			fmt.Println(p)
			return nil
		},
	}

	detect := &cobra.Command{
		Use:   "detect",
		Short: "Suggest a project name from the current repo",
		RunE: func(cmd *cobra.Command, args []string) error {
			s := suggestedProjectFromRepo(opts.repo)
			if s == "" {
				fmt.Println("(unknown)")
				return nil
			}
			fmt.Println(s)
			return nil
		},
	}
	detect.Flags().StringVar(&opts.repo, "repo", "", "path to repo (for detect)")
	_ = detect.Flags().MarkHidden("repo")

	activate := &cobra.Command{
		Use:   "activate <name>",
		Short: "Activate a project scope in your shell",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runProjectsActivate(opts, args[0])
		},
	}

	deactivate := &cobra.Command{
		Use:   "deactivate",
		Short: "Deactivate project scope in your shell",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runProjectsDeactivate(opts)
		},
	}

	promptCmd := &cobra.Command{
		Use:   "prompt",
		Short: "Print the active project (for shell prompts)",
		RunE: func(cmd *cobra.Command, args []string) error {
			p := activeProjectFromEnv()
			if p == "" {
				return nil
			}
			fmt.Printf("sage:%s", p)
			return nil
		},
	}

	cmd.AddCommand(list, current, detect, activate, deactivate, promptCmd)
	return cmd
}

func runProjectsActivate(opts *projectsOptions, raw string) error {
	name := normalizeProjectName(raw)
	if name == "" {
		return fmt.Errorf("invalid project name")
	}

	sk, err := parseShellKind(opts.shell)
	if err != nil {
		return err
	}
	switch sk {
	case shellFish:
		fmt.Printf("set -gx SAGE_PROJECT %q\n", name)
	default:
		fmt.Printf("export SAGE_PROJECT=%q\n", name)
	}
	return nil
}

func runProjectsDeactivate(opts *projectsOptions) error {
	sk, err := parseShellKind(opts.shell)
	if err != nil {
		return err
	}
	switch sk {
	case shellFish:
		fmt.Println("set -e SAGE_PROJECT")
	default:
		fmt.Println("unset SAGE_PROJECT")
	}
	return nil
}

func runProjectsList() error {
	s, err := openGlobalStore()
	if err != nil {
		return err
	}
	defer func() { _ = s.Close() }()

	projects, err := s.ListProjects()
	if err != nil {
		return err
	}

	// Hide the implicit default.
	filtered := make([]string, 0, len(projects))
	for _, p := range projects {
		p = normalizeProjectName(p)
		if p == "" || p == defaultProjectName {
			continue
		}
		filtered = append(filtered, p)
	}
	sort.Strings(filtered)

	cur := activeProjectFromEnv()
	if cur == "" {
		cur = "(none)"
	}

	fmt.Printf("Active: %s\n\n", cur)
	fmt.Println("Known projects:")
	if len(filtered) == 0 {
		fmt.Println("(none yet)")
	} else {
		for _, p := range filtered {
			mark := " "
			if cur != "(none)" && p == cur {
				mark = "*"
			}
			fmt.Printf("%s %s\n", mark, p)
		}
	}

	fmt.Println()
	fmt.Println("Activate (bash/zsh): eval \"$(sage projects activate <name>)\"")
	fmt.Println("Activate (fish):     sage projects activate <name> --shell fish | source")
	fmt.Println("Deactivate:          eval \"$(sage projects deactivate)\"")
	return nil
}

func parseShellKind(s string) (shellKind, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimPrefix(s, ".")
	switch s {
	case "", "sh", "bash", "zsh":
		return shellSh, nil
	case "fish":
		return shellFish, nil
	default:
		return "", fmt.Errorf("unsupported shell %q (use sh or fish)", s)
	}
}
