package cli

import (
	"fmt"
	"sort"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/divijg19/sage/internal/event"
)

func (m chronicleModel) View() tea.View {
	if m.width == 0 || m.height == 0 {
		return tea.NewView("Loading Chronicle...")
	}

	theme := newChronicleTheme()
	header := m.renderMasthead(theme)
	prompt := m.renderPromptBar(theme)
	footer := m.renderFooter(theme)
	bodyHeight := max(10, m.height-lipgloss.Height(header)-lipgloss.Height(prompt)-lipgloss.Height(footer))

	var body string
	switch {
	case m.isCompact():
		body = m.renderCompactBody(theme, bodyHeight)
	case m.isMedium():
		body = m.renderMediumBody(theme, bodyHeight)
	default:
		body = m.renderWideBody(theme, bodyHeight)
	}

	if m.showFilters {
		body = m.placeOverlay(theme, body, m.renderFilterOverlay(theme))
	}
	if m.showQuick {
		body = m.placeOverlay(theme, body, m.renderQuickEntryOverlay(theme))
	}
	if m.showHelp {
		body = m.placeOverlay(theme, body, m.renderHelpOverlay(theme))
	}

	view := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, header, body, prompt, footer))
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	return view
}

func (m chronicleModel) renderMasthead(theme chronicleTheme) string {
	contentWidth := max(20, m.width-4)

	topTokens := []string{
		theme.badge("Chronicle"),
		theme.chip(chronicleScopeLabel(m.selectedProject), true, true),
		theme.chip(chronicleCountLabel(m.filteredCount()), true, false),
	}
	if m.isCompact() {
		topTokens = append(topTokens, theme.chip(m.activeModeLabel(), true, false))
	}

	searchSummary := "Search: all notes"
	if strings.TrimSpace(m.query) != "" {
		searchSummary = fmt.Sprintf("Search: %q", strings.TrimSpace(m.query))
	}
	filterSummary := chronicleFilterSummary(m)
	lines := []string{
		truncateLine(strings.Join(topTokens, " "), contentWidth),
		truncateLine(theme.muted().Render(searchSummary)+"  "+theme.muted().Render(filterSummary), contentWidth),
	}

	return theme.masthead(m.width).Render(strings.Join(lines, "\n"))
}

func (m chronicleModel) availableBodyHeight() int {
	theme := newChronicleTheme()
	return m.height -
		lipgloss.Height(m.renderMasthead(theme)) -
		lipgloss.Height(m.renderPromptBar(theme)) -
		lipgloss.Height(m.renderFooter(theme))
}

type chronicleBodyLayout struct {
	leftWidth   int
	centerWidth int
	rightWidth  int
}

func (m chronicleModel) bodyLayout() chronicleBodyLayout {
	switch {
	case m.isCompact():
		return chronicleBodyLayout{centerWidth: max(20, m.width)}
	case m.isMedium():
		leftWidth := min(32, max(28, m.width/4))
		centerWidth := max(40, m.width-leftWidth-2)
		return chronicleBodyLayout{leftWidth: leftWidth, centerWidth: centerWidth}
	default:
		available := max(80, m.width-4)
		leftWidth := min(42, max(30, available/5))
		rightWidth := max(42, (available*3)/10)
		centerWidth := available - leftWidth - rightWidth
		if centerWidth < 48 {
			rightWidth = max(36, rightWidth-(48-centerWidth))
			centerWidth = available - leftWidth - rightWidth
		}
		return chronicleBodyLayout{
			leftWidth:   leftWidth,
			centerWidth: centerWidth,
			rightWidth:  m.width - leftWidth - centerWidth - 4,
		}
	}
}

func (m chronicleModel) renderPromptBar(theme chronicleTheme) string {
	contentWidth := max(20, m.width-4)
	input := m.queryInput
	mode := "Search"
	prefix := "/"
	if m.inputMode == chronicleInputCommand {
		input = m.commandInput
		mode = "sage"
		prefix = ":"
	}

	label := theme.chip(prefix+" "+mode, true, m.focused == "input")
	inputWidth := max(10, contentWidth-ansi.StringWidth(label)-1)
	input.SetWidth(inputWidth)

	inputLine := truncateLine(label+" "+m.bottomInputDisplay(theme, input, inputWidth), contentWidth)
	statusLine := truncateLine(theme.statusText(m.statusTone).Render(m.status), contentWidth)

	return theme.promptBar(m.width, m.focused == "input").Render(inputLine + "\n" + statusLine)
}

