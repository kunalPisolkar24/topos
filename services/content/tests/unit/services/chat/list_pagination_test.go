package services_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/models"
	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
	chatrepo "github.com/kunalPisolkar24/detectAI/services/chats/internal/repository/chat"
)

func pagedSummaries() []chatmodels.ChatSummary {
	base := time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)
	return []chatmodels.ChatSummary{
		{ID: "c5", Title: "five", UpdatedAt: base.Add(5 * time.Second)},
		{ID: "c4", Title: "four", UpdatedAt: base.Add(4 * time.Second)},
		{ID: "c3-b", Title: "tie b", UpdatedAt: base.Add(3 * time.Second)},
		{ID: "c3-a", Title: "tie a", UpdatedAt: base.Add(3 * time.Second)},
		{ID: "c2", Title: "two", UpdatedAt: base.Add(2 * time.Second)},
		{ID: "c1", Title: "one", UpdatedAt: base},
	}
}

func pagedRepoFunc(summaries []chatmodels.ChatSummary, capturedLimit *int) func(context.Context, chatrepo.ListChatsInput) ([]chatmodels.ChatSummary, string, error) {
	return func(_ context.Context, in chatrepo.ListChatsInput) ([]chatmodels.ChatSummary, string, error) {
		if capturedLimit != nil {
			*capturedLimit = in.Limit
		}
		items := summaries
		if in.Cursor != "" {
			key, err := chatmodels.DecodeListCursor(in.Cursor)
			if err != nil {
				return nil, "", models.ErrInvalidCursor
			}
			filtered := make([]chatmodels.ChatSummary, 0, len(items))
			for _, item := range items {
				if item.UpdatedAt.Before(key.T) || (item.UpdatedAt.Equal(key.T) && item.ID < key.ID) {
					filtered = append(filtered, item)
				}
			}
			items = filtered
		}
		limit := in.Limit
		if limit <= 0 {
			limit = chatmodels.DefaultChatsLimit
		}
		if len(items) <= limit {
			return items, "", nil
		}
		page := items[:limit]
		last := page[len(page)-1]
		next, err := chatmodels.EncodeListCursor(last.UpdatedAt, last.ID)
		if err != nil {
			return nil, "", err
		}
		return page, next, nil
	}
}

func pageIDs(page chatmodels.ChatListPage) []string {
	ids := make([]string, 0, len(page.Chats))
	for _, chat := range page.Chats {
		ids = append(ids, chat.ID)
	}
	return ids
}

func TestListChatsFirstPageWithMoreRemainingYieldsNextCursor(t *testing.T) {
	summaries := pagedSummaries()
	repo := &fakeRepository{chats: pagedRepoFunc(summaries, nil)}
	service := newService(repo, newFakeCache())

	page, err := service.ListChats(context.Background(), "owner-1", "", 2)
	if err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	if got, want := pageIDs(page), []string{"c5", "c4"}; !slices.Equal(got, want) {
		t.Fatalf("first page = %v, want %v", got, want)
	}
	if page.NextCursor == "" {
		t.Fatal("next cursor is empty, want one that chains to the next page")
	}
	key, err := chatmodels.DecodeListCursor(page.NextCursor)
	if err != nil {
		t.Fatalf("DecodeListCursor: %v", err)
	}
	if key.ID != "c4" || !key.T.Equal(summaries[1].UpdatedAt) {
		t.Errorf("cursor key = %+v, want the last returned chat c4 at %v", key, summaries[1].UpdatedAt)
	}
}

func TestListChatsCursorPagesContinueWithoutDuplicatesOrSkips(t *testing.T) {
	repo := &fakeRepository{chats: pagedRepoFunc(pagedSummaries(), nil)}
	service := newService(repo, newFakeCache())
	ctx := context.Background()

	var got []string
	cursor := ""
	pages := 0
	for {
		page, err := service.ListChats(ctx, "owner-1", cursor, 2)
		if err != nil {
			t.Fatalf("ListChats page %d: %v", pages+1, err)
		}
		pages++
		got = append(got, pageIDs(page)...)
		cursor = page.NextCursor
		if cursor == "" {
			break
		}
		if pages > 10 {
			t.Fatal("paging did not terminate")
		}
	}

	want := []string{"c5", "c4", "c3-b", "c3-a", "c2", "c1"}
	if !slices.Equal(got, want) {
		t.Errorf("paged chats = %v, want %v", got, want)
	}
	if pages != 3 {
		t.Errorf("pages = %d, want 3", pages)
	}
}

