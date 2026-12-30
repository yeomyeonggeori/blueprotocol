package model

import (
	"encoding/json"
	"strings"
)

const (
	CallToolName                  = "call"
	toolsCalledThroughCallHeading = "Tools you call with call"
	toolsNotCallableHeading       = "Listed above but not callable now: "
)

type ToolCalledThroughCall struct {
	Name        string
	Description string
	InputSchema string
}

func CallTool(parameters json.RawMessage) ChatCompletionTool {
	return ChatCompletionTool{Type: "function", Function: ChatCompletionFunction{
		Name:        CallToolName,
		Description: "Call a tool listed under \"" + toolsCalledThroughCallHeading + "\". The runtime's own tools are called directly by name.",
		Parameters:  parameters,
	}}
}

func CallToolParameters() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"tool":  map[string]any{"type": "string", "description": "The exact name of a tool listed under \"" + toolsCalledThroughCallHeading + "\"."},
			"input": map[string]any{"type": "object", "description": "The tool's input, written to the input schema listed with it."},
		},
		"required": []string{"tool", "input"},
	}
}

func ToolsCalledThroughCallText(tools []ToolCalledThroughCall) string {
	entries := make([]string, 0, len(tools))
	for _, tool := range tools {
		entries = append(entries, "- "+tool.Name+": "+strings.TrimSpace(tool.Description)+"\n  input schema: "+tool.InputSchema)
	}
	if len(entries) == 0 {
		return ""
	}
	return toolsCalledThroughCallHeading + " (name the tool in call's tool and write its input to the schema):\n" + strings.Join(entries, "\n")
}

func ToolsNotCallableText(toolNames []string) string {
	if len(toolNames) == 0 {
		return ""
	}
	return toolsNotCallableHeading + strings.Join(toolNames, ", ")
}

func ToolNamesListedForCall(messages []ChatCompletionMessage) []string {
	toolNames := []string{}
	for _, message := range messages {
		if _, listing, isListed := strings.Cut(message.Content, toolsCalledThroughCallHeading); isListed {
			toolNames = append(toolNames, namesNotIn(listedToolNamesOf(listing), toolNames)...)
		}
		toolNames = namesNotIn(toolNames, toolNamesNotCallableIn(message.Content))
	}
	return toolNames
}

func toolNamesNotCallableIn(content string) []string {
	for _, line := range strings.Split(content, "\n") {
		if toolNames, isStated := strings.CutPrefix(line, toolsNotCallableHeading); isStated {
			return strings.Split(toolNames, ", ")
		}
	}
	return nil
}

func namesNotIn(toolNames []string, excludedNames []string) []string {
	remaining := []string{}
	for _, toolName := range toolNames {
		if !containsName(excludedNames, toolName) {
			remaining = append(remaining, toolName)
		}
	}
	return remaining
}

func listedToolNamesOf(listing string) []string {
	toolNames := []string{}
	for _, line := range strings.Split(listing, "\n") {
		entry, isEntry := strings.CutPrefix(line, "- ")
		toolName, _, hasDescription := strings.Cut(entry, ": ")
		if isEntry && hasDescription {
			toolNames = append(toolNames, toolName)
		}
	}
	return toolNames
}

func CallArguments(toolName string, input json.RawMessage) string {
	encodedName, _ := json.Marshal(toolName)
	if len(input) == 0 {
		input = json.RawMessage("{}")
	}
	arguments, _ := json.Marshal(map[string]json.RawMessage{"tool": encodedName, "input": input})
	return string(arguments)
}

func CalledTool(arguments map[string]json.RawMessage) (string, json.RawMessage, bool) {
	var toolName string
	if json.Unmarshal(arguments["tool"], &toolName) != nil || strings.TrimSpace(toolName) == "" {
		return "", nil, false
	}
	input, isObject := calledToolInput(arguments["input"])
	return strings.TrimSpace(toolName), input, isObject
}

func calledToolInput(rawInput json.RawMessage) (json.RawMessage, bool) {
	var encodedObject string
	if json.Unmarshal(rawInput, &encodedObject) == nil {
		rawInput = json.RawMessage(encodedObject)
	}
	var inputDocument map[string]json.RawMessage
	if json.Unmarshal(rawInput, &inputDocument) != nil || inputDocument == nil {
		return nil, false
	}
	compactInput, errorValue := json.Marshal(inputDocument)
	return compactInput, errorValue == nil
}

func ModelCallReaching(request ChatCompletionRequest, toolName string, input json.RawMessage) (ChatCompletionToolCallFunction, bool) {
	if requestOffersTool(request, toolName) {
		if len(input) == 0 {
			input = json.RawMessage("{}")
		}
		return ChatCompletionToolCallFunction{Name: toolName, Arguments: string(input)}, true
	}
	if requestOffersTool(request, CallToolName) && containsName(ToolNamesListedForCall(request.Messages), toolName) {
		return ChatCompletionToolCallFunction{Name: CallToolName, Arguments: CallArguments(toolName, input)}, true
	}
	return ChatCompletionToolCallFunction{}, false
}

func requestOffersTool(request ChatCompletionRequest, toolName string) bool {
	for _, tool := range request.Tools {
		if tool.Function.Name == toolName {
			return true
		}
	}
	return false
}

func containsName(names []string, name string) bool {
	for _, candidate := range names {
		if candidate == name {
			return true
		}
	}
	return false
}
