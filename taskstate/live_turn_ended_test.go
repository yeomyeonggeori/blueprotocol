package taskstate

import "testing"

func hasEnded(ended <-chan struct{}) bool {
	select {
	case <-ended:
		return true
	default:
		return false
	}
}

func TestALiveTurnIsWaitedForUntilItLetsGoOfTheRun(t *testing.T) {
	taskRunService := NewTaskRunService(NewTaskEventService())
	taskRun := taskRunService.CreateTaskRun("person-1", "conversation-1", "long work")

	if !hasEnded(taskRunService.LiveTurnEnded(taskRun.TaskRunID)) {
		t.Fatal("a run nobody works on has nothing to wait for")
	}
	letGo := taskRunService.RegisterTaskRunCancel(taskRun.TaskRunID, func() {})
	ended := taskRunService.LiveTurnEnded(taskRun.TaskRunID)
	if hasEnded(ended) {
		t.Fatal("the turn is still working")
	}
	letGo()
	letGo()
	if !hasEnded(ended) {
		t.Fatal("the turn let go of the run and nobody was told")
	}
}
