package repository_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository"
	chatrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chats"
	"github.com/kunalPisolkar24/topos/services/content/tests/integration/support"
)

const testDatabase = "content_db_test"

func TestMain(m *testing.M) {
	support.Main(m)
}

func owner() string {
	return "owner-" + uuid.NewString()
}

func newRepository(t *testing.T) *repository.Mongo {
	t.Helper()
	dbClient := support.ConnectMongo(t, testDatabase)
	repo, err := repository.New(support.TestContext(t), dbClient.Database(), observability.NullTelemetry{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return repo
}

func createChat(t *testing.T, repo *repository.Mongo, ownerID, title string) chatmodels.Chat {
	t.Helper()
	chat, err := repo.CreateChat(support.TestContext(t), ownerID, title)
	if err != nil {
		t.Fatalf("CreateChat: %v", err)
	}
	return chat
}

func assistantMessage(chatID, id, content string, citedPostIDs ...string) chatmodels.Message {
	return chatmodels.Message{
		ID:           id,
		ChatID:       chatID,
		Role:         chatmodels.RoleAssistant,
		Content:      content,
		CitedPostIDs: citedPostIDs,
	}
}

func assertErrorIs(t *testing.T, err error, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("err = %v, want %v", err, target)
	}
}

func countMessages(t *testing.T, chatID string) int64 {
	t.Helper()
	count, err := support.ConnectMongo(t, testDatabase).Database().
		Collection("messages").
		CountDocuments(support.TestContext(t), bson.M{"chat_id": chatID})
	if err != nil {
		t.Fatalf("CountDocuments: %v", err)
	}
	return count
}

func TestNewEnsuresDataModelIndexes(t *testing.T) {
	newRepository(t)

	chats := support.IndexKeys(t, testDatabase, "chats")
	if !chats["user_id:1,updated_at:-1,_id:-1"] {
		t.Errorf("chats indexes = %v, want the sidebar index {user_id: 1, updated_at: -1, _id: -1}", chats)
	}
	messages := support.IndexKeys(t, testDatabase, "messages")
	if !messages["chat_id:1,created_at:-1,_id:-1"] {
		t.Errorf("messages indexes = %v, want the history index {chat_id: 1, created_at: -1, _id: -1}", messages)
	}
}

func TestCreateChatStoresOwnerAndTitle(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()

	chat := createChat(t, repo, ownerID, "first question")

	if chat.ID == "" {
		t.Error("chat id is empty, want a server-generated id")
	}
	if chat.UserID != ownerID {
		t.Errorf("user id = %q, want %q", chat.UserID, ownerID)
	}
	if chat.Title != "first question" {
		t.Errorf("title = %q, want %q", chat.Title, "first question")
	}
	if chat.CreatedAt.IsZero() || chat.UpdatedAt.IsZero() {
		t.Errorf("timestamps = %v/%v, want both set", chat.CreatedAt, chat.UpdatedAt)
	}

	stored, err := repo.Chat(support.TestContext(t), ownerID, chat.ID)
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if stored.ID != chat.ID || stored.Title != chat.Title {
		t.Errorf("stored chat = %+v, want id %q and title %q", stored, chat.ID, chat.Title)
	}
}

func TestChatRejectsAnotherOwner(t *testing.T) {
	repo := newRepository(t)
	chat := createChat(t, repo, owner(), "private")

	_, err := repo.Chat(support.TestContext(t), owner(), chat.ID)
	assertErrorIs(t, err, models.ErrNotFound)
}

func TestChatsListsNewestFirst(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()

	oldest := createChat(t, repo, ownerID, "oldest")
	time.Sleep(2 * time.Millisecond)
	middle := createChat(t, repo, ownerID, "middle")
	time.Sleep(2 * time.Millisecond)
	newest := createChat(t, repo, ownerID, "newest")

	summaries, _, err := repo.Chats(support.TestContext(t), chatrepo.ListChatsInput{OwnerID: ownerID, Limit: 0})
	if err != nil {
		t.Fatalf("Chats: %v", err)
	}
	if len(summaries) != 3 {
		t.Fatalf("summaries = %d, want 3", len(summaries))
	}
	want := []string{newest.ID, middle.ID, oldest.ID}
	for i, id := range want {
		if summaries[i].ID != id {
			t.Errorf("summary %d = %q, want %q", i, summaries[i].ID, id)
		}
	}

	limited, _, err := repo.Chats(support.TestContext(t), chatrepo.ListChatsInput{OwnerID: ownerID, Limit: 2})
	if err != nil {
		t.Fatalf("Chats: %v", err)
	}
	if len(limited) != 2 {
		t.Fatalf("limited summaries = %d, want 2", len(limited))
	}
	if limited[0].ID != newest.ID {
		t.Errorf("limited summary 0 = %q, want %q", limited[0].ID, newest.ID)
	}

	clamped, _, err := repo.Chats(support.TestContext(t), chatrepo.ListChatsInput{OwnerID: ownerID, Limit: chatmodels.MaxChatsLimit + 100})
	if err != nil {
		t.Fatalf("Chats oversized limit: %v", err)
	}
	if len(clamped) != 3 {
		t.Errorf("clamped summaries = %d, want all 3 under the cap", len(clamped))
	}
}

func TestChatsPagesWithCursorAndTheIDTiebreaker(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	ctx := support.TestContext(t)

	oldest := createChat(t, repo, ownerID, "oldest")
	tieOne := createChat(t, repo, ownerID, "tie one")
	tieTwo := createChat(t, repo, ownerID, "tie two")
	middle := createChat(t, repo, ownerID, "middle")
	newest := createChat(t, repo, ownerID, "newest")

	base := time.Now().UTC().Truncate(time.Millisecond)
	stamps := map[string]time.Time{
		oldest.ID: base,
		tieOne.ID: base.Add(1 * time.Second),
		tieTwo.ID: base.Add(1 * time.Second),
		middle.ID: base.Add(2 * time.Second),
		newest.ID: base.Add(3 * time.Second),
	}
	chats := support.ConnectMongo(t, testDatabase).Database().Collection("chats")
	for id, stamp := range stamps {
		if _, err := chats.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{"updated_at": stamp}}); err != nil {
			t.Fatalf("set updated_at on %s: %v", id, err)
		}
	}

	tieFirst, tieSecond := tieOne, tieTwo
	if tieSecond.ID > tieFirst.ID {
		tieFirst, tieSecond = tieTwo, tieOne
	}
	want := []string{newest.ID, middle.ID, tieFirst.ID, tieSecond.ID, oldest.ID}

	var got []string
	cursor := ""
	pages := 0
	for {
		summaries, next, err := repo.Chats(ctx, chatrepo.ListChatsInput{OwnerID: ownerID, Cursor: cursor, Limit: 2})
		if err != nil {
			t.Fatalf("Chats page %d: %v", pages+1, err)
		}
		pages++
		for _, summary := range summaries {
			got = append(got, summary.ID)
		}
		cursor = next
		if cursor == "" {
			break
		}
		if pages > 10 {
			t.Fatal("paging did not terminate")
		}
	}
	if pages != 3 {
		t.Errorf("pages = %d, want 3", pages)
	}
	if len(got) != len(want) {
		t.Fatalf("paged chats = %v, want %v", got, want)
	}
	for i, id := range want {
		if got[i] != id {
			t.Errorf("chat %d = %q, want %q", i, got[i], id)
		}
	}

	summaries, next, err := repo.Chats(ctx, chatrepo.ListChatsInput{OwnerID: ownerID, Limit: len(want)})
	if err != nil {
		t.Fatalf("Chats exact-limit page: %v", err)
	}
	if len(summaries) != len(want) {
		t.Errorf("exact-limit page = %d chats, want %d", len(summaries), len(want))
	}
	if next != "" {
		t.Errorf("next cursor = %q, want it empty when the page holds every row", next)
	}
}

