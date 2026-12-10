package cli

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/divijg19/sage/internal/event"
)

func (m chronicleModel) updateFilterPalette(msg tea.KeyPressMsg) chronicleModel {
	items := m.filterItems()
	if len(items) == 0 {
		m.showFilters = false
		return m
	}
	if m.filterIndex >= len(items) {
		m.filterIndex = len(items) - 1
	}

	switch {
	case key.Matches(msg, m.keys.Close):
		m.showFilters = false
		m.setStatusInfo("Closed filters")
		return m
	case key.Matches(msg, m.keys.MoveDown):
		if m.filterIndex < len(items)-1 {
			m.filterIndex++
		}
	case key.Matches(msg, m.keys.MoveUp):
		if m.filterIndex > 0 {
			m.filterIndex--
		}
	case key.Matches(msg, m.keys.Toggle):
		item := items[m.filterIndex]
		switch item.Kind {
		case "scope_all":
			m.selectedProject = ""
			m.setStatusInfo("Scope set to all projects")
		case "scope_project":
			m.selectedProject = item.Value
			m.setStatusInfo("Scope set to " + chronicleScopeLabel(item.Value))
		case "kind":
			kind := event.EntryKind(item.Value)
			m.kindFilter[kind] = !m.kindFilter[kind]
			if !m.hasEnabledKinds() {
				m.kindFilter[kind] = true
			}
			m.setStatusInfo("Kinds updated")
		case "tag":
			if m.tagFilter[item.Value] {
				delete(m.tagFilter, item.Value)
				m.setStatusInfo("Removed #" + item.Value + " filter")
			} else {
				m.tagFilter[item.Value] = true
				m.setStatusInfo("Added #" + item.Value + " filter")
			}
		}
		m.rebuildRows(0)
	}

	return m
}

func (m chronicleModel) filterItems() []chronicleFilterItem {
	items := []chronicleFilterItem{
		{Group: "Scope", Label: "All projects", Kind: "scope_all", On: strings.TrimSpace(m.selectedProject) == ""},
	}
	for _, project := range m.projects {
		items = append(items, chronicleFilterItem{
			Group: "Scope",
			Label: chronicleScopeLabel(project),
			Kind:  "scope_project",
			Value: project,
			On:    m.selectedProject == project,
		})
	}
	for _, kind := range []event.EntryKind{event.RecordKind, event.DecisionKind, event.CommitKind} {
		items = append(items, chronicleFilterItem{
			Group: "Kinds",
			Label: chronicleKindLabel(kind),
			Kind:  "kind",
			Value: string(kind),
			On:    m.kindFilter[kind],
		})
	}
	for _, tag := range m.availableTags {
		items = append(items, chronicleFilterItem{
			Group: "Tags",
			Label: "#" + tag,
			Kind:  "tag",
			Value: tag,
			On:    m.tagFilter[tag],
		})
	}
	return items
}
