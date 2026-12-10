package cli

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/divijg19/sage/internal/event"
)

func newChronicleModel(opts chronicleOptions) chronicleModel {
	queryInput := textinput.New()
	queryInput.Prompt = ""
	queryInput.Placeholder = "Search title, notes, tags, project"
	queryInput.SetValue(opts.Query)
	queryInput.CharLimit = 256
	queryInput.SetWidth(26)

	commandInput := textinput.New()
	commandInput.Prompt = ""
	commandInput.Placeholder = "add, filters, reload, view 12"
	commandInput.CharLimit = 160
	commandInput.SetWidth(26)

	titleInput := textinput.New()
	titleInput.Prompt = ""
	titleInput.Placeholder = "Entry title"
	titleInput.CharLimit = 120
	titleInput.SetWidth(30)

	tagsInput := textinput.New()
	tagsInput.Prompt = ""
	tagsInput.Placeholder = "auth,backend"
	tagsInput.CharLimit = 120
	tagsInput.SetWidth(30)

	kindFilter := map[event.EntryKind]bool{
		event.RecordKind:   true,
		event.DecisionKind: true,
		event.CommitKind:   true,
	}

	tagFilter := make(map[string]bool)
	for _, tag := range opts.Tags {
		tagFilter[tag] = true
	}

	return chronicleModel{
		queryInput:      queryInput,
		commandInput:    commandInput,
		titleInput:      titleInput,
		tagsInput:       tagsInput,
		selectedProject: opts.Project,
		tagFilter:       tagFilter,
		kindFilter:      kindFilter,
		collapsedDays:   map[string]bool{},
		expandedEntries: map[int64]bool{},
		query:           opts.Query,
		keys:            defaultChronicleKeyMap(),
		inputMode:       chronicleInputSearch,
		loading:         true,
		quickKind:       event.RecordKind,
		status:          "Loading Chronicle...",
		statusTone:      chronicleStatusInfo,
	}
}

func (m chronicleModel) Init() tea.Cmd {
	return tea.Batch(loadChronicleDataCmd(), textinput.Blink)
}

func (m chronicleModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.queryInput.SetWidth(max(18, min(52, m.width-24)))
		m.commandInput.SetWidth(max(18, min(52, m.width-24)))
		return m, nil

	case chronicleDataLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.setStatusError(msg.err.Error())
			return m, nil
		}
		m.events = event.SortChronologically(msg.events)
		m.availableTags = msg.tags
		m.projects = chronicleProjectOptions(msg.events)
		m.rebuildRows(msg.highlight)
		m.setStatusInfo(m.scopeStatusMessage())
		return m, nil

	case chronicleEditorFinishedMsg:
		return m.finishQuickEntry(msg.err)

	case tea.PasteMsg:
		return m.pasteIntoFocusedInput(msg)

	case tea.MouseWheelMsg:
		if m.pending != nil || m.showQuick || m.showFilters || m.showHelp {
			return m, nil
		}
		switch msg.Mouse().Button {
		case tea.MouseWheelUp:
			m.moveSelection(-1)
		case tea.MouseWheelDown:
			m.moveSelection(1)
		}
		return m, nil

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		if m.pending != nil {
			return m, nil
		}

		if m.showHelp {
			if key.Matches(msg, m.keys.Close) ||
				key.Matches(msg, m.keys.Submit) ||
				key.Matches(msg, m.keys.Toggle) ||
				key.Matches(msg, m.keys.Quit) ||
				key.Matches(msg, m.keys.Help) {
				m.showHelp = false
			}
			return m, nil
		}

		if m.showQuick {
			return m.updateQuickEntry(msg)
		}

		if m.showFilters {
			if key.Matches(msg, m.keys.Quit) {
				return m, tea.Quit
			}
			return m.updateFilterPalette(msg), nil
		}

		if m.focused == "input" {
			return m.updateBottomInput(msg)
		}

		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, m.keys.MoveDown):
			m.moveSelection(1)
		case key.Matches(msg, m.keys.MoveUp):
			m.moveSelection(-1)
		case key.Matches(msg, m.keys.Toggle):
			m.toggleSelected()
		case key.Matches(msg, m.keys.Search):
			return m.openBottomInput(chronicleInputSearch, "Search Chronicle")
		case key.Matches(msg, m.keys.Command):
			return m.openBottomInput(chronicleInputCommand, "Sage command prompt")
		case key.Matches(msg, m.keys.Filters):
			m.showFilters = true
			m.filterIndex = 0
			m.setStatusInfo("Filter Chronicle")
		case key.Matches(msg, m.keys.New):
			m.openQuickEntry()
			return m, m.titleInput.Focus()
		case key.Matches(msg, m.keys.Reload):
			m.loading = true
			m.setStatusInfo("Reloading Chronicle...")
			return m, loadChronicleDataCmd()
		case key.Matches(msg, m.keys.Inspect):
			if m.isCompact() {
				m.showPreview = !m.showPreview
				if m.showPreview {
					m.setStatusInfo("Inspector mode")
				} else {
					m.setStatusInfo("Browse mode")
				}
			}
		case key.Matches(msg, m.keys.Help):
			m.showHelp = true
			m.setStatusInfo("Help")
		}

		return m, nil
	}

	return m, nil
}

