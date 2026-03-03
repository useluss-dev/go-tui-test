package main

import (
	"charm.land/lipgloss/v2"
)

type styles struct {
	app           lipgloss.Style
	title         lipgloss.Style
	completed     lipgloss.Style
	statusMessage lipgloss.Style
}

func newStyles(darkBG bool) styles {
	lightDark := lipgloss.LightDark(darkBG)

	return styles{
		app: lipgloss.NewStyle().Padding(1, 2),
		title: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFDF5")).
			Background(lipgloss.Color("#25A065")).
			Padding(0, 1),
		completed: lipgloss.NewStyle().
			Strikethrough(true).
			Foreground(
				lipgloss.Color("#666666"),
			),
		statusMessage: lipgloss.NewStyle().
			Foreground(
				lightDark(lipgloss.Color("#04B575"), lipgloss.Color("#04B575")),
			),
	}
}
