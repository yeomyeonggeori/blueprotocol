package agentcontract

import (
	"strings"
	"testing"
)

func TestAGoalThatIsWhatYouAreAskedNowKeepsItsStateWithoutTheWords(t *testing.T) {
	instruction := "use the date command to find today, then sum this month's likes"
	bare := ActiveGoalDescription(ActiveGoal{GoalID: "goal-1", OriginalInstruction: instruction}, instruction)
	if bare != "" {
		t.Fatalf("a goal that only repeats the message adds a second copy and nothing else: %s", bare)
	}

	planned := ActiveGoalDescription(ActiveGoal{GoalID: "goal-1", OriginalInstruction: instruction, MissingInformation: []string{"which month"}}, instruction)
	if strings.Contains(planned, "use the date command") {
		t.Fatalf("the request already speaks once as the user, and a system-side copy re-issues it with authority it was never given: %s", planned)
	}
	if !strings.Contains(planned, "which month") || !strings.Contains(planned, "what you are asked now") {
		t.Fatalf("what the plan worked out about the message has to reach the model, tied to it: %s", planned)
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
