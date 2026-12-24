package cache

import (
	"context"
	"errors"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	chatsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chats"
)

func (s *CachedChats) CreateChat(ctx context.Context, ownerID, title string) (chatmodels.Chat, error) {
	var chat chatmodels.Chat
	err := s.meta.Query(ctx, func(ctx context.Context) error {
		var err error
		chat, err = s.repo.CreateChat(ctx, ownerID, title)
		return err
	})
	return chat, err
}

func (s *CachedChats) Chat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
	return s.cachedChat(ctx, ownerID, chatID)
}

func (s *CachedChats) Chats(ctx context.Context, in chatsrepo.ListChatsInput) ([]chatmodels.ChatSummary, string, error) {
	page, err := s.cachedList(ctx, in)
	if err != nil {
		return nil, "", err
	}
	return page.Chats, page.NextCursor, nil
}

func (s *CachedChats) RenameChat(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error) {
	var summary chatmodels.ChatSummary
	err := s.meta.Write(ctx, keys.ChatResource(chatID), func(ctx context.Context) error {
		var err error
		summary, err = s.repo.RenameChat(ctx, ownerID, chatID, title)
		if err != nil {
			return err
		}
		s.invalidateMeta(ctx, chatID, ownerID)
		return nil
	})
	return summary, err
}

func (s *CachedChats) DeleteChat(ctx context.Context, ownerID, chatID string) error {
	return s.meta.Write(ctx, keys.ChatResource(chatID), func(ctx context.Context) error {
		if err := s.repo.DeleteChat(ctx, ownerID, chatID); err != nil {
			return err
		}
		s.invalidateChat(ctx, chatID, ownerID)
		return nil
	})
}

func (s *CachedChats) SaveUserMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error) {
	var saved chatmodels.Message
	err := s.meta.Write(ctx, keys.ChatResource(msg.ChatID), func(ctx context.Context) error {
		var err error
		saved, err = s.repo.SaveUserMessage(ctx, ownerID, msg)
		if err != nil {
			return err
		}
		s.invalidateChat(ctx, saved.ChatID, ownerID)
		return nil
	})
	return saved, err
}

func (s *CachedChats) SaveAssistantMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error) {
	var saved chatmodels.Message
	err := s.meta.Write(ctx, keys.ChatResource(msg.ChatID), func(ctx context.Context) error {
		var err error
		saved, err = s.repo.SaveAssistantMessage(ctx, ownerID, msg)
		if err != nil {
			return err
		}
		s.invalidateChat(ctx, saved.ChatID, ownerID)
		return nil
	})
	return saved, err
}

func (s *CachedChats) ChatHistory(ctx context.Context, in chatsrepo.ChatHistoryInput) ([]chatmodels.Message, string, error) {
	if in.Cursor != "" {
		return s.repo.ChatHistory(ctx, in)
	}
	page, err := s.headPage(ctx, in.OwnerID, in.ChatID, chatmodels.ClampHistoryLimit(in.Limit))
	if err != nil {
		return nil, "", err
	}
	return page.Messages, page.NextCursor, nil
}

// cachedChat returns the chat meta, cache first. It keeps a local
// load-through skeleton (rather than decorator.ReadThrough) because a
// cache hit owned by someone else must answer not-found without fetching,
// and the negative marker is keyed by the owner-scoped lookup while the
// lock is keyed by the chat.
func (s *CachedChats) cachedChat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
	return loadThrough(s.meta, ctx, "chat", keys.ChatResource(chatID),
		func(ctx context.Context) (chatmodels.Chat, bool, error) {
			return s.readChatCache(ctx, ownerID, chatID)
		},
		func(ctx context.Context) (chatmodels.Chat, error) {
			chat, err := s.repo.Chat(ctx, ownerID, chatID)
			if err != nil {
				if errors.Is(err, models.ErrNotFound) {
					s.meta.MarkMissing(ctx, keys.ChatLookupResource(ownerID, chatID))
				}
				return chatmodels.Chat{}, err
			}
			s.meta.Put(ctx, keys.DataKey(keys.ChatResource(chat.ID)), chatEnvelope{Version: envelopeVersion, Chat: chat}, keys.ChatMetaTTL)
			return chat, nil
		})
}

