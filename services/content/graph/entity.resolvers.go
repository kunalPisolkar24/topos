package graph

import (
	"context"
	"errors"

	"github.com/kunalPisolkar24/topos/services/content/graph/model"
	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/auth"
	"github.com/kunalPisolkar24/topos/services/content/internal/models"
)

func (r *entityResolver) FindChatByID(ctx context.Context, id string) (*model.Chat, error) {
	if r.ChatService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	ownerID, ok := auth.OwnerFrom(ctx)
	if !ok {
		if headerOwner, err := auth.Authenticate(ctx, auth.HeaderFrom(ctx)); err == nil {
			ownerID, _ = auth.OwnerFrom(headerOwner)
			ok = ownerID != ""
		}
	}
	if !ok || id == "" {
		return nil, nil
	}
	chat, _, _, err := r.ChatService.GetChat(ctx, ownerID, id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return chatModel(chat), nil
}

func (r *entityResolver) FindPostByID(ctx context.Context, id string) (*model.Post, error) {
	if r.PostService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	if id == "" {
		return nil, nil
	}
	post, err := r.PostService.GetPost(ctx, id)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return postModel(post), nil
}

func (r *entityResolver) FindUserByID(ctx context.Context, id string) (*model.User, error) {
	if id == "" {
		return nil, nil
	}
	return &model.User{ID: id}, nil
}

func (r *Resolver) Entity() EntityResolver { return &entityResolver{r} }

type entityResolver struct{ *Resolver }
