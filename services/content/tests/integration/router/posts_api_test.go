package router_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
)

const (
	createPostMutation = `mutation($input: CreatePostInput!) { createPost(input: $input) { id title slug summary summaryStatus authorId tags createdAt } }`
	updatePostMutation = `mutation($id: ID!, $input: UpdatePostInput!) { updatePost(id: $id, input: $input) { id title slug summary summaryStatus } }`
	deletePostMutation = `mutation($id: ID!) { deletePost(id: $id) }`
	postQuery          = `query($id: ID!) { post(id: $id) { id title slug summary summaryStatus authorId tags } }`
	postBySlugQuery    = `query($slug: String!) { postBySlug(slug: $slug) { id title } }`
	postsQuery         = `query($page: Int, $limit: Int) { posts(page: $page, limit: $limit) { posts { id } totalPages currentPage totalPosts } }`
	postsByTagQuery    = `query($tag: String!, $page: Int, $limit: Int) { postsByTag(tag: $tag, page: $page, limit: $limit) { posts { id } totalPosts } }`
	tagsQuery          = `query($query: String, $limit: Int) { tags(query: $query, limit: $limit) { tags { id name } nextCursor } }`
	recordViewMutation = `mutation($postId: ID!) { recordPostView(postId: $postId) }`
	likePostMutation   = `mutation($postId: ID!) { likePost(postId: $postId) }`
	savePostMutation   = `mutation($postId: ID!) { savePost(postId: $postId) }`
	postStateQuery     = `query($id: ID!) { post(id: $id) { id likedByMe savedByMe } }`
	postsStateQuery    = `query { posts(page: 1, limit: 50) { posts { id likedByMe savedByMe } } }`
)

type postPayload struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	Slug          string   `json:"slug"`
	Summary       *string  `json:"summary"`
	SummaryStatus *string  `json:"summaryStatus"`
	AuthorID      string   `json:"authorId"`
	Tags          []string `json:"tags"`
}

func decodePost(t *testing.T, env gqlEnvelope, field string) postPayload {
	t.Helper()
	mustData(t, env)
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(env.Data, &raw); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	var post postPayload
	if err := json.Unmarshal(raw[field], &post); err != nil {
		t.Fatalf("decode %s: %v", field, err)
	}
	return post
}

