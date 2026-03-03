package main

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"time"
)

type model struct {
	choices  []string
	selected map[int]struct{}
	cursor   int
	date     string
}

func initialModel() model {
	time := time.Now()
	return model{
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
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", "space":
			if _, ok := m.selected[m.cursor]; ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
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

	s += "\nPress q to quit\n"

	return tea.NewView(s)
}
