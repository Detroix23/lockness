// Package llm speaks the OpenAI-compatible chat completion wire protocol.
//
// lockness only ever targets /v1/chat/completions with streaming enabled:
// it is the one format served natively by Ollama and shared by LM Studio,
// vLLM and llama.cpp servers, so a single hand-written client covers every
// backend the settings pane can point at.
package llm

// Role constants used in chat messages.
const (
	RoleSystem    = "system"
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

// Message is one entry of a chat conversation.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest is the payload sent to /v1/chat/completions. Streaming is
// always requested: lockness renders tokens as they arrive and measures
// them per second.
type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

// Delta is the incremental piece of an assistant message carried by a chunk.
type Delta struct {
	Content string `json:"content"`
}

// Choice is one completion alternative inside a chunk.
type Choice struct {
	Index        int     `json:"index"`
	Delta        Delta   `json:"delta"`
	FinishReason *string `json:"finish_reason"`
}

// Chunk is a single server-sent event of a streamed completion. The
// assistant's answer is the concatenation of every chunk's Delta.Content.
type Chunk struct {
	Choices []Choice `json:"choices"`
}

// FinishReason returns the finish reason of the first choice, if set.
func (c Chunk) FinishReason() (string, bool) {
	if len(c.Choices) == 0 || c.Choices[0].FinishReason == nil {
		return "", false
	}
	return *c.Choices[0].FinishReason, true
}