func TestChatsRejectsAMalformedCursor(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	createChat(t, repo, ownerID, "a chat")

	for _, cursor := range []string{"not base64!!", "bm90IGpzb24"} {
		_, _, err := repo.Chats(support.TestContext(t), chatrepo.ListChatsInput{OwnerID: ownerID, Cursor: cursor, Limit: 10})
		assertErrorIs(t, err, models.ErrInvalidCursor)
	}
}

func TestRenameChatUpdatesSummary(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	chat := createChat(t, repo, ownerID, "before")

	time.Sleep(2 * time.Millisecond)

	summary, err := repo.RenameChat(support.TestContext(t), ownerID, chat.ID, "after")
	if err != nil {
		t.Fatalf("RenameChat: %v", err)
	}
	if summary.ID != chat.ID {
		t.Errorf("summary id = %q, want %q", summary.ID, chat.ID)
	}
	if summary.Title != "after" {
		t.Errorf("title = %q, want %q", summary.Title, "after")
	}
	if !summary.UpdatedAt.After(chat.UpdatedAt) {
		t.Errorf("updated at = %v, want it past %v", summary.UpdatedAt, chat.UpdatedAt)
	}
}

func TestRenameChatRejectsAnotherOwner(t *testing.T) {
	repo := newRepository(t)
	chat := createChat(t, repo, owner(), "private")

	_, err := repo.RenameChat(support.TestContext(t), owner(), chat.ID, "hijacked")
	assertErrorIs(t, err, models.ErrNotFound)
}

