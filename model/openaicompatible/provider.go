package openaicompatible

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strings"
	"time"

	"github.com/yeomyeonggeori/blueprotocol/model"
	"github.com/yeomyeonggeori/blueprotocol/model/transientretry"
)

type Provider struct {
	endpointURL     string
	apiKey          string
	modelName       string
	fallbackModels  []string
	providerOrder   []string
	providerSort    string
	reasoningEffort string
	httpClient      *http.Client
	retryBaseDelay  time.Duration
	retries         int
	attribution     Attribution
}

func NewProvider(endpointURL string, apiKey string, modelName string) *Provider {
	return &Provider{
		endpointURL:    strings.TrimSuffix(strings.TrimSpace(endpointURL), "/"),
		apiKey:         strings.TrimSpace(apiKey),
		modelName:      strings.TrimSpace(modelName),
		httpClient:     http.DefaultClient,
		retryBaseDelay: transientretry.BaseDelay,
		retries:        transientretry.Retries,
	}
}

// HandTransientFailuresBack returns a transient failure at once, for a caller
// that has another endpoint to send the call to.
func (provider *Provider) HandTransientFailuresBack() {
	provider.retries = 0
}

func (provider *Provider) WithAttribution(attribution Attribution) *Provider {
	provider.attribution = attribution
	return provider
}

func (provider *Provider) UseHTTPClient(httpClient *http.Client) {
	provider.httpClient = httpClient
}

func (provider *Provider) GenerateResponse(ctx context.Context, prompt string) (string, error) {
	response, errorValue := provider.complete(ctx, []model.Message{{Role: "user", Content: prompt}}, nil, model.GenerationOptions{})
	if errorValue != nil {
		return "", errorValue
	}
	return response.Content, nil
}

func (provider *Provider) GenerateStructuredResponse(ctx context.Context, request model.StructuredResponseRequest) (model.StructuredResponse, error) {
	return provider.complete(ctx, request.Messages, &request.StructuredOutputSchema, request.GenerationOptions)
}

func (provider *Provider) GenerateChatCompletion(ctx context.Context, request model.ChatCompletionRequest) (model.ChatCompletionResponse, error) {
	body, errorValue := json.Marshal(provider.chatCompletionRequest(request))
	if errorValue != nil {
		return model.ChatCompletionResponse{}, errorValue
	}
	for attempt := 0; ; attempt++ {
		responseBody, postError := provider.post(ctx, body)
		if postError != nil {
			return model.ChatCompletionResponse{}, postError
		}
		response, decodeError := decodeChatCompletion(responseBody, provider.modelName)
		if decodeError != nil {
			return model.ChatCompletionResponse{}, decodeError
		}
		if response.FinishReason != "error" || attempt >= provider.retries || ctx.Err() != nil {
			return response, nil
		}
		if transientretry.Wait(ctx, transientretry.Delay(provider.retryBaseDelay, attempt, 0)) != nil {
			return response, nil
		}
	}
}

func (provider *Provider) GenerateRecoveryChatCompletion(ctx context.Context, request model.ChatCompletionRequest) (model.ChatCompletionResponse, error) {
	return provider.GenerateChatCompletion(ctx, request)
}

func (provider *Provider) chatCompletionRequest(request model.ChatCompletionRequest) map[string]any {
	chatRequest := map[string]any{
		"model":    provider.modelName,
		"messages": chatCompletionMessages(provider.placeSystemMessages(request.Messages)),
	}
	provider.applyServingPreferences(chatRequest)
	if len(request.Tools) > 0 {
		chatRequest["tools"] = request.Tools
	}
	if len(request.ToolChoice) > 0 {
		chatRequest["tool_choice"] = json.RawMessage(request.ToolChoice)
	}
	chatRequest["parallel_tool_calls"] = request.ParallelToolCalls
	chatRequest["usage"] = map[string]any{"include": true}
	applyGenerationOptions(chatRequest, request.GenerationOptions)
	return chatRequest
}

