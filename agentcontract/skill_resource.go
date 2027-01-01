package agentcontract

import (
	"encoding/json"
	"net/url"
)

const SkillMetaKey = "blueprotocol/skill"

const skillResourceURIPrefix = "skill:///"

func SkillResourceURI(skillName string) string {
	return skillResourceURIPrefix + url.PathEscape(skillName)
}

func SkillMeta(skillInstruction SkillInstruction) map[string]any {
	skillInstruction.Prompt = ""
	return map[string]any{SkillMetaKey: skillInstruction}
}

func SkillOfMeta(meta map[string]any) (SkillInstruction, bool) {
	value, isPresent := meta[SkillMetaKey]
	if !isPresent {
		return SkillInstruction{}, false
	}
	encoded, errorValue := json.Marshal(value)
	if errorValue != nil {
		return SkillInstruction{}, false
	}
	skillInstruction := SkillInstruction{}
	return skillInstruction, json.Unmarshal(encoded, &skillInstruction) == nil && skillInstruction.Name != ""
}
