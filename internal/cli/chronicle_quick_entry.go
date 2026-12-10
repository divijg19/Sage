package cli

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/divijg19/sage/internal/entryflow"
	"github.com/divijg19/sage/internal/event"
)

func (m chronicleModel) updateQuickEntry(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Close):
		m.closeQuickEntry("Quick entry canceled", chronicleStatusWarn)
		return m, nil
	case key.Matches(msg, m.keys.NextField):
		m.quickField = (m.quickField + 1) % 3
		return m, m.focusQuickField()
	case key.Matches(msg, m.keys.PrevField):
		m.quickField--
		if m.quickField < 0 {
			m.quickField = 2
		}
		return m, m.focusQuickField()
	case key.Matches(msg, m.keys.FieldUp):
		if m.quickField > 0 {
			m.quickField--
		}
		return m, m.focusQuickField()
	case key.Matches(msg, m.keys.FieldDown):
		if m.quickField < 2 {
			m.quickField++
		}
		return m, m.focusQuickField()
	case key.Matches(msg, m.keys.KindPrev):
		if m.quickField == 2 {
			m.toggleQuickKind()
			return m, nil
		}
	case key.Matches(msg, m.keys.KindNext):
		if m.quickField == 2 {
			m.toggleQuickKind()
			return m, nil
		}
	case key.Matches(msg, m.keys.Submit):
		if m.quickField < 2 {
			m.quickField++
			return m, m.focusQuickField()
		}
		return m.startQuickEntry()
	}

	var cmd tea.Cmd
	switch m.quickField {
	case 0:
		m.titleInput, cmd = m.titleInput.Update(msg)
	case 1:
		m.tagsInput, cmd = m.tagsInput.Update(msg)
	}
	return m, cmd
}

func (m chronicleModel) finishQuickEntry(execErr error) (tea.Model, tea.Cmd) {
	if m.pending == nil {
		return m, nil
	}

	launch := m.pending.launch
	req := m.pending.request
	s := m.pending.store
	m.pending = nil
	if s != nil {
		defer func() { _ = s.Close() }()
	}

	edited := ""
	if execErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(execErr, &exitErr) {
			return m.keepDraft(launch, execErr)
		}
	} else {
		content, err := launch.result()
		if err != nil {
			return m.keepDraft(launch, err)
		}
		edited = content
	}

	if s == nil {
		var err error
		s, err = openGlobalStore()
		if err != nil {
			return m.keepDraft(launch, err)
		}
		defer func() { _ = s.Close() }()
	}

	req.Edited = edited
	result, err := entryflow.Finalize(req, entryflow.Dependencies{
		Store:       s,
		EnsureTags:  ensureTagsConfigured,
		ResolveKind: resolveKind,
	})
	if err != nil {
		return m.keepDraft(launch, err)
	}

	launch.cleanup()
	switch result.Status {
	case entryflow.StatusSaved:
		m.setStatusSuccess("Entry recorded")
		m.showQuick = false
		m.focused = ""
		return m, loadChronicleDataCmdWithHighlight(result.Event.Seq)
	case entryflow.StatusCanceled:
		m.setStatusWarn("Editor canceled")
	case entryflow.StatusUnchanged:
		m.setStatusInfo("No changes recorded")
	case entryflow.StatusEmpty:
		m.setStatusWarn("Entry was empty")
	case entryflow.StatusDuplicate:
		m.setStatusWarn("Duplicate entry skipped")
	}

	m.showQuick = false
	m.focused = ""
	return m, loadChronicleDataCmd()
}

func (m chronicleModel) startQuickEntry() (tea.Model, tea.Cmd) {
	title := strings.TrimSpace(m.titleInput.Value())
	if title == "" {
		m.setStatusWarn("Quick entry needs a title")
		return m, nil
	}

	explicitKind := "record"
	if m.quickKind == event.DecisionKind {
		explicitKind = "decision"
	}

	tags := parseTags([]string{m.tagsInput.Value()})
	prepared := entryflow.PrepareInitialBuffer(title, explicitKind, "", "")

	// Open the store before handing the terminal to the editor so a store
	// failure can never discard the edited buffer.
	s, err := openGlobalStore()
	if err != nil {
		m.setStatusError(err.Error())
		return m, nil
	}

	launch, err := prepareEditorLaunch(prepared.Body)
	if err != nil {
		_ = s.Close()
		m.setStatusError(err.Error())
		return m, nil
	}

	m.pending = &chroniclePendingEditor{
		launch: launch,
		store:  s,
		request: entryflow.FinalizeRequest{
			Title:         title,
			ExplicitKind:  explicitKind,
			SuggestedKind: "",
			SeedKind:      prepared.SeedKind,
			InitialBody:   prepared.Body,
			Project:       projectForNewEntry(),
			Tags:          tags,
		},
	}
	m.setStatusInfo("Opening editor...")
	return m, tea.ExecProcess(launch.command(), func(err error) tea.Msg {
		return chronicleEditorFinishedMsg{err: err}
	})
}

func (m *chronicleModel) openQuickEntry() {
	m.showQuick = true
	m.quickField = 0
	m.quickKind = event.RecordKind
	m.focused = "quick"
	m.titleInput.SetValue("")
	m.tagsInput.SetValue("")
	m.setStatusInfo("Quick entry")
}

func (m *chronicleModel) seedQuickEntry(kind event.EntryKind, title string) {
	m.quickKind = kind
	m.titleInput.SetValue(strings.TrimSpace(title))
	if strings.TrimSpace(title) != "" {
		m.quickField = 1
	}
}

func (m *chronicleModel) closeQuickEntry(status string, tone chronicleStatusTone) {
	m.showQuick = false
	m.focused = ""
	m.titleInput.Blur()
	m.tagsInput.Blur()
	m.setStatus(status, tone)
}

// keepDraft closes the overlay but leaves the edited temp file on disk so the
// user can recover their work.
func (m chronicleModel) keepDraft(launch *editorLaunch, err error) (tea.Model, tea.Cmd) {
	detail := err.Error()
	if launch != nil && launch.tempPath != "" {
		detail = fmt.Sprintf("%v (draft kept at %s)", err, launch.tempPath)
	}
	m.closeQuickEntry(detail, chronicleStatusError)
	return m, nil
}

func (m *chronicleModel) focusQuickField() tea.Cmd {
	m.titleInput.Blur()
	m.tagsInput.Blur()
	switch m.quickField {
	case 0:
		return m.titleInput.Focus()
	case 1:
		return m.tagsInput.Focus()
	default:
		return nil
	}
}

func (m *chronicleModel) toggleQuickKind() {
	if m.quickKind == event.DecisionKind {
		m.quickKind = event.RecordKind
	} else {
		m.quickKind = event.DecisionKind
	}
	m.setStatusInfo("Quick entry kind: " + chronicleKindLabel(m.quickKind))
}

func (m chronicleModel) quickKindLabel() string {
	return chronicleKindLabel(m.quickKind)
}
