package repository_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	"github.com/kunalPisolkar24/topos/services/content/tests/integration/support"
)

// A replay arriving with unnormalized citations (duplicates, stray spaces)
// normalizes to the stored message, so it is an identical replay rather
// than a conflict.
func TestAssistantReplayNormalisesCitationsBeforeComparing(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	chat := createChat(t, repo, ownerID, "thread")
	id := uuid.NewString()

	stored, err := repo.SaveAssistantMessage(support.TestContext(t), ownerID,
		assistantMessage(chat.ID, id, "grounded answer", "post-1", "post-2"))
	if err != nil {
		t.Fatalf("SaveAssistantMessage: %v", err)
	}

	replay, err := repo.SaveAssistantMessage(support.TestContext(t), ownerID,
		assistantMessage(chat.ID, id, "grounded answer", " post-1 ", "post-1", "post-2"))
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if !replay.CreatedAt.Equal(stored.CreatedAt) {
		t.Errorf("replay created at = %v, want the stored %v", replay.CreatedAt, stored.CreatedAt)
	}
}

func TestAssistantReplayRejectsEachChangedField(t *testing.T) {
	for name, change := range map[string]func(*chatmodels.Message){
		"content":   func(m *chatmodels.Message) { m.Content = "another answer" },
		"role":      func(m *chatmodels.Message) { m.Role = chatmodels.RoleUser },
		"citations": func(m *chatmodels.Message) { m.CitedPostIDs = []string{"post-9"} },
		"reordered citations": func(m *chatmodels.Message) {
			m.CitedPostIDs = []string{"post-2", "post-1"}
		},
		"dropped citations": func(m *chatmodels.Message) { m.CitedPostIDs = nil },
	} {
		t.Run(name, func(t *testing.T) {
			repo := newRepository(t)
			ownerID := owner()
			chat := createChat(t, repo, ownerID, "thread")
			id := uuid.NewString()

			if _, err := repo.SaveAssistantMessage(support.TestContext(t), ownerID,
				assistantMessage(chat.ID, id, "grounded answer", "post-1", "post-2")); err != nil {
				t.Fatalf("SaveAssistantMessage: %v", err)
			}

			incoming := assistantMessage(chat.ID, id, "grounded answer", "post-1", "post-2")
			change(&incoming)
			_, err := repo.SaveAssistantMessage(support.TestContext(t), ownerID, incoming)
			assertErrorIs(t, err, models.ErrConflict)
		})
	}
}
