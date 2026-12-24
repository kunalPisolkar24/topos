package cache

import (
	"context"
	"errors"
	"time"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chat"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/coalescer"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/keys"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	chatrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chat"
	"go.uber.org/zap"
)

func (s *CachedChat) CreateChat(ctx context.Context, ownerID, title string) (chatmodels.Chat, error) {
	return s.repo.CreateChat(ctx, ownerID, title)
}

func (s *CachedChat) Chat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
	return s.cachedChat(ctx, ownerID, chatID)
}

func (s *CachedChat) Chats(ctx context.Context, in chatrepo.ListChatsInput) ([]chatmodels.ChatSummary, string, error) {
	page, err := s.cachedList(ctx, in.OwnerID, in.Cursor, in.Limit)
	if err != nil {
		return nil, "", err
	}
	return page.Chats, page.NextCursor, nil
}

func (s *CachedChat) RenameChat(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error) {
	summary, err := s.repo.RenameChat(ctx, ownerID, chatID, title)
	if err == nil {
		s.invalidateMeta(ctx, chatID, ownerID)
	}
	return summary, err
}

func (s *CachedChat) DeleteChat(ctx context.Context, ownerID, chatID string) error {
	err := s.repo.DeleteChat(ctx, ownerID, chatID)
	if err == nil {
		s.invalidateChat(ctx, chatID, ownerID)
	}
	return err
}

func (s *CachedChat) SaveUserMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error) {
	saved, err := s.repo.SaveUserMessage(ctx, ownerID, msg)
	if err == nil {
		s.invalidateChat(ctx, saved.ChatID, ownerID)
	}
	return saved, err
}

func (s *CachedChat) SaveAssistantMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error) {
	saved, err := s.repo.SaveAssistantMessage(ctx, ownerID, msg)
	if err == nil {
		s.invalidateChat(ctx, saved.ChatID, ownerID)
	}
	return saved, err
}

func (s *CachedChat) ChatHistory(ctx context.Context, in chatrepo.ChatHistoryInput) ([]chatmodels.Message, string, error) {
	if in.Cursor != "" {
		return s.repo.ChatHistory(ctx, in)
	}
	page, err := s.headPage(ctx, in.OwnerID, in.ChatID, chatmodels.ClampHistoryLimit(in.Limit))
	if err != nil {
		return nil, "", err
	}
	return page.Messages, page.NextCursor, nil
}

// loadThrough is the cache-aside skeleton every cold read shares: coalesce
// same-process duplicates, then lock so replicas fill a cold key once, with
// a cache re-read inside the lock before touching the source.
func loadThrough[T any](
	s *CachedChat,
	ctx context.Context,
	kind, resource string,
	read func(context.Context) (T, bool, error),
	fill func(context.Context) (T, error),
) (T, error) {
	return coalescer.Coalesce(s.flights, ctx, keys.FlightKey(kind, resource), func(ctx context.Context) (T, error) {
		if value, found, err := read(ctx); found || err != nil {
			return value, err
		}
		return lock.Execute(ctx, s.locker, keys.LockKey(resource), s.policy, s.logger, func(ctx context.Context) (T, error) {
			if value, found, err := read(ctx); found || err != nil {
				return value, err
			}
			return fill(ctx)
		})
	})
}

// cachedChat returns the chat meta, cache first. A cached chat carries its
// owner, so the ownership rule holds on a hit as well as on a miss.
func (s *CachedChat) cachedChat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
	return loadThrough(s, ctx, "chat", keys.ChatResource(chatID),
		func(ctx context.Context) (chatmodels.Chat, bool, error) {
			return s.readChatCache(ctx, ownerID, chatID)
		},
		func(ctx context.Context) (chatmodels.Chat, error) {
			chat, err := s.repo.Chat(ctx, ownerID, chatID)
			if err != nil {
				if errors.Is(err, models.ErrNotFound) {
					s.markMissing(ctx, ownerID, chatID)
				}
				return chatmodels.Chat{}, err
			}
			s.putChat(ctx, chat)
			return chat, nil
		})
}

