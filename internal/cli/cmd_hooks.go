package cli

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

type hooksOptions struct {
	repo   string
	hook   string
	force  bool
	dryRun bool
	sync   bool
}

func newHooksCmd() *cobra.Command {
	opts := &hooksOptions{}
	cmd := &cobra.Command{
		Use:   "hooks",
		Short: "Install and manage Git hooks",
		Long: "Install and manage Sage Git hooks for the current repository (or --repo).\n\n" +
			"Sage hooks are designed to be safe: they never block commits, and will back up\n" +
			"existing hooks and chain them by default.\n\n" +
			"Commit events are recorded under a project derived from the repo name.",
	}

	cmd.PersistentFlags().StringVar(&opts.repo, "repo", "", "path to repo (defaults to current directory)")
	cmd.PersistentFlags().StringVar(&opts.hook, "hook", "post-commit", "hook name (currently only post-commit is supported)")
	cmd.PersistentFlags().BoolVar(&opts.dryRun, "dry-run", false, "print what would change without modifying files")

	install := &cobra.Command{
		Use:   "install",
		Short: "Install Sage Git hook(s)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runHooksInstall(opts)
		},
	}
	install.Flags().BoolVar(&opts.force, "force", false, "overwrite existing hook instead of backing it up")
	install.Flags().BoolVar(&opts.sync, "sync", false, "run Sage synchronously on commit (default: background)")

	status := &cobra.Command{
		Use:   "status",
		Short: "Show hook installation status",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runHooksStatus(opts)
		},
	}

	uninstall := &cobra.Command{
		Use:   "uninstall",
		Short: "Uninstall Sage Git hook(s)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runHooksUninstall(opts)
		},
	}

	cmd.AddCommand(install, status, uninstall)
	return cmd
}

func runHooksInstall(opts *hooksOptions) error {
	hook, err := validateHookName(opts.hook)
	if err != nil {
		return err
	}

	hooksDir, coreHooksPath, err := gitHooksDir(opts.repo)
	if err != nil {
		return err
	}

	res, err := InstallHook(hooksDir, hook, HookInstallOptions{Force: opts.force, DryRun: opts.dryRun, Sync: opts.sync})
	if err != nil {
		return err
	}

	fmt.Printf("Repo hooks dir: %s\n", hooksDir)
	if coreHooksPath != "" {
		fmt.Printf("core.hooksPath: %s\n", coreHooksPath)
		fmt.Println("Warning: core.hooksPath may be shared across repos.")
	}
	hookPath := filepath.Join(hooksDir, hook)
	if opts.dryRun {
		fmt.Printf("Would write: %s\n", hookPath)
		if res.BackedUp {
			fmt.Printf("Would back up existing hook to: %s\n", res.BackupPath)
		}
		fmt.Println("(dry-run) no files were modified")
		return nil
	}
	if res.Updated {
		fmt.Printf("Updated: %s\n", hookPath)
	} else {
		fmt.Printf("Installed: %s\n", hookPath)
	}
	if res.BackedUp {
		fmt.Printf("Backed up existing hook to: %s\n", res.BackupPath)
	}
	return nil
}

func runHooksStatus(opts *hooksOptions) error {
	hook, err := validateHookName(opts.hook)
	if err != nil {
		return err
	}

	root, err := gitRepoRoot(opts.repo)
	if err != nil {
		return err
	}
	hooksDir, coreHooksPath, err := gitHooksDir(opts.repo)
	if err != nil {
		return err
	}

	ins, err := InspectHook(hooksDir, hook)
	if err != nil {
		return err
	}

	fmt.Printf("Repo: %s\n", root)
	fmt.Printf("Hooks dir: %s\n", hooksDir)
	if coreHooksPath != "" {
		fmt.Printf("core.hooksPath: %s\n", coreHooksPath)
		fmt.Println("Warning: core.hooksPath may be shared across repos.")
	}

	if !ins.Exists {
		fmt.Printf("%s: not installed\n", hook)
		return nil
	}
	fmt.Printf("%s: installed at %s\n", hook, ins.HookPath)
	fmt.Printf("Sage-managed: %t\n", ins.SageManaged)
	if ins.LegacyHookPath != "" {
		fmt.Printf("Chained legacy hook: %s\n", ins.LegacyHookPath)
	}
	return nil
}

func runHooksUninstall(opts *hooksOptions) error {
	hook, err := validateHookName(opts.hook)
	if err != nil {
		return err
	}

	hooksDir, coreHooksPath, err := gitHooksDir(opts.repo)
	if err != nil {
		return err
	}

	msg, err := UninstallHook(hooksDir, hook, HookInstallOptions{DryRun: opts.dryRun})
	if err != nil {
		return err
	}

	fmt.Printf("Repo hooks dir: %s\n", hooksDir)
	if coreHooksPath != "" {
		fmt.Printf("core.hooksPath: %s\n", coreHooksPath)
		fmt.Println("Warning: core.hooksPath may be shared across repos.")
	}
	fmt.Printf("%s: %s\n", hook, dryRunHookMessage(msg, opts.dryRun))
	if opts.dryRun {
		fmt.Println("(dry-run) no files were modified")
	}
	return nil
}

// dryRunHookMessage makes destructive-sounding uninstall messages honest when
// nothing was actually changed.
func dryRunHookMessage(msg string, dryRun bool) string {
	if !dryRun {
		return msg
	}
	switch msg {
	case "restored legacy hook":
		return "would restore legacy hook"
	case "removed Sage hook":
		return "would remove Sage hook"
	default:
		return msg
	}
}

func validateHookName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "post-commit"
	}
	if name != "post-commit" {
		return "", fmt.Errorf("unsupported hook: %s (only post-commit is supported)", name)
	}
	return name, nil
}
