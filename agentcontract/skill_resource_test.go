package agentcontract

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"
)

func overTheWire(t *testing.T, meta map[string]any) map[string]any {
	t.Helper()
	document, errorValue := json.Marshal(meta)
	if errorValue != nil {
		t.Fatal(errorValue)
	}
	received := map[string]any{}
	if errorValue := json.Unmarshal(document, &received); errorValue != nil {
		t.Fatal(errorValue)
	}
	return received
}

func TestASkillTravelsAsWhatItIsForAndNotWhatItSays(t *testing.T) {
	offered := SkillInstruction{
		Name:           "office:hwp",
		Description:    "한글 문서를 읽고 쓴다",
		Prompt:         "THE WHOLE TEXT OF THE SKILL",
		ToolReferences: []string{"bash"},
		Source:         InstructionSource{Path: "/plugins/office/skills/hwp/SKILL.md", SHA256: "abc"},
	}

	meta := overTheWire(t, SkillMeta(offered))
	received, isSkill := SkillOfMeta(meta)

	if !isSkill || received.Name != offered.Name || received.Description != offered.Description || received.Source != offered.Source || len(received.ToolReferences) != 1 {
		t.Fatalf("expected everything the choice is made from, got %+v", received)
	}
	if document, _ := json.Marshal(meta); strings.Contains(string(document), "THE WHOLE TEXT") || strings.Contains(string(document), "prompt") {
		t.Fatalf("thousands of skills cannot each send their whole text to be passed over, got %s", document)
	}
}

func TestAResourceThatIsNoSkillIsNotReadAsOne(t *testing.T) {
	for _, meta := range []map[string]any{nil, {"other": "value"}, {SkillMetaKey: "weather"}, {SkillMetaKey: map[string]any{}}} {
		if skill, isSkill := SkillOfMeta(meta); isSkill {
			t.Errorf("expected %v to be no skill, got %+v", meta, skill)
		}
	}
}

func TestEverySkillNameMakesAnAddressOfItsOwn(t *testing.T) {
	addresses := map[string]bool{}
	for _, skillName := range []string{"weather", "learned/follow ups", "learned%2Ffollow ups", "office:hwp", "회의록", "a?b", "a#b"} {
		address := SkillResourceURI(skillName)
		parsed, errorValue := url.Parse(address)
		if errorValue != nil || parsed.Path != "/"+skillName {
			t.Errorf("expected %q to be read back from its address %q: %v", skillName, address, errorValue)
		}
		addresses[address] = true
	}
	if len(addresses) != 7 {
		t.Fatalf("expected no two skills at one address, got %v", addresses)
	}
}

func TestASkillIsReadOnlyWhenItIsWrittenOut(t *testing.T) {
	readCount := 0
	listed := SkillInstruction{Name: "weather", ReadPrompt: func(context.Context) (string, error) {
		readCount++
		return "Look outside.", nil
	}}

	written, errorValue := listed.WrittenOut(t.Context())
	if errorValue != nil || written.Prompt != "Look outside." || listed.Prompt != "" {
		t.Fatalf("expected the text read for the one written out, got %+v, %v", written, errorValue)
	}
	if _, errorValue := written.WrittenOut(t.Context()); errorValue != nil || readCount != 1 {
		t.Fatalf("expected a text in hand not to be read again, read %d times, %v", readCount, errorValue)
	}
}

func TestATextThatCannotBeReadIsAnErrorAndNotAnEmptySkill(t *testing.T) {
	unreadable := errors.New("the host went away")
	_, errorValue := SkillInstruction{Name: "weather", ReadPrompt: func(context.Context) (string, error) { return "", unreadable }}.WrittenOut(t.Context())
	if !errors.Is(errorValue, unreadable) {
		t.Fatalf("expected the cause, got %v", errorValue)
	}
}