func (s *CachedChat) cachedList(ctx context.Context, ownerID, cursor string, limit int) (chatmodels.ChatListPage, error) {
	if cursor != "" {
		chats, next, err := s.repo.Chats(ctx, chatrepo.ListChatsInput{OwnerID: ownerID, Cursor: cursor, Limit: limit})
		if err != nil {
			return chatmodels.ChatListPage{}, err
		}
		return chatmodels.ChatListPage{Chats: chats, NextCursor: next}, nil
	}
	return loadThrough(s, ctx, "chats", keys.OwnerChatsResource(ownerID),
		func(ctx context.Context) (chatmodels.ChatListPage, bool, error) {
			return s.readListCache(ctx, ownerID, limit)
		},
		func(ctx context.Context) (chatmodels.ChatListPage, error) {
			chats, next, err := s.repo.Chats(ctx, chatrepo.ListChatsInput{OwnerID: ownerID, Limit: chatmodels.MaxChatsLimit + 1})
			if err != nil {
				return chatmodels.ChatListPage{}, err
			}
			page := chatmodels.ChatListPage{Chats: chats, NextCursor: next}
			s.putChatList(ctx, ownerID, page)
			return trimListPage(page, limit)
		})
}

// headPage returns a chat's head page, cache first, trimmed to the requested
// limit. The cache always holds a full page, so a smaller request trims it
// and the larger one reads the source.
func (s *CachedChat) headPage(ctx context.Context, ownerID, chatID string, limit int) (chatmodels.Page, error) {
	return loadThrough(s, ctx, "head", keys.ChatHeadResource(chatID),
		func(ctx context.Context) (chatmodels.Page, bool, error) {
			return s.readHeadCache(ctx, chatID, limit)
		},
		func(ctx context.Context) (chatmodels.Page, error) {
			messages, next, err := s.repo.ChatHistory(ctx, chatrepo.ChatHistoryInput{
				OwnerID: ownerID, ChatID: chatID, Limit: chatmodels.DefaultHistoryLimit,
			})
			if err != nil {
				return chatmodels.Page{}, err
			}
			page := chatmodels.Page{Messages: messages, NextCursor: next}
			s.putHead(ctx, chatID, page)
			return trimPage(chatID, page, limit)
		})
}

func (s *CachedChat) readChatCache(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, bool, error) {
	start := time.Now()
	cached, found, err := s.cache.Chat(ctx, chatID)
	s.recordCacheRead(observability.CacheOperationChat, found, err, start)
	if err != nil {
		s.absorb(ctx, "chat read", err)
		return chatmodels.Chat{}, false, nil
	}
	if found {
		if cached.UserID != ownerID {
			return chatmodels.Chat{}, false, models.ErrNotFound
		}
		return cached, true, nil
	}

	start = time.Now()
	missing, err := s.cache.Missing(ctx, ownerID, chatID)
	s.recordCacheRead(observability.CacheOperationNegative, missing, err, start)
	if err != nil {
		s.absorb(ctx, "negative read", err)
		return chatmodels.Chat{}, false, nil
	}
	if missing {
		return chatmodels.Chat{}, false, models.ErrNotFound
	}
	return chatmodels.Chat{}, false, nil
}

func (s *CachedChat) markMissing(ctx context.Context, ownerID, chatID string) {
	s.cacheWrite(ctx, observability.CacheOperationPutNegative, "negative write", func() error {
		return s.cache.MarkMissing(ctx, ownerID, chatID)
	})
}

func (s *CachedChat) clearMissing(ctx context.Context, ownerID, chatID string) {
	s.cacheWrite(ctx, observability.CacheOperationClearNegative, "negative invalidation", func() error {
		return s.cache.ClearMissing(ctx, ownerID, chatID)
	})
}

