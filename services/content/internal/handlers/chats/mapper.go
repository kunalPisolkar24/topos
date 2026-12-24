package chats

import (
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
)

func chatToProto(chat chatmodels.Chat) *Chat {
	return &Chat{
		Id:        chat.ID,
		Title:     chat.Title,
		CreatedAt: timestamppb.New(chat.CreatedAt),
		UpdatedAt: timestamppb.New(chat.UpdatedAt),
	}
}

func summaryToProto(summary chatmodels.ChatSummary) *ChatSummary {
	return &ChatSummary{
		Id:        summary.ID,
		Title:     summary.Title,
		UpdatedAt: timestamppb.New(summary.UpdatedAt),
	}
}

func messagesToProto(messages []chatmodels.Message) []*Message {
	converted := make([]*Message, 0, len(messages))
	for _, message := range messages {
		converted = append(converted, messageToProto(message))
	}
	return converted
}

func messageToProto(message chatmodels.Message) *Message {
	return &Message{
		Id:           message.ID,
		ChatId:       message.ChatID,
		Role:         roleToProto(message.Role),
		Content:      message.Content,
		CitedPostIds: message.CitedPostIDs,
		CreatedAt:    timestamppb.New(message.CreatedAt),
	}
}

func roleToProto(role chatmodels.Role) Role {
	switch role {
	case chatmodels.RoleUser:
		return Role_ROLE_USER
	case chatmodels.RoleAssistant:
		return Role_ROLE_ASSISTANT
	default:
		return Role_ROLE_UNSPECIFIED
	}
}

func timestampOf(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return ts.AsTime()
}