func TestPostsEndToEnd(t *testing.T) {
	stack := newStack(t)
	ownerID := owner()
	tag := "e2etag-" + uuid.NewString()[:8]
	title := "E2E Post " + uuid.NewString()[:8]

	// Mutations require an owner.
	env := stack.authed(t, "", createPostMutation, map[string]any{
		"input": map[string]any{"title": title, "body": "body"},
	})
	if code := env.errCode(); code != "UNAUTHENTICATED" {
		t.Fatalf("createPost without owner code = %q, want UNAUTHENTICATED", code)
	}

	env = stack.authed(t, ownerID, createPostMutation, map[string]any{
		"input": map[string]any{
			"title": title, "body": "the body", "summary": "short version",
			"tags": []string{tag},
		},
	})
	created := decodePost(t, env, "createPost")
	if created.ID == "" || created.AuthorID != ownerID {
		t.Fatalf("created post = %+v, want the author's new post", created)
	}
	if created.SummaryStatus == nil || *created.SummaryStatus != "COMPLETED" {
		t.Errorf("summaryStatus = %v, want COMPLETED for a supplied summary", created.SummaryStatus)
	}
	if !strings.HasPrefix(created.Slug, "e2e-post-") {
		t.Errorf("slug = %q, want the title-derived slug", created.Slug)
	}

	// Reads are public: API key only, no owner header.
	env = stack.authed(t, "", postQuery, map[string]any{"id": created.ID})
	if post := decodePost(t, env, "post"); post.ID != created.ID {
		t.Errorf("public post = %+v, want the created post", post)
	}
	env = stack.authed(t, "", postBySlugQuery, map[string]any{"slug": created.Slug})
	if post := decodePost(t, env, "postBySlug"); post.ID != created.ID {
		t.Errorf("postBySlug = %+v, want the created post", post)
	}
	env = stack.authed(t, "", postQuery, map[string]any{"id": "missing-" + uuid.NewString()})
	mustData(t, env)
	var missing struct {
		Post *postPayload `json:"post"`
	}
	if err := json.Unmarshal(env.Data, &missing); err != nil {
		t.Fatalf("decode missing post: %v", err)
	}
	if missing.Post != nil {
		t.Errorf("missing post = %+v, want null", missing.Post)
	}

	// Lists and tags.
	env = stack.authed(t, "", postsByTagQuery, map[string]any{"tag": tag, "page": 1, "limit": 10})
	mustData(t, env)
	var byTag struct {
		PostsByTag struct {
			Posts      []postPayload `json:"posts"`
			TotalPosts int           `json:"totalPosts"`
		} `json:"postsByTag"`
	}
	if err := json.Unmarshal(env.Data, &byTag); err != nil {
		t.Fatalf("decode postsByTag: %v", err)
	}
	if byTag.PostsByTag.TotalPosts != 1 || len(byTag.PostsByTag.Posts) != 1 {
		t.Fatalf("postsByTag = %+v, want the one tagged post", byTag.PostsByTag)
	}

	env = stack.authed(t, "", tagsQuery, map[string]any{"query": tag, "limit": 10})
	mustData(t, env)
	var tagsOut struct {
		Tags struct {
			Tags []struct {
				Name string `json:"name"`
			} `json:"tags"`
		} `json:"tags"`
	}
	if err := json.Unmarshal(env.Data, &tagsOut); err != nil {
		t.Fatalf("decode tags: %v", err)
	}
	if len(tagsOut.Tags.Tags) != 1 || tagsOut.Tags.Tags[0].Name != tag {
		t.Errorf("tags search = %+v, want the ensured tag", tagsOut.Tags.Tags)
	}

	// Another author cannot modify the post.
	env = stack.authed(t, owner(), updatePostMutation, map[string]any{
		"id": created.ID, "input": map[string]any{"title": "Hijacked"},
	})
	if code := env.errCode(); code != "FORBIDDEN" {
		t.Fatalf("updatePost by another author code = %q, want FORBIDDEN", code)
	}

	// The author can; a title change regenerates the slug and clears the summary.
	env = stack.authed(t, ownerID, updatePostMutation, map[string]any{
		"id": created.ID, "input": map[string]any{"title": "Renamed " + uuid.NewString()[:8]},
	})
	updated := decodePost(t, env, "updatePost")
	if updated.Slug == created.Slug {
		t.Errorf("slug = %q, want a regenerated slug after the title change", updated.Slug)
	}
	if updated.Summary != nil {
		t.Errorf("summary = %q, want null after the summary went stale", *updated.Summary)
	}
	if updated.SummaryStatus == nil || *updated.SummaryStatus != "PENDING" {
		t.Errorf("summaryStatus = %v, want PENDING", updated.SummaryStatus)
	}

	// Delete is author-gated too, then the post reads as missing.
	env = stack.authed(t, owner(), deletePostMutation, map[string]any{"id": created.ID})
	if code := env.errCode(); code != "FORBIDDEN" {
		t.Fatalf("deletePost by another author code = %q, want FORBIDDEN", code)
	}
	env = stack.authed(t, ownerID, deletePostMutation, map[string]any{"id": created.ID})
	mustData(t, env)
	var deleted struct {
		DeletePost bool `json:"deletePost"`
	}
	if err := json.Unmarshal(env.Data, &deleted); err != nil {
		t.Fatalf("decode deletePost: %v", err)
	}
	if !deleted.DeletePost {
		t.Error("deletePost = false, want true")
	}

	env = stack.authed(t, "", postQuery, map[string]any{"id": created.ID})
	mustData(t, env)
	if err := json.Unmarshal(env.Data, &missing); err != nil {
		t.Fatalf("decode deleted post: %v", err)
	}
	if missing.Post != nil {
		t.Errorf("deleted post = %+v, want null", missing.Post)
	}
}

