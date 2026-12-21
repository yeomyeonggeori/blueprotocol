package taskstate

import (
	"testing"

	"github.com/yeomyeonggeori/blueprotocol/agentcontract"
)

const (
	sessionConversationID = "buzz:direct-1"
	sessionThreadID       = "buzz:direct-1:root-1"
)

type sessionRuns struct {
	threadRoot      agentcontract.TaskRun
	threadReply     agentcontract.TaskRun
	otherThread     agentcontract.TaskRun
	rootTimeline    agentcontract.TaskRun
	otherPersonsRun agentcontract.TaskRun
}

func runningRunFrom(t *testing.T, taskRunService *TaskRunService, personID string, origin TaskRunOrigin) agentcontract.TaskRun {
	t.Helper()
	taskRun := taskRunService.CreateTaskRunWithOrigin(personID, origin, "long task")
	runningTaskRun, errorValue := taskRunService.AdvanceTaskRun(taskRun.TaskRunID, "assistant")
	if errorValue != nil {
		t.Fatal(errorValue)
	}
	return runningTaskRun
}

func seedSessionRuns(t *testing.T, taskRunService *TaskRunService) sessionRuns {
	t.Helper()
	return sessionRuns{
		threadRoot:      runningRunFrom(t, taskRunService, "person-1", TaskRunOrigin{ConversationID: sessionConversationID, ReplyTargetID: sessionThreadID}),
		threadReply:     runningRunFrom(t, taskRunService, "person-1", TaskRunOrigin{ConversationID: sessionConversationID, ReplyTargetID: sessionThreadID, IsThread: true}),
		otherThread:     runningRunFrom(t, taskRunService, "person-1", TaskRunOrigin{ConversationID: sessionConversationID, ReplyTargetID: "buzz:direct-1:root-2", IsThread: true}),
		rootTimeline:    runningRunFrom(t, taskRunService, "person-1", TaskRunOrigin{ConversationID: sessionConversationID, ReplyTargetID: sessionConversationID}),
		otherPersonsRun: runningRunFrom(t, taskRunService, "person-2", TaskRunOrigin{ConversationID: sessionConversationID, ReplyTargetID: sessionThreadID, IsThread: true}),
	}
}

func statusOf(t *testing.T, taskRunService *TaskRunService, taskRun agentcontract.TaskRun) agentcontract.TaskStatus {
	t.Helper()
	found, isFound := taskRunService.FindTaskRun(taskRun.TaskRunID)
	if !isFound {
		t.Fatalf("run %s is gone", taskRun.TaskRunID)
	}
	return found.Status
}

func cancelTheSession(taskRunService *TaskRunService, requesterPersonID string) []agentcontract.TaskRun {
	return taskRunService.CancelActiveTaskRuns(TaskRunCancelRequest{
		RequesterPersonID:    requesterPersonID,
		ThreadConversationID: sessionConversationID,
		ThreadReplyTargetID:  sessionThreadID,
		Reason:               "user requested session stop",
	})
}

func TestCancellingAThreadStopsTheRequestersRunsStartedInIt(t *testing.T) {
	taskRunService := NewTaskRunService(NewTaskEventService())
	runs := seedSessionRuns(t, taskRunService)

	cancelled := cancelTheSession(taskRunService, "person-1")

	if len(cancelled) != 2 {
		t.Fatalf("cancelled %d runs, want the thread's root and its reply", len(cancelled))
	}
	for name, taskRun := range map[string]agentcontract.TaskRun{"thread root": runs.threadRoot, "thread reply": runs.threadReply} {
		if status := statusOf(t, taskRunService, taskRun); status != agentcontract.TaskStatusCancelled {
			t.Fatalf("the %s run is %s, want cancelled", name, status)
		}
	}
	for name, taskRun := range map[string]agentcontract.TaskRun{"other thread": runs.otherThread, "root timeline": runs.rootTimeline, "other person's": runs.otherPersonsRun} {
		if status := statusOf(t, taskRunService, taskRun); status != agentcontract.TaskStatusRunning {
			t.Fatalf("the %s run is %s, want running", name, status)
		}
	}
}

func TestCancellingAThreadUnrestrictedStopsEveryonesRunsInIt(t *testing.T) {
	taskRunService := NewTaskRunService(NewTaskEventService())
	runs := seedSessionRuns(t, taskRunService)

	cancelled := cancelTheSession(taskRunService, "")

	if len(cancelled) != 3 {
		t.Fatalf("cancelled %d runs, want every run in the thread", len(cancelled))
	}
	if status := statusOf(t, taskRunService, runs.otherPersonsRun); status != agentcontract.TaskStatusCancelled {
		t.Fatalf("the other person's run in the thread is %s, want cancelled", status)
	}
	if status := statusOf(t, taskRunService, runs.otherThread); status != agentcontract.TaskStatusRunning {
		t.Fatalf("the run in another thread is %s, want running", status)
	}
}
