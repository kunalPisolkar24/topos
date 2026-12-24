package services_test

import (
	"context"
	"slices"
	"testing"

	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	chatsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chats"
)

func TestEmptyCacheServesEveryReadFromTheRepository(t *testing.T) {
	repo := &fakeRepository{
		chat: func(_ context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
			return chatmodels.Chat{ID: chatID, UserID: ownerID, Title: "from the source"}, nil
		},
		chatHistory: func(_ context.Context, in chatsrepo.ChatHistoryInput) ([]chatmodels.Message, string, error) {
			return []chatmodels.Message{{ID: "m1", ChatID: in.ChatID}}, "", nil
		},
	}
	service := newService(repo, newFakeStore())

	chat, messages, _, err := service.GetChat(context.Background(), "owner-1", "chat-1")
	if err != nil {
		t.Fatalf("GetChat: %v", err)
	}
	if chat.Title != "from the source" {
		t.Errorf("title = %q, want the repository's value", chat.Title)
	}
	if len(messages) != 1 {
		t.Errorf("messages = %+v, want the head page from the repository", messages)
	}
	if !slices.Contains(repo.calls, "Chat") || !slices.Contains(repo.calls, "ChatHistory") {
		t.Errorf("repository calls = %v, want the reads to reach the source", repo.calls)
	}
}