func (m *chronicleModel) setStatus(status string, tone chronicleStatusTone) {
	m.status = status
	m.statusTone = tone
}

func (m *chronicleModel) setStatusInfo(status string) {
	m.setStatus(status, chronicleStatusInfo)
}

func (m *chronicleModel) setStatusSuccess(status string) {
	m.setStatus(status, chronicleStatusSuccess)
}

func (m *chronicleModel) setStatusWarn(status string) {
	m.setStatus(status, chronicleStatusWarn)
}

func (m *chronicleModel) setStatusError(status string) {
	m.setStatus(status, chronicleStatusError)
}

func loadChronicleDataCmd() tea.Cmd {
	return loadChronicleDataCmdWithHighlight(0)
}

func loadChronicleDataCmdWithHighlight(highlight int64) tea.Cmd {
	return func() tea.Msg {
		s, err := openGlobalStore()
		if err != nil {
			return chronicleDataLoadedMsg{err: err}
		}
		defer func() { _ = s.Close() }()

		events, err := s.List(event.Filter{})
		if err != nil {
			return chronicleDataLoadedMsg{err: err}
		}
		configured, err := getConfiguredTags()
		if err != nil {
			return chronicleDataLoadedMsg{err: err}
		}
		return chronicleDataLoadedMsg{
			events:    events,
			tags:      chronicleUnionTags(configured, events),
			highlight: highlight,
		}
	}
}

func chronicleKindLabel(kind event.EntryKind) string {
	switch kind {
	case event.DecisionKind:
		return "decision"
	case event.CommitKind:
		return "commit"
	default:
		return "record"
	}
}

func chronicleSearchStatus(query string) string {
	if strings.TrimSpace(query) == "" {
		return "Search cleared"
	}
	return fmt.Sprintf("Search applied: %q", strings.TrimSpace(query))
}

func chronicleSearchDraftStatus(query string) string {
	if strings.TrimSpace(query) == "" {
		return "Searching all Chronicle entries"
	}
	return fmt.Sprintf("Searching: %q", strings.TrimSpace(query))
}

func chronicleCommandDraftStatus(command string) string {
	command = strings.TrimSpace(command)
	if command == "" {
		return "Type a Sage command"
	}
	return "Command: " + command
}

func tagKeys(set map[string]bool) []string {
	var tags []string
	for tag, on := range set {
		if on {
			tags = append(tags, tag)
		}
	}
	sort.Strings(tags)
	return tags
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	rs := []rune(s)
	rs[0] = unicode.ToUpper(rs[0])
	for i := 1; i < len(rs); i++ {
		rs[i] = unicode.ToLower(rs[i])
	}
	return string(rs)
}

func truncateLine(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if width == 1 {
		return ansi.Truncate(s, width, "")
	}
	return ansi.Truncate(s, width, "…")
}
