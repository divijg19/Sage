package cli

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

type chronicleTheme struct {
	surface      color.Color
	surfaceAlt   color.Color
	surfaceDeep  color.Color
	border       color.Color
	borderStrong color.Color
	text         color.Color
	textSoft     color.Color
	textMuted    color.Color
	accent       color.Color
	accentDeep   color.Color
	success      color.Color
	warn         color.Color
	danger       color.Color

	// Styles that never depend on a parameter are built once instead of on
	// every render.
	titleStyle        lipgloss.Style
	sectionTitleStyle lipgloss.Style
	bodyStyle         lipgloss.Style
	mutedStyle        lipgloss.Style
	selectedRowStyle  lipgloss.Style
}

func newChronicleTheme() chronicleTheme {
	t := chronicleTheme{
		surface:      lipgloss.Color("236"),
		surfaceAlt:   lipgloss.Color("235"),
		surfaceDeep:  lipgloss.Color("238"),
		border:       lipgloss.Color("239"),
		borderStrong: lipgloss.Color("25"),
		text:         lipgloss.Color("252"),
		textSoft:     lipgloss.Color("250"),
		textMuted:    lipgloss.Color("244"),
		accent:       lipgloss.Color("39"),
		accentDeep:   lipgloss.Color("25"),
		success:      lipgloss.Color("42"),
		warn:         lipgloss.Color("179"),
		danger:       lipgloss.Color("167"),
	}

	t.titleStyle = lipgloss.NewStyle().Bold(true).Foreground(t.text)
	t.sectionTitleStyle = lipgloss.NewStyle().Bold(true).Foreground(t.textSoft)
	t.bodyStyle = lipgloss.NewStyle().Foreground(t.text)
	t.mutedStyle = lipgloss.NewStyle().Foreground(t.textMuted)
	t.selectedRowStyle = lipgloss.NewStyle().Foreground(t.text).Background(t.surfaceDeep)
	return t
}

func (t chronicleTheme) panel(width int, height int, accent bool) lipgloss.Style {
	border := t.border
	if accent {
		border = t.borderStrong
	}
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Background(t.surfaceAlt).
		Padding(1)
	if width > 0 {
		style = style.Width(max(0, width))
	}
	if height > 0 {
		style = style.Height(max(0, height))
	}
	return style
}

func (t chronicleTheme) modal(width int) lipgloss.Style {
	return lipgloss.NewStyle().
		Width(max(0, width)).
		Border(lipgloss.DoubleBorder()).
		BorderForeground(t.accent).
		Background(t.surfaceAlt).
		Padding(1)
}

func (t chronicleTheme) masthead(width int) lipgloss.Style {
	return lipgloss.NewStyle().
		Width(max(0, width)).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.borderStrong).
		Background(t.surface).
		Padding(1)
}

func (t chronicleTheme) promptBar(width int, focused bool) lipgloss.Style {
	border := t.border
	if focused {
		border = t.accent
	}
	return lipgloss.NewStyle().
		Width(max(0, width)).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Background(t.surface).
		Padding(0, 1)
}

func (t chronicleTheme) footer(width int) lipgloss.Style {
	return lipgloss.NewStyle().
		Width(width).
		Foreground(t.textMuted)
}

func (t chronicleTheme) title() lipgloss.Style {
	return t.titleStyle
}

func (t chronicleTheme) sectionTitle() lipgloss.Style {
	return t.sectionTitleStyle
}

func (t chronicleTheme) body() lipgloss.Style {
	return t.bodyStyle
}

func (t chronicleTheme) muted() lipgloss.Style {
	return t.mutedStyle
}

func (t chronicleTheme) badge(label string) string {
	return lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("230")).
		Background(t.accentDeep).
		Padding(0, 1).
		Render(label)
}

func (t chronicleTheme) chip(label string, active bool, accent bool) string {
	style := lipgloss.NewStyle().
		Foreground(t.textMuted).
		Background(t.surfaceDeep).
		Padding(0, 1)
	if active {
		if accent {
			style = style.Foreground(lipgloss.Color("230")).Background(t.accentDeep)
		} else {
			style = style.Foreground(t.text).Background(t.surface)
		}
	}
	return style.Render(label)
}

func (t chronicleTheme) keycap(label string) string {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("230")).
		Background(t.accentDeep).
		Padding(0, 1).
		Bold(true).
		Render(label)
}

func (t chronicleTheme) inputBox(focused bool) lipgloss.Style {
	border := t.border
	if focused {
		border = t.accent
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Background(t.surface).
		Padding(0, 1)
}

func (t chronicleTheme) selectedRow() lipgloss.Style {
	return t.selectedRowStyle
}

func (t chronicleTheme) statusText(tone chronicleStatusTone) lipgloss.Style {
	var c color.Color
	switch tone {
	case chronicleStatusSuccess:
		c = t.success
	case chronicleStatusWarn:
		c = t.warn
	case chronicleStatusError:
		c = t.danger
	default:
		c = t.accent
	}
	return lipgloss.NewStyle().Foreground(c)
}
