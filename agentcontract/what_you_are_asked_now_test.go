package agentcontract

import "testing"

func TestWhatYouAreAskedNowLabelsTheWordsAsWritten(t *testing.T) {
	if labelled := WhatYouAreAskedNow("  오늘 일정 알려줘 "); labelled != WhatYouAreAskedNowLabel+"\n오늘 일정 알려줘" {
		t.Fatalf("the label goes above the person's words, which stay as written: %q", labelled)
	}
	if WhatYouAreAskedNow("   ") != "" {
		t.Fatal("nothing asked labels nothing")
	}
}
