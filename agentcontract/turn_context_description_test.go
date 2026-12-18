package agentcontract

import (
	"strings"
	"testing"
)

func TestAGoalThatIsWhatYouAreAskedNowAddsNothing(t *testing.T) {
	instruction := "use the date command to find today, then sum this month's likes"
	described := ActiveGoalDescription(ActiveGoal{GoalID: "goal-1", OriginalInstruction: instruction}, instruction)

	if described != "" {
		t.Fatalf("the request already speaks once as the user, and a system-side copy or pointer only competes with it: %s", described)
	}
}

func TestAGoalFromAnEarlierMessageIsShownAsEarlier(t *testing.T) {
	instruction := "use the date command to find today, then sum this month's likes"
	described := ActiveGoalDescription(ActiveGoal{GoalID: "goal-1", OriginalInstruction: instruction}, "different follow-up message")

	if !strings.Contains(described, "use the date command") {
		t.Fatal("a goal from an earlier turn is not in the current message, and dropping it would lose the task")
	}
	if !strings.Contains(described, "An earlier request") || !strings.Contains(described, "what you are asked now") {
		t.Fatalf("an earlier request must read as earlier, behind what is asked now: %s", described)
	}
}

func TestPriorTaskReportsAreHypothesesAndCallsAreEvidence(t *testing.T) {
	description := PriorTaskDescription(PriorTaskContext{
		TaskRunID: "previous", Result: "Both tasks were not created.",
		RecordedAttempts: []PriorTaskAttempt{{ObservationID: "obs-001", Tool: "record_create"}},
	})
	for _, text := range []string{"recordedAttempts", "hypotheses", "original user messages", "current state", "obs-001"} {
		if !strings.Contains(description, text) {
			t.Fatalf("retry lost %q: %s", text, description)
		}
	}
}
