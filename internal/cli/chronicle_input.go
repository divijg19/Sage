package cli

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/divijg19/sage/internal/event"
)

func (m chronicleModel) openBottomInput(mode chronicleInputMode, status string) (tea.Model, tea.Cmd) {
	m.focused = "input"
	m.inputMode = mode
	m.setStatusInfo(status)
	return m, m.focusBottomInput()
}

func (m *chronicleModel) focusBottomInput() tea.Cmd {
	m.queryInput.Blur()
	m.commandInput.Blur()
	if m.inputMode == chronicleInputCommand {
		return m.commandInput.Focus()
	}
	return m.queryInput.Focus()
}

func (m chronicleModel) updateBottomInput(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.NextField):
		if m.inputMode == chronicleInputSearch {
			m.inputMode = chronicleInputCommand
			m.setStatusInfo("Sage command prompt")
		} else {
			m.inputMode = chronicleInputSearch
			m.setStatusInfo("Search Chronicle")
		}
		return m, m.focusBottomInput()
	case key.Matches(msg, m.keys.Close):
		return m.blurBottomInput()
	case key.Matches(msg, m.keys.HistoryUp):
		if m.inputMode == chronicleInputCommand {
			return m.historyPrevious()
		}
	case key.Matches(msg, m.keys.HistoryDown):
		if m.inputMode == chronicleInputCommand {
			return m.historyNext()
		}
	case key.Matches(msg, m.keys.Submit):
		if m.inputMode == chronicleInputCommand {
			return m.runCommandInput()
		}
		return m.applySearchInput()
	}

	var cmd tea.Cmd
	if m.inputMode == chronicleInputCommand {
		m.commandInput, cmd = m.commandInput.Update(msg)
		m.setStatusInfo(chronicleCommandDraftStatus(m.commandInput.Value()))
		return m, cmd
	}

	m.queryInput, cmd = m.queryInput.Update(msg)
	m.query = strings.TrimSpace(m.queryInput.Value())
	m.rebuildRows(0)
	m.setStatusInfo(chronicleSearchDraftStatus(m.query))
	return m, cmd
}

func (m chronicleModel) pasteIntoFocusedInput(msg tea.PasteMsg) (tea.Model, tea.Cmd) {
	if m.pending != nil {
		return m, nil
	}

	var cmd tea.Cmd
	if m.showQuick {
		switch m.quickField {
		case 0:
			m.titleInput, cmd = m.titleInput.Update(msg)
		case 1:
			m.tagsInput, cmd = m.tagsInput.Update(msg)
		}
		return m, cmd
	}

	if m.focused != "input" {
		return m, nil
	}
	if m.inputMode == chronicleInputCommand {
		m.commandInput, cmd = m.commandInput.Update(msg)
		m.setStatusInfo(chronicleCommandDraftStatus(m.commandInput.Value()))
		return m, cmd
	}

	m.queryInput, cmd = m.queryInput.Update(msg)
	m.query = strings.TrimSpace(m.queryInput.Value())
	m.rebuildRows(0)
	m.setStatusInfo(chronicleSearchDraftStatus(m.query))
	return m, cmd
}

func (m chronicleModel) blurBottomInput() (tea.Model, tea.Cmd) {
	m.focused = ""
	m.queryInput.Blur()
	m.commandInput.Blur()
	if m.inputMode == chronicleInputSearch {
		m.query = strings.TrimSpace(m.queryInput.Value())
		m.queryInput.SetValue(m.query)
		m.rebuildRows(0)
		m.setStatusInfo(chronicleSearchStatus(m.query))
		return m, nil
	}
	m.commandInput.SetValue("")
	m.setStatusInfo("Command prompt closed")
	return m, nil
}

func (m chronicleModel) applySearchInput() (tea.Model, tea.Cmd) {
	m.focused = ""
	m.queryInput.Blur()
	m.query = strings.TrimSpace(m.queryInput.Value())
	m.queryInput.SetValue(m.query)
	m.rebuildRows(0)
	m.setStatusInfo(chronicleSearchStatus(m.query))
	return m, nil
}

