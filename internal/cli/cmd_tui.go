package cli

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	"github.com/divijg19/sage/internal/entryflow"
	"github.com/divijg19/sage/internal/event"
)

type tuiOptions struct {
	all     bool
	project string
	tags    []string
	query   string
}

type chronicleProgram interface {
	Run() (tea.Model, error)
}

var newChronicleProgram = func(model tea.Model) chronicleProgram {
	return tea.NewProgram(model)
}

func newTUICmd() *cobra.Command {
	opts := &tuiOptions{}
	cmd := &cobra.Command{
		Use:   "tui",
		Short: "Open the Chronicle terminal interface",
		Long: "Open Chronicle, Sage's keyboard-first terminal interface for browsing\n" +
			"and adding entries from the same local event store used by the CLI.",
		RunE: func(cmd *cobra.Command, args []string) error {
			model := newChronicleModel(chronicleOptionsFromFlags(opts))
			program := newChronicleProgram(model)
			_, err := program.Run()
			return err
		},
	}
	cmd.Flags().BoolVar(&opts.all, "all", false, "show entries from all projects")
	cmd.Flags().StringVar(&opts.project, "project", "", "override project scope (ignores active project)")
	cmd.Flags().StringArrayVar(&opts.tags, "tags", nil, "filter by tags (repeatable or comma-separated)")
	cmd.Flags().StringVar(&opts.query, "query", "", "apply an initial text query")
	return cmd
}

type chronicleOptions struct {
	Query   string
	Project string
	Tags    []string
}

func chronicleOptionsFromFlags(opts *tuiOptions) chronicleOptions {
	project, filter := resolveProjectFilter(opts.project, opts.all)
	if !filter {
		project = ""
	}
	return chronicleOptions{
		Query:   strings.TrimSpace(opts.query),
		Project: project,
		Tags:    parseTags(opts.tags),
	}
}

type chronicleDataLoadedMsg struct {
	events    []event.Event
	tags      []string
	highlight int64
	err       error
}

type chronicleEditorFinishedMsg struct {
	err error
}

type (
	chronicleStatusTone string
	chronicleInputMode  string
)

const (
	chronicleStatusInfo    chronicleStatusTone = "info"
	chronicleStatusSuccess chronicleStatusTone = "success"
	chronicleStatusWarn    chronicleStatusTone = "warn"
	chronicleStatusError   chronicleStatusTone = "error"

	chronicleInputSearch  chronicleInputMode = "search"
	chronicleInputCommand chronicleInputMode = "command"
)

// chronicleModel follows the Elm-style Bubble Tea convention: methods that
// return a tea.Model use value receivers, while small in-place helpers use
// pointer receivers and are only called on locals whose value is returned
// afterwards.
type chronicleModel struct {
	width  int
	height int

	queryInput   textinput.Model
	commandInput textinput.Model
	titleInput   textinput.Model
	tagsInput    textinput.Model

	events          []event.Event
	visibleEvents   []event.Event
	filteredTotal   int
	rows            []chronicleRow
	projects        []string
	availableTags   []string
	selectedProject string
	tagFilter       map[string]bool
	kindFilter      map[event.EntryKind]bool
	collapsedDays   map[string]bool
	expandedEntries map[int64]bool

	selectedRow int
	scrollLine  int
	rowHeights  []int
	rowOffsets  []int

	query       string
	focused     string
	inputMode   chronicleInputMode
	status      string
	statusTone  chronicleStatusTone
	loading     bool
	showFilters bool
	showQuick   bool
	showPreview bool
	showHelp    bool
	filterIndex int
	quickField  int
	quickKind   event.EntryKind

	commandHistory      []string
	commandHistoryIndex int

	keys chronicleKeyMap

	pending *chroniclePendingEditor
}

// pendingStore is the slice of the store the quick-entry editor needs.
type pendingStore interface {
	entryflow.Store
	Close() error
}

type chroniclePendingEditor struct {
	launch  *editorLaunch
	request entryflow.FinalizeRequest
	store   pendingStore
}

type chronicleFilterItem struct {
	Group string
	Label string
	Kind  string
	Value string
	On    bool
}
