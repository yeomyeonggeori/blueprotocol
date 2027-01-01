package agentcontract

import (
	"fmt"
	"strings"

	"github.com/yeomyeonggeori/blueprotocol/toolcontract"
)

func (equipped EquippedTools) Summary() string {
	lines := []string{}
	if len(equipped.SelectedTools) > 0 {
		lines = append(lines, "Callable from your next step:")
		for _, selectedTool := range equipped.SelectedTools {
			lines = append(lines, summaryLine(selectedTool.Name, selectedTool.Description))
		}
	}
	if len(equipped.SelectedSkills) > 0 {
		lines = append(lines, "Skills that guide this:")
		for _, selectedSkill := range equipped.SelectedSkills {
			lines = append(lines, summaryLine(selectedSkill.Name, selectedSkill.Description))
		}
	}
	if len(lines) == 0 {
		lines = append(lines, "No tool or skill in the catalog matches that need.")
	}
	if equipped.UnexaminedCount > 0 {
		lines = append(lines, fmt.Sprintf("%d more in the catalog could not be looked at this time, because asking about them failed. If what you need is not above, call %s again.", equipped.UnexaminedCount, toolcontract.EquipToolName))
	}
	return strings.Join(lines, "\n")
}

func summaryLine(name string, description string) string {
	if trimmedDescription := strings.TrimSpace(description); trimmedDescription != "" {
		return "- " + name + " — " + trimmedDescription
	}
	return "- " + name
}
