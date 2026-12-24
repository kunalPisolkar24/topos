package chat

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/models"
	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability"
)

func (r *Mongo) CreateChat(ctx context.Context, ownerID, title string) (chatmodels.Chat, error) {
	return r.recorded(observability.DatastoreOperationCreateChat, func() (chatmodels.Chat, error) {
		return r.createChat(ctx, ownerID, title)
	})
}

func (r *Mongo) createChat(ctx context.Context, ownerID, title string) (chatmodels.Chat, error) {
	now := stamp(time.Now())
	chat := chatmodels.Chat{
		ID:        uuid.NewString(),
		UserID:    ownerID,
		Title:     title,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if _, err := r.chats.InsertOne(ctx, chat); err != nil {
		return chatmodels.Chat{}, wrap("create chat", err)
	}
	return chat, nil
}

func (r *Mongo) Chat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
	return r.recorded(observability.DatastoreOperationChat, func() (chatmodels.Chat, error) {
		return r.chat(ctx, ownerID, chatID)
	})
}

func (r *Mongo) chat(ctx context.Context, ownerID, chatID string) (chatmodels.Chat, error) {
	var chat chatmodels.Chat
	err := r.chats.FindOne(ctx, bson.M{"_id": chatID, "user_id": ownerID}).Decode(&chat)
	if errors.Is(err, driver.ErrNoDocuments) {
		return chatmodels.Chat{}, models.ErrNotFound
	}
	if err != nil {
		return chatmodels.Chat{}, wrap("chat", err)
	}
	return chat, nil
}

func (r *Mongo) Chats(ctx context.Context, in ListChatsInput) ([]chatmodels.ChatSummary, string, error) {
	return r.recordedPair(observability.DatastoreOperationChats, func() ([]chatmodels.ChatSummary, string, error) {
		return r.listChats(ctx, in)
	})
}

func (r *Mongo) listChats(ctx context.Context, in ListChatsInput) ([]chatmodels.ChatSummary, string, error) {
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
		filter = keysetFilter(bson.M{"user_id": in.OwnerID}, "updated_at", key.T, key.ID)
	}

	find, err := r.chats.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "updated_at", Value: -1}, {Key: "_id", Value: -1}}).
		SetLimit(int64(limit)+1))
	if err != nil {
		return nil, "", wrap("chats", err)
	}
	defer find.Close(ctx)

	summaries := make([]chatmodels.ChatSummary, 0, limit)
	if err := find.All(ctx, &summaries); err != nil {
		return nil, "", wrap("chats", err)
	}
	return cutPage(summaries, limit, func(summary chatmodels.ChatSummary) (string, error) {
		return chatmodels.EncodeListCursor(summary.UpdatedAt, summary.ID)
	})
}

func (r *Mongo) RenameChat(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error) {
	return r.recorded(observability.DatastoreOperationRenameChat, func() (chatmodels.ChatSummary, error) {
		return r.renameChat(ctx, ownerID, chatID, title)
	})
}

func (r *Mongo) renameChat(ctx context.Context, ownerID, chatID, title string) (chatmodels.ChatSummary, error) {
	var summary chatmodels.ChatSummary
	err := r.chats.FindOneAndUpdate(ctx,
		bson.M{"_id": chatID, "user_id": ownerID},
		bson.M{"$set": bson.M{"title": title, "updated_at": stamp(time.Now())}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&summary)
	if errors.Is(err, driver.ErrNoDocuments) {
		return chatmodels.ChatSummary{}, models.ErrNotFound
	}
	if err != nil {
		return chatmodels.ChatSummary{}, wrap("rename chat", err)
	}
	return summary, nil
}

// DeleteChat runs without a transaction.
func (r *Mongo) DeleteChat(ctx context.Context, ownerID, chatID string) error {
	_, err := r.recorded(observability.DatastoreOperationDeleteChat, func() (struct{}, error) {
		return struct{}{}, r.deleteChat(ctx, ownerID, chatID)
	})
	return err
}

func (r *Mongo) deleteChat(ctx context.Context, ownerID, chatID string) error {
	res, err := r.chats.DeleteOne(ctx, bson.M{"_id": chatID, "user_id": ownerID})
	if err != nil {
		return wrap("delete chat", err)
	}
	if res.DeletedCount == 0 {
		return r.deletedChatOutcome(ctx, chatID)
	}
	if _, err := r.messages.DeleteMany(ctx, bson.M{"chat_id": chatID}); err != nil {
		return wrap("delete messages", err)
	}
	return nil
}

// deletedChatOutcome tells an already-deleted chat apart from another owner's chat:
// the first is a successful replay, the second is not the caller's chat.
func (r *Mongo) deletedChatOutcome(ctx context.Context, chatID string) error {
	var chat chatmodels.Chat
	err := r.chats.FindOne(ctx, bson.M{"_id": chatID}).Decode(&chat)
	if errors.Is(err, driver.ErrNoDocuments) {
		return nil
	}
	if err != nil {
		return wrap("delete chat", err)
	}
	return models.ErrNotFound
}

func (r *Mongo) ownChat(ctx context.Context, ownerID, chatID string) error {
	err := r.chats.FindOne(ctx, bson.M{"_id": chatID, "user_id": ownerID}).Err()
	if errors.Is(err, driver.ErrNoDocuments) {
		return models.ErrNotFound
	}
	if err != nil {
		return wrap("chat ownership", err)
	}
	return nil
}

func (r *Mongo) bumpChat(ctx context.Context, chatID string) error {
	if _, err := r.chats.UpdateOne(ctx,
		bson.M{"_id": chatID},
		bson.M{"$set": bson.M{"updated_at": stamp(time.Now())}},
	); err != nil {
		return wrap("bump chat", err)
	}
	return nil
}
