package chats

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/utils"
)

var errConcurrentWrite = errors.New("repository: save assistant message: concurrent write did not settle")

func (r *ChatStore) SaveUserMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationSaveUserMessage, func() (chatmodels.Message, error) {
		return r.saveUserMessage(ctx, ownerID, msg)
	})
}

func (r *ChatStore) saveUserMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error) {
	msg, err := r.prepareMessage(ctx, ownerID, msg)
	if err != nil {
		return chatmodels.Message{}, err
	}

	if _, err := r.messages.InsertOne(ctx, msg); err != nil {
		if !driver.IsDuplicateKeyError(err) {
			return chatmodels.Message{}, utils.Wrap("save user message", err)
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

func (r *ChatStore) SaveAssistantMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationSaveAssistantMessage, func() (chatmodels.Message, error) {
		return r.saveAssistantMessage(ctx, ownerID, msg)
	})
}

func (r *ChatStore) saveAssistantMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error) {
	msg, err := r.prepareMessage(ctx, ownerID, msg)
	if err != nil {
		return chatmodels.Message{}, err
	}
	// Citations are stored normalized, so the returned message matches the
	// stored one and replays compare against what is actually in Mongo.
	msg.CitedPostIDs = chatmodels.NormalizeCitedPostIDs(msg.CitedPostIDs)

	for attempt := 0; attempt < writeAttempts; attempt++ {
		var stored chatmodels.Message
		err := r.messages.FindOne(ctx, bson.M{"_id": msg.ID}).Decode(&stored)
		if errors.Is(err, driver.ErrNoDocuments) {
			if _, err := r.messages.InsertOne(ctx, msg); err != nil {
				if driver.IsDuplicateKeyError(err) {
					continue
				}
				return chatmodels.Message{}, utils.Wrap("save assistant message", err)
			}
			if err := r.bumpChat(ctx, msg.ChatID); err != nil {
				return chatmodels.Message{}, err
			}
			return msg, nil
		}
		if err != nil {
			return chatmodels.Message{}, utils.Wrap("save assistant message", err)
		}

		if stored.ChatID != msg.ChatID {
			return chatmodels.Message{}, models.ErrNotFound
		}
		if stored.SameAs(msg) {
			return stored, nil
		}
		return chatmodels.Message{}, models.ErrConflict
	}
	return chatmodels.Message{}, errConcurrentWrite
}

// prepareMessage applies the ownership check and the insert defaults both
// save paths share: a server id when none was supplied, and a created_at
// stamped at the precision bson stores.
func (r *ChatStore) prepareMessage(ctx context.Context, ownerID string, msg chatmodels.Message) (chatmodels.Message, error) {
	if err := r.ownChat(ctx, ownerID, msg.ChatID); err != nil {
		return chatmodels.Message{}, err
	}
	if msg.ID == "" {
		msg.ID = uuid.NewString()
	}
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now()
	}
	msg.CreatedAt = utils.Stamp(msg.CreatedAt)
	return msg, nil
}

func (r *ChatStore) ChatHistory(ctx context.Context, in ChatHistoryInput) ([]chatmodels.Message, string, error) {
	return utils.RecordedPair(r.telemetry, observability.DatastoreOperationChatHistory, func() ([]chatmodels.Message, string, error) {
		return r.chatHistory(ctx, in)
	})
}

func (r *ChatStore) chatHistory(ctx context.Context, in ChatHistoryInput) ([]chatmodels.Message, string, error) {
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
		filter = utils.KeysetFilter(bson.M{"chat_id": in.ChatID}, "created_at", key.T, key.ID)
	}

	return utils.FindPage(ctx, r.messages, filter, "created_at", limit, "chat history",
		func(message chatmodels.Message) (string, error) {
			return chatmodels.EncodeCursor(in.ChatID, message.CreatedAt, message.ID)
		})
}

// A miss means the id belongs elsewhere.
func (r *ChatStore) chatMessage(ctx context.Context, id, chatID string) (chatmodels.Message, bool, error) {
	var msg chatmodels.Message
	err := r.messages.FindOne(ctx, bson.M{"_id": id, "chat_id": chatID}).Decode(&msg)
	if errors.Is(err, driver.ErrNoDocuments) {
		return chatmodels.Message{}, false, nil
	}
	if err != nil {
		return chatmodels.Message{}, false, utils.Wrap("message", err)
	}
	return msg, true, nil
}