func TestPostsListReturnsTotals(t *testing.T) {
	stack := newStack(t)
	ownerID := owner()

	for i := 0; i < 3; i++ {
		env := stack.authed(t, ownerID, createPostMutation, map[string]any{
			"input": map[string]any{
				"title": fmt.Sprintf("List Post %s %d", uuid.NewString()[:8], i),
				"body":  "body",
			},
		})
		mustData(t, env)
	}

	env := stack.authed(t, "", postsQuery, map[string]any{"page": 1, "limit": 2})
	mustData(t, env)
	var out struct {
		Posts struct {
			Posts       []postPayload `json:"posts"`
			TotalPages  int           `json:"totalPages"`
			CurrentPage int           `json:"currentPage"`
			TotalPosts  int           `json:"totalPosts"`
		} `json:"posts"`
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("decode posts: %v", err)
	}
	if out.Posts.CurrentPage != 1 || len(out.Posts.Posts) != 2 {
		t.Errorf("posts page = %+v, want 2 posts at page 1", out.Posts)
	}
	if out.Posts.TotalPosts < 3 || out.Posts.TotalPages != (out.Posts.TotalPosts+1)/2 {
		t.Errorf("posts totals = %+v, want consistent offset totals", out.Posts)
	}
}

func TestUserPostsViaEntities(t *testing.T) {
	stack := newStack(t)
	authorID := owner()
	otherID := owner()

	for i := 0; i < 2; i++ {
		env := stack.authed(t, authorID, createPostMutation, map[string]any{
			"input": map[string]any{
				"title": fmt.Sprintf("Author Post %s %d", uuid.NewString()[:8], i),
				"body":  "body",
			},
		})
		mustData(t, env)
	}
	env := stack.authed(t, otherID, createPostMutation, map[string]any{
		"input": map[string]any{
			"title": "Other Post " + uuid.NewString()[:8],
			"body":  "body",
		},
	})
	mustData(t, env)

	// The gateway reaches User.posts through _entities; no owner header
	// is asserted because profile posts are publicly readable.
	entitiesQuery := `query($reps: [_Any!]!) { _entities(representations: $reps) { ... on User { id posts(page: 1, limit: 1) { posts { id authorId } totalPosts totalPages currentPage } } } }`
	type userEntity struct {
		ID    string `json:"id"`
		Posts struct {
			Posts       []postPayload `json:"posts"`
			TotalPosts  int           `json:"totalPosts"`
			TotalPages  int           `json:"totalPages"`
			CurrentPage int           `json:"currentPage"`
		} `json:"posts"`
	}
	decode := func(t *testing.T, env gqlEnvelope) []userEntity {
		t.Helper()
		mustData(t, env)
		var out struct {
			Entities []userEntity `json:"_entities"`
		}
		if err := json.Unmarshal(env.Data, &out); err != nil {
			t.Fatalf("decode _entities: %v", err)
		}
		return out.Entities
	}

	entities := decode(t, stack.authed(t, "", entitiesQuery, map[string]any{
		"reps": []map[string]any{{"__typename": "User", "id": authorID}},
	}))
	if len(entities) != 1 || entities[0].ID != authorID {
		t.Fatalf("entities = %+v, want the requested user", entities)
	}
	if got := entities[0].Posts; len(got.Posts) != 1 || got.Posts[0].AuthorID != authorID || got.TotalPosts != 2 || got.TotalPages != 2 || got.CurrentPage != 1 {
		t.Errorf("User.posts = %+v, want one of the author's two posts with page totals", got)
	}

	// An author with no posts resolves to an empty page, not an error.
	entities = decode(t, stack.authed(t, "", entitiesQuery, map[string]any{
		"reps": []map[string]any{{"__typename": "User", "id": "nobody-" + uuid.NewString()}},
	}))
	if len(entities) != 1 || len(entities[0].Posts.Posts) != 0 || entities[0].Posts.TotalPosts != 0 {
		t.Errorf("User.posts for a post-less user = %+v, want an empty page", entities)
	}
}

type postState struct {
	ID        string `json:"id"`
	LikedByMe bool   `json:"likedByMe"`
	SavedByMe bool   `json:"savedByMe"`
}

