package agentcontract

import (
	"strings"
	"testing"
)

func TestASpokenRequestSaysItMayBeMisheardEvenWithNothingSaidBefore(t *testing.T) {
	spoken := BuildVisibleContextDescription(VisibleContext{IsRequestTranscribed: true}, "Asia/Seoul")
	typed := BuildVisibleContextDescription(VisibleContext{}, "Asia/Seoul")

	if spoken != TranscribedRequestGuidance {
		t.Fatalf("a spoken request that opens a conversation reads:\n%s", spoken)
	}
	if typed != "" {
		t.Fatalf("a typed request that opens a conversation reads:\n%s", typed)
	}
}

func TestOnlyWhatWasSpokenIsMarkedAsTranscribed(t *testing.T) {
	described := BuildVisibleContextDescription(VisibleContext{Messages: []VisibleContextMessage{
		{Speaker: "이샘플", Text: "박예신님께 메일 보내줘", IsTranscribed: true},
		{Speaker: "이샘플", Text: "박예시 님이야"},
	}}, "Asia/Seoul")

	for _, line := range []string{"- 이샘플 (transcribed speech): 박예신님께 메일 보내줘", "- 이샘플: 박예시 님이야"} {
		if !strings.Contains(described, line) {
			t.Fatalf("%q is missing from:\n%s", line, described)
		}
	}
	if strings.Contains(described, TranscribedRequestGuidance) {
		t.Fatalf("a typed request is described as spoken:\n%s", described)
	}
}
