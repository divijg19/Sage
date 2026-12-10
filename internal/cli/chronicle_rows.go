package cli

import (
	"fmt"
	"strings"

	"github.com/divijg19/sage/internal/event"
)

func (m *chronicleModel) moveSelection(delta int) {
	if len(m.rows) == 0 {
		return
	}
	m.selectedRow += delta
	if m.selectedRow < 0 {
		m.selectedRow = 0
	}
	if m.selectedRow >= len(m.rows) {
		m.selectedRow = len(m.rows) - 1
	}
	m.ensureSelectedVisible()
}

func (m *chronicleModel) toggleSelected() {
	row := m.selected()
	if row == nil {
		return
	}
	switch row.Kind {
	case chronicleRowDay:
		m.collapsedDays[row.DayKey] = !m.collapsedDays[row.DayKey]
		m.rebuildRows(0)
		if m.collapsedDays[row.DayKey] {
			m.setStatusInfo("Day collapsed")
		} else {
			m.setStatusInfo("Day expanded")
		}
	case chronicleRowEntry:
		m.expandedEntries[row.Event.Seq] = !m.expandedEntries[row.Event.Seq]
		m.rebuildRows(row.Event.Seq)
		if m.expandedEntries[row.Event.Seq] {
			m.setStatusInfo("Entry expanded")
		} else {
			m.setStatusInfo("Entry collapsed")
		}
	}
}

func (m *chronicleModel) clearSearchAndFilters() {
	m.query = ""
	m.queryInput.SetValue("")
	m.tagFilter = map[string]bool{}
	m.kindFilter = map[event.EntryKind]bool{
		event.RecordKind:   true,
		event.DecisionKind: true,
		event.CommitKind:   true,
	}
	m.rebuildRows(0)
}

func (m *chronicleModel) selectEventBySeq(seq int64) bool {
	var target *event.Event
	for i := range m.events {
		if m.events[i].Seq == seq {
			target = &m.events[i]
			break
		}
	}
	if target == nil {
		return false
	}

	// Jumping to an entry intentionally overrides filters that hide it.
	if len(filterChronicleEvents([]event.Event{*target}, m.filters())) == 0 {
		m.clearSearchAndFilters()
		m.selectedProject = ""
	}

	delete(m.collapsedDays, target.Timestamp.Local().Format("2006-01-02"))
	m.rebuildRows(seq)
	row := m.selected()
	return row != nil && row.Kind == chronicleRowEntry && row.Event.Seq == seq
}

func (m *chronicleModel) rebuildRows(preferSeq int64) {
	m.visibleEvents = filterChronicleEvents(m.events, m.filters())
	m.filteredTotal = len(m.visibleEvents)
	m.rows = buildChronicleRows(m.visibleEvents, m.collapsedDays, m.expandedEntries)
	m.recomputeRowMetrics()
	if len(m.rows) == 0 {
		m.selectedRow = 0
		m.scrollLine = 0
		return
	}

	previousDay := ""
	var previousSeq int64
	if current := m.selected(); current != nil {
		previousDay = current.DayKey
		if current.Kind == chronicleRowEntry {
			previousSeq = current.Event.Seq
		}
	}

	target := 0
	if preferSeq != 0 {
		for i, row := range m.rows {
			if row.Kind == chronicleRowEntry && row.Event.Seq == preferSeq {
				target = i
				break
			}
		}
	} else if previousSeq != 0 {
		for i, row := range m.rows {
			if row.Kind == chronicleRowEntry && row.Event.Seq == previousSeq {
				target = i
				break
			}
		}
	} else if previousDay != "" {
		for i, row := range m.rows {
			if row.DayKey == previousDay {
				target = i
				break
			}
		}
	}

	m.selectedRow = target
	m.ensureSelectedVisible()
}

// recomputeRowMetrics caches rendered row heights so scrolling and visibility
// checks never have to render the whole timeline.
func (m *chronicleModel) recomputeRowMetrics() {
	m.rowHeights = make([]int, len(m.rows))
	m.rowOffsets = make([]int, len(m.rows)+1)
	for i, row := range m.rows {
		m.rowHeights[i] = timelineRowHeight(row)
		m.rowOffsets[i+1] = m.rowOffsets[i] + m.rowHeights[i]
	}
}

