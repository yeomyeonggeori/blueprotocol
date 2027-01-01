package agentcontract

import (
	"context"

	"github.com/yeomyeonggeori/blueprotocol/toolcontract"
)

type IntakeAttachmentFact struct {
	Kind        string `json:"kind"`
	MimeType    string `json:"mimeType,omitempty"`
	FileName    string `json:"fileName,omitempty"`
	SizeBytes   int64  `json:"sizeBytes,omitempty"`
	Description string `json:"description,omitempty"`
}

func AttachmentFactsFromParts(parts []AgentPart) []IntakeAttachmentFact {
	facts := []IntakeAttachmentFact{}
	for _, part := range parts {
		switch part.Type {
		case AgentPartTypeImage:
			if part.Image == nil {
				continue
			}
			facts = append(facts, IntakeAttachmentFact{Kind: "image", MimeType: part.Image.MimeType, FileName: part.Image.Filename})
		case AgentPartTypeFile:
			if part.File == nil {
				continue
			}
			facts = append(facts, IntakeAttachmentFact{Kind: "file", MimeType: part.File.ContentType, FileName: part.File.Filename, SizeBytes: part.File.SizeBytes})
		}
	}
	return facts
}

const (
	IntakeQuestionWork               = "work"
	IntakeQuestionRelation           = "relation"
	IntakeQuestionTaskShape          = "taskShape"
	IntakeQuestionDeliverableKind    = "deliverableKind"
	IntakeQuestionPriorTaskReference = "priorTaskReference"
	IntakeQuestionResponseLanguage   = "responseLanguage"

	IntakeQuestionPrefixFormat = "format."
	IntakeQuestionPrefixTool   = "tool."
	IntakeQuestionPrefixSkill  = "skill."
	IntakeQuestionPrefixShelf  = "shelf."

	IntakeChoiceOptionNone = "none_of_these"
)

type ToolSelectionNeed struct {
	Need              string
	ToolSet           *toolcontract.ToolSet
	CallableToolNames []string
	AvailableSkills   []SkillInstruction
	CallObserver      LLMCallObserver
}

type ToolSelector interface {
	Equip(context.Context, ToolSelectionNeed) (EquippedTools, error)
}

type SelectedTool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type SelectedSkill struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type EquippedTools struct {
	SelectedTools   []SelectedTool  `json:"selectedTools"`
	SelectedSkills  []SelectedSkill `json:"selectedSkills"`
	UnexaminedCount int             `json:"unexaminedCount,omitempty"`
}
