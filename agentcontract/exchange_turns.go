package agentcontract

import "strings"

type ExchangeTurn struct {
	IsFromTheAgent bool
	Text           string
}

func (visibleContext VisibleContext) ExchangeTurns() []ExchangeTurn {
	if !visibleContext.MessagesContinueThisExchange {
		return nil
	}
	turns := []ExchangeTurn{}
	for _, message := range visibleContext.Messages {
		if text := exchangeTurnText(message); text != "" {
			turns = append(turns, ExchangeTurn{IsFromTheAgent: message.IsFromTheAgent, Text: text})
		}
	}
	return turns
}

func (visibleContext VisibleContext) WithoutTheExchange() VisibleContext {
	if !visibleContext.MessagesContinueThisExchange {
		return visibleContext
	}
	visibleContext.Messages = nil
	return visibleContext
}

func exchangeTurnText(message VisibleContextMessage) string {
	lines := []string{}
	if text := strings.TrimSpace(message.Text); text != "" {
		lines = append(lines, text)
	}
	for _, material := range message.Materials {
		if line := formatVisibleContextMaterial(material); line != "" {
			lines = append(lines, "attached "+line)
		}
	}
	if len(lines) == 0 || message.IsFromTheAgent {
		return strings.Join(lines, "\n")
	}
	return formatSpeakerLabel(message.SpeakerCallingName, message.SpeakerHandle, message.Speaker) + ": " + strings.Join(lines, "\n")
}
