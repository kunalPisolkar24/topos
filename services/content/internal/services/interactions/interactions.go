package interactions

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
)

func (s *interactionService) RecordView(ctx context.Context, userID, postID string) error {
	userID, postID, err := validateIDs(userID, postID)
	if err != nil {
		return err
	}
	_, err = s.record(ctx, userID, postID, interactionmodels.KindView)
	return err
}

func (s *interactionService) ToggleLike(ctx context.Context, userID, postID string) (bool, error) {
	return s.toggle(ctx, userID, postID, interactionmodels.KindLike)
}

func (s *interactionService) ToggleSave(ctx context.Context, userID, postID string) (bool, error) {
	return s.toggle(ctx, userID, postID, interactionmodels.KindSave)
}

// toggle switches one interaction off when it exists and on when it
// does not, answering the new state. The user id from the caller keys
// every lookup, so a user can only ever toggle their own interaction.
func (s *interactionService) toggle(ctx context.Context, userID, postID string, kind interactionmodels.Kind) (bool, error) {
	userID, postID, err := validateIDs(userID, postID)
	if err != nil {
		return false, err
	}

	existing, err := s.interactions.FindByUserPostAndKind(ctx, userID, postID, kind)
	switch {
	case err == nil:
		if err := s.interactions.DeleteInteraction(ctx, existing.ID); err != nil {
			if errors.Is(err, models.ErrNotFound) {
				// A concurrent untoggle already removed it; the
				// interaction is off either way.
				return false, nil
			}
			return false, err
		}
		return false, nil
	case errors.Is(err, models.ErrNotFound):
		if _, err := s.record(ctx, userID, postID, kind); err != nil {
			return false, err
		}
		return true, nil
	default:
		return false, err
	}
}

// record stores one interaction through the repository's idempotent
// upsert. It is the single seam interaction persistence flows
// through. The interaction carries a service-generated id, so the
// stored document answers whether this call created it: a match
// means new (append user.interacted in the same transaction); a
// mismatch means the triple already existed — the idempotent
// upsert returned the original, and no event fires.
func (s *interactionService) record(ctx context.Context, userID, postID string, kind interactionmodels.Kind) (interactionmodels.PostInteraction, error) {
	in := interactionmodels.PostInteraction{
		ID:        uuid.NewString(),
		UserID:    userID,
		PostID:    postID,
		Kind:      kind,
		CreatedAt: s.clock(),
	}

	var stored interactionmodels.PostInteraction
	err := s.tx.WithTransaction(ctx, func(txCtx context.Context) error {
		saved, err := s.interactions.Record(txCtx, in)
		if err != nil {
			return err
		}
		stored = saved
		if saved.ID != in.ID {
			return nil
		}
		seq, err := s.events.NextSeq(txCtx, saved.UserID)
		if err != nil {
			return err
		}
		event, err := eventmodels.NewUserInteractedEvent(saved, uuid.NewString(), seq, s.clock())
		if err != nil {
			return err
		}
		_, err = s.events.Append(txCtx, event)
		return err
	})
	if err != nil {
		return interactionmodels.PostInteraction{}, err
	}
	return stored, nil
}

func (s *interactionService) States(ctx context.Context, userID string, postIDs []string) (map[string]interactionmodels.State, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, &interactionmodels.ValidationError{Field: "user_id", Reason: "must not be empty"}
	}

	unique := make([]string, 0, len(postIDs))
	seen := make(map[string]struct{}, len(postIDs))
	for _, postID := range postIDs {
		if strings.TrimSpace(postID) == "" {
			continue
		}
		if _, dup := seen[postID]; dup {
			continue
		}
		seen[postID] = struct{}{}
		unique = append(unique, postID)
	}
	if len(unique) == 0 {
		return map[string]interactionmodels.State{}, nil
	}
	return s.interactions.ListStates(ctx, strings.TrimSpace(userID), unique)
}

// validateIDs checks both ids of an interaction write and answers the
// trimmed pair the repository stores.
func validateIDs(userID, postID string) (string, string, error) {
	if strings.TrimSpace(userID) == "" {
		return "", "", &interactionmodels.ValidationError{Field: "user_id", Reason: "must not be empty"}
	}
	if strings.TrimSpace(postID) == "" {
		return "", "", &interactionmodels.ValidationError{Field: "post_id", Reason: "must not be empty"}
	}
	return strings.TrimSpace(userID), strings.TrimSpace(postID), nil
}
