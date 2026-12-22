package agentcontract

type MessagePlacement struct {
	ConversationID string
	ReplyTargetID  string
	IsThread       bool
}

func IsReplyInThread(conversationID string, threadReplyTargetID string, reply MessagePlacement) bool {
	return reply.IsThread && reply.ConversationID == conversationID && reply.ReplyTargetID == threadReplyTargetID
}

func (taskRun TaskRun) SharesThreadWith(reply MessagePlacement) bool {
	return IsReplyInThread(taskRun.OriginConversationID, taskRun.OriginReplyTargetID, reply)
}
