package agentcontract

import "strings"

const WhatYouAreAskedNowLabel = "What you are asked now:"

func WhatYouAreAskedNow(prompt string) string {
	trimmedPrompt := strings.TrimSpace(prompt)
	if trimmedPrompt == "" {
		return ""
	}
	return WhatYouAreAskedNowLabel + "\n" + trimmedPrompt
}
