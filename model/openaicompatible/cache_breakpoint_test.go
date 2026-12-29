package openaicompatible

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/yeomyeonggeori/blueprotocol/model"
)

func encodedMessages(t *testing.T, modelName string, messages []model.ChatCompletionMessage) []string {
	t.Helper()
	provider := NewProvider("https://example.test/v1", "key", modelName)
	chat, isChat := provider.chatCompletionRequest(model.ChatCompletionRequest{Messages: messages})["messages"].([]map[string]any)
	if !isChat {
		t.Fatal("the request carries no messages")
	}
	encoded := []string{}
	for _, message := range chat {
		document, errorValue := json.Marshal(message)
		if errorValue != nil {
			t.Fatal(errorValue)
		}
		encoded = append(encoded, string(document))
	}
	return encoded
}

func conversationWithAChangingEnd() []model.ChatCompletionMessage {
	return []model.ChatCompletionMessage{
		{Role: "user", Content: "look at the room"},
		{Role: "tool", ToolCallID: "call-1", Content: "a white room", EndsReusablePrefix: true},
		{Role: "user", Content: "step 2 of 9"},
	}
}

func TestTheReusablePrefixEndsInACacheBreakpoint(t *testing.T) {
	encoded := encodedMessages(t, "openai/gpt-6.3-astra", conversationWithAChangingEnd())

	for index, message := range encoded {
		if strings.Contains(message, "prompt_cache_breakpoint") != (index == 1) {
			t.Fatalf("only the message that ends the reusable prefix may carry the breakpoint, got %d: %s", index, message)
		}
	}
	if !strings.Contains(encoded[1], "a white room") {
		t.Fatalf("the marked message lost its text: %s", encoded[1])
	}
}

func TestOnlyTheLatestBreakpointsARequestCanReadAreSent(t *testing.T) {
	messages := []model.ChatCompletionMessage{}
	for range mostCacheBreakpoints + 5 {
		messages = append(messages, model.ChatCompletionMessage{Role: "tool", Content: "a white room", EndsReusablePrefix: true})
	}

	for index, message := range encodedMessages(t, "openai/gpt-6.3-astra", messages) {
		if strings.Contains(message, "prompt_cache_breakpoint") != (index >= 5) {
			t.Fatalf("expected the latest %d messages to carry a breakpoint, got %d: %s", mostCacheBreakpoints, index, message)
		}
	}
}

func TestAModelWithoutBreakpointsKeepsThePlainTextShape(t *testing.T) {
	for _, modelName := range []string{"meta/muse-ember-1.1", "openai/gpt-5-mini", "openai/gpt-5.5", "openai/gpt-oss-120b"} {
		for _, message := range encodedMessages(t, modelName, conversationWithAChangingEnd()) {
			if strings.Contains(message, "prompt_cache_breakpoint") || strings.Contains(message, `"type":"text"`) {
				t.Fatalf("%s takes no breakpoint and was sent another shape: %s", modelName, message)
			}
		}
	}
}

func TestAMarkedMessageKeepsItsImage(t *testing.T) {
	encoded := encodedMessages(t, "openai/gpt-6.3-astra", []model.ChatCompletionMessage{{
		Role:               "user",
		Content:            "the picture",
		Parts:              []model.MessagePart{{Type: "image", MimeType: "image/png", DataBase64: "aGVsbG8="}},
		EndsReusablePrefix: true,
	}})

	if !strings.Contains(encoded[0], "aGVsbG8=") || !strings.Contains(encoded[0], "prompt_cache_breakpoint") {
		t.Fatalf("expected the image and the breakpoint, got %s", encoded[0])
	}
}
