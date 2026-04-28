package view

import (
	"fmt"
	"io"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	defaultStyle = lipgloss.NewStyle().Border(lipgloss.HiddenBorder()).Padding(0, 1)
	activeStyle  = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Padding(0, 1)
)

type Item string

func (i Item) FilterValue() string {
	return string(i)
}

func (i Item) Title() string {
	return string(i)
}

func (i Item) Description() string {
	return ""
}

type SimpleDelegate struct{}

func (d SimpleDelegate) Height() int {
	return 1
}

func (d SimpleDelegate) Spacing() int {
	return 0
}

func (d SimpleDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd {
	return nil
}

func truncateLeft(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[len(s)-max:]
	}
	return "..." + s[len(s)-(max-3):]
}

func (d SimpleDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	i, ok := item.(Item)
	if !ok {
		return
	}

	text := i.Title()

	width := m.Width() - 4
	if width < 1 {
		width = 1
	}

	text = truncateLeft(text, width)

	if index == m.Index() {
		text = lipgloss.NewStyle().Bold(true).Render("+ " + text)
	} else {
		text = "  " + text
	}

	fmt.Fprint(w, text)
}

func (view *View) configureList(list *list.Model, listName string) {
	list.Title = listName
	list.Styles.Title = lipgloss.NewStyle().Bold(true)
	list.SetShowHelp(false)
	list.SetShowStatusBar(false)
	list.SetFilteringEnabled(false)
}