func TestListChatsExactLimitRowsHasNoNextCursor(t *testing.T) {
	repo := &fakeRepository{chats: pagedRepoFunc(pagedSummaries(), nil)}
	service := newService(repo, newFakeCache())

	page, err := service.ListChats(context.Background(), "owner-1", "", len(pagedSummaries()))
	if err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	if len(page.Chats) != len(pagedSummaries()) {
		t.Fatalf("chats = %d, want %d", len(page.Chats), len(pagedSummaries()))
	}
	if page.NextCursor != "" {
		t.Errorf("next cursor = %q, want it empty when the page holds every row", page.NextCursor)
	}
}

func TestListChatsClampsTheLimitPerPage(t *testing.T) {
	summaries := pagedSummaries()
	var captured int
	repo := &fakeRepository{chats: pagedRepoFunc(summaries, &captured)}
	service := newService(repo, newFakeCache())
	ctx := context.Background()

	cursor, err := chatmodels.EncodeListCursor(summaries[1].UpdatedAt, summaries[1].ID)
	if err != nil {
		t.Fatalf("EncodeListCursor: %v", err)
	}
	if _, err := service.ListChats(ctx, "owner-1", cursor, chatmodels.MaxChatsLimit+100); err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	if captured != chatmodels.MaxChatsLimit {
		t.Errorf("repository limit = %d, want the %d cap", captured, chatmodels.MaxChatsLimit)
	}

	if _, err := service.ListChats(ctx, "owner-1", cursor, 0); err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	if captured != chatmodels.DefaultChatsLimit {
		t.Errorf("repository limit = %d, want the %d default", captured, chatmodels.DefaultChatsLimit)
	}
}

func TestListChatsInvalidCursorSurfaces(t *testing.T) {
	repo := &fakeRepository{chats: pagedRepoFunc(pagedSummaries(), nil)}
	service := newService(repo, newFakeCache())

	page, err := service.ListChats(context.Background(), "owner-1", "not base64!!", 2)
	if !errors.Is(err, models.ErrInvalidCursor) {
		t.Fatalf("err = %v, want %v", err, models.ErrInvalidCursor)
	}
	if len(page.Chats) != 0 || page.NextCursor != "" {
		t.Errorf("page = %+v, want no fallback to the first page", page)
	}
}

func TestListChatsCursorRequestsBypassTheListCache(t *testing.T) {
	summaries := pagedSummaries()
	ctx := context.Background()

	t.Run("a cursor page neither reads nor populates the cache", func(t *testing.T) {
		repo := &fakeRepository{chats: pagedRepoFunc(summaries, nil)}
		entries := newFakeCache()
		service := newService(repo, entries)

		cursor, err := chatmodels.EncodeListCursor(summaries[1].UpdatedAt, summaries[1].ID)
		if err != nil {
			t.Fatalf("EncodeListCursor: %v", err)
		}
		page, err := service.ListChats(ctx, "owner-1", cursor, 2)
		if err != nil {
			t.Fatalf("ListChats: %v", err)
		}
		if got, want := pageIDs(page), []string{"c3-b", "c3-a"}; !slices.Equal(got, want) {
			t.Fatalf("cursor page = %v, want %v", got, want)
		}
		if entries.listReads != 0 || entries.listWrites != 0 {
			t.Errorf("cache list reads/writes = %d/%d, want 0/0", entries.listReads, entries.listWrites)
		}
		if _, ok := entries.lists["owner-1"]; ok {
			t.Error("the cursor page populated the list cache, want it untouched")
		}
	})

	t.Run("a cursor page after a warm first page leaves the cache alone", func(t *testing.T) {
		repo := &fakeRepository{chats: pagedRepoFunc(summaries, nil)}
		entries := newFakeCache()
		service := newService(repo, entries)

		first, err := service.ListChats(ctx, "owner-1", "", 2)
		if err != nil {
			t.Fatalf("ListChats first page: %v", err)
		}
		if entries.listWrites == 0 {
			t.Fatal("the first page did not populate the list cache")
		}
		reads, writes := entries.listReads, entries.listWrites

		page, err := service.ListChats(ctx, "owner-1", first.NextCursor, 2)
		if err != nil {
			t.Fatalf("ListChats cursor page: %v", err)
		}
		if got, want := pageIDs(page), []string{"c3-b", "c3-a"}; !slices.Equal(got, want) {
			t.Fatalf("cursor page = %v, want %v", got, want)
		}
		if entries.listReads != reads || entries.listWrites != writes {
			t.Errorf("cache list reads/writes moved %d/%d -> %d/%d, want no cache traffic", reads, writes, entries.listReads, entries.listWrites)
		}
		if got := len(entries.lists["owner-1"].Chats); got != len(summaries) {
			t.Errorf("cached list = %d chats, want the first-page fill left at %d", got, len(summaries))
		}
	})
}

