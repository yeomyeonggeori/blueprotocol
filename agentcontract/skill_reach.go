package agentcontract

import "github.com/yeomyeonggeori/blueprotocol/toolcontract"

func (skillInstruction SkillInstruction) IsReachableWith(toolSet *toolcontract.ToolSet) bool {
	toolNames := decidingToolNames(skillInstruction.ToolReferences, toolSet)
	if len(toolNames) == 0 {
		return true
	}
	for _, toolName := range toolNames {
		if toolSet != nil && (toolSet.IsAllowed(toolName) || toolSet.CanExpose(toolName)) {
			return true
		}
	}
	return false
}

func decidingToolNames(toolReferences []string, toolSet *toolcontract.ToolSet) []string {
	if toolSet == nil {
		return toolReferences
	}
	registeredToolNames := []string{}
	for _, toolReference := range toolReferences {
		if !toolSet.IsBuiltInTool(toolReference) && toolSet.IsRegistered(toolReference) {
			registeredToolNames = append(registeredToolNames, toolReference)
		}
	}
	if len(registeredToolNames) == 0 {
		return toolReferences
	}
	return registeredToolNames
}