// timelineRowHeight mirrors renderTimelineRow's line count without styling.
func timelineRowHeight(row chronicleRow) int {
	if row.Kind == chronicleRowDay {
		return 1
	}
	height := 2 // title + meta
	if row.EntryOpen {
		height += len(strings.Split(chronicleBodyExcerpt(row.PreviewBody, 4), "\n"))
	}
	return height
}

// timelineVisibleHeight is the number of timeline lines that actually fit in
// the panel (heading + padding excluded).
func (m chronicleModel) timelineVisibleHeight() int {
	return max(1, m.timelineHeight()-6)
}

func (m *chronicleModel) ensureSelectedVisible() {
	height := m.timelineVisibleHeight()
	if height <= 0 || len(m.rows) == 0 || m.selectedRow < 0 || m.selectedRow >= len(m.rows) {
		m.scrollLine = 0
		return
	}

	selectedStart := m.rowOffsets[m.selectedRow]
	selectedEnd := m.rowOffsets[m.selectedRow+1]

	if selectedStart < m.scrollLine {
		m.scrollLine = selectedStart
	}
	if selectedEnd > m.scrollLine+height {
		m.scrollLine = selectedEnd - height
	}
	if m.scrollLine < 0 {
		m.scrollLine = 0
	}
}

func (m chronicleModel) filters() chronicleFilters {
	enabledKinds := map[event.EntryKind]bool{}
	for kind, on := range m.kindFilter {
		if on {
			enabledKinds[kind] = true
		}
	}

	return chronicleFilters{
		Query:        m.query,
		Project:      m.selectedProject,
		EnabledKinds: enabledKinds,
		EnabledTags:  m.tagFilter,
	}
}

func (m chronicleModel) selected() *chronicleRow {
	if len(m.rows) == 0 || m.selectedRow < 0 || m.selectedRow >= len(m.rows) {
		return nil
	}
	row := m.rows[m.selectedRow]
	return &row
}

func (m chronicleModel) selectedEvent() *event.Event {
	row := m.selected()
	if row == nil {
		return nil
	}
	if row.Kind == chronicleRowEntry {
		return &row.Event
	}
	return nil
}

func (m chronicleModel) hasEnabledKinds() bool {
	for _, on := range m.kindFilter {
		if on {
			return true
		}
	}
	return false
}

func (m chronicleModel) timelineWidth() int {
	return m.bodyLayout().centerWidth
}

func (m chronicleModel) timelineHeight() int {
	bodyHeight := max(10, m.availableBodyHeight())
	switch {
	case m.isCompact():
		return bodyHeight
	case m.isMedium():
		timeline, _ := mediumPanelHeights(bodyHeight)
		return timeline
	default:
		return bodyHeight
	}
}

func (m chronicleModel) isCompact() bool {
	return m.width < 92
}

func (m chronicleModel) isMedium() bool {
	return m.width >= 92 && m.width < 124
}

func (m chronicleModel) filteredCount() int {
	return m.filteredTotal
}

func (m chronicleModel) activeKindLabels() []string {
	var kinds []string
	for _, kind := range []event.EntryKind{event.RecordKind, event.DecisionKind, event.CommitKind} {
		if m.kindFilter[kind] {
			kinds = append(kinds, chronicleKindLabel(kind))
		}
	}
	return kinds
}

func (m chronicleModel) activeTagLabels() []string {
	tags := tagKeys(m.tagFilter)
	for i := range tags {
		tags[i] = "#" + tags[i]
	}
	return tags
}

func (m chronicleModel) scopeStatusMessage() string {
	return fmt.Sprintf("%s in %s", chronicleCountLabel(m.filteredCount()), chronicleScopeLabel(m.selectedProject))
}

func (m chronicleModel) activeModeLabel() string {
	if m.isCompact() && m.showPreview {
		return "Inspect"
	}
	return "Browse"
}
