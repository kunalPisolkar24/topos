package repository_test

import (
	"testing"

	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository"
	"github.com/kunalPisolkar24/topos/services/content/tests/integration/support"
	"github.com/kunalPisolkar24/topos/services/content/tests/support"
)

func TestTheRepositoryRecordsEveryOperationAndItsOutcome(t *testing.T) {
	recorder := &testsupport.RecordingTelemetry{}
	repo, err := repository.New(support.TestContext(t), support.ConnectMongo(t, testDatabase).Database(), recorder)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ownerID := owner()

	chat, err := repo.CreateChat(support.TestContext(t), ownerID, "a title")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	if _, err := repo.Chat(support.TestContext(t), ownerID, chat.ID); err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if _, err := repo.Chat(support.TestContext(t), ownerID, "missing-chat"); err == nil {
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
	repo, err := repository.New(support.TestContext(t), support.ConnectMongo(t, testDatabase).Database(), recorder)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ownerID := owner()
	chat, err := repo.CreateChat(support.TestContext(t), ownerID, "a title")
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	id := "assistant-1"

	if _, err := repo.SaveAssistantMessage(support.TestContext(t), ownerID, chatmodels.Message{
		ID:           id,
		ChatID:       chat.ID,
		Role:         chatmodels.RoleAssistant,
		Content:      "grounded answer",
		CitedPostIDs: []string{"post-1"},
	}); err != nil {
		t.Fatalf("SaveAssistantMessage: %v", err)
	}

	if _, err := repo.SaveAssistantMessage(support.TestContext(t), ownerID, chatmodels.Message{
		ID:           id,
		ChatID:       chat.ID,
		Role:         chatmodels.RoleAssistant,
		Content:      "a different answer",
		CitedPostIDs: []string{"post-1"},
	}); err == nil {
		t.Fatal("the conflicting write answered without an error, want the conflict refused")
	}

	operations := recorder.DatastoreOperations()
	last := operations[len(operations)-1]
	want := testsupport.DatastoreOperation{Operation: observability.DatastoreOperationSaveAssistantMessage, Result: observability.DatastoreConflict}
	if last != want {
		t.Errorf("the last operation = %+v, want %+v", last, want)
	}
}
