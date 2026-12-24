package chats

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/utils"
)

func (r *ChatStore) CreateChat(ctx context.Context, ownerID, title string) (chatmodels.Chat, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationCreateChat, func() (chatmodels.Chat, error) {
		return r.createChat(ctx, ownerID, title)
	})
}

func (r *ChatStore) createChat(ctx context.Context, ownerID, title string) (chatmodels.Chat, error) {
	now := utils.Stamp(time.Now())
	chat := chatmodels.Chat{
		ID:        uuid.NewString(),
		UserID:    ownerID,
		Title:     title,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if _, err := r.chats.InsertOne(ctx, chat); err != nil {
		return chatmodels.Chat{}, utils.Wrap("create chat", err)
	}
	return chat, nil
}

func (r *ChatStore) Chat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationChat, func() (chatmodels.Chat, error) {
		return r.chat(ctx, ownerID, chatID)
	})
}

func (r *ChatStore) chat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
	var chat chatmodels.Chat
	err := r.chats.FindOne(ctx, ownedChatFilter(ownerID, chatID)).Decode(&chat)
	if err != nil {
		return chatmodels.Chat{}, utils.WrapNotFound("chat", err)
	}
	return chat, nil
}

func (r *ChatStore) Chats(ctx context.Context, in ListChatsInput) ([]chatmodels.ChatSummary, string, error) {
	return utils.RecordedPair(r.telemetry, observability.DatastoreOperationChats, func() ([]chatmodels.ChatSummary, string, error) {
		return r.listChats(ctx, in)
	})
}

func (r *ChatStore) listChats(ctx context.Context, in ListChatsInput) ([]chatmodels.ChatSummary, string, error) {
	// The service clamps user limits to MaxChatsLimit; the +1 ceiling admits its cache-fill fetch.
	limit := in.Limit
	if limit <= 0 {
		limit = chatmodels.DefaultChatsLimit
	}
	if limit > chatmodels.MaxChatsLimit+1 {
		limit = chatmodels.MaxChatsLimit + 1
	}

	filter := bson.M{"user_id": in.OwnerID}
	if in.Cursor != "" {
		key, err := chatmodels.DecodeListCursor(in.Cursor)
		if err != nil {
			return nil, "", models.ErrInvalidCursor
		}
		filter = utils.KeysetFilter(bson.M{"user_id": in.OwnerID}, "updated_at", key.T, key.ID)
	}

	return utils.FindPage(ctx, r.chats, filter, "updated_at", limit, "chats",
		func(summary chatmodels.ChatSummary) (string, error) {
			return chatmodels.EncodeListCursor(summary.UpdatedAt, summary.ID)
		})
}

func (r *ChatStore) RenameChat(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationRenameChat, func() (chatmodels.ChatSummary, error) {
		return r.renameChat(ctx, ownerID, chatID, title)
	})
}

func (r *ChatStore) renameChat(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error) {
	var summary chatmodels.ChatSummary
	err := r.chats.FindOneAndUpdate(ctx,
		ownedChatFilter(ownerID, chatID),
		bson.M{"$set": bson.M{"title": title, "updated_at": utils.Stamp(time.Now())}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&summary)
	if err != nil {
		return chatmodels.ChatSummary{}, utils.WrapNotFound("rename chat", err)
	}
	return summary, nil
}

// DeleteChat runs without a transaction.
func (r *ChatStore) DeleteChat(ctx context.Context, ownerID, chatID string) error {
	_, err := utils.Recorded(r.telemetry, observability.DatastoreOperationDeleteChat, func() (struct{}, error) {
		return struct{}{}, r.deleteChat(ctx, ownerID, chatID)
	})
	return err
}

func (r *ChatStore) deleteChat(ctx context.Context, ownerID, chatID string) error {
	res, err := r.chats.DeleteOne(ctx, ownedChatFilter(ownerID, chatID))
	if err != nil {
		return utils.Wrap("delete chat", err)
	}
	if res.DeletedCount == 0 {
		return r.deletedChatOutcome(ctx, chatID)
	}
	if _, err := r.messages.DeleteMany(ctx, bson.M{"chat_id": chatID}); err != nil {
		return utils.Wrap("delete messages", err)
	}
	return nil
}

// deletedChatOutcome tells an already-deleted chat apart from another owner's chat:
// the first is a successful replay, the second is not the caller's chat.
func (r *ChatStore) deletedChatOutcome(ctx context.Context, chatID string) error {
	var chat chatmodels.Chat
	err := r.chats.FindOne(ctx, bson.M{"_id": chatID}).Decode(&chat)
	if errors.Is(err, driver.ErrNoDocuments) {
		return nil
	}
	if err != nil {
		return utils.Wrap("delete chat", err)
	}
	return models.ErrNotFound
}

// ownedChatFilter scopes a chat lookup to its owner: every read or write of
// a chat document carries it, so another owner's chat answers as missing.
func ownedChatFilter(ownerID, chatID string) bson.M {
	return bson.M{"_id": chatID, "user_id": ownerID}
}

func (r *ChatStore) ownChat(ctx context.Context, ownerID, chatID string) error {
	err := r.chats.FindOne(ctx, ownedChatFilter(ownerID, chatID)).Err()
	if err != nil {
		return utils.WrapNotFound("chat ownership", err)
	}
	return nil
}

func (r *ChatStore) bumpChat(ctx context.Context, chatID string) error {
	if _, err := r.chats.UpdateOne(ctx,
		bson.M{"_id": chatID},
		bson.M{"$set": bson.M{"updated_at": utils.Stamp(time.Now())}},
	); err != nil {
		return utils.Wrap("bump chat", err)
	}
	return nil
}
