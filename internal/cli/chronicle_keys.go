package cli

import (
	"charm.land/bubbles/v2/key"
)

// chronicleKeyMap is the single source of truth for Chronicle shortcuts: the
// update loops and the footer both read from it, so hints cannot drift from
// behavior.
type chronicleKeyMap struct {
	Quit        key.Binding
	Help        key.Binding
	MoveUp      key.Binding
	MoveDown    key.Binding
	Toggle      key.Binding
	Search      key.Binding
	Command     key.Binding
	Filters     key.Binding
	New         key.Binding
	Reload      key.Binding
	Inspect     key.Binding
	Close       key.Binding
	Submit      key.Binding
	NextField   key.Binding
	PrevField   key.Binding
	KindPrev    key.Binding
	KindNext    key.Binding
	FieldUp     key.Binding
	FieldDown   key.Binding
	HistoryUp   key.Binding
	HistoryDown key.Binding
}

func defaultChronicleKeyMap() chronicleKeyMap {
	return chronicleKeyMap{
		Quit:        key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),
		Help:        key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		MoveUp:      key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("j/k", "move")),
		MoveDown:    key.NewBinding(key.WithKeys("j", "down")),
		Toggle:      key.NewBinding(key.WithKeys("enter", "space"), key.WithHelp("enter/space", "toggle")),
		Search:      key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
		Command:     key.NewBinding(key.WithKeys(":"), key.WithHelp(":", "command")),
		Filters:     key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "filters")),
		New:         key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new")),
		Reload:      key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "reload")),
		Inspect:     key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "inspect")),
		Close:       key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "close")),
		Submit:      key.NewBinding(key.WithKeys("enter")),
		NextField:   key.NewBinding(key.WithKeys("tab")),
		PrevField:   key.NewBinding(key.WithKeys("shift+tab")),
		KindPrev:    key.NewBinding(key.WithKeys("left", "h")),
		KindNext:    key.NewBinding(key.WithKeys("right", "l")),
		FieldUp:     key.NewBinding(key.WithKeys("up")),
		FieldDown:   key.NewBinding(key.WithKeys("down")),
		HistoryUp:   key.NewBinding(key.WithKeys("up")),
		HistoryDown: key.NewBinding(key.WithKeys("down")),
	}
}
