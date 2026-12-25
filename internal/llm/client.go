package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// StreamFunc receives every decoded chunk as it arrives from the server.
// Returning an error from the callback aborts the stream and is reported
// by Stream itself.
type StreamFunc func(Chunk) error

// ChatClient is the seam the rest of lockness programs against: the UI
// knows only about streaming chat chunks, never about HTTP details. A
// mock implementation of this interface is all that is needed to test the
// TUI later.
type ChatClient interface {
	// Stream sends a chat request and delivers decoded chunks to onChunk.
	Stream(ctx context.Context, req ChatRequest, onChunk StreamFunc) error
}

// Client is a ChatClient for OpenAI-compatible servers.
type Client struct {
	// baseURL is the trimmed base URL of the OpenAI-compatible API.
	baseURL string
	// http is the HTTP client used for completion requests.
	http *http.Client
}

// Compile-time check that Client satisfies ChatClient.
var _ ChatClient = (*Client)(nil)

// NewClient returns a client talking to baseURL, which must be the base of
// an OpenAI-compatible API (e.g. http://127.0.0.1:11434/v1).
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		http:    &http.Client{},
	}
}

// Stream sends req and calls onChunk for every server-sent event until the
// completion finishes with [DONE] or the context is cancelled (Esc during a
// generation). The returned error wraps context.Canceled when aborted.
func (c *Client) Stream(ctx context.Context, req ChatRequest, onChunk StreamFunc) error {
	req.Stream = true

	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("encode request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return fmt.Errorf("connect to %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("%s returned %s: %s", c.baseURL, resp.Status, strings.TrimSpace(string(snippet)))
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}

		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			return nil
		}

		var chunk Chunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return fmt.Errorf("decode chunk: %w", err)
		}
		if err := onChunk(chunk); err != nil {
			return fmt.Errorf("chunk handler: %w", err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read stream: %w", err)
	}
	return nil
}