func (m chronicleModel) bottomInputDisplay(theme chronicleTheme, input textinput.Model, width int) string {
	value := input.Value()
	if strings.TrimSpace(value) == "" {
		return truncateLine(theme.muted().Render(input.Placeholder), width)
	}
	if m.focused == "input" {
		value += "|"
	}
	return truncateLine(theme.body().Render(value), width)
}

func (m chronicleModel) renderFooter(theme chronicleTheme) string {
	return theme.footer(m.width).Render(wrapFooterTokens(chronicleFooterHints(theme, m), max(20, m.width)))
}

func (m chronicleModel) renderWideBody(theme chronicleTheme, height int) string {
	layout := m.bodyLayout()

	left := m.renderRail(theme, layout.leftWidth, height)
	center := m.renderTimeline(theme, layout.centerWidth, height)
	right := m.renderPreview(theme, layout.rightWidth, height)

	return lipgloss.JoinHorizontal(lipgloss.Top, left, "  ", center, "  ", right)
}

// mediumPanelHeights splits the body between the stacked timeline and preview.
func mediumPanelHeights(height int) (timeline int, preview int) {
	preview = min(height-8, max(11, height/3))
	if preview < 0 {
		preview = 0
	}
	timeline = max(8, height-preview)
	return timeline, preview
}

func (m chronicleModel) renderMediumBody(theme chronicleTheme, height int) string {
	layout := m.bodyLayout()
	timelineHeight, previewHeight := mediumPanelHeights(height)

	left := m.renderRail(theme, layout.leftWidth, height)
	center := lipgloss.JoinVertical(
		lipgloss.Left,
		m.renderTimeline(theme, layout.centerWidth, timelineHeight),
		m.renderPreview(theme, layout.centerWidth, previewHeight),
	)
	return lipgloss.JoinHorizontal(lipgloss.Top, left, "  ", center)
}

func (m chronicleModel) renderCompactBody(theme chronicleTheme, height int) string {
	width := m.bodyLayout().centerWidth
	if m.showPreview {
		return m.renderPreview(theme, width, height)
	}
	return m.renderTimeline(theme, width, height)
}

func (m chronicleModel) renderRail(theme chronicleTheme, width int, height int) string {
	contentWidth := max(18, width-4)

	activeKinds := m.activeKindLabels()
	kindTokens := make([]string, 0, len(activeKinds))
	for _, kind := range activeKinds {
		kindTokens = append(kindTokens, theme.chip(titleCase(kind), true, false))
	}
	if len(kindTokens) == 0 {
		kindTokens = append(kindTokens, theme.chip("None", false, false))
	}

	activeTags := m.activeTagLabels()
	tagTokens := make([]string, 0, len(activeTags))
	for _, tag := range activeTags {
		tagTokens = append(tagTokens, theme.chip(tag, true, false))
	}
	if len(tagTokens) == 0 {
		tagTokens = append(tagTokens, theme.chip("No tag filters", false, false))
	}

	selected := m.selectedContextLine()

	sections := []string{
		theme.sectionTitle().Render("Context"),
		theme.sectionTitle().Render("Scope"),
		theme.body().Render(chronicleScopeLabel(m.selectedProject)),
		"",
		theme.sectionTitle().Render("Search"),
		theme.body().Render(m.searchContextLabel()),
		"",
		theme.sectionTitle().Render("Kinds"),
		wrapStyledTokens(kindTokens, contentWidth),
		"",
		theme.sectionTitle().Render("Tags"),
		wrapStyledTokens(tagTokens, contentWidth),
		"",
		theme.sectionTitle().Render("Selected"),
		theme.muted().Render(truncateLine(selected, contentWidth)),
	}

	return theme.panel(width, height, false).Render(strings.Join(sections, "\n"))
}

func (m chronicleModel) searchContextLabel() string {
	if strings.TrimSpace(m.query) == "" {
		return "all notes"
	}
	return fmt.Sprintf("%q", strings.TrimSpace(m.query))
}

func (m chronicleModel) selectedContextLine() string {
	row := m.selected()
	if row == nil {
		return "Move through the timeline"
	}
	if row.Kind == chronicleRowDay {
		return row.DayLabel + " · " + chronicleCountLabel(row.DayCount)
	}
	title := chroniclePreviewTitle(&row.Event)
	return fmt.Sprintf("ID %d · %s", row.Event.Seq, title)
}