func (s *CachedChat) readListCache(ctx context.Context, ownerID string, limit int) (chatmodels.ChatListPage, bool, error) {
	start := time.Now()
	cached, found, err := s.cache.ChatList(ctx, ownerID)
	s.recordCacheRead(observability.CacheOperationChatList, found, err, start)
	if err != nil {
		s.absorb(ctx, "chat list read", err)
		return chatmodels.ChatListPage{}, false, nil
	}
	if !found {
		return chatmodels.ChatListPage{}, false, nil
	}
	page, err := trimListPage(cached, limit)
	return page, true, err
}

func (s *CachedChat) readHeadCache(ctx context.Context, chatID string, limit int) (chatmodels.Page, bool, error) {
	start := time.Now()
	cached, found, err := s.cache.Head(ctx, chatID)
	s.recordCacheRead(observability.CacheOperationHead, found, err, start)
	if err != nil {
		s.absorb(ctx, "head read", err)
		return chatmodels.Page{}, false, nil
	}
	if !found {
		return chatmodels.Page{}, false, nil
	}
	page, err := trimPage(chatID, cached, limit)
	return page, true, err
}

func (s *CachedChat) invalidateChat(ctx context.Context, chatID, ownerID string) {
	s.cacheWrite(ctx, observability.CacheOperationInvalidateChat, "chat invalidation", func() error {
		return s.cache.InvalidateChat(ctx, chatID)
	})
	s.clearMissing(ctx, ownerID, chatID)
	s.invalidateOwner(ctx, ownerID)
}

func (s *CachedChat) invalidateMeta(ctx context.Context, chatID, ownerID string) {
	s.cacheWrite(ctx, observability.CacheOperationInvalidateMeta, "chat meta invalidation", func() error {
		return s.cache.InvalidateMeta(ctx, chatID)
	})
	s.clearMissing(ctx, ownerID, chatID)
	s.invalidateOwner(ctx, ownerID)
}

func (s *CachedChat) invalidateOwner(ctx context.Context, ownerID string) {
	s.cacheWrite(ctx, observability.CacheOperationInvalidateOwner, "owner invalidation", func() error {
		return s.cache.InvalidateOwner(ctx, ownerID)
	})
}

func (s *CachedChat) putChat(ctx context.Context, chat chatmodels.Chat) {
	s.cacheWrite(ctx, observability.CacheOperationPutChat, "chat write", func() error {
		return s.cache.PutChat(ctx, chat)
	})
}

func (s *CachedChat) putChatList(ctx context.Context, ownerID string, page chatmodels.ChatListPage) {
	s.cacheWrite(ctx, observability.CacheOperationPutChatList, "chat list write", func() error {
		return s.cache.PutChatList(ctx, ownerID, page)
	})
}

func (s *CachedChat) putHead(ctx context.Context, chatID string, page chatmodels.Page) {
	s.cacheWrite(ctx, observability.CacheOperationPutHead, "head write", func() error {
		return s.cache.PutHead(ctx, chatID, page)
	})
}

// cacheWrite runs a best-effort cache mutation: it records the outcome and
// absorbs any fault, because a cache fault never fails an RPC.
func (s *CachedChat) cacheWrite(ctx context.Context, operation, label string, fn func() error) {
	start := time.Now()
	err := fn()
	s.recordCacheWrite(operation, err, start)
	if err != nil {
		s.absorb(ctx, label, err)
	}
}

func (s *CachedChat) recordCacheRead(operation string, found bool, err error, start time.Time) {
	result := observability.CacheMiss
	switch {
	case err != nil:
		result = observability.CacheError
	case found:
		result = observability.CacheHit
	}
	s.telemetry.RecordCacheOp(operation, result, time.Since(start))
}

func (s *CachedChat) recordCacheWrite(operation string, err error, start time.Time) {
	result := observability.CacheOK
	if err != nil {
		result = observability.CacheError
	}
	s.telemetry.RecordCacheOp(operation, result, time.Since(start))
}

func (s *CachedChat) absorb(ctx context.Context, op string, err error) {
	observability.FromContext(ctx, s.logger).Warn("cache fault absorbed", zap.String("op", op), zap.Error(err))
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
