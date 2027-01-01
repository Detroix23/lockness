package ui

import (
	"encoding/json"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/Detroix23/lockness/internal/config"
	"github.com/Detroix23/lockness/internal/llm"
)

// applyMessage sends message through Update and returns the resulting Model.
func applyMessage(t *testing.T, model Model, message tea.Msg) Model {
	t.Helper()
	updated, _ := model.Update(message)
	result, ok := updated.(Model)
	if !ok {
		t.Fatalf("Update returned %T, want Model", updated)
	}
	return result
}

// pressText enters text into the prompt one character at a time.
func pressText(t *testing.T, model Model, text string) Model {
	t.Helper()
	for _, character := range text {
		model = applyMessage(t, model, tea.KeyPressMsg{
			Code: character,
			Text: string(character),
		})
	}
	return model
}

// sendPrompt presses Enter to submit the current prompt.
func sendPrompt(t *testing.T, model Model) Model {
	t.Helper()
	return applyMessage(t, model, tea.KeyPressMsg{Code: tea.KeyEnter})
}

// decodePlaceholderRequest extracts and decodes the JSON preview from message.
func decodePlaceholderRequest(t *testing.T, message llm.Message) llm.ChatRequest {
	t.Helper()
	const prefix = "Placeholder request (not sent):\n"
	if !strings.HasPrefix(message.Content, prefix) {
		t.Fatalf("assistant content does not start with %q: %q", prefix, message.Content)
	}
	var request llm.ChatRequest
	if err := json.Unmarshal([]byte(strings.TrimPrefix(message.Content, prefix)), &request); err != nil {
		t.Fatalf("decode placeholder request: %v", err)
	}
	return request
}

// TestEnterSendsPromptAndAddsPlaceholderRequest verifies the local send flow.
func TestEnterSendsPromptAndAddsPlaceholderRequest(t *testing.T) {
	model := New(config.Default())
	model = pressText(t, model, "hello")
	model = sendPrompt(t, model)

	if model.prompt != "" {
		t.Fatalf("prompt = %q, want empty", model.prompt)
	}
	if len(model.messages) != 2 {
		t.Fatalf("got %d messages, want user and assistant messages", len(model.messages))
	}
	userMessage := model.messages[0]
	if userMessage.Role != llm.RoleUser || userMessage.Content != "hello" {
		t.Errorf("user message = %+v, want hello user message", userMessage)
	}
	request := decodePlaceholderRequest(t, model.messages[1])
	if request.Model != placeholderModel || !request.Stream {
		t.Errorf("request = %+v, want placeholder model and streaming", request)
	}
	if len(request.Messages) != 1 || request.Messages[0].Content != "hello" {
		t.Errorf("request messages = %+v, want the sent prompt", request.Messages)
	}

	content := model.View().Content
	if !strings.Contains(content, "You:") || !strings.Contains(content, "hello") {
		t.Errorf("view does not display the user message: %q", content)
	}
	if !strings.Contains(content, "Placeholder request (not sent):") {
		t.Errorf("view does not display the placeholder request: %q", content)
	}
}

// TestShiftEnterAddsNewlineWithoutSending verifies multiline prompt editing.
func TestShiftEnterAddsNewlineWithoutSending(t *testing.T) {
	model := New(config.Default())
	model = pressText(t, model, "first")
	model = applyMessage(t, model, tea.KeyPressMsg{
		Code: tea.KeyEnter,
		Mod:  tea.ModShift,
	})
	model = pressText(t, model, "second")

	if model.prompt != "first\nsecond" {
		t.Fatalf("prompt = %q, want a newline between the texts", model.prompt)
	}
	if len(model.messages) != 0 {
		t.Fatalf("Shift+Enter sent %d messages, want none", len(model.messages))
	}

	model = sendPrompt(t, model)
	if got := model.messages[0].Content; got != "first\nsecond" {
		t.Errorf("sent content = %q, want multiline prompt", got)
	}
}

// TestEmptyPromptDoesNotSend verifies that Enter ignores blank input.
func TestEmptyPromptDoesNotSend(t *testing.T) {
	model := New(config.Default())
	model = sendPrompt(t, model)
	if len(model.messages) != 0 {
		t.Fatalf("empty prompt created %d messages, want none", len(model.messages))
	}
}

// TestPlaceholderRepliesAreNotSentBack verifies that previews stay display-only.
func TestPlaceholderRepliesAreNotSentBack(t *testing.T) {
	model := New(config.Default())
	model = pressText(t, model, "first")
	model = sendPrompt(t, model)
	model = pressText(t, model, "second")
	model = sendPrompt(t, model)

	request := decodePlaceholderRequest(t, model.messages[len(model.messages)-1])
	if len(request.Messages) != 2 {
		t.Fatalf("request contains %d messages, want two user messages", len(request.Messages))
	}
	for _, message := range request.Messages {
		if message.Role != llm.RoleUser {
			t.Errorf("request contains non-user message: %+v", message)
		}
	}
}
