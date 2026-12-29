package openaicompatible

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/yeomyeonggeori/blueprotocol/model"
)

var openAIModelVersion = regexp.MustCompile(`^openai/gpt-(\d+)(?:\.(\d+))?`)

// GPT-5.6 and later write one cache entry, at the end of the last message,
// unless a text block carries a breakpoint of its own. Earlier models refuse
// the breakpoint.
// https://developers.openai.com/api/docs/guides/prompt-caching
func (provider *Provider) markReusablePrefix(chat []map[string]any, messages []model.ChatCompletionMessage) []map[string]any {
	if !takesCacheBreakpoints(provider.modelName) {
		return chat
	}
	for index, message := range messages {
		if message.EndsReusablePrefix {
			chat[index]["content"] = withCacheBreakpoint(chat[index]["content"])
		}
	}
	return chat
}

func takesCacheBreakpoints(modelName string) bool {
	version := openAIModelVersion.FindStringSubmatch(modelName)
	if version == nil {
		return false
	}
	major, _ := strconv.Atoi(version[1])
	minor, _ := strconv.Atoi(version[2])
	return major > 5 || major == 5 && minor >= 6
}

func withCacheBreakpoint(content any) any {
	blocks := textBlocks(content)
	for index := len(blocks) - 1; index >= 0; index-- {
		if blocks[index]["type"] == "text" {
			blocks[index]["prompt_cache_breakpoint"] = map[string]any{"mode": "explicit"}
			return blocks
		}
	}
	return content
}

func textBlocks(content any) []map[string]any {
	if blocks, isBlocks := content.([]map[string]any); isBlocks {
		return blocks
	}
	text, isText := content.(string)
	if !isText || strings.TrimSpace(text) == "" {
		return nil
	}
	return []map[string]any{{"type": "text", "text": text}}
}
