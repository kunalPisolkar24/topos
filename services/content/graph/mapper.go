package graph

import (
	"context"
	"time"

	"github.com/kunalPisolkar24/topos/services/content/graph/model"
	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/apierrors"
	auth "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/auth"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
)

func formatTime(t time.Time) string {
	return t.Format(time.RFC3339Nano)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefInt(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

// parseTimeInput reads an optional RFC3339 timestamp input; an absent
// input stays the zero time, which the repository stamps at insert.
func parseTimeInput(s *string) (time.Time, error) {
	if s == nil || *s == "" {
		return time.Time{}, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, *s)
	if err != nil {
		return time.Time{}, apierrors.ErrInvalidArgument
	}
	return parsed, nil
}

func cursorPtr(cursor string) *string {
	if cursor == "" {
		return nil
	}
	return &cursor
}

func chatModel(chat chatmodels.Chat) *model.Chat {
	return &model.Chat{
		ID:        chat.ID,
		Title:     chat.Title,
		CreatedAt: formatTime(chat.CreatedAt),
		UpdatedAt: formatTime(chat.UpdatedAt),
		Messages:  []*model.Message{},
	}
}

func chatWithMessagesModel(chat chatmodels.Chat, messages []chatmodels.Message, cursor string) *model.Chat {
	out := chatModel(chat)
	out.Messages = messagesModel(messages)
	out.NextCursor = cursorPtr(cursor)
	return out
}

func summaryModel(summary chatmodels.ChatSummary) *model.ChatSummary {
	return &model.ChatSummary{
		ID:        summary.ID,
		Title:     summary.Title,
		UpdatedAt: formatTime(summary.UpdatedAt),
	}
}

func messageModel(message chatmodels.Message) *model.Message {
	citations := message.CitedPostIDs
	if citations == nil {
		citations = []string{}
	}
	return &model.Message{
		ID:           message.ID,
		ChatID:       message.ChatID,
		Role:         roleModel(message.Role),
		Content:      message.Content,
		CitedPostIds: citations,
		CreatedAt:    formatTime(message.CreatedAt),
	}
}

func messagesModel(messages []chatmodels.Message) []*model.Message {
	out := make([]*model.Message, 0, len(messages))
	for _, message := range messages {
		out = append(out, messageModel(message))
	}
	return out
}

func postModel(post postmodels.Post) *model.Post {
	tags := post.Tags
	if tags == nil {
		tags = []string{}
	}
	return &model.Post{
		ID:            post.ID,
		Title:         post.Title,
		Body:          post.Body,
		Slug:          post.Slug,
		ImageURL:      post.ImageURL,
		Summary:       summaryPtr(post.Summary),
		SummaryStatus: summaryStatusModel(post.SummaryStatus),
		AuthorID:      post.AuthorID,
		ApprovedByID:  strPtrOrNil(post.ApprovedByID),
		Tags:          tags,
		CreatedAt:     formatTime(post.CreatedAt),
		UpdatedAt:     formatTime(post.UpdatedAt),
	}
}

func postsPageModel(page postmodels.PostPage) *model.PaginatedPosts {
	posts := make([]*model.Post, 0, len(page.Posts))
	for _, post := range page.Posts {
		posts = append(posts, postModel(post))
	}
	return &model.PaginatedPosts{
		Posts:       posts,
		TotalPages:  page.TotalPages,
		CurrentPage: page.Page,
		TotalPosts:  int(page.TotalPosts),
	}
}

func tagPageModel(page tagmodels.TagPage) *model.TagPage {
	tags := make([]*model.Tag, 0, len(page.Tags))
	for _, tag := range page.Tags {
		tags = append(tags, &model.Tag{ID: tag.ID, Name: tag.Name})
	}
	return &model.TagPage{Tags: tags, NextCursor: cursorPtr(page.NextCursor)}
}

func summaryPtr(summary string) *string {
	if summary == "" {
		return nil
	}
	return &summary
}

func summaryStatusModel(status postmodels.SummaryStatus) *model.SummaryStatus {
	if !status.Valid() {
		return nil
	}
	out := model.SummaryStatus(status)
	return &out
}

func strPtrOrNil(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func roleModel(role chatmodels.Role) model.MessageRole {
	if role == chatmodels.RoleAssistant {
		return model.MessageRoleAssistant
	}
	return model.MessageRoleUser
}

// optionalOwnerID reads the viewer id when one is identified — by
// the field middleware or, on public reads it never authenticated, by
// the x-user-id header. Absence is not an error: public fields
// personalize when a viewer is present and stay neutral when not.
func optionalOwnerID(ctx context.Context) (string, bool) {
	if ownerID, ok := auth.OwnerFrom(ctx); ok {
		return ownerID, true
	}
	authed, err := auth.Authenticate(ctx, auth.HeaderFrom(ctx))
	if err != nil {
		return "", false
	}
	return auth.OwnerFrom(authed)
}

// ownerIDFrom reads the owner id the field middleware put on the
// context; a missing owner means the middleware did not authenticate
// this field, which is an unauthenticated refusal either way.
func ownerIDFrom(ctx context.Context) (string, error) {
	ownerID, ok := auth.OwnerFrom(ctx)
	if !ok {
		return "", apierrors.ErrUnauthenticated
	}
	return ownerID, nil
}
