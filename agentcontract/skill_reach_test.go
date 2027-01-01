package agentcontract

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/yeomyeonggeori/blueprotocol/toolcontract"
)

func TestASkillIsReachableWhenAnyOfItsToolsIs(t *testing.T) {
	toolSet := toolcontract.NewToolSet([]string{"bash"})
	if errorValue := toolSet.RegisterTool(toolcontract.ToolDefinition{Name: "bash", Visibility: toolcontract.ToolVisibilityModel, ResultContract: &toolcontract.ToolResultContract{Schema: json.RawMessage(`{"type":"object"}`)}}, func(context.Context, toolcontract.ToolInvocation) (toolcontract.ToolResult, error) {
		return toolcontract.ToolResult{}, nil
	}); errorValue != nil {
		t.Fatal(errorValue)
	}
	for _, testCase := range []struct {
		name           string
		toolReferences []string
		isReachable    bool
	}{
		{"names no tool", nil, true},
		{"has one of its tools", []string{"bash", "file_deliver"}, true},
		{"has none of its tools", []string{"message_send"}, false},
	} {
		if isReachable := (SkillInstruction{ToolReferences: testCase.toolReferences}).IsReachableWith(toolSet); isReachable != testCase.isReachable {
			t.Errorf("a skill that %s: reachable %v, want %v", testCase.name, isReachable, testCase.isReachable)
		}
	}
	if (SkillInstruction{ToolReferences: []string{"bash"}}).IsReachableWith(nil) {
		t.Error("with no tools at hand, a skill about tools is out of reach")
	}
}
