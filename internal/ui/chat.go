package ui

import (
	"encoding/json"

	"github.com/Detroix23/lockness/internal/llm"
)

// placeholderModel is the model name used only in local request previews.
const placeholderModel = "placeholder-model"

// newPlaceholderRequest builds the request payload that a provider call would
// send, without performing any network operation.
func newPlaceholderRequest(requestMessages []llm.Message) llm.ChatRequest {
	return llm.ChatRequest{
		Model:    placeholderModel,
		Messages: requestMessages,
		Stream:   true,
	}
}

// placeholderMessage creates an assistant message containing the JSON request
// preview for requestMessages.
func placeholderMessage(requestMessages []llm.Message) llm.Message {
	payload, err := json.MarshalIndent(newPlaceholderRequest(requestMessages), "", "  ")
	if err != nil {
		return llm.Message{
			Role:    llm.RoleAssistant,
			Content: "Could not encode placeholder request: " + err.Error(),
		}
	}
	return llm.Message{
		Role:    llm.RoleAssistant,
		Content: "Placeholder request (not sent):\n" + string(payload),
	}
}
