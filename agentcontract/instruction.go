package agentcontract

import "context"

type InstructionSource struct {
	Path      string `json:"path"`
	SkillName string `json:"skillName,omitempty"`
	ByteSize  int    `json:"byteSize"`
	SHA256    string `json:"sha256,omitempty"`
	Missing   bool   `json:"missing,omitempty"`
}

type InstructionBundle struct {
	Prompt         string                   `json:"prompt"`
	SkillPrompt    string                   `json:"skillPrompt,omitempty"`
	Sources        []InstructionSource      `json:"sources"`
	Skills         []SkillInstruction       `json:"skills,omitempty"`
	SkillDecisions []SkillSelectionDecision `json:"skillDecisions,omitempty"`
}

type SkillInstruction struct {
	Name           string   `json:"name"`
	Description    string   `json:"description,omitempty"`
	WhenToUse      string   `json:"whenToUse,omitempty"`
	Category       string   `json:"category,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	TriggerHints   []string `json:"triggerHints,omitempty"`
	Prompt         string   `json:"prompt,omitempty"`
	ToolReferences []string `json:"toolReferences,omitempty"`
	Source         InstructionSource

	ReadPrompt func(context.Context) (string, error) `json:"-"`
}

func (skillInstruction SkillInstruction) WrittenOut(ctx context.Context) (SkillInstruction, error) {
	if skillInstruction.Prompt != "" || skillInstruction.ReadPrompt == nil {
		return skillInstruction, nil
	}
	prompt, errorValue := skillInstruction.ReadPrompt(ctx)
	skillInstruction.Prompt = prompt
	return skillInstruction, errorValue
}

type SkillSelectionDecision struct {
	Name                  string            `json:"name"`
	Status                string            `json:"status"`
	Reason                string            `json:"reason"`
	ProfileName           string            `json:"profileName,omitempty"`
	Score                 float64           `json:"score,omitempty"`
	MissingToolReferences []string          `json:"missingToolReferences,omitempty"`
	Source                InstructionSource `json:"source,omitempty"`
}
