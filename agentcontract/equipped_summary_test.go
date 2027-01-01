package agentcontract

import (
	"strings"
	"testing"
)

func TestWhatEquipFoundIsSaidInOneLineEach(t *testing.T) {
	summary := EquippedTools{
		SelectedTools:  []SelectedTool{{Name: "event_list", Description: "Lists events"}, {Name: "event_add"}},
		SelectedSkills: []SelectedSkill{{Name: "calendar", Description: "Guides calendar work"}},
	}.Summary()

	if expected := "Callable from your next step:\n- event_list — Lists events\n- event_add\nSkills that guide this:\n- calendar — Guides calendar work"; summary != expected {
		t.Fatalf("expected %q, got %q", expected, summary)
	}
}

func TestFindingNothingIsSaid(t *testing.T) {
	if summary := (EquippedTools{}).Summary(); summary != "No tool or skill in the catalog matches that need." {
		t.Fatalf("got %q", summary)
	}
}

func TestWhatCouldNotBeLookedAtIsSaidBesideWhatWasFound(t *testing.T) {
	summary := EquippedTools{SelectedTools: []SelectedTool{{Name: "event_list"}}, UnexaminedCount: 1200}.Summary()

	if !strings.Contains(summary, "- event_list") || !strings.Contains(summary, "1200 more in the catalog could not be looked at") {
		t.Fatalf("a partial look that reads as a whole one hides what it missed, got %q", summary)
	}
}