func (m chronicleModel) renderTimeline(theme chronicleTheme, width int, height int) string {
	contentWidth := max(22, width-4)
	heading := truncateLine(theme.sectionTitle().Render("Timeline")+"  "+theme.muted().Render(m.scopeStatusMessage()), contentWidth)

	if len(m.rows) == 0 {
		body := lipgloss.JoinVertical(
			lipgloss.Left,
			heading,
			"",
			theme.body().Render("No Chronicle entries match the current filters."),
			theme.muted().Render("Adjust search or filters to broaden the view."),
		)
		return theme.panel(width, height, false).Render(body)
	}

	// Render only the rows that intersect the visible window.
	viewHeight := m.timelineVisibleHeight()
	total := m.rowOffsets[len(m.rows)]
	start := min(m.scrollLine, max(0, total-viewHeight))
	end := min(total, start+viewHeight)

	first := sort.Search(len(m.rows), func(i int) bool {
		return m.rowOffsets[i+1] > start
	})
	var bodyLines []string
	for i := first; i < len(m.rows) && m.rowOffsets[i] < end; i++ {
		lines := m.renderTimelineRow(theme, m.rows[i], i == m.selectedRow, contentWidth)
		for j, line := range lines {
			lineNo := m.rowOffsets[i] + j
			if lineNo < start || lineNo >= end {
				continue
			}
			bodyLines = append(bodyLines, line)
		}
	}

	body := lipgloss.JoinVertical(lipgloss.Left, append([]string{heading, ""}, bodyLines...)...)
	return theme.panel(width, height, false).Render(body)
}

func (m chronicleModel) renderTimelineRow(theme chronicleTheme, row chronicleRow, selected bool, width int) []string {
	selectedStyle := theme.selectedRow()

	switch row.Kind {
	case chronicleRowDay:
		prefix := "▾"
		if !row.DayOpen {
			prefix = "▸"
		}
		line := fmt.Sprintf("%s %s  %s", prefix, row.DayLabel, chronicleCountLabel(row.DayCount))
		style := theme.sectionTitle()
		if selected {
			style = selectedStyle.Bold(true)
		}
		return []string{truncateLine(style.Render(line), width)}
	default:
		title := strings.TrimSpace(row.Event.Title)
		if title == "" {
			title = "(untitled)"
		}

		project := chronicleScopeLabel(row.Event.Project)
		metaParts := []string{titleCase(chronicleKindLabel(row.Event.Kind)), fmt.Sprintf("ID %d", row.Event.Seq), project}
		tagLine := row.TagLine
		if tagLine == "" && len(row.Event.Tags) > 0 {
			tagLine = chronicleTagLine(row.Event.Tags)
		}
		if tagLine != "" {
			metaParts = append(metaParts, tagLine)
		}

		marker := " "
		if selected {
			marker = "›"
		}
		head := fmt.Sprintf("%s %s  %s", marker, row.Event.Timestamp.Local().Format("15:04"), title)
		sub := "  " + strings.Join(metaParts, " · ")

		headStyle := theme.body()
		subStyle := theme.muted()
		if selected {
			headStyle = selectedStyle.Bold(true)
			subStyle = selectedStyle.Foreground(theme.textSoft)
		}

		lines := []string{
			truncateLine(headStyle.Render(head), width),
			truncateLine(subStyle.Render(sub), width),
		}
		if row.EntryOpen {
			excerpt := chronicleBodyExcerpt(row.PreviewBody, 4)
			for _, detail := range strings.Split(excerpt, "\n") {
				line := "    " + detail
				style := theme.muted()
				if selected {
					style = selectedStyle.Foreground(theme.textSoft)
				}
				lines = append(lines, truncateLine(style.Render(line), width))
			}
		}
		return lines
	}
}

