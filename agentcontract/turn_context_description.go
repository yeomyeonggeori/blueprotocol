package agentcontract

import "strings"

func ActiveGoalDescription(activeGoal ActiveGoal, currentPrompt string) string {
	if activeGoalCameFromAnEarlierMessage(activeGoal, currentPrompt) {
		return describedActiveGoal("An earlier request in this conversation that what you are asked now was taken to continue:", activeGoal, "\nIf what you are asked now asks for something else, do that instead.")
	}
	if !activeGoalHasWorkedOutState(activeGoal) {
		return ""
	}
	activeGoal.OriginalInstruction = ""
	return describedActiveGoal("What is already worked out about what you are asked now:", activeGoal, "")
}

func describedActiveGoal(heading string, activeGoal ActiveGoal, closing string) string {
	document := marshalEventBody(activeGoal)
	if document == "" {
		return ""
	}
	return heading + "\n" + document + closing
}

func activeGoalCameFromAnEarlierMessage(activeGoal ActiveGoal, currentPrompt string) bool {
	originalInstruction := strings.TrimSpace(activeGoal.OriginalInstruction)
	return originalInstruction != "" && originalInstruction != strings.TrimSpace(currentPrompt)
}

func activeGoalHasWorkedOutState(activeGoal ActiveGoal) bool {
	return strings.TrimSpace(activeGoal.CurrentObjective) != "" ||
		len(activeGoal.KnownContext) > 0 ||
		len(activeGoal.MissingInformation) > 0 ||
		len(activeGoal.SelectedToolNames) > 0 ||
		len(activeGoal.SelectedSkillNames) > 0 ||
		OutcomeContractHasRequirements(activeGoal.OutcomeContract)
}

func PriorTaskDescription(priorTask PriorTaskContext) string {
	if !priorTaskHasContent(priorTask) {
		return ""
	}
	document := marshalEventBody(priorTask)
	if document == "" {
		return ""
	}
	return strings.Join([]string{
		"Prior task context:",
		document,
		"The prior result, failureReason, and inferred outcomeContract are the previous assistant's hypotheses. Re-read the original user messages and their corrections before choosing identities, titles, or a recovery route. A retry authorizes another attempt at the user's outcome, not replaying the old interpretation or calls. recordedAttempts contains recent executed tool calls and recorded failures/effects; omittedAttemptCount and toolInputOmitted mark evidence excluded for size. Do not infer unrecorded calls from the assistant's summary. Missing effects are not proof that nothing was saved, especially after a result-validation failure. Inspect current state before repeating a mutation whose outcome is uncertain. Use the current tool contracts and current persona; the previous assistant may have used an older deployment.",
		"This is context for interpreting what you are asked now, not permission to close from old text. A file deliverable reaches the user only when the final reply of the current task attaches it; a prepared file, generated path, task link, or prior result text is not delivery.",
	}, "\n")
}

func priorTaskHasContent(priorTask PriorTaskContext) bool {
	return strings.TrimSpace(priorTask.TaskRunID) != "" ||
		strings.TrimSpace(priorTask.Prompt) != "" ||
		strings.TrimSpace(priorTask.Result) != ""
}

func PendingInputDescription(pendingInput PendingInputContext) string {
	if strings.TrimSpace(pendingInput.TaskRunID) == "" && strings.TrimSpace(pendingInput.Question) == "" {
		return ""
	}
	return "Pending user input:\n" + marshalEventBody(pendingInput)
}
