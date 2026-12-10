package openaicompatible

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/yeomyeonggeori/blueprotocol/model"
)

func recordedModelsOf(t *testing.T, endpoint Endpoint) any {
	t.Helper()
	recorded := map[string]any{}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		json.NewDecoder(request.Body).Decode(&recorded)
		writer.Write([]byte(oneToolCallAnswer))
	}))
	defer server.Close()
	endpoint.URL = server.URL
	provider, errorValue := endpoint.Provider()
	if errorValue != nil {
		t.Fatal(errorValue)
	}
	provider.GenerateChatCompletion(context.Background(), model.ChatCompletionRequest{
		Messages: []model.ChatCompletionMessage{{Role: "user", Content: "hello"}},
	})
	return recorded["models"]
}

func TestAnEndpointAsksForItsFallbackModelsInTheSameRequest(t *testing.T) {
	models := recordedModelsOf(t, Endpoint{ModelName: "example/first", FallbackModels: []string{"example/second", "example/third"}})

	listed, isList := models.([]any)
	if !isList || !slices.Equal(listed, []any{"example/first", "example/second", "example/third"}) {
		t.Fatalf("the endpoint must be offered the model first and its fallbacks after it, in order, got %v", models)
	}
}

func TestAnEndpointWithNoFallbackModelsNamesNoList(t *testing.T) {
	if models := recordedModelsOf(t, Endpoint{ModelName: "example/first"}); models != nil {
		t.Fatalf("a server that reads only model must not be sent a list it never asked for, got %v", models)
	}
}

func TestTheModelThatAnsweredIsTheOneRecorded(t *testing.T) {
	response, errorValue := decodeChatCompletion([]byte(`{"model":"example/second","choices":[{"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}]}`), "example/first")
	if errorValue != nil {
		t.Fatal(errorValue)
	}
	if response.ModelName != "example/second" {
		t.Fatalf("an answer a fallback model gave must be recorded as that model's, got %q", response.ModelName)
	}

	structured, errorValue := decodeCompletion([]byte(`{"model":"example/second","choices":[{"message":{"content":"{}"},"finish_reason":"stop"}]}`), "example/first")
	if errorValue != nil {
		t.Fatal(errorValue)
	}
	if structured.ModelName != "example/second" {
		t.Fatalf("a structured answer a fallback model gave must be recorded as that model's, got %q", structured.ModelName)
	}
}

func TestAnAnswerNamingNoModelIsRecordedAsTheOneAskedFor(t *testing.T) {
	response, errorValue := decodeChatCompletion([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}]}`), "example/first")
	if errorValue != nil {
		t.Fatal(errorValue)
	}
	if response.ModelName != "example/first" {
		t.Fatalf("expected the requested model when the answer names none, got %q", response.ModelName)
	}
}

func TestAProviderThatHandsFailuresBackAsksOnce(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requestCount++
		writer.Header().Set("Retry-After", "30")
		writer.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()
	provider := NewProvider(server.URL, "", "example/first")
	provider.retryBaseDelay = time.Millisecond
	provider.HandTransientFailuresBack()

	started := time.Now()
	_, errorValue := provider.GenerateChatCompletion(context.Background(), model.ChatCompletionRequest{})

	if errorValue == nil || requestCount != 1 {
		t.Fatalf("a caller with another endpoint to try must get the 429 at once, got %v after %d requests", errorValue, requestCount)
	}
	if time.Since(started) > 5*time.Second {
		t.Fatal("the Retry-After of an endpoint the caller is leaving must not be waited out")
	}
}

func TestAProviderThatHandsFailuresBackReturnsAnAbortedGenerationAtOnce(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requestCount++
		writer.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":""},"finish_reason":"error"}]}`))
	}))
	defer server.Close()
	provider := NewProvider(server.URL, "", "example/first")
	provider.retryBaseDelay = time.Millisecond
	provider.HandTransientFailuresBack()

	response, _ := provider.GenerateChatCompletion(context.Background(), model.ChatCompletionRequest{})

	if response.FinishReason != "error" || requestCount != 1 {
		t.Fatalf("expected the aborted generation back after one request, got %q after %d", response.FinishReason, requestCount)
	}
}
