package model

import (
	"encoding/json"
	"testing"
)

func TestAToolListedForCallIsReachedThroughCallAndAnOfferedToolByName(t *testing.T) {
	listing := ToolsCalledThroughCallText([]ToolCalledThroughCall{{Name: "task_add", Description: "Add a task.", InputSchema: `{"type":"object"}`}})
	request := ChatCompletionRequest{
		Tools:    []ChatCompletionTool{{Type: "function", Function: ChatCompletionFunction{Name: "bash"}}, CallTool(nil)},
		Messages: []ChatCompletionMessage{{Role: "user", Content: "<runtime kind=\"state\">\n" + listing + "\n</runtime>"}},
	}

	byName, reachesByName := ModelCallReaching(request, "bash", json.RawMessage(`{"command":"ls"}`))
	throughCall, reachesThroughCall := ModelCallReaching(request, "task_add", json.RawMessage(`{"title":"plan"}`))
	_, reachesUnlisted := ModelCallReaching(request, "message_send", nil)

	if !reachesByName || byName.Name != "bash" || byName.Arguments != `{"command":"ls"}` {
		t.Fatalf("expected bash called by name, got %+v", byName)
	}
	if !reachesThroughCall || throughCall.Name != CallToolName || throughCall.Arguments != `{"input":{"title":"plan"},"tool":"task_add"}` {
		t.Fatalf("expected task_add called through call, got %+v", throughCall)
	}
	if reachesUnlisted {
		t.Fatal("a tool neither offered nor listed cannot be reached")
	}
}

func TestTheArgumentsOfACallReadBackAsTheToolAndItsInput(t *testing.T) {
	for name, arguments := range map[string]string{
		"an object input":       CallArguments("task_add", json.RawMessage(`{"title":"plan"}`)),
		"an input sent as text": `{"tool":"task_add","input":"{\"title\":\"plan\"}"}`,
	} {
		var document map[string]json.RawMessage
		if errorValue := json.Unmarshal([]byte(arguments), &document); errorValue != nil {
			t.Fatal(errorValue)
		}
		toolName, input, isReadable := CalledTool(document)
		if !isReadable || toolName != "task_add" || string(input) != `{"title":"plan"}` {
			t.Fatalf("%s: got %q %s %t", name, toolName, input, isReadable)
		}
	}
	if _, _, isReadable := CalledTool(map[string]json.RawMessage{"tool": json.RawMessage(`"task_add"`), "input": json.RawMessage(`[1]`)}); isReadable {
		t.Fatal("an input that is not an object cannot be a tool's input")
	}
}