func TestDeleteChatRemovesChatAndMessages(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	chat := createChat(t, repo, ownerID, "doomed")
	_, err := repo.SaveUserMessage(support.TestContext(t), ownerID, chatmodels.Message{
		ID:      uuid.NewString(),
		ChatID:  chat.ID,
		Role:    chatmodels.RoleUser,
		Content: "hello",
	})
	if err != nil {
		t.Fatalf("SaveUserMessage: %v", err)
	}

	if err := repo.DeleteChat(support.TestContext(t), ownerID, chat.ID); err != nil {
		t.Fatalf("DeleteChat: %v", err)
	}

	_, err = repo.Chat(support.TestContext(t), ownerID, chat.ID)
	assertErrorIs(t, err, models.ErrNotFound)
	if count := countMessages(t, chat.ID); count != 0 {
		t.Errorf("messages left = %d, want 0", count)
	}
}

func TestDeleteChatIsIdempotent(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	chat := createChat(t, repo, ownerID, "doomed")

	if err := repo.DeleteChat(support.TestContext(t), ownerID, chat.ID); err != nil {
		t.Fatalf("DeleteChat: %v", err)
	}
	if err := repo.DeleteChat(support.TestContext(t), ownerID, chat.ID); err != nil {
		t.Fatalf("re-delete = %v, want nil", err)
	}
}

func TestDeleteChatRejectsAnotherOwner(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	chat := createChat(t, repo, ownerID, "private")

	err := repo.DeleteChat(support.TestContext(t), owner(), chat.ID)
	assertErrorIs(t, err, models.ErrNotFound)

	if _, err := repo.Chat(support.TestContext(t), ownerID, chat.ID); err != nil {
		t.Fatalf("Chat after the rejected delete: %v", err)
	}
}

func TestSaveUserMessageStoresTheMessage(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	chat := createChat(t, repo, ownerID, "thread")

	saved, err := repo.SaveUserMessage(support.TestContext(t), ownerID, chatmodels.Message{
		ID:      uuid.NewString(),
		ChatID:  chat.ID,
		Role:    chatmodels.RoleUser,
		Content: "hello there",
	})
	if err != nil {
		t.Fatalf("SaveUserMessage: %v", err)
	}
	if saved.Content != "hello there" {
		t.Errorf("content = %q, want %q", saved.Content, "hello there")
	}
	if saved.CreatedAt.IsZero() {
		t.Error("created at is zero, want the server timestamp")
	}
}

func TestSaveUserMessageReplaysTheStoredMessage(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	chat := createChat(t, repo, ownerID, "thread")
	id := uuid.NewString()

	first, err := repo.SaveUserMessage(support.TestContext(t), ownerID, chatmodels.Message{
		ID:      id,
		ChatID:  chat.ID,
		Role:    chatmodels.RoleUser,
		Content: "the original",
	})
	if err != nil {
		t.Fatalf("SaveUserMessage: %v", err)
	}

	replay, err := repo.SaveUserMessage(support.TestContext(t), ownerID, chatmodels.Message{
		ID:      id,
		ChatID:  chat.ID,
		Role:    chatmodels.RoleUser,
		Content: "a different take",
	})
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if replay.Content != "the original" {
		t.Errorf("content = %q, want the stored %q", replay.Content, "the original")
	}
	if !replay.CreatedAt.Equal(first.CreatedAt) {
		t.Errorf("created at = %v, want %v", replay.CreatedAt, first.CreatedAt)
	}
}