func decodeBool(t *testing.T, env gqlEnvelope, field string) bool {
	t.Helper()
	mustData(t, env)
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(env.Data, &raw); err != nil {
		t.Fatalf("decode data: %v", err)
	}
	var value bool
	if err := json.Unmarshal(raw[field], &value); err != nil {
		t.Fatalf("decode %s: %v", field, err)
	}
	return value
}

func decodePostState(t *testing.T, env gqlEnvelope) postState {
	t.Helper()
	mustData(t, env)
	var out struct {
		Post postState `json:"post"`
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("decode post: %v", err)
	}
	return out.Post
}

func TestPostInteractionsEndToEnd(t *testing.T) {
	stack := newStack(t)
	authorID := owner()
	viewerID := owner()

	env := stack.authed(t, authorID, createPostMutation, map[string]any{
		"input": map[string]any{
			"title": "Interaction Post " + uuid.NewString()[:8],
			"body":  "body",
		},
	})
	created := decodePost(t, env, "createPost")

	// Interaction mutations require an owner.
	env = stack.authed(t, "", likePostMutation, map[string]any{"postId": created.ID})
	if code := env.errCode(); code != "UNAUTHENTICATED" {
		t.Fatalf("likePost without owner code = %q, want UNAUTHENTICATED", code)
	}

	// Viewing is idempotent: the second record answers true again.
	for i := 0; i < 2; i++ {
		env = stack.authed(t, viewerID, recordViewMutation, map[string]any{"postId": created.ID})
		if got := decodeBool(t, env, "recordPostView"); !got {
			t.Fatalf("recordPostView #%d = false, want true", i+1)
		}
	}

	if got := decodeBool(t, stack.authed(t, viewerID, likePostMutation, map[string]any{"postId": created.ID}), "likePost"); !got {
		t.Error("likePost = false, want true for a newly liked post")
	}
	if got := decodeBool(t, stack.authed(t, viewerID, savePostMutation, map[string]any{"postId": created.ID}), "savePost"); !got {
		t.Error("savePost = false, want true for a newly saved post")
	}

	// Public reads personalize only when a viewer is identified.
	if state := decodePostState(t, stack.authed(t, "", postStateQuery, map[string]any{"id": created.ID})); state.LikedByMe || state.SavedByMe {
		t.Errorf("anonymous state = %+v, want unmarked", state)
	}
	if state := decodePostState(t, stack.authed(t, authorID, postStateQuery, map[string]any{"id": created.ID})); state.LikedByMe || state.SavedByMe {
		t.Errorf("author state = %+v, want unmarked", state)
	}
	if state := decodePostState(t, stack.authed(t, viewerID, postStateQuery, map[string]any{"id": created.ID})); !state.LikedByMe || !state.SavedByMe {
		t.Errorf("viewer state = %+v, want liked and saved", state)
	}

	// The state fields also resolve inside list pages.
	env = stack.authed(t, viewerID, postsStateQuery, nil)
	mustData(t, env)
	var list struct {
		Posts struct {
			Posts []postState `json:"posts"`
		} `json:"posts"`
	}
	if err := json.Unmarshal(env.Data, &list); err != nil {
		t.Fatalf("decode posts: %v", err)
	}
	found := false
	for _, post := range list.Posts.Posts {
		if post.ID == created.ID {
			found = true
			if !post.LikedByMe || !post.SavedByMe {
				t.Errorf("list state = %+v, want liked and saved", post)
			}
		}
	}
	if !found {
		t.Fatalf("posts list = %+v, want the created post present", list.Posts.Posts)
	}

	// Toggling the like off answers false and clears only that state.
	if got := decodeBool(t, stack.authed(t, viewerID, likePostMutation, map[string]any{"postId": created.ID}), "likePost"); got {
		t.Error("second likePost = true, want false for an unliked post")
	}
	if state := decodePostState(t, stack.authed(t, viewerID, postStateQuery, map[string]any{"id": created.ID})); state.LikedByMe || !state.SavedByMe {
		t.Errorf("viewer state after unlike = %+v, want unliked but saved", state)
	}
}