// loadThrough is the cache-aside skeleton the meta read shares with the
// decorator engine: coalesce same-process duplicates, then lock so
// replicas fill a cold key once, with a cache re-read inside the lock
// before touching the source.
func loadThrough[T any](
	base decorator.Base,
	ctx context.Context,
	kind, resource string,
	read func(context.Context) (T, bool, error),
	fill func(context.Context) (T, error),
) (T, error) {
	return coalescer.Coalesce(base.Flights, ctx, keys.FlightKey(kind, resource), func(ctx context.Context) (T, error) {
		if value, found, err := read(ctx); found || err != nil {
			return value, err
		}
		return lock.Execute(ctx, base.Locker, keys.LockKey(resource), base.Policy, base.Logger, func(ctx context.Context) (T, error) {
			if value, found, err := read(ctx); found || err != nil {
				return value, err
			}
			return fill(ctx)
		})
	})
}

// readChatCache reports the meta entry when held and owned; a foreign
// owner's entry and a negative marker both answer ErrNotFound, and a
// cache fault counts as a miss so the caller falls through to the source.
func (s *CachedChats) readChatCache(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, bool, error) {
	var entry chatEnvelope
	_, ok, err := decorator.TryGet(ctx, &s.meta, s.meta.Ops.Get, keys.DataKey(keys.ChatResource(chatID)), &entry, func(e chatEnvelope) bool {
		return e.Version == envelopeVersion
	})
	if err != nil {
		return chatmodels.Chat{}, false, nil
	}
	if ok {
		if entry.Chat.UserID != ownerID {
			return chatmodels.Chat{}, false, models.ErrNotFound
		}
		return entry.Chat, true, nil
	}
	if s.meta.Missing(ctx, keys.ChatLookupResource(ownerID, chatID)) {
		return chatmodels.Chat{}, false, models.ErrNotFound
	}
	return chatmodels.Chat{}, false, nil
}

func (s *CachedChats) cachedList(ctx context.Context, in chatsrepo.ListChatsInput) (chatmodels.ChatListPage, error) {
	if in.Cursor != "" {
		chats, next, err := s.repo.Chats(ctx, in)
		if err != nil {
			return chatmodels.ChatListPage{}, err
		}
		return chatmodels.ChatListPage{Chats: chats, NextCursor: next}, nil
	}
	full, err := coalescer.Coalesce(s.list.Flights, ctx, keys.FlightKey("chats", keys.OwnerChatsResource(in.OwnerID)), func(ctx context.Context) (chatmodels.ChatListPage, error) {
		return decorator.ReadThrough(ctx, &s.list, keys.OwnerChatsResource(in.OwnerID), models.ErrNotFound,
			func(ctx context.Context) (chatmodels.ChatListPage, bool) {
				return s.readList(ctx, in.OwnerID)
			},
			func(ctx context.Context) (chatmodels.ChatListPage, error) {
				chats, next, err := s.repo.Chats(ctx, chatsrepo.ListChatsInput{OwnerID: in.OwnerID, Limit: chatmodels.MaxChatsLimit + 1})
				if err != nil {
					return chatmodels.ChatListPage{}, err
				}
				return chatmodels.ChatListPage{Chats: chats, NextCursor: next}, nil
			},
			func(ctx context.Context, page chatmodels.ChatListPage) {
				s.putList(ctx, in.OwnerID, page)
			},
			func(err error) bool { return false },
		)
	})
	if err != nil {
		return chatmodels.ChatListPage{}, err
	}
	// The cache holds the full page; trim to the requested limit here so a
	// cursor-minting fault surfaces instead of reading as a cache miss.
	return trimListPage(full, in.Limit)
}

// putList stores a full (untrimmed) list page.
func (s *CachedChats) putList(ctx context.Context, ownerID string, page chatmodels.ChatListPage) {
	s.list.Put(ctx, keys.DataKey(keys.OwnerChatsResource(ownerID)), chatListEnvelope{Version: envelopeVersion, Page: page}, keys.ChatListTTL)
}

func (s *CachedChats) readList(ctx context.Context, ownerID string) (chatmodels.ChatListPage, bool) {
	var entry chatListEnvelope
	_, ok, _ := decorator.TryGet(ctx, &s.list, s.list.Ops.Get, keys.DataKey(keys.OwnerChatsResource(ownerID)), &entry, func(e chatListEnvelope) bool {
		return e.Version == envelopeVersion
	})
	if !ok {
		return chatmodels.ChatListPage{}, false
	}
	if entry.Page.Chats == nil {
		entry.Page.Chats = []chatmodels.ChatSummary{}
	}
	return entry.Page, true
}

