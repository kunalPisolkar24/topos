package graph_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/graph"
	"github.com/kunalPisolkar24/topos/services/content/graph/model"
	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/apierrors"
	auth "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/auth"
	ratelimit "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/ratelimit"
	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	interactionmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/interactions"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/limiter"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	"github.com/kunalPisolkar24/topos/services/content/internal/router"
	chatsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
	interactionsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/interactions"
	postsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/posts"
	tagsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/tags"
	"github.com/kunalPisolkar24/topos/services/content/tests/support"
)

const testAPIKey = "key-0123456789abcdef79"

type denyLimiter struct{}

func (denyLimiter) Consume(context.Context, string, string, int) (limiter.Decision, error) {
	return limiter.Decision{Allowed: false, Limit: 5, Remaining: 0, RetryAfter: 2 * time.Second, ResetAfter: 2 * time.Second}, nil
}

type gqlEnvelope struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message    string         `json:"message"`
		Extensions map[string]any `json:"extensions"`
	} `json:"errors"`
}

func (e gqlEnvelope) errCode() string {
	if len(e.Errors) == 0 {
		return ""
	}
	code, _ := e.Errors[0].Extensions["code"].(string)
	return code
}

func postGraphQL(t *testing.T, baseURL, query string, variables map[string]any, ownerID string) gqlEnvelope {
	t.Helper()
	body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, baseURL+"/graphql", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", testAPIKey)
	if ownerID != "" {
		req.Header.Set("x-user-id", ownerID)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post graphql: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var env gqlEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		t.Fatalf("decode (status %d): %v", resp.StatusCode, err)
	}
	return env
}

func stubService() testsupport.StubService {
	return testsupport.StubService{
		GetChatFunc: func(_ context.Context, ownerID, chatID string) (chatmodels.Chat, []chatmodels.Message, string, error) {
			if chatID != "chat-1" {
				return chatmodels.Chat{}, nil, "", models.ErrNotFound
			}
			return chatmodels.Chat{ID: chatID, UserID: ownerID, Title: "a title", CreatedAt: time.Unix(1, 0).UTC(), UpdatedAt: time.Unix(2, 0).UTC()}, nil, "", nil
		},
	}
}

func newGraphStack(t *testing.T, telemetry observability.Telemetry, rateLimiter limiter.Limiter) string {
	t.Helper()
	limited := ratelimit.NewRateLimiter(rateLimiter, ratelimit.Limits{Read: 5, Create: 5, Write: 5}, zap.NewNop(), telemetry)
	gql := graph.NewServer(graph.NewResolver(stubService(), nil, nil, nil), graph.MiddlewareDeps{RateLimiter: limited, Telemetry: telemetry})
	engine := router.New(router.Dependencies{
		Database:  testsupport.FakeDatabase{},
		GraphQL:   gql,
		APIKey:    testAPIKey,
		Telemetry: telemetry,
		Logger:    zap.NewNop(),
	})
	server := httptest.NewServer(engine)
	t.Cleanup(server.Close)
	return server.URL
}

