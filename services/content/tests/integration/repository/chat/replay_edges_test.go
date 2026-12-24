package repository_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/models"
	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
)

func completedAnalysis() *chatmodels.Analysis {
	return &chatmodels.Analysis{
		State:           chatmodels.StateCompleted,
		Model:           chatmodels.ModelSpark,
		SourceMessageID: "source-1",
		Result: &chatmodels.AnalysisResult{
			Label:      chatmodels.LabelAI,
			Confidence: 0.9,
			Scores:     chatmodels.Scores{AI: 0.9, Human: 0.1},
			Highlights: []chatmodels.Highlight{{CharStart: 0, CharEnd: 4, AIConfidence: 0.8, Label: chatmodels.LabelAI}},
			Raw: map[string]any{
				"doc": map[string]any{"verdict": "ai"},
				"arr": []any{"first", map[string]any{"score": 0.5}},
				"num": 0.9,
				"nil": nil,
			},
		},
	}
}

func TestAnalysisReplayNormalisesTheBsonShapes(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	chat := createChat(t, repo, ownerID, "thread")
	id := uuid.NewString()

	stored, err := repo.SaveAnalysisMessage(testContext(t), ownerID, chatmodels.Message{
		ID: id, ChatID: chat.ID, Role: chatmodels.RoleAssistant, Analysis: completedAnalysis(),
	})
	if err != nil {
		t.Fatalf("SaveAnalysisMessage: %v", err)
	}

	replay, err := repo.SaveAnalysisMessage(testContext(t), ownerID, chatmodels.Message{
		ID: id, ChatID: chat.ID, Role: chatmodels.RoleAssistant, Analysis: completedAnalysis(),
	})
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if !replay.CreatedAt.Equal(stored.CreatedAt) {
		t.Errorf("replay created at = %v, want the stored %v", replay.CreatedAt, stored.CreatedAt)
	}
}

func TestAnalysisReplayRejectsEachChangedField(t *testing.T) {
	for name, change := range map[string]func(*chatmodels.Analysis){
		"state": func(a *chatmodels.Analysis) { a.State = chatmodels.StateFailed },
		"model": func(a *chatmodels.Analysis) { a.Model = chatmodels.ModelFlare },
		"source message": func(a *chatmodels.Analysis) {
			a.SourceMessageID = "another-source"
		},
		"error": func(a *chatmodels.Analysis) { a.Error = "inference timeout" },
		"label": func(a *chatmodels.Analysis) { a.Result.Label = chatmodels.LabelHuman },
		"confidence": func(a *chatmodels.Analysis) {
			a.Result.Confidence = 0.1
		},
		"scores": func(a *chatmodels.Analysis) { a.Result.Scores = chatmodels.Scores{AI: 0.1, Human: 0.9} },
		"highlights": func(a *chatmodels.Analysis) {
			a.Result.Highlights = []chatmodels.Highlight{{CharStart: 9, CharEnd: 12, Label: chatmodels.LabelHuman}}
		},
		"raw":            func(a *chatmodels.Analysis) { a.Result.Raw["doc"] = map[string]any{"verdict": "human"} },
		"missing result": func(a *chatmodels.Analysis) { a.Result = nil },
	} {
		t.Run(name, func(t *testing.T) {
			repo := newRepository(t)
			ownerID := owner()
			chat := createChat(t, repo, ownerID, "thread")
			id := uuid.NewString()

			if _, err := repo.SaveAnalysisMessage(testContext(t), ownerID, chatmodels.Message{
				ID: id, ChatID: chat.ID, Role: chatmodels.RoleAssistant, Analysis: completedAnalysis(),
			}); err != nil {
				t.Fatalf("SaveAnalysisMessage: %v", err)
			}

			incoming := completedAnalysis()
			change(incoming)
			_, err := repo.SaveAnalysisMessage(testContext(t), ownerID, chatmodels.Message{
				ID: id, ChatID: chat.ID, Role: chatmodels.RoleAssistant, Analysis: incoming,
			})
			assertErrorIs(t, err, models.ErrConflict)
		})
	}
}
