package agentcontract

import (
	"strings"
	"testing"
)

func TestTheMessagesOfTheExchangeBecomeItsTurnsAndLeaveTheConversation(t *testing.T) {
	visibleContext := VisibleContext{
		MessagesContinueThisExchange: true,
		Messages: []VisibleContextMessage{
			{Speaker: "이샘플", SpeakerCallingName: "샘플 님", Text: "hello"},
			{Speaker: "김인턴", Text: "안녕하십니까.", IsFromTheAgent: true},
		},
	}

	turns := visibleContext.ExchangeTurns()

	if len(turns) != 2 || turns[0].IsFromTheAgent || !turns[1].IsFromTheAgent {
		t.Fatalf("each message of the exchange is a turn by whoever wrote it, got %+v", turns)
	}
	if turns[1].Text != "안녕하십니까." || !strings.HasSuffix(turns[0].Text, ": hello") {
		t.Fatalf("the agent's own words come back as it wrote them and a person's under their name, got %+v", turns)
	}
	if len(visibleContext.WithoutTheExchange().Messages) != 0 {
		t.Fatal("a message carried as a turn and again in the conversation reaches the model twice")
	}
}

func TestMessagesOfOtherExchangesStayInTheConversation(t *testing.T) {
	visibleContext := VisibleContext{Messages: []VisibleContextMessage{{Speaker: "이샘플", Text: "어제 보낸 메일 확인해줘"}}}

	if turns := visibleContext.ExchangeTurns(); len(turns) != 0 {
		t.Fatalf("what other exchanges opened with is context, never this exchange's turns, got %+v", turns)
	}
	if len(visibleContext.WithoutTheExchange().Messages) != 1 {
		t.Fatal("messages of other exchanges were dropped from the conversation")
	}
}
