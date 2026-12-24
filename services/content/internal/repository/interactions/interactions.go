package interactions

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	driver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/repository/utils"
)

var errConcurrentWrite = errors.New("repository: record post interaction: concurrent write did not settle")

func (r *InteractionStore) Record(ctx context.Context, in interactionmodels.PostInteraction) (interactionmodels.PostInteraction, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationRecordInteraction, func() (interactionmodels.PostInteraction, error) {
		return r.record(ctx, in)
	})
}

func (r *InteractionStore) record(ctx context.Context, in interactionmodels.PostInteraction) (interactionmodels.PostInteraction, error) {
	if err := in.Validate(); err != nil {
		return interactionmodels.PostInteraction{}, err
	}
	if in.ID == "" {
		in.ID = uuid.NewString()
	}
	if in.CreatedAt.IsZero() {
		in.CreatedAt = time.Now()
	}
	in.CreatedAt = utils.Stamp(in.CreatedAt)

	filter := bson.M{"user_id": in.UserID, "post_id": in.PostID, "kind": in.Kind}
	insert := bson.M{
		"_id":        in.ID,
		"user_id":    in.UserID,
		"post_id":    in.PostID,
		"kind":       in.Kind,
		"created_at": in.CreatedAt,
	}
	for attempt := 0; attempt < writeAttempts; attempt++ {
		var stored interactionmodels.PostInteraction
		err := r.interactions.FindOneAndUpdate(ctx, filter,
			bson.M{"$setOnInsert": insert},
			options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After),
		).Decode(&stored)
		if err == nil {
			return stored, nil
		}
		if !driver.IsDuplicateKeyError(err) {
			return interactionmodels.PostInteraction{}, utils.Wrap("record post interaction", err)
		}
		// A concurrent insert won the triple race; the stored document is the answer.
		found, findErr := r.findByUserPostAndKind(ctx, in.UserID, in.PostID, in.Kind)
		if findErr == nil {
			return found, nil
		}
		if !errors.Is(findErr, models.ErrNotFound) {
			return interactionmodels.PostInteraction{}, findErr
		}
	}
	return interactionmodels.PostInteraction{}, errConcurrentWrite
}

func (r *InteractionStore) FindByUserPostAndKind(ctx context.Context, userID, postID string, kind interactionmodels.Kind) (interactionmodels.PostInteraction, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationPostInteraction, func() (interactionmodels.PostInteraction, error) {
		return r.findByUserPostAndKind(ctx, userID, postID, kind)
	})
}

func (r *InteractionStore) findByUserPostAndKind(ctx context.Context, userID, postID string, kind interactionmodels.Kind) (interactionmodels.PostInteraction, error) {
	var interaction interactionmodels.PostInteraction
	filter := bson.M{"user_id": userID, "post_id": postID, "kind": kind}
	if err := r.interactions.FindOne(ctx, filter).Decode(&interaction); err != nil {
		return interactionmodels.PostInteraction{}, utils.WrapNotFound("post interaction", err)
	}
	return interaction, nil
}

func (r *InteractionStore) DeleteInteraction(ctx context.Context, id string) error {
	_, err := utils.Recorded(r.telemetry, observability.DatastoreOperationDeletePostInteraction, func() (struct{}, error) {
		return struct{}{}, r.delete(ctx, id)
	})
	return err
}

func (r *InteractionStore) delete(ctx context.Context, id string) error {
	res, err := r.interactions.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return utils.Wrap("delete post interaction", err)
	}
	if res.DeletedCount == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (r *InteractionStore) ListStates(ctx context.Context, userID string, postIDs []string) (map[string]interactionmodels.State, error) {
	return utils.Recorded(r.telemetry, observability.DatastoreOperationPostInteractionStates, func() (map[string]interactionmodels.State, error) {
		return r.listStates(ctx, userID, postIDs)
	})
}

func (r *InteractionStore) listStates(ctx context.Context, userID string, postIDs []string) (map[string]interactionmodels.State, error) {
	states := make(map[string]interactionmodels.State, len(postIDs))
	if len(postIDs) == 0 {
		return states, nil
	}

	filter := bson.M{"user_id": userID, "post_id": bson.M{"$in": postIDs}}
	cursor, err := r.interactions.Find(ctx, filter)
	if err != nil {
		return nil, utils.Wrap("post interaction states", err)
	}
	defer cursor.Close(ctx)

	interactions := make([]interactionmodels.PostInteraction, 0, len(postIDs))
	if err := cursor.All(ctx, &interactions); err != nil {
		return nil, utils.Wrap("post interaction states", err)
	}
	for _, interaction := range interactions {
		state := states[interaction.PostID]
		state.Mark(interaction.Kind)
		states[interaction.PostID] = state
	}
	return states, nil
}