// OpenRouter balances a request across providers by price unless the request
// names an order or a sort, lets a model reason at its default length unless
// the request names an effort, and answers with the first of a request's
// models that it can serve.
// https://openrouter.ai/docs/features/provider-routing
// https://openrouter.ai/docs/use-cases/reasoning-tokens
// https://openrouter.ai/docs/features/model-routing
func (provider *Provider) applyServingPreferences(request map[string]any) {
	if len(provider.fallbackModels) > 0 {
		request["models"] = append([]string{provider.modelName}, provider.fallbackModels...)
	}
	if routing := provider.providerRouting(); routing != nil {
		request["provider"] = routing
	}
	if provider.reasoningEffort != "" {
		request["reasoning"] = map[string]any{"effort": provider.reasoningEffort}
	}
}

func (provider *Provider) providerRouting() map[string]any {
	if provider.providerSort == "" && len(provider.providerOrder) == 0 {
		return nil
	}
	routing := map[string]any{"allow_fallbacks": true}
	if len(provider.providerOrder) > 0 {
		routing["order"] = append([]string{}, provider.providerOrder...)
	}
	if provider.providerSort != "" {
		routing["sort"] = provider.providerSort
	}
	return routing
}

func applyGenerationOptions(chatRequest map[string]any, generationOptions model.GenerationOptions) {
	if generationOptions.MaxTokens != nil {
		chatRequest["max_tokens"] = *generationOptions.MaxTokens
	}
	if generationOptions.Seed != nil {
		chatRequest["seed"] = *generationOptions.Seed
	}
	if generationOptions.Temperature != nil {
		chatRequest["temperature"] = *generationOptions.Temperature
	}
}

// Gemini's GenerateContentRequest.systemInstruction and the Anthropic Messages
// API's system parameter each hold one instruction apart from the turns, so
// OpenRouter folds every system message of a request into it.
var singleSystemInstructionModelFamilies = []string{"google/", "anthropic/"}

func keepsOneSystemInstruction(modelName string) bool {
	name := strings.TrimPrefix(modelName, "~")
	for _, family := range singleSystemInstructionModelFamilies {
		if strings.HasPrefix(name, family) {
			return true
		}
	}
	return false
}

func (provider *Provider) placeSystemMessages(messages []model.ChatCompletionMessage) []model.ChatCompletionMessage {
	if !keepsOneSystemInstruction(provider.modelName) {
		return messages
	}
	return turnLateSystemMessagesIntoUserTurns(messages)
}

func turnLateSystemMessagesIntoUserTurns(messages []model.ChatCompletionMessage) []model.ChatCompletionMessage {
	placed := make([]model.ChatCompletionMessage, 0, len(messages))
	hasConversationStarted := false
	for _, message := range messages {
		hasConversationStarted = hasConversationStarted || message.Role != "system"
		if hasConversationStarted && message.Role == "system" {
			message.Role = "user"
		}
		placed = append(placed, message)
	}
	return placed
}

func chatCompletionMessages(messages []model.ChatCompletionMessage) []map[string]any {
	chat := make([]map[string]any, 0, len(messages))
	for _, message := range messages {
		entry := map[string]any{"role": message.Role, "content": chatCompletionContent(message.Content, message.Parts)}
		if message.Role == "assistant" && message.Reasoning != "" {
			entry[reasoningFieldName(message.ReasoningField)] = message.Reasoning
		}
		if message.ToolCallID != "" {
			entry["tool_call_id"] = message.ToolCallID
		}
		if len(message.ToolCalls) > 0 {
			entry["tool_calls"] = message.ToolCalls
		}
		chat = append(chat, entry)
	}
	return chat
}

func reasoningFieldName(fieldName string) string {
	switch fieldName {
	case "reasoning", "reasoning_content":
		return fieldName
	default:
		return "reasoning_content"
	}
}