func (m chronicleModel) renderPreview(theme chronicleTheme, width int, height int) string {
	contentWidth := max(22, width-4)
	lines := []string{truncateLine(theme.sectionTitle().Render("Inspector"), contentWidth), ""}

	row := m.selected()
	if row == nil {
		lines = append(lines,
			theme.body().Render("No entry selected."),
			theme.muted().Render("Move through the timeline to inspect a day or entry."),
		)
		return theme.panel(width, height, false).Render(strings.Join(lines, "\n"))
	}

	if row.Kind == chronicleRowDay {
		lines = append(lines,
			theme.title().Render(row.DayLabel),
			theme.muted().Render(chronicleDaySummary(row.DayKey, row.DayCount)),
			"",
			theme.body().Render("This is a day group."),
			theme.muted().Render("Press Enter to collapse or expand the entries for this day."),
		)
		return theme.panel(width, height, false).Render(strings.Join(lines, "\n"))
	}

	e := m.selectedEvent()
	if e == nil {
		lines = append(lines, theme.body().Render("No entry selected."))
		return theme.panel(width, height, false).Render(strings.Join(lines, "\n"))
	}

	project := chronicleScopeLabel(e.Project)
	if strings.TrimSpace(e.Project) == "" {
		project = "global"
	}

	metaTokens := []string{
		theme.chip(titleCase(chronicleKindLabel(e.Kind)), true, true),
		theme.chip(fmt.Sprintf("[%d]", e.Seq), true, false),
		theme.chip(e.Timestamp.Local().Format("2006-01-02 15:04"), true, false),
		theme.chip("Project: "+project, true, false),
	}

	tagTokens := []string{theme.chip("Tags: (none)", false, false)}
	if len(e.Tags) > 0 {
		tagParts := append([]string(nil), e.Tags...)
		sort.Strings(tagParts)
		tagTokens = tagTokens[:0]
		for _, tag := range tagParts {
			tagTokens = append(tagTokens, theme.chip("#"+tag, true, false))
		}
	}

	bodyLines := max(4, height-16)
	lines = append(lines,
		truncateLine(theme.title().Render(chroniclePreviewTitle(e)), contentWidth),
		wrapStyledTokens(metaTokens, contentWidth),
		"",
		theme.sectionTitle().Render("Tags"),
		wrapStyledTokens(tagTokens, contentWidth),
		"",
		theme.sectionTitle().Render("Notes"),
		theme.body().Render(chronicleBodyExcerpt(e.Content, bodyLines)),
	)

	return theme.panel(width, height, false).Render(strings.Join(lines, "\n"))
}

func (m chronicleModel) renderFilterOverlay(theme chronicleTheme) string {
	items := m.filterItems()
	width := min(62, max(44, m.width-10))
	height := min(max(14, len(items)+8), max(14, m.height-8))
	bodyHeight := max(4, height-8)

	start := 0
	if m.filterIndex >= bodyHeight {
		start = m.filterIndex - bodyHeight + 1
	}
	end := min(len(items), start+bodyHeight)

	lines := []string{
		theme.title().Render("Filter Chronicle"),
		theme.muted().Render("Scope, kinds, and tags"),
		"",
	}

	group := ""
	for i := start; i < end; i++ {
		item := items[i]
		if item.Group != group {
			group = item.Group
			lines = append(lines, theme.sectionTitle().Render(group))
		}
		cursor := " "
		if i == m.filterIndex {
			cursor = "›"
		}
		check := "○"
		if item.On {
			check = "●"
		}
		line := fmt.Sprintf("%s %s %s", cursor, check, item.Label)
		style := theme.body()
		if i == m.filterIndex {
			style = theme.selectedRow()
		}
		lines = append(lines, style.Render(line))
	}

	lines = append(lines, "", theme.muted().Render("Space toggles · Esc closes"))
	return theme.modal(width).Render(strings.Join(lines, "\n"))
}

func (m chronicleModel) renderQuickEntryOverlay(theme chronicleTheme) string {
	width := min(66, max(46, m.width-12))

	titleBox := theme.inputBox(m.quickField == 0).Render(m.titleInput.View())
	tagsBox := theme.inputBox(m.quickField == 1).Render(m.tagsInput.View())
	kindBox := theme.inputBox(m.quickField == 2).Render(titleCase(m.quickKindLabel()))

	lines := []string{
		theme.title().Render("Quick Entry"),
		theme.sectionTitle().Render("Title"),
		titleBox,
		theme.sectionTitle().Render("Tags"),
		tagsBox,
		theme.sectionTitle().Render("Kind"),
		kindBox,
		"",
		theme.muted().Render("Tab fields · arrows change kind · Enter continue · Esc close"),
	}

	return theme.modal(width).Render(strings.Join(lines, "\n"))
}