func TestSaveUserMessageRejectsMessageBoundToAnotherChat(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	first := createChat(t, repo, ownerID, "first")
	second := createChat(t, repo, ownerID, "second")
	id := uuid.NewString()

	_, err := repo.SaveUserMessage(support.TestContext(t), ownerID, chatmodels.Message{
		ID:      id,
		ChatID:  first.ID,
		Role:    chatmodels.RoleUser,
		Content: "hello",
	})
	if err != nil {
		t.Fatalf("SaveUserMessage: %v", err)
	}

	_, err = repo.SaveUserMessage(support.TestContext(t), ownerID, chatmodels.Message{
		ID:      id,
		ChatID:  second.ID,
		Role:    chatmodels.RoleUser,
		Content: "hello",
	})
	assertErrorIs(t, err, models.ErrNotFound)
}

func TestSaveUserMessageRejectsAnotherOwner(t *testing.T) {
	repo := newRepository(t)
	chat := createChat(t, repo, owner(), "private")

	_, err := repo.SaveUserMessage(support.TestContext(t), owner(), chatmodels.Message{
		ID:      uuid.NewString(),
		ChatID:  chat.ID,
		Role:    chatmodels.RoleUser,
		Content: "hello",
	})
	assertErrorIs(t, err, models.ErrNotFound)
}

func TestSaveUserMessageBumpsTheSidebarOrder(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	quiet := createChat(t, repo, ownerID, "quiet")
	time.Sleep(2 * time.Millisecond)
	busy := createChat(t, repo, ownerID, "busy")

	time.Sleep(2 * time.Millisecond)
	if _, err := repo.SaveUserMessage(support.TestContext(t), ownerID, chatmodels.Message{
		ID:      uuid.NewString(),
		ChatID:  quiet.ID,
		Role:    chatmodels.RoleUser,
		Content: "hello",
	}); err != nil {
		t.Fatalf("SaveUserMessage: %v", err)
	}

	summaries, _, err := repo.Chats(support.TestContext(t), chatrepo.ListChatsInput{OwnerID: ownerID, Limit: 0})
	if err != nil {
		t.Fatalf("Chats: %v", err)
	}
	if len(summaries) != 2 {
		t.Fatalf("summaries = %d, want 2", len(summaries))
	}
	if summaries[0].ID != quiet.ID {
		t.Errorf("first summary = %q, want the appended chat %q", summaries[0].ID, quiet.ID)
	}
	if summaries[1].ID != busy.ID {
		t.Errorf("second summary = %q, want %q", summaries[1].ID, busy.ID)
	}
}

func TestSaveAssistantMessageStoresAnswerWithCitations(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	chat := createChat(t, repo, ownerID, "thread")
	id := uuid.NewString()

	saved, err := repo.SaveAssistantMessage(support.TestContext(t), ownerID,
		assistantMessage(chat.ID, id, "grounded answer", "post-2", "post-1", "post-2", " post-3 "))
	if err != nil {
		t.Fatalf("SaveAssistantMessage: %v", err)
	}
	wantCited := []string{"post-2", "post-1", "post-3"}
	if !slices.Equal(saved.CitedPostIDs, wantCited) {
		t.Errorf("cited post ids = %v, want the normalized %v", saved.CitedPostIDs, wantCited)
	}
	if saved.CreatedAt.IsZero() {
		t.Error("created at is zero, want the server timestamp")
	}

	history, _, err := repo.ChatHistory(support.TestContext(t), chatrepo.ChatHistoryInput{OwnerID: ownerID, ChatID: chat.ID, Limit: 10})
	if err != nil {
		t.Fatalf("ChatHistory: %v", err)
	}
	if len(history) != 1 {
		t.Fatalf("history = %d messages, want 1", len(history))
	}
	if history[0].Content != "grounded answer" || !slices.Equal(history[0].CitedPostIDs, wantCited) {
		t.Errorf("stored message = %+v, want the answer citing %v", history[0], wantCited)
	}
}

