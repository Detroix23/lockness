// Package ui contains lockness's Bubble Tea v2 interface.
//
// This is the scaffold milestone: a single placeholder model that proves
// the alt-screen loop, key routing and styling stack. M1 replaces it with
// the chat pane, prompt textarea and tokens-per-second status bar.
package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/Detroix23/lockness/internal/config"
)

// theme groups every style in one place so future UI customization (the
// settings pane section that is "mostly empty" for now) has a single
// surface to render from.
type theme struct {
	// title styles the application heading.
	title lipgloss.Style
	// text styles the primary body copy.
	text lipgloss.Style
	// hint styles secondary information and key bindings.
	hint lipgloss.Style
}

// defaultTheme returns the styles used by the scaffold interface.
func defaultTheme() theme {
	return theme{
		title: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12")),
		text:  lipgloss.NewStyle().Foreground(lipgloss.Color("15")),
		hint:  lipgloss.NewStyle().Foreground(lipgloss.Color("8")),
	}
}

// Model is the root Bubble Tea model. In the first step, it will own the chat view,
// the prompt box and the streaming goroutine plumbing.
type Model struct {
	// cfg supplies the active connection details shown in the view.
	cfg config.Config
	// t holds the styles used to render the view.
	t theme
}

// New returns the root model for the given configuration.
func New(cfg config.Config) Model {
	return Model{cfg: cfg, t: defaultTheme()}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model. For now it only routes quit keys.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

// View implements tea.Model. AltScreen is declared on the view itself, as
// Bubble Tea v2 replaced imperative program options with these fields.
func (m Model) View() tea.View {
	var b strings.Builder

	b.WriteString(m.t.title.Render(" 🐉 Lockness."))
	b.WriteString("\n\n")
	b.WriteString(m.t.text.Render("No chat yet — this is the scaffold milestone."))
	b.WriteString("\n\n")

	if conn, err := m.cfg.Connection(m.cfg.Active); err == nil {
		b.WriteString(m.t.text.Render("Active connection: " + conn.Name))
		b.WriteString(" ")
		b.WriteString(m.t.hint.Render("(" + conn.URL() + ")"))
		b.WriteString("\n")
	} else {
		b.WriteString(m.t.hint.Render("No active connection — add one in the settings pane (M2)"))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(m.t.hint.Render("q / ctrl+c to quit"))

	v := tea.NewView(b.String())
	v.AltScreen = true
	return v
}
