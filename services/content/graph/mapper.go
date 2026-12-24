package graph

import (
	"context"
	"time"

	"github.com/kunalPisolkar24/topos/services/content/graph/model"
	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/apierrors"
	auth "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/auth"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
)

func formatTime(t time.Time) string {
	return t.Format(time.RFC3339Nano)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefInt(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

// parseTimeInput reads an optional RFC3339 timestamp input; an absent
// input stays the zero time, which the repository stamps at insert.
func parseTimeInput(s *string) (time.Time, error) {
	if s == nil || *s == "" {
		return time.Time{}, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, *s)
	if err != nil {
		return time.Time{}, apierrors.ErrInvalidArgument
	}
	return parsed, nil
}

func cursorPtr(cursor string) *string {
	if cursor == "" {
		return nil
	}
	return &cursor
}

func chatModel(chat chatmodels.Chat) *model.Chat {
	return &model.Chat{
		ID:        chat.ID,
		Title:     chat.Title,
		CreatedAt: formatTime(chat.CreatedAt),
		UpdatedAt: formatTime(chat.UpdatedAt),
		Messages:  []*model.Message{},
	}
}

func chatWithMessagesModel(chat chatmodels.Chat, messages []chatmodels.Message, cursor string) *model.Chat {
	out := chatModel(chat)
	out.Messages = messagesModel(messages)
	out.NextCursor = cursorPtr(cursor)
	return out
}

func summaryModel(summary chatmodels.ChatSummary) *model.ChatSummary {
	return &model.ChatSummary{
		ID:        summary.ID,
		Title:     summary.Title,
		UpdatedAt: formatTime(summary.UpdatedAt),
	}
}

func messageModel(message chatmodels.Message) *model.Message {
	citations := message.CitedPostIDs
	if citations == nil {
		citations = []string{}
	}
	return &model.Message{
		ID:           message.ID,
		ChatID:       message.ChatID,
		Role:         roleModel(message.Role),
		Content:      message.Content,
		CitedPostIds: citations,
		CreatedAt:    formatTime(message.CreatedAt),
	}
}

func messagesModel(messages []chatmodels.Message) []*model.Message {
	out := make([]*model.Message, 0, len(messages))
	for _, message := range messages {
		out = append(out, messageModel(message))
	}
	return out
}

func roleModel(role chatmodels.Role) model.MessageRole {
	if role == chatmodels.RoleAssistant {
		return model.MessageRoleAssistant
	}
	return model.MessageRoleUser
}

// ownerIDFrom reads the owner id the field middleware put on the
// context; a missing owner means the middleware did not authenticate
// this field, which is an unauthenticated refusal either way.
func ownerIDFrom(ctx context.Context) (string, error) {
	ownerID, ok := auth.OwnerFrom(ctx)
	if !ok {
		return "", apierrors.ErrUnauthenticated
	}
	return ownerID, nil
}
