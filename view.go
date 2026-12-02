package main

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	appNameStyle = lipgloss.NewStyle().Background(lipgloss.Color("99")).Padding(0, 1)

	faint = lipgloss.NewStyle().Foreground(lipgloss.Color("255")).Faint(true)
)

func (m model) View() string {
	if m.state == listView {
		return m.list.View()
	}

	var b strings.Builder

	header := appNameStyle.Render("Project Ideas")
	b.WriteString(lipgloss.PlaceHorizontal(m.width, lipgloss.Center, header))
	b.WriteString("\n\n")

	switch m.state {
	case titleView:
		b.WriteString("Note title:\n\n")
		b.WriteString(m.textinput.View())
		b.WriteString("\n\n")
		b.WriteString(faint.Render("enter - save • esc - discard"))

	case bodyView:
		b.WriteString("Note:\n\n")
		b.WriteString(m.textarea.View())
		b.WriteString("\n\n")
		b.WriteString(faint.Render("ctrl+s - save • esc - discard"))
	}

	return b.String()
}