type reportedUsage struct {
	PromptTokens        int64   `json:"prompt_tokens"`
	CompletionTokens    int64   `json:"completion_tokens"`
	TotalTokens         int64   `json:"total_tokens"`
	Cost                float64 `json:"cost"`
	PromptTokensDetails struct {
		CachedTokens int64 `json:"cached_tokens"`
	} `json:"prompt_tokens_details"`
	CompletionTokensDetails struct {
		ReasoningTokens int64 `json:"reasoning_tokens"`
	} `json:"completion_tokens_details"`
}

func (usage reportedUsage) measured() model.Usage {
	return model.Usage{
		PromptTokens:       usage.PromptTokens,
		CompletionTokens:   usage.CompletionTokens,
		TotalTokens:        usage.TotalTokens,
		CostUSD:            usage.Cost,
		CachedPromptTokens: usage.PromptTokensDetails.CachedTokens,
		ReasoningTokens:    usage.CompletionTokensDetails.ReasoningTokens,
	}
}

func answeringModel(reportedModel string, requestedModel string) string {
	if strings.TrimSpace(reportedModel) == "" {
		return requestedModel
	}
	return reportedModel
}

func decodeChatCompletion(responseBody []byte, modelName string) (model.ChatCompletionResponse, error) {
	var decoded struct {
		Provider string `json:"provider"`
		Model    string `json:"model"`
		Choices  []struct {
			Message struct {
				Role             string     `json:"role"`
				Content          string     `json:"content"`
				Reasoning        string     `json:"reasoning"`
				ReasoningContent string     `json:"reasoning_content"`
				ToolCalls        []toolCall `json:"tool_calls"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage reportedUsage `json:"usage"`
	}
	if errorValue := json.Unmarshal(responseBody, &decoded); errorValue != nil {
		return model.ChatCompletionResponse{}, errorValue
	}
	if len(decoded.Choices) == 0 {
		return model.ChatCompletionResponse{}, errors.New("model endpoint returned no choices")
	}
	reasoning, reasoningField := decoded.Choices[0].Message.ReasoningContent, "reasoning_content"
	if reasoning == "" {
		reasoning, reasoningField = decoded.Choices[0].Message.Reasoning, "reasoning"
	}
	if reasoning == "" {
		reasoningField = ""
	}
	finishReason := decoded.Choices[0].FinishReason
	if finishReason == "" && len(decoded.Choices[0].Message.ToolCalls) > 0 {
		finishReason = "tool_calls"
	}
	return model.ChatCompletionResponse{
		Transport:        "http",
		ProviderName:     "openai-compatible",
		UpstreamProvider: decoded.Provider,
		ModelName:        answeringModel(decoded.Model, modelName),
		FinishReason:     finishReason,
		Message: model.ChatCompletionMessage{
			Role:           decoded.Choices[0].Message.Role,
			Content:        decoded.Choices[0].Message.Content,
			Reasoning:      reasoning,
			ReasoningField: reasoningField,
			ToolCalls:      chatCompletionToolCalls(decoded.Choices[0].Message.ToolCalls),
		},
		Usage: decoded.Usage.measured(),
	}, nil
}

func (provider *Provider) complete(ctx context.Context, messages []model.Message, schema *model.StructuredOutputSchema, generationOptions model.GenerationOptions) (model.StructuredResponse, error) {
	request := provider.completionRequest(messages, generationOptions)
	schemaDocument, hasSchema := schemaDocumentOf(schema)
	if !hasSchema {
		return provider.completeAs(ctx, request)
	}
	response, forcedError := provider.completeAs(ctx, withForcedTool(request, schema.Name, schemaDocument))
	if !refusedTheRequestShape(forcedError) {
		return response, forcedError
	}
	response, errorValue := provider.completeAs(ctx, withResponseFormat(request, schema, schemaDocument))
	response.UsedFallback = true
	response.FallbackReason = "the endpoint refused the forced tool call, so the schema was sent as response_format"
	if errorValue != nil {
		return response, errors.Join(forcedError, errorValue)
	}
	return response, nil
}

func (provider *Provider) completeAs(ctx context.Context, request map[string]any) (model.StructuredResponse, error) {
	body, errorValue := json.Marshal(request)
	if errorValue != nil {
		return model.StructuredResponse{}, errorValue
	}
	responseBody, errorValue := provider.post(ctx, body)
	if errorValue != nil {
		return model.StructuredResponse{}, errorValue
	}
	return decodeCompletion(responseBody, provider.modelName)
}

// Routes behind one OpenRouter model differ on tool_choice: for meta/muse-ember the Meta route
// answers a named function choice with 400 "only auto is supported", while every route serves
// response_format. https://openrouter.ai/docs/features/structured-outputs
func refusedTheRequestShape(errorValue error) bool {
	var endpointError model.EndpointError
	return errors.As(errorValue, &endpointError) && endpointError.StatusCode == http.StatusBadRequest
}

func (provider *Provider) post(ctx context.Context, body []byte) ([]byte, error) {
	return transientretry.Do(ctx, provider.retries, provider.retryBaseDelay, func() ([]byte, transientretry.Outcome, error) {
		return provider.postOnce(ctx, body)
	})
}

func (provider *Provider) postOnce(ctx context.Context, body []byte) ([]byte, transientretry.Outcome, error) {
	httpRequest, errorValue := http.NewRequestWithContext(ctx, http.MethodPost, provider.endpointURL+"/chat/completions", bytes.NewReader(body))
	if errorValue != nil {
		return nil, transientretry.Outcome{}, errorValue
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	provider.attribution.apply(httpRequest)
	if provider.apiKey != "" {
		httpRequest.Header.Set("Authorization", "Bearer "+provider.apiKey)
	}

	httpResponse, errorValue := provider.httpClient.Do(httpRequest)
	if errorValue != nil {
		return nil, transientretry.TransportOutcome(ctx), model.UnreachedEndpointError(ctx, errorValue)
	}
	defer httpResponse.Body.Close()

	responseBody, errorValue := io.ReadAll(httpResponse.Body)
	if errorValue != nil {
		return nil, transientretry.TransportOutcome(ctx), model.UnreachedEndpointError(ctx, errorValue)
	}
	if httpResponse.StatusCode != http.StatusOK {
		return nil, transientretry.StatusOutcome(httpResponse), model.AnsweredEndpointError(
			httpResponse.StatusCode,
			responseBody,
			fmt.Errorf("model endpoint returned %d: %s", httpResponse.StatusCode, truncated(string(responseBody))),
		)
	}
	model.RecordWireExchange(ctx, model.WireExchange{Endpoint: httpRequest.URL.String(), Request: string(body), Response: string(responseBody)})
	return responseBody, transientretry.Outcome{}, nil
}

func (provider *Provider) completionRequest(messages []model.Message, generationOptions model.GenerationOptions) map[string]any {
	request := map[string]any{
		"model":    provider.modelName,
		"messages": chatMessages(messages),
	}
	provider.applyServingPreferences(request)
	applyGenerationOptions(request, generationOptions)
	return request
}

func schemaDocumentOf(schema *model.StructuredOutputSchema) (any, bool) {
	if schema == nil || strings.TrimSpace(schema.Document) == "" {
		return nil, false
	}
	var schemaDocument any
	if json.Unmarshal([]byte(schema.Document), &schemaDocument) != nil {
		return nil, false
	}
	return schemaDocument, true
}

func withForcedTool(request map[string]any, name string, schemaDocument any) map[string]any {
	forced := maps.Clone(request)
	forced["tools"] = []map[string]any{{
		"type":     "function",
		"function": map[string]any{"name": name, "parameters": schemaDocument},
	}}
	forced["tool_choice"] = map[string]any{"type": "function", "function": map[string]any{"name": name}}
	forced["usage"] = map[string]any{"include": true}
	return forced
}

func withResponseFormat(request map[string]any, schema *model.StructuredOutputSchema, schemaDocument any) map[string]any {
	formatted := maps.Clone(request)
	formatted["response_format"] = map[string]any{
		"type":        "json_schema",
		"json_schema": map[string]any{"name": schema.Name, "strict": schema.IsStrictlyEnforced, "schema": schemaDocument},
	}
	formatted["usage"] = map[string]any{"include": true}
	return formatted
}

func chatMessages(messages []model.Message) []map[string]string {
	chat := make([]map[string]string, 0, len(messages))
	for _, message := range messages {
		chat = append(chat, map[string]string{"role": message.Role, "content": messageText(message.Content, message.Parts)})
	}
	return chat
}

func chatCompletionContent(content string, parts []model.MessagePart) any {
	if !partsCarryAnImage(parts) {
		return messageText(content, parts)
	}
	contentParts := []map[string]any{}
	if text := strings.TrimSpace(content); text != "" {
		contentParts = append(contentParts, map[string]any{"type": "text", "text": text})
	}
	for _, part := range parts {
		if isImagePart(part) {
			contentParts = append(contentParts, map[string]any{
				"type":      "image_url",
				"image_url": map[string]any{"url": "data:" + part.MimeType + ";base64," + part.DataBase64},
			})
			continue
		}
		if text := strings.TrimSpace(part.Text); text != "" {
			contentParts = append(contentParts, map[string]any{"type": "text", "text": text})
		}
	}
	return contentParts
}

func partsCarryAnImage(parts []model.MessagePart) bool {
	for _, part := range parts {
		if isImagePart(part) {
			return true
		}
	}
	return false
}

func isImagePart(part model.MessagePart) bool {
	return strings.HasPrefix(strings.TrimSpace(part.MimeType), "image/") && strings.TrimSpace(part.DataBase64) != ""
}

func messageText(content string, parts []model.MessagePart) string {
	for _, part := range parts {
		content += part.Text
	}
	return content
}

func decodeCompletion(responseBody []byte, modelName string) (model.StructuredResponse, error) {
	var decoded struct {
		Provider string `json:"provider"`
		Model    string `json:"model"`
		Choices  []struct {
			Message struct {
				Content   string     `json:"content"`
				ToolCalls []toolCall `json:"tool_calls"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage reportedUsage `json:"usage"`
	}
	if errorValue := json.Unmarshal(responseBody, &decoded); errorValue != nil {
		return model.StructuredResponse{}, errorValue
	}
	if len(decoded.Choices) == 0 {
		return model.StructuredResponse{}, errors.New("model endpoint returned no choices")
	}
	choice := decoded.Choices[0]
	response := model.StructuredResponse{
		Transport:        "http",
		ProviderName:     "openai-compatible",
		UpstreamProvider: decoded.Provider,
		ModelName:        answeringModel(decoded.Model, modelName),
		FinishReason:     choice.FinishReason,
		Usage:            decoded.Usage.measured(),
	}
	if choice.FinishReason == string(model.StructuredOutputDiagnosticFinishLength) {
		return response, completionTruncatedError{}
	}
	arguments, hasToolCall := firstToolCallArguments(choice.Message.ToolCalls)
	if hasToolCall {
		response.Content = arguments
		return response, nil
	}
	if answer, isObject := jsonObjectContent(choice.Message.Content); isObject {
		response.Content = answer
		return response, nil
	}
	return response, proseInsteadOfSchemaError{finishReason: choice.FinishReason, content: choice.Message.Content}
}

func jsonObjectContent(content string) (string, bool) {
	trimmed := strings.TrimSpace(content)
	var object map[string]json.RawMessage
	if json.Unmarshal([]byte(trimmed), &object) != nil || object == nil {
		return "", false
	}
	return trimmed, true
}

type proseInsteadOfSchemaError struct {
	finishReason string
	content      string
}

func (errorValue proseInsteadOfSchemaError) Error() string {
	return "model answered " + errorValue.finishReason + " with prose instead of calling the schema it was given: " + truncated(errorValue.content)
}

func (errorValue proseInsteadOfSchemaError) StructuredOutputCorrection() (model.StructuredOutputCorrection, bool) {
	return model.StructuredOutputCorrection{Code: "provider_response_invalid", Diagnostic: errorValue.diagnostic()}, true
}

func (errorValue proseInsteadOfSchemaError) StructuredOutputDiagnostic() (model.StructuredOutputDiagnostic, bool) {
	return errorValue.diagnostic(), true
}

func (errorValue proseInsteadOfSchemaError) diagnostic() model.StructuredOutputDiagnostic {
	return model.StructuredOutputDiagnostic{Category: model.StructuredOutputDiagnosticToolCallContract}
}

type completionTruncatedError struct{}

func (completionTruncatedError) Error() string {
	return "model response ended because the completion length limit was reached"
}

func (completionTruncatedError) StructuredOutputCorrection() (model.StructuredOutputCorrection, bool) {
	return model.StructuredOutputCorrection{
		Code: "provider_response_invalid",
		Diagnostic: model.StructuredOutputDiagnostic{
			Category:     model.StructuredOutputDiagnosticFinishReason,
			FinishReason: model.StructuredOutputDiagnosticFinishLength,
		},
	}, true
}

func (completionTruncatedError) StructuredOutputDiagnostic() (model.StructuredOutputDiagnostic, bool) {
	return model.StructuredOutputDiagnostic{
		Category:     model.StructuredOutputDiagnosticFinishReason,
		FinishReason: model.StructuredOutputDiagnosticFinishLength,
	}, true
}

type toolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func chatCompletionToolCalls(toolCalls []toolCall) []model.ChatCompletionToolCall {
	calls := make([]model.ChatCompletionToolCall, 0, len(toolCalls))
	for _, toolCall := range toolCalls {
		calls = append(calls, model.ChatCompletionToolCall{
			ID:   toolCall.ID,
			Type: toolCall.Type,
			Function: model.ChatCompletionToolCallFunction{
				Name:      toolCall.Function.Name,
				Arguments: toolCall.Function.Arguments,
			},
		})
	}
	return calls
}

func firstToolCallArguments(toolCalls []toolCall) (string, bool) {
	for _, toolCall := range toolCalls {
		if arguments := strings.TrimSpace(toolCall.Function.Arguments); arguments != "" {
			return arguments, true
		}
	}
	return "", false
}

func truncated(text string) string {
	const limit = 300
	if len(text) <= limit {
		return text
	}
	return strings.ToValidUTF8(text[:limit], "") + "…"
}

func (provider *Provider) ContextWindowTokens(ctx context.Context) int {
	httpRequest, errorValue := http.NewRequestWithContext(ctx, http.MethodGet, provider.endpointURL+"/models", nil)
	if errorValue != nil {
		return 0
	}
	provider.attribution.apply(httpRequest)
	if provider.apiKey != "" {
		httpRequest.Header.Set("Authorization", "Bearer "+provider.apiKey)
	}
	httpResponse, errorValue := provider.httpClient.Do(httpRequest)
	if errorValue != nil {
		return 0
	}
	defer httpResponse.Body.Close()
	responseBody, errorValue := io.ReadAll(httpResponse.Body)
	if errorValue != nil || httpResponse.StatusCode != http.StatusOK {
		return 0
	}
	var catalogue struct {
		Data []struct {
			ID            string `json:"id"`
			ContextLength int    `json:"context_length"`
		} `json:"data"`
	}
	if json.Unmarshal(responseBody, &catalogue) != nil {
		return 0
	}
	for _, entry := range catalogue.Data {
		if entry.ID == provider.modelName {
			return entry.ContextLength
		}
	}
	return 0
}
