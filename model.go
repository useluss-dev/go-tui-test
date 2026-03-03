package main

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"fmt"
	"time"
)

type model struct {
	keys       keyMap
	help       help.Model
	inputStyle lipgloss.Style
	choices    []string
	selected   map[int]struct{}
	cursor     int
	date       string
}

func initialModel() model {
	time := time.Now()
	return model{
		keys:       keys,
		help:       help.New(),
		inputStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("#FF75B7")),
		choices: []string{
			"Write some go",
			"Drink water",
			"Read for 30 minutes",
			"Work out",
		},
		selected: make(map[int]struct{}),
		date:     fmt.Sprintf("%d-%d-%d", time.Year(), time.Month(), time.Day()),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// If we set a width on the help menu it can gracefully truncate
		// its view as needed.
		m.help.SetWidth(msg.Width)

	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, m.keys.Down):
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case key.Matches(msg, m.keys.Select):
			if _, ok := m.selected[m.cursor]; ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
		case key.Matches(msg, m.keys.Help):
			m.help.ShowAll = !m.help.ShowAll
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		}

	}
	return m, nil
}

func (m model) View() tea.View {
	s := fmt.Sprintf("Habit tracker - %s\n", m.date)

	for i, choice := range m.choices {
		cursor := " " // No cursor
		if m.cursor == i {
			cursor = ">"
		}

		checked := " " // Not selected
		if _, ok := m.selected[i]; ok {
			checked = "x"
		}

		s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)
	}

	s += "\nPress q to quit\n\n"

	helpView := m.help.View(m.keys)

	return tea.NewView(s + helpView)
}
