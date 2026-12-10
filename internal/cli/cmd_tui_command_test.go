package cli

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

type stubChronicleProgram struct {
	model tea.Model
	err   error
}

func (p stubChronicleProgram) Run() (tea.Model, error) {
	return p.model, p.err
}

func runTUICommand(t *testing.T, args ...string) chronicleModel {
	t.Helper()

	oldFactory := newChronicleProgram
	t.Cleanup(func() { newChronicleProgram = oldFactory })

	var captured chronicleModel
	newChronicleProgram = func(model tea.Model) chronicleProgram {
		captured = model.(chronicleModel)
		return stubChronicleProgram{model: model}
	}

	cmd := newTUICmd()
	cmd.SetArgs(args)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("tui command: %v", err)
	}
	return captured
}

func TestTUICmd_SeedsModelFromFlags(t *testing.T) {
	t.Setenv("SAGE_PROJECT", "")

	m := runTUICommand(t, "--project", "beta", "--tags", "Ops, Infra", "--query", "  rollout plan  ")

	if m.selectedProject != "beta" {
		t.Fatalf("expected selected project beta, got %q", m.selectedProject)
	}
	if m.query != "rollout plan" {
		t.Fatalf("expected trimmed query, got %q", m.query)
	}
	if !m.tagFilter["ops"] || !m.tagFilter["infra"] {
		t.Fatalf("expected normalized tags in initial filter: %#v", m.tagFilter)
	}
}

func TestTUICmd_AllOverridesProjectAndEnv(t *testing.T) {
	t.Setenv("SAGE_PROJECT", "envproj")

	m := runTUICommand(t, "--all", "--project", "explicit")

	if m.selectedProject != "" {
		t.Fatalf("expected all scope to clear project, got %q", m.selectedProject)
	}
}

func TestTUICmd_EnvProjectScopesByDefault(t *testing.T) {
	t.Setenv("SAGE_PROJECT", "Env Proj")

	m := runTUICommand(t)

	if m.selectedProject != "env-proj" {
		t.Fatalf("expected normalized env project, got %q", m.selectedProject)
	}
}