func TestListChatsCachedPageKeepsItsNextCursorWhenNotTrimmed(t *testing.T) {
	summaries := pagedSummaries()
	repo := &fakeRepository{chats: pagedRepoFunc(summaries, nil)}
	entries := newFakeCache()
	entries.lists["owner-1"] = chatmodels.ChatListPage{Chats: summaries[:2], NextCursor: "stored-cursor"}
	service := newService(repo, entries)

	page, err := service.ListChats(context.Background(), "owner-1", "", 2)
	if err != nil {
		t.Fatalf("ListChats: %v", err)
	}
	if page.NextCursor != "stored-cursor" {
		t.Errorf("next cursor = %q, want the cached page's stored cursor preserved", page.NextCursor)
	}
	if countOf(repo.calls, "Chats") != 0 {
		t.Errorf("repository calls = %v, want the cached page served without a fill", repo.calls)
	}
}

func TestListChatsPagesPastTheCachedWindowAtTheLimitCap(t *testing.T) {
	base := time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)
	const total = chatmodels.MaxChatsLimit + 50
	summaries := make([]chatmodels.ChatSummary, 0, total)
	for i := range total {
		summaries = append(summaries, chatmodels.ChatSummary{
			ID:        fmt.Sprintf("c%03d", total-i),
			Title:     fmt.Sprintf("chat %d", total-i),
			UpdatedAt: base.Add(time.Duration(total-i) * time.Second),
		})
	}
	repo := &fakeRepository{chats: pagedRepoFunc(summaries, nil)}
	service := newService(repo, newFakeCache())
	ctx := context.Background()

	var got []string
	cursor := ""
	pages := 0
	var firstCursor string
	for {
		page, err := service.ListChats(ctx, "owner-1", cursor, chatmodels.MaxChatsLimit)
		if err != nil {
			t.Fatalf("ListChats page %d: %v", pages+1, err)
		}
		pages++
		got = append(got, pageIDs(page)...)
		cursor = page.NextCursor
		if pages == 1 {
			firstCursor = cursor
		}
		if cursor == "" {
			break
		}
		if pages > 10 {
			t.Fatal("paging did not terminate")
		}
	}

	want := make([]string, 0, total)
	for _, summary := range summaries {
		want = append(want, summary.ID)
	}
	if !slices.Equal(got, want) {
		t.Errorf("paged chats = %d ids, want all %d in order with no skips or duplicates", len(got), total)
	}
	if pages != 2 {
		t.Errorf("pages = %d, want 2 (200 + %d)", pages, total-chatmodels.MaxChatsLimit)
	}
	if firstCursor == "" {
		t.Error("first page next cursor is empty, want one chaining past the cached window")
	}

	again, err := service.ListChats(ctx, "owner-1", "", chatmodels.MaxChatsLimit)
	if err != nil {
		t.Fatalf("ListChats cached first page: %v", err)
	}
	if len(again.Chats) != chatmodels.MaxChatsLimit || again.NextCursor == "" {
		t.Errorf("cached first page = %d chats with cursor %q, want a full capped page and a cursor", len(again.Chats), again.NextCursor)
	}
}
