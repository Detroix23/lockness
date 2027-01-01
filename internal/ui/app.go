// Package ui contains lockness's Bubble Tea v2 interface.
//
// The interface currently provides a local chat prompt and display. Sending a
// prompt only creates a placeholder request; it does not contact a model
// provider.
package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/Detroix23/lockness/internal/config"
	"github.com/Detroix23/lockness/internal/llm"
)

// theme groups every style in one place so future UI customization has a
// single surface to render through.
type theme struct {
	// title styles the application heading.
	title lipgloss.Style
	// text styles the primary body copy.
	text lipgloss.Style
	// hint styles secondary information and key bindings.
	hint lipgloss.Style
}

// defaultTheme returns the styles used by the interface.
func defaultTheme() theme {
	return theme{
		title: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12")),
		text:  lipgloss.NewStyle().Foreground(lipgloss.Color("15")),
		hint:  lipgloss.NewStyle().Foreground(lipgloss.Color("8")),
	}
}

// Model is the root Bubble Tea model for the local chat interface.
type Model struct {
	// cfg supplies the active connection details shown in the view.
	cfg config.Config
	// t holds the styles used to render the view.
	t theme
	// messages contains user messages and display-only assistant replies.
	messages []llm.Message
	// requestMessages contains the conversation intended for a future provider
	// request. Placeholder assistant replies are not added to this slice.
	requestMessages []llm.Message
	// prompt contains the text currently being edited.
	prompt string
}

// New returns the root model for the given configuration.
func New(cfg config.Config) Model {
	return Model{cfg: cfg, t: defaultTheme()}
}

// Init implements tea.Model and returns no initial command.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model and routes input messages to the prompt editor.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return m.updateKeyPress(msg)
	case tea.PasteMsg:
		m.prompt += msg.Content
		return m, nil
	default:
		return m, nil
	}
}

// updateKeyPress handles one key press and updates the prompt or sends it.
func (m Model) updateKeyPress(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.Key()
	switch {
	case isQuitKey(key):
		return m, tea.Quit
	case isNewlineKey(key):
		m.prompt += "\n"
	case isSendKey(key):
		return m.sendPrompt()
	case isBackspaceKey(key):
		m.prompt = removeLastRune(m.prompt)
	case isPrintableKey(key):
		m.prompt += key.Text
	}
	return m, nil
}

// isQuitKey reports whether key is the Ctrl+C quit shortcut.
func isQuitKey(key tea.Key) bool {
	return key.Mod.Contains(tea.ModCtrl) && (key.Code == 'c' || key.Code == 'C')
}

// isNewlineKey reports whether key is Shift+Enter.
func isNewlineKey(key tea.Key) bool {
	return key.Code == tea.KeyEnter && key.Mod.Contains(tea.ModShift)
}

// isSendKey reports whether key is Enter without the newline modifier.
func isSendKey(key tea.Key) bool {
	return key.Code == tea.KeyEnter && !key.Mod.Contains(tea.ModShift)
}

// isBackspaceKey reports whether key is Backspace.
func isBackspaceKey(key tea.Key) bool {
	return key.Code == tea.KeyBackspace
}

// isPrintableKey reports whether key contains text that can be inserted into
// the prompt without a control or alt modifier.
func isPrintableKey(key tea.Key) bool {
	return key.Text != "" &&
		!key.Mod.Contains(tea.ModCtrl) &&
		!key.Mod.Contains(tea.ModAlt)
}

// removeLastRune removes the final Unicode code point from value and returns
// the remaining string.
func removeLastRune(value string) string {
	runes := []rune(value)
	if len(runes) == 0 {
		return value
	}
	return string(runes[:len(runes)-1])
}

// takePrompt returns the current prompt and clears the editor.
func (m *Model) takePrompt() string {
	content := m.prompt
	m.prompt = ""
	return content
}

// appendUserMessage adds message to both the display and provider-request
// histories.
func (m *Model) appendUserMessage(message llm.Message) {
	m.messages = append(m.messages, message)
	m.requestMessages = append(m.requestMessages, message)
}

// appendPlaceholderRequest adds a display-only request preview to the chat.
func (m *Model) appendPlaceholderRequest() {
	m.messages = append(m.messages, placeholderMessage(m.requestMessages))
}

// sendPrompt submits the current non-empty prompt as a user message and adds
// a placeholder request preview as the assistant reply.
func (m Model) sendPrompt() (tea.Model, tea.Cmd) {
	if strings.TrimSpace(m.prompt) == "" {
		return m, nil
	}
	userMessage := llm.Message{Role: llm.RoleUser, Content: m.takePrompt()}
	m.appendUserMessage(userMessage)
	m.appendPlaceholderRequest()
	return m, nil
}

// View implements tea.Model and renders the connection, chat history, and
// prompt in the alternate screen.
func (m Model) View() tea.View {
	var builder strings.Builder
	builder.WriteString(m.t.title.Render(" 🐉 Lockness."))
	builder.WriteString("\n\n")
	builder.WriteString(m.renderConnection())
	builder.WriteString("\n\n")
	builder.WriteString(m.renderMessages())
	builder.WriteString(m.renderPrompt())
	view := tea.NewView(builder.String())
	view.AltScreen = true
	return view
}

// renderConnection returns the active endpoint or a hint when none is
// configured.
func (m Model) renderConnection() string {
	connection, err := m.cfg.Connection(m.cfg.Active)
	if err != nil {
		return m.t.hint.Render("No active connection.")
	}
	return m.t.text.Render("Active connection: "+connection.Name) + " " +
		m.t.hint.Render("("+connection.URL()+")")
}

// renderMessages returns the chat history, or an empty-state hint when no
// messages have been sent.
func (m Model) renderMessages() string {
	if len(m.messages) == 0 {
		return m.t.hint.Render("No messages yet.") + "\n\n"
	}
	var builder strings.Builder
	for _, message := range m.messages {
		builder.WriteString(m.renderMessage(message))
	}
	return builder.String()
}

// renderMessage returns one user or assistant message with its label.
func (m Model) renderMessage(message llm.Message) string {
	if message.Role == llm.RoleAssistant {
		return m.t.hint.Render("Lockness: ") + message.Content + "\n\n"
	}
	return m.t.text.Render("You: ") + message.Content + "\n\n"
}

// renderPrompt returns the editable prompt and its key-binding hints.
func (m Model) renderPrompt() string {
	prompt := m.prompt
	if prompt == "" {
		prompt = m.t.hint.Render("Type a message...")
	}
	return m.t.text.Render("> ") + prompt + "\n\n" +
		m.t.hint.Render("Enter to send • Shift+Enter for new line • Ctrl+C to quit")
}
