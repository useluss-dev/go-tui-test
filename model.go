package main

import (
	"fmt"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
)

type model struct {
	styles        styles
	darkBG        bool
	width, height int
	list          list.Model
	appKeys       *appKeyMap
	listKeys      *listKeyMap
	delegateKeys  *delegateKeyMap
}

func initialModel() model {
	now := time.Now()
	currentDate := fmt.Sprintf("%d-%d-%d", now.Year(), now.Month(), now.Day())

	m := model{}
	m.styles = newStyles(false)

	delegateKeys := newDelegateKeyMap()
	listKeys := newListKeyMap()
	appKeys := newAppKeyMap()

	delegate := newItemDelegate(delegateKeys, &m.styles)
	habitList := list.New(
		[]list.Item{
			item{title: "Write some code"},
			item{title: "Drink water"},
			item{title: "Read for 30 minutes"},
			item{title: "Work out"},
		},
		delegate, 0, 0,
	)
	habitList.Title = fmt.Sprintf("Habit Tracker - %s", currentDate)
	habitList.Styles.Title = m.styles.title
	habitList.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			// appKeys.toggleHelp,
			// appKeys.quit,
		}
	}
	habitList.AdditionalFullHelpKeys = func() []key.Binding {
		return []key.Binding{
			listKeys.toggleSpinner,
			listKeys.insertItem,
			listKeys.toggleTitleBar,
			listKeys.toggleStatusBar,
			listKeys.togglePagination,
		}
	}

	m.list = habitList
	m.appKeys = appKeys
	m.listKeys = listKeys
	m.delegateKeys = delegateKeys

	return m
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		tea.RequestBackgroundColor,
	)
}

func (m *model) updateListProperties() {
	h, v := m.styles.app.GetFrameSize()
	m.list.SetSize(m.width-h, m.height-v)

	m.styles = newStyles(m.darkBG)
	m.list.Styles.Title = m.styles.title
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	// case tea.WindowSizeMsg:
	// If we set a width on the help menu it can gracefully truncate
	// its view as needed.
	// m.help.SetWidth(msg.Width)
	case tea.BackgroundColorMsg:
		m.darkBG = msg.IsDark()
		m.updateListProperties()
		return m, nil

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.updateListProperties()
		return m, nil

	case tea.KeyPressMsg:
		if m.list.FilterState() == list.Filtering {
			break
		}

		switch {
		case key.Matches(msg, m.listKeys.insertItem):
			m.delegateKeys.remove.SetEnabled(true)
			newItem := item{title: "test"}
			insCmd := m.list.InsertItem(0, newItem)
			statusCmd := m.list.NewStatusMessage(m.styles.statusMessage.Render("Added " + newItem.Title()))
			return m, tea.Batch(insCmd, statusCmd)

		case key.Matches(msg, m.listKeys.toggleSpinner):
			cmd := m.list.ToggleSpinner()
			return m, cmd

		case key.Matches(msg, m.listKeys.toggleTitleBar):
			v := !m.list.ShowTitle()
			m.list.SetShowTitle(v)
			m.list.SetShowFilter(v)
			m.list.SetFilteringEnabled(v)
			return m, nil

		case key.Matches(msg, m.listKeys.toggleStatusBar):
			m.list.SetShowStatusBar(!m.list.ShowStatusBar())
			return m, nil

		case key.Matches(msg, m.listKeys.togglePagination):
			m.list.SetShowPagination(!m.list.ShowPagination())
			return m, nil
		}
	}

	// This will also call our delegate's update function.
	newListModel, cmd := m.list.Update(msg)
	m.list = newListModel
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m model) View() tea.View {
	v := tea.NewView(m.styles.app.Render(m.list.View()))
	v.AltScreen = true

	return v
}