func (m chronicleModel) runCommandInput() (tea.Model, tea.Cmd) {
	raw := strings.TrimSpace(m.commandInput.Value())
	m.commandInput.SetValue("")
	m.focused = ""
	m.commandInput.Blur()
	if raw == "" {
		m.setStatusInfo("Command prompt closed")
		return m, nil
	}
	m.rememberCommand(raw)
	return m.runChronicleCommand(raw)
}

func (m *chronicleModel) rememberCommand(raw string) {
	if n := len(m.commandHistory); n > 0 && m.commandHistory[n-1] == raw {
		m.commandHistoryIndex = n
		return
	}
	m.commandHistory = append(m.commandHistory, raw)
	m.commandHistoryIndex = len(m.commandHistory)
}

func (m chronicleModel) historyPrevious() (tea.Model, tea.Cmd) {
	if len(m.commandHistory) == 0 {
		return m, nil
	}
	if m.commandHistoryIndex > 0 {
		m.commandHistoryIndex--
	}
	m.commandInput.SetValue(m.commandHistory[m.commandHistoryIndex])
	m.commandInput.CursorEnd()
	m.setStatusInfo(chronicleCommandDraftStatus(m.commandInput.Value()))
	return m, nil
}

func (m chronicleModel) historyNext() (tea.Model, tea.Cmd) {
	if len(m.commandHistory) == 0 {
		return m, nil
	}
	if m.commandHistoryIndex < len(m.commandHistory)-1 {
		m.commandHistoryIndex++
		m.commandInput.SetValue(m.commandHistory[m.commandHistoryIndex])
	} else {
		m.commandHistoryIndex = len(m.commandHistory)
		m.commandInput.SetValue("")
	}
	m.commandInput.CursorEnd()
	m.setStatusInfo(chronicleCommandDraftStatus(m.commandInput.Value()))
	return m, nil
}

func (m chronicleModel) runChronicleCommand(raw string) (tea.Model, tea.Cmd) {
	parts := strings.Fields(raw)
	if len(parts) == 0 {
		m.setStatusInfo("Command prompt closed")
		return m, nil
	}

	command := strings.ToLower(parts[0])
	args := parts[1:]
	switch command {
	case "add", "new", "n":
		m.openQuickEntry()
		m.seedQuickEntry(event.RecordKind, strings.Join(args, " "))
		return m, m.focusQuickField()
	case "record":
		m.openQuickEntry()
		m.seedQuickEntry(event.RecordKind, strings.Join(args, " "))
		return m, m.focusQuickField()
	case "decision":
		m.openQuickEntry()
		m.seedQuickEntry(event.DecisionKind, strings.Join(args, " "))
		return m, m.focusQuickField()
	case "filters", "filter", "f":
		m.showFilters = true
		m.filterIndex = 0
		m.setStatusInfo("Filter Chronicle")
	case "reload", "refresh":
		m.loading = true
		m.setStatusInfo("Reloading Chronicle...")
		return m, loadChronicleDataCmd()
	case "clear":
		m.clearSearchAndFilters()
		m.setStatusInfo("Search and filters cleared")
	case "help", "?":
		m.showHelp = true
		m.setStatusInfo("Help")
	case "quit", "q", "exit":
		return m, tea.Quit
	case "view":
		if len(args) == 0 {
			m.setStatusWarn("Usage: view <id>")
			return m, nil
		}
		seq, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			m.setStatusWarn("Usage: view <id>")
			return m, nil
		}
		if !m.selectEventBySeq(seq) {
			m.setStatusWarn(fmt.Sprintf("No entry with ID %d", seq))
			return m, nil
		}
		m.setStatusInfo(fmt.Sprintf("Viewing entry %d", seq))
	default:
		m.setStatusWarn("Unknown command: " + command)
	}
	return m, nil
}
