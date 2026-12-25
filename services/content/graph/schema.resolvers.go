package graph

import (
	"context"
	"errors"

	"github.com/kunalPisolkar24/topos/services/content/graph/model"
	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/apierrors"
	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	chatsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
	postsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/posts"
	tagsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/tags"
)

func (r *mutationResolver) CreateChat(ctx context.Context, initialMessage string) (*model.Chat, error) {
	if r.ChatService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	ownerID, err := ownerIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	chat, err := r.ChatService.CreateChat(ctx, ownerID, initialMessage)
	if err != nil {
		return nil, err
	}
	return chatModel(chat), nil
}

func (r *mutationResolver) RenameChat(ctx context.Context, id string, title string) (*model.ChatSummary, error) {
	if r.ChatService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	ownerID, err := ownerIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	summary, err := r.ChatService.RenameChat(ctx, ownerID, id, title)
	if err != nil {
		return nil, err
	}
	return summaryModel(summary), nil
}

func (r *mutationResolver) DeleteChat(ctx context.Context, id string) (bool, error) {
	if r.ChatService == nil {
		return false, apierrors.ErrUnimplemented
	}
	ownerID, err := ownerIDFrom(ctx)
	if err != nil {
		return false, err
	}
	if err := r.ChatService.DeleteChat(ctx, ownerID, id); err != nil {
		return false, err
	}
	return true, nil
}

func (r *mutationResolver) SaveUserMessage(ctx context.Context, input model.SaveUserMessageInput) (*model.Message, error) {
	if r.ChatService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	ownerID, err := ownerIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	createdAt, err := parseTimeInput(input.CreatedAt)
	if err != nil {
		return nil, err
	}
	saved, err := r.ChatService.SaveUserMessage(ctx, chatsvc.SaveUserMessageInput{
		OwnerID:   ownerID,
		ChatID:    input.ChatID,
		MessageID: deref(input.MessageID),
		Content:   input.Content,
		CreatedAt: createdAt,
	})
	if err != nil {
		return nil, err
	}
	return messageModel(saved), nil
}

func (r *mutationResolver) SaveAssistantMessage(ctx context.Context, input model.SaveAssistantMessageInput) (*model.Message, error) {
	if r.ChatService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	ownerID, err := ownerIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	createdAt, err := parseTimeInput(input.CreatedAt)
	if err != nil {
		return nil, err
	}
	saved, err := r.ChatService.SaveAssistantMessage(ctx, chatsvc.SaveAssistantMessageInput{
		OwnerID:      ownerID,
		ChatID:       input.ChatID,
		MessageID:    deref(input.MessageID),
		Content:      input.Content,
		CitedPostIDs: input.CitedPostIds,
		CreatedAt:    createdAt,
	})
	if err != nil {
		return nil, err
	}
	return messageModel(saved), nil
}

func (r *mutationResolver) CreatePost(ctx context.Context, input model.CreatePostInput) (*model.Post, error) {
	if r.PostService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	authorID, err := ownerIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	post, err := r.PostService.CreatePost(ctx, authorID, postsvc.CreatePostInput{
		Title:    input.Title,
		Body:     input.Body,
		Summary:  input.Summary,
		Tags:     input.Tags,
		ImageURL: input.ImageURL,
	})
	if err != nil {
		return nil, err
	}
	return postModel(post), nil
}

func (r *mutationResolver) UpdatePost(ctx context.Context, id string, input model.UpdatePostInput) (*model.Post, error) {
	if r.PostService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	authorID, err := ownerIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	post, err := r.PostService.UpdatePost(ctx, authorID, id, postsvc.UpdatePostInput{
		Title:    input.Title,
		Body:     input.Body,
		Tags:     input.Tags,
		ImageURL: input.ImageURL,
	})
	if err != nil {
		return nil, err
	}
	return postModel(post), nil
}

func (r *mutationResolver) DeletePost(ctx context.Context, id string) (bool, error) {
	if r.PostService == nil {
		return false, apierrors.ErrUnimplemented
	}
	authorID, err := ownerIDFrom(ctx)
	if err != nil {
		return false, err
	}
	if err := r.PostService.DeletePost(ctx, authorID, id); err != nil {
		return false, err
	}
	return true, nil
}

func (r *mutationResolver) RecordPostView(ctx context.Context, postID string) (bool, error) {
	if r.InteractionService == nil {
		return false, apierrors.ErrUnimplemented
	}
	userID, err := ownerIDFrom(ctx)
	if err != nil {
		return false, err
	}
	if err := r.InteractionService.RecordView(ctx, userID, postID); err != nil {
		return false, err
	}
	return true, nil
}

func (r *mutationResolver) LikePost(ctx context.Context, postID string) (bool, error) {
	if r.InteractionService == nil {
		return false, apierrors.ErrUnimplemented
	}
	userID, err := ownerIDFrom(ctx)
	if err != nil {
		return false, err
	}
	return r.InteractionService.ToggleLike(ctx, userID, postID)
}

