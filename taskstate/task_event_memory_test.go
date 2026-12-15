package taskstate

import (
	"errors"
	"testing"

	"github.com/yeomyeonggeori/blueprotocol/agentcontract"
)

func TestAnEndedRunLeavesNothingInMemoryWhereARepositoryHoldsTheLedger(t *testing.T) {
	taskRunService, taskEventService := newTaskRunServiceOverAnUnreadableLedger()
	taskRun := taskRunService.CreateTaskRun("person-1", "direct-1", "render the deck")
	taskEventService.AppendTaskEvent(taskRun.TaskRunID, "tool.file_read.completed", "{}")

	if _, errorValue := taskRunService.CompleteTaskRun(taskRun.TaskRunID, "done"); errorValue != nil {
		t.Fatal(errorValue)
	}
	taskEventService.AppendTaskEvent(taskRun.TaskRunID, "reply.delivered", "{}")

	if held := taskEventService.ListTaskEvent(taskRun.TaskRunID); len(held) != 0 {
		t.Fatalf("an ended run still holds %d events in memory: %+v", len(held), held)
	}
}

func TestARunStillUnderWayKeepsItsLedgerInMemory(t *testing.T) {
	taskRunService, taskEventService := newTaskRunServiceOverAnUnreadableLedger()
	taskRun := taskRunService.CreateTaskRun("person-1", "direct-1", "render the deck")
	if _, errorValue := taskRunService.AdvanceTaskRun(taskRun.TaskRunID, "assistant"); errorValue != nil {
		t.Fatal(errorValue)
	}
	if _, errorValue := taskRunService.PauseTaskRun(taskRun.TaskRunID, agentcontract.TaskStatusWaitingUserInput, "which deck"); errorValue != nil {
		t.Fatal(errorValue)
	}
	taskEventService.AppendTaskEvent(taskRun.TaskRunID, "tool.file_read.completed", "{}")

	if !holdsEventNamed(taskEventService.ListTaskEvent(taskRun.TaskRunID), "tool.file_read.completed") {
		t.Fatal("a run waiting on its requester lost its ledger from memory")
	}
}

func TestWithoutARepositoryAnEndedRunKeepsItsLedger(t *testing.T) {
	taskEventService := NewTaskEventService()
	taskRunService := NewTaskRunService(taskEventService)
	taskRun := taskRunService.CreateTaskRun("person-1", "direct-1", "render the deck")
	taskEventService.AppendTaskEvent(taskRun.TaskRunID, "tool.file_read.completed", "{}")

	if _, errorValue := taskRunService.CompleteTaskRun(taskRun.TaskRunID, "done"); errorValue != nil {
		t.Fatal(errorValue)
	}

	if !holdsEventNamed(taskEventService.ListTaskEvent(taskRun.TaskRunID), "tool.file_read.completed") {
		t.Fatal("with no repository the memory is the ledger, and an ended run lost it")
	}
}

func newTaskRunServiceOverAnUnreadableLedger() (*TaskRunService, *TaskEventService) {
	taskEventService := NewTaskEventService()
	taskEventService.UseRepository(unreadableTaskEventRepository{})
	return NewTaskRunService(taskEventService), taskEventService
}

func holdsEventNamed(taskEvents []agentcontract.TaskEvent, name string) bool {
	for _, taskEvent := range taskEvents {
		if taskEvent.Name == name {
			return true
		}
	}
	return false
}

// unreadableTaskEventRepository takes every write and refuses every read, so a
// list answers from the copy the event service keeps in memory.
type unreadableTaskEventRepository struct{}

func (unreadableTaskEventRepository) InsertTaskEvent(agentcontract.TaskEvent) error { return nil }

func (unreadableTaskEventRepository) ListTaskEvent(string) ([]agentcontract.TaskEvent, error) {
	return nil, errors.New("the ledger cannot be read")
}

func (unreadableTaskEventRepository) ListTaskEventByNameForTaskRuns([]string, string) ([]agentcontract.TaskEvent, error) {
	return nil, errors.New("the ledger cannot be read")
}