func TestSaveAssistantMessageAcceptsAnIdenticalReplay(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	chat := createChat(t, repo, ownerID, "thread")
	id := uuid.NewString()

	first, err := repo.SaveAssistantMessage(support.TestContext(t), ownerID,
		assistantMessage(chat.ID, id, "grounded answer", "post-1", "post-2"))
	if err != nil {
		t.Fatalf("SaveAssistantMessage: %v", err)
	}

	replay, err := repo.SaveAssistantMessage(support.TestContext(t), ownerID,
		assistantMessage(chat.ID, id, "grounded answer", "post-1", "post-2"))
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if replay.Content != first.Content || !slices.Equal(replay.CitedPostIDs, first.CitedPostIDs) {
		t.Errorf("replay = %+v, want the stored message %+v", replay, first)
	}
	if !replay.CreatedAt.Equal(first.CreatedAt) {
		t.Errorf("created at = %v, want the stored %v", replay.CreatedAt, first.CreatedAt)
	}
}

func TestSaveAssistantMessageRejectsAConflictingReplay(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	chat := createChat(t, repo, ownerID, "thread")
	id := uuid.NewString()

	if _, err := repo.SaveAssistantMessage(support.TestContext(t), ownerID,
		assistantMessage(chat.ID, id, "grounded answer", "post-1")); err != nil {
		t.Fatalf("SaveAssistantMessage: %v", err)
	}

	_, err := repo.SaveAssistantMessage(support.TestContext(t), ownerID,
		assistantMessage(chat.ID, id, "a different answer", "post-1"))
	assertErrorIs(t, err, models.ErrConflict)
}

func TestSaveAssistantMessageRejectsChangedCitations(t *testing.T) {
	for name, cited := range map[string][]string{
		"replaced citations":  {"post-9"},
		"reordered citations": {"post-2", "post-1"},
		"dropped citations":   {},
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

			_, err := repo.SaveAssistantMessage(support.TestContext(t), ownerID,
				assistantMessage(chat.ID, id, "grounded answer", cited...))
			assertErrorIs(t, err, models.ErrConflict)
		})
	}
}

func TestSaveAssistantMessageRejectsMessageBoundToAnotherChat(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	first := createChat(t, repo, ownerID, "first")
	second := createChat(t, repo, ownerID, "second")
	id := uuid.NewString()

	if _, err := repo.SaveAssistantMessage(support.TestContext(t), ownerID,
		assistantMessage(first.ID, id, "grounded answer", "post-1")); err != nil {
		t.Fatalf("SaveAssistantMessage: %v", err)
	}

	_, err := repo.SaveAssistantMessage(support.TestContext(t), ownerID,
		assistantMessage(second.ID, id, "grounded answer", "post-1"))
	assertErrorIs(t, err, models.ErrNotFound)
}

func TestSaveAssistantMessageRejectsAnotherOwner(t *testing.T) {
	repo := newRepository(t)
	chat := createChat(t, repo, owner(), "private")

	_, err := repo.SaveAssistantMessage(support.TestContext(t), owner(),
		assistantMessage(chat.ID, uuid.NewString(), "grounded answer", "post-1"))
	assertErrorIs(t, err, models.ErrNotFound)
}