func (r *mutationResolver) SavePost(ctx context.Context, postID string) (bool, error) {
	if r.InteractionService == nil {
		return false, apierrors.ErrUnimplemented
	}
	userID, err := ownerIDFrom(ctx)
	if err != nil {
		return false, err
	}
	return r.InteractionService.ToggleSave(ctx, userID, postID)
}

func (r *postResolver) LikedByMe(ctx context.Context, obj *model.Post) (bool, error) {
	state, err := r.interactionState(ctx, obj.ID)
	if err != nil {
		return false, err
	}
	return state.Liked, nil
}

func (r *postResolver) SavedByMe(ctx context.Context, obj *model.Post) (bool, error) {
	state, err := r.interactionState(ctx, obj.ID)
	if err != nil {
		return false, err
	}
	return state.Saved, nil
}

func (r *queryResolver) Chat(ctx context.Context, id string) (*model.Chat, error) {
	if r.ChatService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	ownerID, err := ownerIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	chat, messages, cursor, err := r.ChatService.GetChat(ctx, ownerID, id)
	if err != nil {
		return nil, err
	}
	return chatWithMessagesModel(chat, messages, cursor), nil
}

func (r *queryResolver) Chats(ctx context.Context, cursor *string, limit *int) (*model.ChatListPage, error) {
	if r.ChatService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	ownerID, err := ownerIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	page, err := r.ChatService.ListChats(ctx, ownerID, deref(cursor), derefInt(limit))
	if err != nil {
		return nil, err
	}
	out := &model.ChatListPage{
		Chats:      make([]*model.ChatSummary, 0, len(page.Chats)),
		NextCursor: cursorPtr(page.NextCursor),
	}
	for _, summary := range page.Chats {
		out.Chats = append(out.Chats, summaryModel(summary))
	}
	return out, nil
}

func (r *queryResolver) ChatHistory(ctx context.Context, chatID string, cursor *string, limit *int) (*model.ChatHistoryPage, error) {
	if r.ChatService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	ownerID, err := ownerIDFrom(ctx)
	if err != nil {
		return nil, err
	}
	messages, next, err := r.ChatService.GetChatHistory(ctx, chatsvc.GetChatHistoryInput{
		OwnerID: ownerID,
		ChatID:  chatID,
		Cursor:  deref(cursor),
		Limit:   derefInt(limit),
	})
	if err != nil {
		return nil, err
	}
	return &model.ChatHistoryPage{
		Messages:   messagesModel(messages),
		NextCursor: cursorPtr(next),
	}, nil
}

func (r *queryResolver) Post(ctx context.Context, id string) (*model.Post, error) {
	if r.PostService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	post, err := r.PostService.GetPost(ctx, id)
	if errors.Is(err, models.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return postModel(post), nil
}

func (r *queryResolver) PostBySlug(ctx context.Context, slug string) (*model.Post, error) {
	if r.PostService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	post, err := r.PostService.GetPostBySlug(ctx, slug)
	if errors.Is(err, models.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return postModel(post), nil
}

func (r *queryResolver) Posts(ctx context.Context, page *int, limit *int) (*model.PaginatedPosts, error) {
	if r.PostService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	out, err := r.PostService.ListPosts(ctx, postsvc.ListPostsInput{Page: derefInt(page), Limit: derefInt(limit)})
	if err != nil {
		return nil, err
	}
	return postsPageModel(out), nil
}

func (r *queryResolver) PostsByTag(ctx context.Context, tag string, page *int, limit *int) (*model.PaginatedPosts, error) {
	if r.PostService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	out, err := r.PostService.ListPostsByTag(ctx, tag, postsvc.ListPostsInput{Page: derefInt(page), Limit: derefInt(limit)})
	if err != nil {
		return nil, err
	}
	return postsPageModel(out), nil
}

func (r *queryResolver) Tags(ctx context.Context, query *string, cursor *string, limit *int) (*model.TagPage, error) {
	if r.TagService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	page, err := r.TagService.GetTags(ctx, tagsvc.GetTagsInput{
		Query:  deref(query),
		Cursor: deref(cursor),
		Limit:  derefInt(limit),
	})
	if err != nil {
		return nil, err
	}
	return tagPageModel(page), nil
}

func (r *userResolver) Posts(ctx context.Context, obj *model.User, page *int, limit *int) (*model.PaginatedPosts, error) {
	if r.PostService == nil {
		return nil, apierrors.ErrUnimplemented
	}
	out, err := r.PostService.ListPostsByAuthor(ctx, obj.ID, postsvc.ListPostsInput{Page: derefInt(page), Limit: derefInt(limit)})
	if err != nil {
		return nil, err
	}
	return postsPageModel(out), nil
}

func (r *Resolver) Mutation() MutationResolver { return &mutationResolver{r} }

func (r *Resolver) Post() PostResolver { return &postResolver{r} }

func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

func (r *Resolver) User() UserResolver { return &userResolver{r} }

type mutationResolver struct{ *Resolver }
type postResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
type userResolver struct{ *Resolver }
