package repository_test

import (
	"testing"

	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability"
	chatrepo "github.com/kunalPisolkar24/detectAI/services/chats/internal/repository/chat"
	"github.com/kunalPisolkar24/detectAI/services/chats/tests/support"
)

func TestTheRepositoryRecordsEveryOperationAndItsOutcome(t *testing.T) {
	recorder := &testsupport.RecordingTelemetry{}
	repo, err := chatrepo.New(testContext(t), connectContainer(t).Database(), recorder)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ownerID := owner()

	chat, err := repo.CreateChat(testContext(t), ownerID, "a title")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if _, err := repo.Chat(testContext(t), ownerID, chat.ID); err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if _, err := repo.Chat(testContext(t), ownerID, "missing-chat"); err == nil {
		t.Fatal("Chat answered without an error, want the missing chat refused")
	}

	want := []testsupport.DatastoreOperation{
		{Operation: observability.DatastoreOperationCreateChat, Result: observability.DatastoreOK},
		{Operation: observability.DatastoreOperationChat, Result: observability.DatastoreOK},
		{Operation: observability.DatastoreOperationChat, Result: observability.DatastoreNotFound},
	}
	got := recorder.DatastoreOperations()
	if len(got) != len(want) {
		t.Fatalf("datastore operations = %v, want %v", got, want)
	}
	for index, expected := range want {
		if got[index].Operation != expected.Operation || got[index].Result != expected.Result {
			t.Errorf("datastore operation %d = %s/%s, want %s/%s", index,
				got[index].Operation, got[index].Result, expected.Operation, expected.Result)
		}
	}
}

func TestTheRepositoryRecordsAConflictOutcome(t *testing.T) {
	recorder := &testsupport.RecordingTelemetry{}
	repo, err := chatrepo.New(testContext(t), connectContainer(t).Database(), recorder)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ownerID := owner()
	chat, err := repo.CreateChat(testContext(t), ownerID, "a title")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	id := "analysis-1"

	if _, err := repo.SaveAnalysisMessage(testContext(t), ownerID, chatmodels.Message{
		ID:     id,
		ChatID: chat.ID,
		Role:   chatmodels.RoleAssistant,
		Analysis: &chatmodels.Analysis{
			State:           chatmodels.StateCompleted,
			Model:           chatmodels.ModelSpark,
			SourceMessageID: "m1",
			Result: &chatmodels.AnalysisResult{
				Label:      chatmodels.LabelAI,
				Confidence: 0.9,
				Scores:     chatmodels.Scores{AI: 0.9, Human: 0.1},
			},
		},
	}); err != nil {
		t.Fatalf("SaveAnalysisMessage: %v", err)
	}

	if _, err := repo.SaveAnalysisMessage(testContext(t), ownerID, chatmodels.Message{
		ID:     id,
		ChatID: chat.ID,
		Role:   chatmodels.RoleAssistant,
		Analysis: &chatmodels.Analysis{
			State:           chatmodels.StateCompleted,
			Model:           chatmodels.ModelSpark,
			SourceMessageID: "m1",
			Result: &chatmodels.AnalysisResult{
				Label:      chatmodels.LabelHuman,
				Confidence: 0.2,
				Scores:     chatmodels.Scores{AI: 0.2, Human: 0.8},
			},
		},
	}); err == nil {
		t.Fatal("the terminal write answered without an error, want the conflict refused")
	}

	operations := recorder.DatastoreOperations()
	last := operations[len(operations)-1]
	want := testsupport.DatastoreOperation{Operation: observability.DatastoreOperationSaveAnalysisMessage, Result: observability.DatastoreConflict}
	if last != want {
		t.Errorf("the last operation = %+v, want %+v", last, want)
	}
}