func TestChatHistoryPagesWithCursor(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	chat := createChat(t, repo, ownerID, "thread")
	base := time.Now().UTC().Truncate(time.Second)

	for i := range 5 {
		if _, err := repo.SaveUserMessage(support.TestContext(t), ownerID, chatmodels.Message{
			ID:        uuid.NewString(),
			ChatID:    chat.ID,
			Role:      chatmodels.RoleUser,
			Content:   "message",
			CreatedAt: base.Add(time.Duration(i) * time.Second),
		}); err != nil {
			t.Fatalf("SaveUserMessage: %v", err)
		}
	}

	first, cursor, err := repo.ChatHistory(support.TestContext(t), chatrepo.ChatHistoryInput{OwnerID: ownerID, ChatID: chat.ID, Cursor: "", Limit: 2})
	if err != nil {
		t.Fatalf("ChatHistory: %v", err)
	}
	if len(first) != 2 {
		t.Fatalf("first page = %d messages, want 2", len(first))
	}
	if cursor == "" {
		t.Fatal("cursor is empty, want the next page boundary")
	}

	second, cursor, err := repo.ChatHistory(support.TestContext(t), chatrepo.ChatHistoryInput{OwnerID: ownerID, ChatID: chat.ID, Cursor: cursor, Limit: 2})
	if err != nil {
		t.Fatalf("ChatHistory: %v", err)
	}
	if len(second) != 2 {
		t.Fatalf("second page = %d messages, want 2", len(second))
	}

	last, cursor, err := repo.ChatHistory(support.TestContext(t), chatrepo.ChatHistoryInput{OwnerID: ownerID, ChatID: chat.ID, Cursor: cursor, Limit: 2})
	if err != nil {
		t.Fatalf("ChatHistory: %v", err)
	}
	if len(last) != 1 {
		t.Fatalf("last page = %d messages, want 1", len(last))
	}
	if cursor != "" {
		t.Errorf("cursor = %q, want it empty at the end of history", cursor)
	}

	seen := make([]string, 0, 5)
	for _, page := range [][]chatmodels.Message{first, second, last} {
		for _, msg := range page {
			seen = append(seen, msg.CreatedAt.UTC().Format(time.RFC3339))
		}
	}
	want := []string{
		base.Add(4 * time.Second).Format(time.RFC3339),
		base.Add(3 * time.Second).Format(time.RFC3339),
		base.Add(2 * time.Second).Format(time.RFC3339),
		base.Add(1 * time.Second).Format(time.RFC3339),
		base.Format(time.RFC3339),
	}
	for i, stamp := range want {
		if seen[i] != stamp {
			t.Errorf("message %d at %q, want %q", i, seen[i], stamp)
		}
	}
}

func TestChatHistoryRejectsAMalformedCursor(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	chat := createChat(t, repo, ownerID, "thread")

	for _, cursor := range []string{"not base64!!", "bm90IGpzb24"} {
		_, _, err := repo.ChatHistory(support.TestContext(t), chatrepo.ChatHistoryInput{OwnerID: ownerID, ChatID: chat.ID, Cursor: cursor, Limit: 10})
		assertErrorIs(t, err, models.ErrInvalidCursor)
	}
}

func TestChatHistoryRejectsAForeignCursor(t *testing.T) {
	repo := newRepository(t)
	ownerID := owner()
	first := createChat(t, repo, ownerID, "first")
	second := createChat(t, repo, ownerID, "second")

	if _, err := repo.SaveUserMessage(support.TestContext(t), ownerID, chatmodels.Message{
		ID:      uuid.NewString(),
		ChatID:  first.ID,
		Role:    chatmodels.RoleUser,
		Content: "hello",
	}); err != nil {
		t.Fatalf("SaveUserMessage: %v", err)
	}
	if _, err := repo.SaveUserMessage(support.TestContext(t), ownerID, chatmodels.Message{
		ID:      uuid.NewString(),
		ChatID:  first.ID,
		Role:    chatmodels.RoleUser,
		Content: "hello again",
	}); err != nil {
		t.Fatalf("SaveUserMessage: %v", err)
	}

	_, cursor, err := repo.ChatHistory(support.TestContext(t), chatrepo.ChatHistoryInput{OwnerID: ownerID, ChatID: first.ID, Cursor: "", Limit: 1})
	if err != nil {
		t.Fatalf("ChatHistory: %v", err)
	}
	if cursor == "" {
		t.Fatal("cursor is empty, want the next page boundary")
	}

	_, _, err = repo.ChatHistory(support.TestContext(t), chatrepo.ChatHistoryInput{OwnerID: ownerID, ChatID: second.ID, Cursor: cursor, Limit: 10})
	assertErrorIs(t, err, models.ErrInvalidCursor)
}

func TestCreateChatCancelledContextSurfacesWrap(t *testing.T) {
	repo := newRepository(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repo.CreateChat(ctx, owner(), "never-stored"); err == nil {
		t.Error("CreateChat with a cancelled context = nil error, want a failure")
	}
}

func TestChatHistoryRejectsAnotherOwner(t *testing.T) {
	repo := newRepository(t)
	chat := createChat(t, repo, owner(), "private")

	_, _, err := repo.ChatHistory(support.TestContext(t), chatrepo.ChatHistoryInput{OwnerID: owner(), ChatID: chat.ID, Cursor: "", Limit: 10})
	assertErrorIs(t, err, models.ErrNotFound)
}