// headPage returns a chat's head page, cache first, trimmed to the requested
// limit. The cache always holds a full page, so a smaller request trims it
// and the larger one reads the source.
func (s *CachedChats) headPage(ctx context.Context, ownerID, chatID string, limit int) (chatmodels.Page, error) {
	full, err := coalescer.Coalesce(s.head.Flights, ctx, keys.FlightKey("head", keys.ChatHeadResource(chatID)), func(ctx context.Context) (chatmodels.Page, error) {
		return decorator.ReadThrough(ctx, &s.head, keys.ChatHeadResource(chatID), models.ErrNotFound,
			func(ctx context.Context) (chatmodels.Page, bool) {
				return s.readHead(ctx, chatID)
			},
			func(ctx context.Context) (chatmodels.Page, error) {
				messages, next, err := s.repo.ChatHistory(ctx, chatsrepo.ChatHistoryInput{
					OwnerID: ownerID, ChatID: chatID, Limit: chatmodels.DefaultHistoryLimit,
				})
				if err != nil {
					return chatmodels.Page{}, err
				}
				return chatmodels.Page{Messages: messages, NextCursor: next}, nil
			},
			func(ctx context.Context, page chatmodels.Page) {
				s.putHead(ctx, chatID, page)
			},
			func(err error) bool { return false },
		)
	})
	if err != nil {
		return chatmodels.Page{}, err
	}
	// The cache holds the full page; trim to the requested limit here so a
	// cursor-minting fault surfaces instead of reading as a cache miss.
	return trimPage(chatID, full, limit)
}

func (s *CachedChats) readHead(ctx context.Context, chatID string) (chatmodels.Page, bool) {
	var entry chatHeadEnvelope
	_, ok, _ := decorator.TryGet(ctx, &s.head, s.head.Ops.Get, keys.DataKey(keys.ChatHeadResource(chatID)), &entry, func(e chatHeadEnvelope) bool {
		return e.Version == envelopeVersion
	})
	if !ok {
		return chatmodels.Page{}, false
	}
	if entry.Page.Messages == nil {
		entry.Page.Messages = []chatmodels.Message{}
	}
	return entry.Page, true
}

func (s *CachedChats) putHead(ctx context.Context, chatID string, page chatmodels.Page) {
	s.head.Put(ctx, keys.DataKey(keys.ChatHeadResource(chatID)), chatHeadEnvelope{Version: envelopeVersion, Page: page}, keys.ChatHeadTTL)
}

func (s *CachedChats) invalidateChat(ctx context.Context, chatID, ownerID string) {
	s.meta.InvalidateKeys(ctx, keys.DataKey(keys.ChatResource(chatID)), keys.DataKey(keys.ChatHeadResource(chatID)))
	s.meta.InvalidateKeys(ctx, keys.MissKey(keys.ChatLookupResource(ownerID, chatID)))
	s.list.InvalidateKeys(ctx, keys.DataKey(keys.OwnerChatsResource(ownerID)))
}

func (s *CachedChats) invalidateMeta(ctx context.Context, chatID, ownerID string) {
	s.meta.InvalidateKeys(ctx, keys.DataKey(keys.ChatResource(chatID)))
	s.meta.InvalidateKeys(ctx, keys.MissKey(keys.ChatLookupResource(ownerID, chatID)))
	s.list.InvalidateKeys(ctx, keys.DataKey(keys.OwnerChatsResource(ownerID)))
}

func trimPage(chatID string, page chatmodels.Page, limit int) (chatmodels.Page, error) {
	messages, cursor, trimmed, err := trimSlice(page.Messages, limit, func(message chatmodels.Message) (string, error) {
		return chatmodels.EncodeCursor(chatID, message.CreatedAt, message.ID)
	})
	if err != nil {
		return chatmodels.Page{}, err
	}
	if !trimmed {
		return page, nil
	}
	return chatmodels.Page{Messages: messages, NextCursor: cursor}, nil
}

func trimListPage(page chatmodels.ChatListPage, limit int) (chatmodels.ChatListPage, error) {
	chats, cursor, trimmed, err := trimSlice(page.Chats, limit, func(summary chatmodels.ChatSummary) (string, error) {
		return chatmodels.EncodeListCursor(summary.UpdatedAt, summary.ID)
	})
	if err != nil {
		return chatmodels.ChatListPage{}, err
	}
	if !trimmed {
		return page, nil
	}
	return chatmodels.ChatListPage{Chats: chats, NextCursor: cursor}, nil
}

// trimSlice cuts a cached page to limit and mints the next cursor from the
// last kept row; an untrimmed page reports trimmed=false so the caller keeps
// the page (and its stored cursor) as-is.
func trimSlice[T any](items []T, limit int, mint func(T) (string, error)) ([]T, string, bool, error) {
	if limit <= 0 || limit >= len(items) {
		return items, "", false, nil
	}
	kept := items[:limit]
	cursor, err := mint(kept[len(kept)-1])
	if err != nil {
		return nil, "", true, err
	}
	return kept, cursor, true, nil
}