func TestFederationServiceSDL(t *testing.T) {
	baseURL := newGraphStack(t, observability.NullTelemetry{}, denyLimiter{})

	env := postGraphQL(t, baseURL, `{ _service { sdl } }`, nil, "")
	var out struct {
		Service struct {
			SDL string `json:"sdl"`
		} `json:"_service"`
	}
	if len(env.Errors) > 0 {
		t.Fatalf("_service errors = %+v", env.Errors)
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	if !strings.Contains(out.Service.SDL, "@key(fields:") || !strings.Contains(out.Service.SDL, "type Chat") || !strings.Contains(out.Service.SDL, "extend type User") || !strings.Contains(out.Service.SDL, "likedByMe") {
		t.Fatalf("sdl missing Chat/User key or likedByMe:\n%s", out.Service.SDL)
	}
}

func TestEntitiesResolveChat(t *testing.T) {
	baseURL := newGraphStack(t, observability.NullTelemetry{}, denyLimiter{})
	query := `query($reps: [_Any!]!) { _entities(representations: $reps) { ... on Chat { id title } } }`

	env := postGraphQL(t, baseURL, query, map[string]any{
		"reps": []map[string]any{{"__typename": "Chat", "id": "chat-1"}},
	}, "owner-1")
	var out struct {
		Entities []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"_entities"`
	}
	if len(env.Errors) > 0 {
		t.Fatalf("_entities errors = %+v", env.Errors)
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	if len(out.Entities) != 1 || out.Entities[0].Title != "a title" {
		t.Fatalf("_entities = %+v, want the stub chat", out.Entities)
	}

	for name, tc := range map[string]struct {
		id    string
		owner string
	}{
		"unknown chat": {"chat-404", "owner-1"},
		"no owner":     {"chat-1", ""},
	} {
		t.Run(name, func(t *testing.T) {
			env := postGraphQL(t, baseURL, query, map[string]any{
				"reps": []map[string]any{{"__typename": "Chat", "id": tc.id}},
			}, tc.owner)
			var raw struct {
				Entities []json.RawMessage `json:"_entities"`
			}
			if err := json.Unmarshal(env.Data, &raw); err != nil {
				t.Fatalf("%s: decode data: %v", name, err)
			}
			if len(raw.Entities) != 1 || string(raw.Entities[0]) != "null" {
				t.Fatalf("%s: _entities = %s, want [null]", name, raw.Entities)
			}
		})
	}
}

func TestEntitiesResolveUser(t *testing.T) {
	baseURL := newGraphStack(t, observability.NullTelemetry{}, denyLimiter{})
	query := `query($reps: [_Any!]!) { _entities(representations: $reps) { ... on User { id } } }`

	env := postGraphQL(t, baseURL, query, map[string]any{
		"reps": []map[string]any{
			{"__typename": "User", "id": "user-1"},
			{"__typename": "User", "id": ""},
		},
	}, "")
	var raw struct {
		Entities []json.RawMessage `json:"_entities"`
	}
	if len(env.Errors) > 0 {
		t.Fatalf("_entities errors = %+v", env.Errors)
	}
	if err := json.Unmarshal(env.Data, &raw); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	if len(raw.Entities) != 2 {
		t.Fatalf("_entities = %s, want 2 entities", raw.Entities)
	}
	var user struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw.Entities[0], &user); err != nil || user.ID != "user-1" {
		t.Fatalf("user entity = %s, %v; want the stub user", raw.Entities[0], err)
	}
	if string(raw.Entities[1]) != "null" {
		t.Fatalf("blank-id entity = %s, want null", raw.Entities[1])
	}
}

func TestFieldMiddlewareRateLimitAndTelemetry(t *testing.T) {
	telemetry := &testsupport.RecordingTelemetry{}
	baseURL := newGraphStack(t, telemetry, denyLimiter{})

	env := postGraphQL(t, baseURL, `query { chats { chats { id } } }`, nil, "owner-1")
	if env.errCode() != "RATE_LIMITED" {
		t.Fatalf("chats code = %q, want RATE_LIMITED (errors=%+v)", env.errCode(), env.Errors)
	}
	if len(env.Errors) == 0 || env.Errors[0].Extensions["scope"] != "read" {
		t.Fatalf("rate limit extensions = %+v, want scope read", env.Errors)
	}
	_, _, codes, procedures := telemetry.SnapshotRPC()
	found := false
	for i, procedure := range procedures {
		if procedure == "Query.chats" && codes[i] == observability.RPCStatus("rate_limited") {
			found = true
		}
	}
	if !found {
		t.Fatalf("telemetry procedures = %v codes = %v, want Query.chats rate_limited", procedures, codes)
	}
}

func TestFieldMiddlewareProtectsFields(t *testing.T) {
	baseURL := newGraphStack(t, observability.NullTelemetry{}, denyLimiter{})

	env := postGraphQL(t, baseURL, `query { chatHistory(chatId: "chat-1") { messages { id } } }`, nil, "")
	if env.errCode() != "UNAUTHENTICATED" {
		t.Fatalf("chatHistory without owner code = %q, want UNAUTHENTICATED", env.errCode())
	}
}

func TestServiceErrorsMapToWireCodes(t *testing.T) {
	for name, tc := range map[string]struct {
		err     error
		want    string
		message string
	}{
		"a missing chat":        {err: models.ErrNotFound, want: "NOT_FOUND"},
		"a malformed cursor":    {err: models.ErrInvalidCursor, want: "INVALID_ARGUMENT"},
		"a conflicting message": {err: models.ErrConflict, want: "FAILED_PRECONDITION"},
		"an unreachable source": {err: models.ErrUnavailable, want: "UNAVAILABLE"},
		"a validation failure":  {err: &chatmodels.ValidationError{Field: "title", Reason: "must not be empty"}, want: "INVALID_ARGUMENT", message: "title must not be empty"},
		"an unexpected failure": {err: errors.New("something broke"), want: "INTERNAL"},
	} {
		t.Run(name, func(t *testing.T) {
			service := testsupport.StubService{
				GetChatFunc: func(_ context.Context, _, _ string) (chatmodels.Chat, []chatmodels.Message, string, error) {
					return chatmodels.Chat{}, nil, "", tc.err
				},
			}
			limited := ratelimit.NewRateLimiter(testsupport.AllowAllLimiter{}, ratelimit.Limits{Read: 600, Create: 10, Write: 60}, zap.NewNop(), observability.NullTelemetry{})
			gql := graph.NewServer(graph.NewResolver(service, nil, nil, nil), graph.MiddlewareDeps{RateLimiter: limited, Telemetry: observability.NullTelemetry{}})
			engine := router.New(router.Dependencies{Database: testsupport.FakeDatabase{}, GraphQL: gql, APIKey: testAPIKey, Logger: zap.NewNop(), Telemetry: observability.NullTelemetry{}})
			server := httptest.NewServer(engine)
			t.Cleanup(server.Close)

			env := postGraphQL(t, server.URL, `query { chat(id: "chat-1") { id } }`, nil, "owner-1")
			if env.errCode() != tc.want {
				t.Fatalf("code = %q, want %q (errors=%+v)", env.errCode(), tc.want, env.Errors)
			}
			if tc.message != "" && (len(env.Errors) == 0 || env.Errors[0].Message != tc.message) {
				t.Errorf("message = %+v, want %q", env.Errors, tc.message)
			}
			if tc.want == "INTERNAL" && len(env.Errors) > 0 && strings.Contains(env.Errors[0].Message, "something broke") {
				t.Error("the internal error leaked the underlying detail")
			}
		})
	}
}

func TestSaveAssistantMessageMapsCitationsAndTimestamp(t *testing.T) {
	var captured chatsvc.SaveAssistantMessageInput
	service := testsupport.StubService{
		SaveAssistantMessageFunc: func(_ context.Context, in chatsvc.SaveAssistantMessageInput) (chatmodels.Message, error) {
			captured = in
			return chatmodels.Message{ID: in.MessageID, ChatID: in.ChatID, Role: chatmodels.RoleAssistant, Content: in.Content, CitedPostIDs: in.CitedPostIDs}, nil
		},
	}
	limited := ratelimit.NewRateLimiter(testsupport.AllowAllLimiter{}, ratelimit.Limits{Read: 600, Create: 10, Write: 60}, zap.NewNop(), observability.NullTelemetry{})
	gql := graph.NewServer(graph.NewResolver(service, nil, nil, nil), graph.MiddlewareDeps{RateLimiter: limited, Telemetry: observability.NullTelemetry{}})
	engine := router.New(router.Dependencies{Database: testsupport.FakeDatabase{}, GraphQL: gql, APIKey: testAPIKey, Logger: zap.NewNop(), Telemetry: observability.NullTelemetry{}})
	server := httptest.NewServer(engine)
	t.Cleanup(server.Close)

	query := `mutation($input: SaveAssistantMessageInput!) { saveAssistantMessage(input: $input) { id role content citedPostIds } }`
	createdAt := "2026-03-04T05:06:07Z"
	env := postGraphQL(t, server.URL, query, map[string]any{
		"input": map[string]any{
			"chatId": "chat-1", "messageId": "a1", "content": "grounded answer",
			"citedPostIds": []string{"post-1", "post-2"}, "createdAt": createdAt,
		},
	}, "owner-1")
	if len(env.Errors) > 0 {
		t.Fatalf("errors = %+v", env.Errors)
	}
	if captured.OwnerID != "owner-1" || captured.ChatID != "chat-1" || captured.MessageID != "a1" || captured.Content != "grounded answer" {
		t.Errorf("service input = %+v, want the request and the resolved owner", captured)
	}
	if len(captured.CitedPostIDs) != 2 || captured.CitedPostIDs[1] != "post-2" {
		t.Errorf("citations = %v, want the request citations", captured.CitedPostIDs)
	}
	if want := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC); !captured.CreatedAt.Equal(want) {
		t.Errorf("createdAt = %v, want %v", captured.CreatedAt, want)
	}

	var out struct {
		SaveAssistantMessage struct {
			Role         string   `json:"role"`
			CitedPostIds []string `json:"citedPostIds"`
		} `json:"saveAssistantMessage"`
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	if out.SaveAssistantMessage.Role != "ASSISTANT" {
		t.Errorf("role = %q, want ASSISTANT", out.SaveAssistantMessage.Role)
	}
	if len(out.SaveAssistantMessage.CitedPostIds) != 2 {
		t.Errorf("wire citations = %v, want the stored citations", out.SaveAssistantMessage.CitedPostIds)
	}

	// A malformed createdAt is an invalid argument before the service runs.
	env = postGraphQL(t, server.URL, query, map[string]any{
		"input": map[string]any{"chatId": "chat-1", "content": "x", "createdAt": "not-a-time"},
	}, "owner-1")
	if env.errCode() != "INVALID_ARGUMENT" {
		t.Fatalf("malformed createdAt code = %q, want INVALID_ARGUMENT", env.errCode())
	}
}

func TestResolversRejectACallWithoutAnOwner(t *testing.T) {
	resolver := graph.NewResolver(testsupport.StubService{}, nil, nil, nil)
	ctx := context.Background()

	calls := map[string]func() error{
		"CreateChat": func() error {
			_, err := resolver.Mutation().CreateChat(ctx, "hello")
			return err
		},
		"Chat": func() error {
			_, err := resolver.Query().Chat(ctx, "chat-1")
			return err
		},
		"Chats": func() error {
			_, err := resolver.Query().Chats(ctx, nil, nil)
			return err
		},
		"ChatHistory": func() error {
			_, err := resolver.Query().ChatHistory(ctx, "chat-1", nil, nil)
			return err
		},
		"RenameChat": func() error {
			_, err := resolver.Mutation().RenameChat(ctx, "chat-1", "new")
			return err
		},
		"DeleteChat": func() error {
			_, err := resolver.Mutation().DeleteChat(ctx, "chat-1")
			return err
		},
		"SaveUserMessage": func() error {
			_, err := resolver.Mutation().SaveUserMessage(ctx, model.SaveUserMessageInput{})
			return err
		},
		"SaveAssistantMessage": func() error {
			_, err := resolver.Mutation().SaveAssistantMessage(ctx, model.SaveAssistantMessageInput{})
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(); !errors.Is(err, apierrors.ErrUnauthenticated) {
				t.Fatalf("err = %v, want ErrUnauthenticated", err)
			}
		})
	}
}

func TestNilResolversUnimplemented(t *testing.T) {
	resolver := graph.NewResolver(nil, nil, nil, nil)
	ctx := context.Background()

	if _, err := resolver.Query().Chat(ctx, "chat-1"); !errors.Is(err, apierrors.ErrUnimplemented) {
		t.Fatalf("Chat err = %v, want ErrUnimplemented", err)
	}
	if _, err := resolver.Mutation().CreateChat(ctx, "hello"); !errors.Is(err, apierrors.ErrUnimplemented) {
		t.Fatalf("CreateChat err = %v, want ErrUnimplemented", err)
	}
	if _, err := resolver.Entity().FindChatByID(ctx, "chat-1"); !errors.Is(err, apierrors.ErrUnimplemented) {
		t.Fatalf("FindChatByID err = %v, want ErrUnimplemented", err)
	}
	if _, err := resolver.Query().Post(ctx, "post-1"); !errors.Is(err, apierrors.ErrUnimplemented) {
		t.Fatalf("Post err = %v, want ErrUnimplemented", err)
	}
	if _, err := resolver.Query().Tags(ctx, nil, nil, nil); !errors.Is(err, apierrors.ErrUnimplemented) {
		t.Fatalf("Tags err = %v, want ErrUnimplemented", err)
	}
	if _, err := resolver.Mutation().CreatePost(ctx, model.CreatePostInput{}); !errors.Is(err, apierrors.ErrUnimplemented) {
		t.Fatalf("CreatePost err = %v, want ErrUnimplemented", err)
	}
	if _, err := resolver.Entity().FindPostByID(ctx, "post-1"); !errors.Is(err, apierrors.ErrUnimplemented) {
		t.Fatalf("FindPostByID err = %v, want ErrUnimplemented", err)
	}
	if _, err := resolver.Mutation().RecordPostView(ctx, "post-1"); !errors.Is(err, apierrors.ErrUnimplemented) {
		t.Fatalf("RecordPostView err = %v, want ErrUnimplemented", err)
	}
	if _, err := resolver.Mutation().LikePost(ctx, "post-1"); !errors.Is(err, apierrors.ErrUnimplemented) {
		t.Fatalf("LikePost err = %v, want ErrUnimplemented", err)
	}
	if _, err := resolver.Mutation().SavePost(ctx, "post-1"); !errors.Is(err, apierrors.ErrUnimplemented) {
		t.Fatalf("SavePost err = %v, want ErrUnimplemented", err)
	}
}

// fakePostService is a minimal PostService returning one stored post.
type fakePostService struct {
	post postmodels.Post
}

func (f fakePostService) CreatePost(_ context.Context, _ string, _ postsvc.CreatePostInput) (postmodels.Post, error) {
	return f.post, nil
}

func (f fakePostService) GetPost(_ context.Context, id string) (postmodels.Post, error) {
	if id != f.post.ID {
		return postmodels.Post{}, models.ErrNotFound
	}
	return f.post, nil
}

func (f fakePostService) GetPostBySlug(_ context.Context, slug string) (postmodels.Post, error) {
	if slug != f.post.Slug {
		return postmodels.Post{}, models.ErrNotFound
	}
	return f.post, nil
}

func (f fakePostService) ListPosts(_ context.Context, _ postsvc.ListPostsInput) (postmodels.PostPage, error) {
	return postmodels.PostPage{Posts: []postmodels.Post{f.post}, TotalPosts: 1, TotalPages: 1, Page: 1}, nil
}

func (f fakePostService) ListPostsByAuthor(_ context.Context, authorID string, _ postsvc.ListPostsInput) (postmodels.PostPage, error) {
	if authorID != f.post.AuthorID {
		return postmodels.PostPage{Posts: []postmodels.Post{}}, nil
	}
	return f.ListPosts(context.Background(), postsvc.ListPostsInput{})
}

func (f fakePostService) GetPostsByIDs(_ context.Context, ids []string) ([]postmodels.Post, error) {
	for _, id := range ids {
		if id == f.post.ID {
			return []postmodels.Post{f.post}, nil
		}
	}
	return []postmodels.Post{}, nil
}

func (f fakePostService) ListPostsByTag(_ context.Context, _ string, _ postsvc.ListPostsInput) (postmodels.PostPage, error) {
	return f.ListPosts(context.Background(), postsvc.ListPostsInput{})
}

func (f fakePostService) UpdatePost(_ context.Context, _, _ string, _ postsvc.UpdatePostInput) (postmodels.Post, error) {
	return f.post, nil
}

func (f fakePostService) DeletePost(_ context.Context, _, _ string) error { return nil }

func (f fakePostService) SetSummary(_ context.Context, _ string, _ postsvc.SetSummaryInput) (bool, error) {
	return false, nil
}

type fakeTagService struct{}

func (fakeTagService) GetTags(_ context.Context, _ tagsvc.GetTagsInput) (tagmodels.TagPage, error) {
	return tagmodels.TagPage{Tags: []tagmodels.Tag{{ID: "t1", Name: "golang"}}}, nil
}

// fakeInteractionService is a minimal InteractionService with canned
// states and call accounting for the viewer and memo tests.
type fakeInteractionService struct {
	states      map[string]interactionmodels.State
	statesErr   error
	err         error
	toggleLiked bool
	toggleSaved bool

	recordViewCalls int
	toggleCalls     int
	statesCalls     int
	lastUser        string
}

var _ interactionsvc.InteractionService = (*fakeInteractionService)(nil)

func (f *fakeInteractionService) RecordView(_ context.Context, userID, _ string) error {
	f.recordViewCalls++
	f.lastUser = userID
	return f.err
}

func (f *fakeInteractionService) ToggleLike(_ context.Context, userID, _ string) (bool, error) {
	f.toggleCalls++
	f.lastUser = userID
	return f.toggleLiked, f.err
}

func (f *fakeInteractionService) ToggleSave(_ context.Context, userID, _ string) (bool, error) {
	f.toggleCalls++
	f.lastUser = userID
	return f.toggleSaved, f.err
}

func (f *fakeInteractionService) States(_ context.Context, userID string, postIDs []string) (map[string]interactionmodels.State, error) {
	f.statesCalls++
	f.lastUser = userID
	if f.statesErr != nil {
		return nil, f.statesErr
	}
	out := make(map[string]interactionmodels.State, len(postIDs))
	for _, postID := range postIDs {
		if state, ok := f.states[postID]; ok {
			out[postID] = state
		}
	}
	return out, nil
}

func TestPostQueriesArePublicAndMissingIsNull(t *testing.T) {
	stored := postmodels.Post{
		ID: "post-1", Title: "T", Body: "B", Slug: "t-slug", AuthorID: "author-1",
		Tags: []string{"golang"}, SummaryStatus: postmodels.SummaryStatusPending,
		CreatedAt: time.Unix(1, 0).UTC(), UpdatedAt: time.Unix(2, 0).UTC(),
	}
	resolver := graph.NewResolver(nil, fakePostService{post: stored}, fakeTagService{}, nil)
	ctx := context.Background()

	post, err := resolver.Query().Post(ctx, "post-1")
	if err != nil {
		t.Fatalf("Post without an owner: %v", err)
	}
	if post == nil || post.ID != "post-1" || post.Summary != nil {
		t.Fatalf("post = %+v, want the stored post with a null summary", post)
	}

	missing, err := resolver.Query().Post(ctx, "missing")
	if err != nil || missing != nil {
		t.Fatalf("missing post = %+v, %v; want null without an error", missing, err)
	}

	entity, err := resolver.Entity().FindPostByID(ctx, "post-1")
	if err != nil || entity == nil || entity.ID != "post-1" {
		t.Fatalf("FindPostByID = %+v, %v; want the post entity", entity, err)
	}
	entity, err = resolver.Entity().FindPostByID(ctx, "missing")
	if err != nil || entity != nil {
		t.Fatalf("FindPostByID missing = %+v, %v; want a null entity", entity, err)
	}

	page, err := resolver.Query().Tags(ctx, nil, nil, nil)
	if err != nil || len(page.Tags) != 1 {
		t.Fatalf("Tags without an owner = %+v, %v; want the tag page", page, err)
	}
}

func TestUserPostsArePublicAndAuthorScoped(t *testing.T) {
	stored := postmodels.Post{
		ID: "post-1", Title: "T", Body: "B", Slug: "t-slug", AuthorID: "author-1",
		Tags: []string{"golang"}, SummaryStatus: postmodels.SummaryStatusPending,
		CreatedAt: time.Unix(1, 0).UTC(), UpdatedAt: time.Unix(2, 0).UTC(),
	}
	resolver := graph.NewResolver(nil, fakePostService{post: stored}, fakeTagService{}, nil)
	ctx := context.Background() // no owner asserted: profile posts are public

	page, err := resolver.User().Posts(ctx, &model.User{ID: "author-1"}, nil, nil)
	if err != nil {
		t.Fatalf("User.posts without an owner: %v", err)
	}
	if page == nil || len(page.Posts) != 1 || page.Posts[0].ID != "post-1" || page.TotalPosts != 1 {
		t.Fatalf("User.posts = %+v, want the author's one post", page)
	}

	page, err = resolver.User().Posts(ctx, &model.User{ID: "someone-else"}, nil, nil)
	if err != nil {
		t.Fatalf("User.posts for a post-less user: %v", err)
	}
	if page == nil || len(page.Posts) != 0 || page.TotalPosts != 0 {
		t.Fatalf("User.posts = %+v, want an empty page", page)
	}

	entity, err := resolver.Entity().FindUserByID(ctx, "author-1")
	if err != nil || entity == nil || entity.ID != "author-1" {
		t.Fatalf("FindUserByID = %+v, %v; want the stub user", entity, err)
	}
	entity, err = resolver.Entity().FindUserByID(ctx, "")
	if err != nil || entity != nil {
		t.Fatalf("FindUserByID blank = %+v, %v; want a null entity", entity, err)
	}

	// The stub needs no post service; the posts field does.
	bare := graph.NewResolver(nil, nil, nil, nil)
	if entity, err := bare.Entity().FindUserByID(ctx, "author-1"); err != nil || entity == nil {
		t.Fatalf("FindUserByID without PostService = %+v, %v; want the stub user", entity, err)
	}
	if _, err := bare.User().Posts(ctx, &model.User{ID: "author-1"}, nil, nil); !errors.Is(err, apierrors.ErrUnimplemented) {
		t.Fatalf("User.posts err = %v, want ErrUnimplemented", err)
	}
}

func TestInteractionMutationsUseTheOwner(t *testing.T) {
	fake := &fakeInteractionService{toggleLiked: true}
	resolver := graph.NewResolver(nil, nil, nil, fake)
	ctx := auth.WithOwner(context.Background(), "user-1")

	viewed, err := resolver.Mutation().RecordPostView(ctx, "post-1")
	if err != nil || !viewed {
		t.Fatalf("RecordPostView = %v, %v; want true, nil", viewed, err)
	}
	liked, err := resolver.Mutation().LikePost(ctx, "post-1")
	if err != nil || !liked {
		t.Fatalf("LikePost = %v, %v; want the service toggle answer true, nil", liked, err)
	}
	saved, err := resolver.Mutation().SavePost(ctx, "post-1")
	if err != nil || saved {
		t.Fatalf("SavePost = %v, %v; want the service toggle answer false, nil", saved, err)
	}
	if fake.recordViewCalls != 1 || fake.toggleCalls != 2 {
		t.Errorf("calls = record %d toggle %d, want 1 and 2", fake.recordViewCalls, fake.toggleCalls)
	}
	if fake.lastUser != "user-1" {
		t.Errorf("service user = %q, want the authenticated owner", fake.lastUser)
	}
}

func TestPostInteractionStateFields(t *testing.T) {
	post := &model.Post{ID: "post-1"}
	states := map[string]interactionmodels.State{
		"post-1": {Viewed: true, Liked: true, Saved: true},
	}

	t.Run("no viewer reads unmarked without calling the service", func(t *testing.T) {
		fake := &fakeInteractionService{states: states}
		resolver := graph.NewResolver(nil, nil, nil, fake)

		liked, err := resolver.Post().LikedByMe(context.Background(), post)
		if err != nil || liked {
			t.Fatalf("LikedByMe = %v, %v; want false, nil", liked, err)
		}
		saved, err := resolver.Post().SavedByMe(context.Background(), post)
		if err != nil || saved {
			t.Fatalf("SavedByMe = %v, %v; want false, nil", saved, err)
		}
		if fake.statesCalls != 0 {
			t.Errorf("States calls = %d, want none without a viewer", fake.statesCalls)
		}
	})

	t.Run("an authenticated viewer reads their state", func(t *testing.T) {
		fake := &fakeInteractionService{states: states}
		resolver := graph.NewResolver(nil, nil, nil, fake)
		ctx := auth.WithOwner(context.Background(), "user-1")

		liked, err := resolver.Post().LikedByMe(ctx, post)
		if err != nil || !liked {
			t.Fatalf("LikedByMe = %v, %v; want true, nil", liked, err)
		}
		saved, err := resolver.Post().SavedByMe(ctx, post)
		if err != nil || !saved {
			t.Fatalf("SavedByMe = %v, %v; want true, nil", saved, err)
		}
		if fake.lastUser != "user-1" {
			t.Errorf("States user = %q, want the viewer", fake.lastUser)
		}
	})

	t.Run("a header-only viewer reads their state", func(t *testing.T) {
		fake := &fakeInteractionService{states: states}
		resolver := graph.NewResolver(nil, nil, nil, fake)
		header := http.Header{}
		header.Set("x-user-id", "user-9")
		ctx := auth.WithRequestContext(context.Background(), header, "")

		liked, err := resolver.Post().LikedByMe(ctx, post)
		if err != nil || !liked {
			t.Fatalf("LikedByMe = %v, %v; want true, nil", liked, err)
		}
		if fake.lastUser != "user-9" {
			t.Errorf("States user = %q, want the header viewer", fake.lastUser)
		}
	})

	t.Run("a viewer with no service is unimplemented", func(t *testing.T) {
		resolver := graph.NewResolver(nil, nil, nil, nil)
		ctx := auth.WithOwner(context.Background(), "user-1")

		if _, err := resolver.Post().LikedByMe(ctx, post); !errors.Is(err, apierrors.ErrUnimplemented) {
			t.Fatalf("LikedByMe err = %v, want ErrUnimplemented", err)
		}
	})

	t.Run("service errors propagate", func(t *testing.T) {
		boom := errors.New("mongo down")
		fake := &fakeInteractionService{statesErr: boom}
		resolver := graph.NewResolver(nil, nil, nil, fake)
		ctx := auth.WithOwner(context.Background(), "user-1")

		if _, err := resolver.Post().SavedByMe(ctx, post); !errors.Is(err, boom) {
			t.Fatalf("SavedByMe err = %v, want %v", err, boom)
		}
	})
}

func TestInteractionStateMemoCollapsesOnePost(t *testing.T) {
	stored := postmodels.Post{
		ID: "post-1", Title: "T", Body: "B", Slug: "t-slug", AuthorID: "author-1",
		Tags: []string{"golang"}, SummaryStatus: postmodels.SummaryStatusPending,
		CreatedAt: time.Unix(1, 0).UTC(), UpdatedAt: time.Unix(2, 0).UTC(),
	}
	fake := &fakeInteractionService{states: map[string]interactionmodels.State{
		"post-1": {Liked: true, Saved: true},
	}}

	limited := ratelimit.NewRateLimiter(testsupport.AllowAllLimiter{}, ratelimit.Limits{Read: 5, Create: 5, Write: 5}, zap.NewNop(), observability.NullTelemetry{})
	gql := graph.NewServer(
		graph.NewResolver(nil, fakePostService{post: stored}, nil, fake),
		graph.MiddlewareDeps{RateLimiter: limited, Telemetry: observability.NullTelemetry{}},
	)
	engine := router.New(router.Dependencies{
		Database:  testsupport.FakeDatabase{},
		GraphQL:   gql,
		APIKey:    testAPIKey,
		Telemetry: observability.NullTelemetry{},
		Logger:    zap.NewNop(),
	})
	server := httptest.NewServer(engine)
	t.Cleanup(server.Close)

	query := `query { post(id: "post-1") { id likedByMe savedByMe } }`
	env := postGraphQL(t, server.URL, query, nil, "user-1")
	if len(env.Errors) > 0 {
		t.Fatalf("post query errors = %+v", env.Errors)
	}
	var out struct {
		Post struct {
			Liked bool `json:"likedByMe"`
			Saved bool `json:"savedByMe"`
		} `json:"post"`
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	if !out.Post.Liked || !out.Post.Saved {
		t.Fatalf("post state = %+v, want liked and saved", out.Post)
	}
	if fake.statesCalls != 1 {
		t.Errorf("States calls = %d, want the memo to collapse both fields into one", fake.statesCalls)
	}

	// Without a viewer the same query reads unmarked and never calls States.
	env = postGraphQL(t, server.URL, query, nil, "")
	if len(env.Errors) > 0 {
		t.Fatalf("anonymous post query errors = %+v", env.Errors)
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	if out.Post.Liked || out.Post.Saved {
		t.Fatalf("anonymous post state = %+v, want unmarked", out.Post)
	}
	if fake.statesCalls != 1 {
		t.Errorf("States calls = %d, want no new call without a viewer", fake.statesCalls)
	}
}

func TestInteractionMutationWithoutOwnerIsRefusedByMiddleware(t *testing.T) {
	baseURL := newGraphStack(t, observability.NullTelemetry{}, denyLimiter{})

	env := postGraphQL(t, baseURL, `mutation { likePost(postId: "post-1") }`, nil, "")
	if code := env.errCode(); code != "UNAUTHENTICATED" {
		t.Fatalf("likePost without owner code = %q, want UNAUTHENTICATED (errors=%+v)", code, env.Errors)
	}
}

func TestPostMutationsRejectACallWithoutAnOwner(t *testing.T) {
	resolver := graph.NewResolver(nil, fakePostService{}, fakeTagService{}, &fakeInteractionService{})
	ctx := context.Background()

	calls := map[string]func() error{
		"CreatePost": func() error {
			_, err := resolver.Mutation().CreatePost(ctx, model.CreatePostInput{})
			return err
		},
		"UpdatePost": func() error {
			_, err := resolver.Mutation().UpdatePost(ctx, "post-1", model.UpdatePostInput{})
			return err
		},
		"DeletePost": func() error {
			_, err := resolver.Mutation().DeletePost(ctx, "post-1")
			return err
		},
		"RecordPostView": func() error {
			_, err := resolver.Mutation().RecordPostView(ctx, "post-1")
			return err
		},
		"LikePost": func() error {
			_, err := resolver.Mutation().LikePost(ctx, "post-1")
			return err
		},
		"SavePost": func() error {
			_, err := resolver.Mutation().SavePost(ctx, "post-1")
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(); !errors.Is(err, apierrors.ErrUnauthenticated) {
				t.Fatalf("err = %v, want ErrUnauthenticated", err)
			}
		})
	}
}
