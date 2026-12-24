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

func (r *Mongo) SaveUserMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error) {
	return r.recorded(observability.DatastoreOperationSaveUserMessage, func() (chatmodels.Message, error) {
		return r.saveUserMessage(ctx, ownerID, msg)
	})
}

func (r *Mongo) saveUserMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error) {
	if err := r.ownChat(ctx, ownerID, msg.ChatID); err != nil {
		return chatmodels.Message{}, err
	}
	if msg.ID == "" {
		msg.ID = uuid.NewString()
	}
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now()
	}
	msg.CreatedAt = stamp(msg.CreatedAt)

	if _, err := r.messages.InsertOne(ctx, msg); err != nil {
		if !driver.IsDuplicateKeyError(err) {
			return chatmodels.Message{}, wrap("save user message", err)
		}
		stored, found, err := r.chatMessage(ctx, msg.ID, msg.ChatID)
		if err != nil {
			return chatmodels.Message{}, err
		}
		if !found {
			return chatmodels.Message{}, models.ErrNotFound
		}
		return stored, nil
	}
	if err := r.bumpChat(ctx, msg.ChatID); err != nil {
		return chatmodels.Message{}, err
	}
	return msg, nil
}

func (r *Mongo) SaveAnalysisMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error) {
	return r.recorded(observability.DatastoreOperationSaveAnalysisMessage, func() (chatmodels.Message, error) {
		return r.saveAnalysisMessage(ctx, ownerID, msg)
	})
}

func (r *Mongo) saveAnalysisMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error) {
	if err := r.ownChat(ctx, ownerID, msg.ChatID); err != nil {
		return chatmodels.Message{}, err
	}
	if msg.ID == "" {
		msg.ID = uuid.NewString()
	}
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now()
	}
	msg.CreatedAt = stamp(msg.CreatedAt)

	for attempt := 0; attempt < writeAttempts; attempt++ {
		var stored chatmodels.Message
		err := r.messages.FindOne(ctx, bson.M{"_id": msg.ID}).Decode(&stored)
		if errors.Is(err, driver.ErrNoDocuments) {
			if _, err := r.messages.InsertOne(ctx, msg); err != nil {
				if driver.IsDuplicateKeyError(err) {
					continue
				}
				return chatmodels.Message{}, wrap("save analysis message", err)
			}
			if err := r.bumpChat(ctx, msg.ChatID); err != nil {
				return chatmodels.Message{}, err
			}
			return msg, nil
		}
		if err != nil {
			return chatmodels.Message{}, wrap("save analysis message", err)
		}

		if stored.ChatID != msg.ChatID {
			return chatmodels.Message{}, models.ErrNotFound
		}
		if stored.Analysis.IsTerminal() && stored.Analysis.SameAs(msg.Analysis) {
			return stored, nil
		}
		// A retry re-runs the same analysis: failed or cancelled may return
		// to running, completed never does.
		resurrecting := msg.Analysis.State == chatmodels.StateRunning &&
			stored.Analysis.State != chatmodels.StateCompleted
		if stored.Analysis.IsTerminal() && !resurrecting {
			return chatmodels.Message{}, models.ErrConflict
		}

		updated, err := r.setAnalysis(ctx, stored.ID, msg.Analysis)
		if err != nil {
			return chatmodels.Message{}, err
		}
		if err := r.bumpChat(ctx, msg.ChatID); err != nil {
			return chatmodels.Message{}, err
		}
		return updated, nil
	}
	return chatmodels.Message{}, errConcurrentWrite
}

func (r *Mongo) ChatHistory(ctx context.Context, in ChatHistoryInput) ([]chatmodels.Message, string, error) {
	return r.recordedPair(observability.DatastoreOperationChatHistory, func() ([]chatmodels.Message, string, error) {
		return r.chatHistory(ctx, in)
	})
}

func (r *Mongo) chatHistory(ctx context.Context, in ChatHistoryInput) ([]chatmodels.Message, string, error) {
	if err := r.ownChat(ctx, in.OwnerID, in.ChatID); err != nil {
		return nil, "", err
	}
	limit := chatmodels.ClampHistoryLimit(in.Limit)

	filter := bson.M{"chat_id": in.ChatID}
	if in.Cursor != "" {
		key, err := chatmodels.DecodeCursor(in.Cursor)
		if err != nil || key.ChatID != in.ChatID {
			return nil, "", models.ErrInvalidCursor
		}
		filter = keysetFilter(bson.M{"chat_id": in.ChatID}, "created_at", key.T, key.ID)
	}

	find, err := r.messages.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}).
		SetLimit(int64(limit)+1))
	if err != nil {
		return nil, "", wrap("chat history", err)
	}
	defer find.Close(ctx)

	var messages []chatmodels.Message
	if err := find.All(ctx, &messages); err != nil {
		return nil, "", wrap("chat history", err)
	}
	return cutPage(messages, limit, func(message chatmodels.Message) (string, error) {
		return chatmodels.EncodeCursor(in.ChatID, message.CreatedAt, message.ID)
	})
}

// A miss means the id belongs elsewhere.
func (r *Mongo) chatMessage(ctx context.Context, id, chatID string) (chatmodels.Message, bool, error) {
	var msg chatmodels.Message
	err := r.messages.FindOne(ctx, bson.M{"_id": id, "chat_id": chatID}).Decode(&msg)
	if errors.Is(err, driver.ErrNoDocuments) {
		return chatmodels.Message{}, false, nil
	}
	if err != nil {
		return chatmodels.Message{}, false, wrap("message", err)
	}
	return msg, true, nil
}

// setAnalysis leaves created_at as it was inserted.
func (r *Mongo) setAnalysis(ctx context.Context, id string, analysis *chatmodels.Analysis) (chatmodels.Message, error) {
	var updated chatmodels.Message
	err := r.messages.FindOneAndUpdate(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"analysis": analysis}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&updated)
	if errors.Is(err, driver.ErrNoDocuments) {
		return chatmodels.Message{}, models.ErrNotFound
	}
	if err != nil {
		return chatmodels.Message{}, wrap("set analysis", err)
	}
	return updated, nil
}