// placeOverlay composes an overlay in the middle of the base view using
// Lip Gloss v2 layers instead of manual ANSI splicing. The overlay is padded
// to a full-width band so the background never bleeds through the modal.
func (m chronicleModel) placeOverlay(theme chronicleTheme, base string, overlay string) string {
	if m.width <= 0 {
		return overlay
	}

	band := lipgloss.NewStyle().Background(theme.surfaceAlt)
	lines := strings.Split(overlay, "\n")
	for i, line := range lines {
		line = ansi.Truncate(line, m.width, "")
		if w := ansi.StringWidth(line); w < m.width {
			line += band.Render(strings.Repeat(" ", m.width-w))
		}
		lines[i] = line
	}
	overlay = strings.Join(lines, "\n")

	baseHeight := lipgloss.Height(base)
	overlayHeight := lipgloss.Height(overlay)
	y := max(0, (baseHeight-overlayHeight)/2)

	compositor := lipgloss.NewCompositor(
		lipgloss.NewLayer(base),
		lipgloss.NewLayer(overlay).X(0).Y(y).Z(1),
	)

	canvas := lipgloss.NewCanvas(m.width, baseHeight)
	canvas.Compose(compositor)
	return canvas.Render()
}

func (m chronicleModel) renderHelpOverlay(theme chronicleTheme) string {
	width := min(72, max(48, m.width-12))

	lines := []string{
		theme.title().Render("Chronicle Help"),
		theme.muted().Render("Keyboard and command reference"),
		"",
		theme.sectionTitle().Render("Keys"),
		theme.body().Render("j/k, arrows   move"),
		theme.body().Render("enter/space   expand or collapse"),
		theme.body().Render("/  :  f       search, command, filters"),
		theme.body().Render("n  r  tab     new entry, reload, inspect"),
		theme.body().Render("q  esc        quit, close"),
		"",
		theme.sectionTitle().Render("Commands"),
		theme.body().Render("add | new | record | decision [title]"),
		theme.body().Render("filters · reload · clear · view <id> · help · quit"),
		"",
		theme.muted().Render("Esc closes help"),
	}
	return theme.modal(width).Render(strings.Join(lines, "\n"))
}

func chronicleFilterSummary(m chronicleModel) string {
	parts := []string{}
	if !allKindsEnabled(m.kindFilter) {
		parts = append(parts, "Kinds: "+strings.Join(m.activeKindLabels(), ", "))
	}
	if len(m.tagFilter) > 0 {
		parts = append(parts, "Tags: "+strings.Join(m.activeTagLabels(), " "))
	}
	if len(parts) == 0 {
		return "Filters: none"
	}
	return "Filters: " + strings.Join(parts, " · ")
}

func chronicleFooterHints(theme chronicleTheme, m chronicleModel) []string {
	inspect := m.keys.Inspect
	if m.focused == "input" {
		inspect = key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "search/command"))
	}

	bindings := []key.Binding{
		m.keys.MoveUp,
		m.keys.Toggle,
		m.keys.Search,
		m.keys.Command,
		m.keys.Filters,
		m.keys.New,
		m.keys.Reload,
		inspect,
		m.keys.Close,
		m.keys.Quit,
	}

	out := make([]string, 0, len(bindings))
	for _, binding := range bindings {
		help := binding.Help()
		out = append(out, theme.keycap(help.Key)+" "+theme.muted().Render(help.Desc))
	}
	return out
}

func wrapFooterTokens(tokens []string, width int) string {
	if len(tokens) == 0 {
		return ""
	}
	var lines []string
	current := ""
	for _, token := range tokens {
		next := token
		if current != "" {
			next = current + " · " + token
		}
		if ansi.StringWidth(next) <= width {
			current = next
			continue
		}
		if current != "" {
			lines = append(lines, current)
		}
		current = token
	}
	if current != "" {
		lines = append(lines, current)
	}
	return strings.Join(lines, "\n")
}

func allKindsEnabled(kindFilter map[event.EntryKind]bool) bool {
	return kindFilter[event.RecordKind] && kindFilter[event.DecisionKind] && kindFilter[event.CommitKind]
}

func wrapStyledTokens(tokens []string, width int) string {
	if len(tokens) == 0 {
		return ""
	}
	var lines []string
	current := ""
	currentWidth := 0
	for _, token := range tokens {
		tokenWidth := ansi.StringWidth(token)
		if current == "" {
			current = token
			currentWidth = tokenWidth
			continue
		}
		if currentWidth+1+tokenWidth <= width {
			current += " " + token
			currentWidth += 1 + tokenWidth
			continue
		}
		lines = append(lines, current)
		current = token
		currentWidth = tokenWidth
	}
	if current != "" {
		lines = append(lines, current)
	}
	return strings.Join(lines, "\n")
}
