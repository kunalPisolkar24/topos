package posts_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	postconsumer "github.com/kunalPisolkar24/topos/services/workers/internal/consumers/posts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients"
	aiclient "github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/ai"
	contentclient "github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/content"
)

type fakeContent struct {
	queue       []contentclient.Post
	getErr      error
	getCalls    int
	setApplied  bool
	setErr      error
	setID       string
	setSummary  string
	setBase     time.Time
	markApplied bool
	markErr     error
	markCalls   int
}

var _ postconsumer.ContentClient = (*fakeContent)(nil)

func (f *fakeContent) GetPost(_ context.Context, _ string) (contentclient.Post, error) {
	f.getCalls++
	if len(f.queue) > 0 {
		post := f.queue[0]
		f.queue = f.queue[1:]
		return post, nil
	}
	return contentclient.Post{}, f.getErr
}

func (f *fakeContent) SetSummary(_ context.Context, id, summary string, base time.Time) (bool, error) {
	f.setID = id
	f.setSummary = summary
	f.setBase = base
	return f.setApplied, f.setErr
}

func (f *fakeContent) MarkSummaryFailed(_ context.Context, _ string, _ time.Time) (bool, error) {
	f.markCalls++
	return f.markApplied, f.markErr
}

type fakeAI struct {
	summaryText  string
	summaryErr   error
	summaryCalls int
	indexErr     error
	indexInput   aiclient.IndexInput
	indexKey     string
	indexCalls   int
	deleteErr    error
	deleteID     string
	deleteKey    string
	deleteCalls  int
}

var _ postconsumer.AIClient = (*fakeAI)(nil)

func (f *fakeAI) CreateSummary(_ context.Context, text string) (string, error) {
	f.summaryCalls++
	f.summaryText = text
	return "  Generated summary.  ", f.summaryErr
}

func (f *fakeAI) IndexPost(_ context.Context, in aiclient.IndexInput, key string) error {
	f.indexCalls++
	f.indexInput = in
	f.indexKey = key
	return f.indexErr
}

func (f *fakeAI) DeletePost(_ context.Context, postID, key string) error {
	f.deleteCalls++
	f.deleteID = postID
	f.deleteKey = key
	return f.deleteErr
}

func typedErr(status int) error {
	return &clients.Error{Service: "test", StatusCode: status, Detail: "boom"}
}

func samplePost(status string) contentclient.Post {
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	return contentclient.Post{
		ID:            "post-1",
		Title:         "Hello",
		Body:          "Body text",
		Tags:          []string{"go"},
		Summary:       "Stored summary.",
		SummaryStatus: status,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

func message(eventType, outboxID string) contracts.Message {
	return contracts.Message{
		Topic:     "posts",
		Partition: 1,
		Offset:    42,
		Key:       []byte("post-1"),
		Value:     []byte("post-1"),
		Headers: map[string]string{
			"event_type":   eventType,
			"outbox_id":    outboxID,
			"aggregate_id": "post-1",
			"seq":          "1",
		},
	}
}

func newConsumer(content *fakeContent, ai *fakeAI) *postconsumer.Consumer {
	return postconsumer.New(postconsumer.Dependencies{Content: content, AI: ai})
}

func TestPendingPostGeneratesSetsAndIndexes(t *testing.T) {
	post := samplePost("PENDING")
	post.Body = strings.Repeat("a", 6000)
	content := &fakeContent{queue: []contentclient.Post{post}, setApplied: true}
	ai := &fakeAI{}
	consumer := newConsumer(content, ai)

	if consumer.Name() != "posts" {
		t.Fatalf("name = %q, want posts", consumer.Name())
	}
	if err := consumer.Handle(context.Background(), message("post.created", "evt-1")); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if len([]rune(ai.summaryText)) != 5000 {
		t.Fatalf("summary text runes = %d, want truncated to 5000", len([]rune(ai.summaryText)))
	}
	if content.setID != "post-1" || content.setSummary != "Generated summary." || !content.setBase.Equal(post.UpdatedAt) {
		t.Fatalf("unexpected set summary call: %q %q %v", content.setID, content.setSummary, content.setBase)
	}
	if ai.indexCalls != 1 || ai.indexInput.PostID != "post-1" || ai.indexInput.Summary != "Generated summary." ||
		ai.indexInput.Title != "Hello" || ai.indexKey != "evt-1" {
		t.Fatalf("unexpected index call: %+v key %q calls %d", ai.indexInput, ai.indexKey, ai.indexCalls)
	}
}

func TestCompletedPostIndexesStoredSummaryOnly(t *testing.T) {
	content := &fakeContent{queue: []contentclient.Post{samplePost("COMPLETED")}}
	ai := &fakeAI{}

	err := newConsumer(content, ai).Handle(context.Background(), message("post.updated", "evt-2"))
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if ai.summaryCalls != 0 || content.setID != "" {
		t.Fatalf("summary must not be regenerated: summaryCalls=%d setID=%q", ai.summaryCalls, content.setID)
	}
	if ai.indexCalls != 1 || ai.indexInput.Summary != "Stored summary." {
		t.Fatalf("unexpected index: %+v calls %d", ai.indexInput, ai.indexCalls)
	}
}

func TestFailedPostIndexesWithoutSummary(t *testing.T) {
	content := &fakeContent{queue: []contentclient.Post{samplePost("FAILED")}}
	ai := &fakeAI{}

	err := newConsumer(content, ai).Handle(context.Background(), message("post.updated", "evt-3"))
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if ai.summaryCalls != 0 {
		t.Fatalf("summary calls = %d, want 0", ai.summaryCalls)
	}
	if ai.indexCalls != 1 || ai.indexInput.Summary != "" {
		t.Fatalf("unexpected index: %+v calls %d", ai.indexInput, ai.indexCalls)
	}
}

func TestDeletedPostDeletesFromIndexOnly(t *testing.T) {
	content := &fakeContent{}
	ai := &fakeAI{}
	msg := message("post.deleted", "evt-4")
	msg.Value = nil

	err := newConsumer(content, ai).Handle(context.Background(), msg)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if content.getCalls != 0 || ai.indexCalls != 0 {
		t.Fatalf("delete must not fetch or index: getCalls=%d indexCalls=%d", content.getCalls, ai.indexCalls)
	}
	if ai.deleteCalls != 1 || ai.deleteID != "post-1" || ai.deleteKey != "evt-4" {
		t.Fatalf("unexpected delete: %q %q calls %d", ai.deleteID, ai.deleteKey, ai.deleteCalls)
	}
}

func TestTombstoneWithoutHeadersDeletes(t *testing.T) {
	ai := &fakeAI{}
	msg := contracts.Message{Topic: "posts", Partition: 2, Offset: 5, Key: []byte("post-1")}

	err := newConsumer(&fakeContent{}, ai).Handle(context.Background(), msg)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if ai.deleteCalls != 1 || ai.deleteKey != "posts-2-5" {
		t.Fatalf("unexpected delete: %q calls %d, want fallback key posts-2-5", ai.deleteKey, ai.deleteCalls)
	}
}

func TestMissingPostIsSkipped(t *testing.T) {
	content := &fakeContent{getErr: typedErr(http.StatusNotFound)}
	ai := &fakeAI{}

	err := newConsumer(content, ai).Handle(context.Background(), message("post.created", "evt-5"))
	if err != nil {
		t.Fatalf("Handle: %v, want nil skip", err)
	}
	if ai.summaryCalls != 0 || ai.indexCalls != 0 {
		t.Fatalf("no downstream ai calls expected: %+v", ai)
	}
}

func TestFetchServerErrorIsTransient(t *testing.T) {
	content := &fakeContent{getErr: typedErr(http.StatusServiceUnavailable)}
	err := newConsumer(content, &fakeAI{}).Handle(context.Background(), message("post.created", "evt-6"))
	if err == nil || contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want transient", err)
	}
}

func TestFetchUnauthorizedIsPermanent(t *testing.T) {
	content := &fakeContent{getErr: typedErr(http.StatusUnauthorized)}
	err := newConsumer(content, &fakeAI{}).Handle(context.Background(), message("post.created", "evt-6"))
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent", err)
	}
}

func TestSummaryRejectedMarksFailedAndIsPermanent(t *testing.T) {
	content := &fakeContent{queue: []contentclient.Post{samplePost("PENDING")}, markApplied: true}
	ai := &fakeAI{summaryErr: typedErr(http.StatusUnprocessableEntity)}

	err := newConsumer(content, ai).Handle(context.Background(), message("post.created", "evt-7"))
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent", err)
	}
	if content.markCalls != 1 {
		t.Fatalf("mark calls = %d, want 1", content.markCalls)
	}
	if ai.indexCalls != 0 || content.setID != "" {
		t.Fatalf("must not set or index: %+v set %q", ai.indexInput, content.setID)
	}
}

func TestSummaryServerErrorIsTransientWithoutMark(t *testing.T) {
	content := &fakeContent{queue: []contentclient.Post{samplePost("PENDING")}}
	ai := &fakeAI{summaryErr: typedErr(http.StatusBadGateway)}

	err := newConsumer(content, ai).Handle(context.Background(), message("post.created", "evt-8"))
	if err == nil || contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want transient", err)
	}
	if content.markCalls != 0 {
		t.Fatalf("mark calls = %d, want 0 on transient failure", content.markCalls)
	}
}

func TestEmptyGeneratedSummaryMarksFailed(t *testing.T) {
	content := &fakeContent{queue: []contentclient.Post{samplePost("PENDING")}}
	ai := &fakeAI{}
	ai.summaryErr = nil
	emptyAI := &emptySummaryAI{inner: ai}
	consumer := postconsumer.New(postconsumer.Dependencies{Content: content, AI: emptyAI})

	err := consumer.Handle(context.Background(), message("post.created", "evt-9"))
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent", err)
	}
	if content.markCalls != 1 || content.setID != "" {
		t.Fatalf("want mark failed and no set: marks=%d set=%q", content.markCalls, content.setID)
	}
}

type emptySummaryAI struct{ inner *fakeAI }

func (e *emptySummaryAI) CreateSummary(ctx context.Context, text string) (string, error) {
	return "   ", nil
}

func (e *emptySummaryAI) IndexPost(ctx context.Context, in aiclient.IndexInput, key string) error {
	return e.inner.IndexPost(ctx, in, key)
}

func (e *emptySummaryAI) DeletePost(ctx context.Context, postID, key string) error {
	return e.inner.DeletePost(ctx, postID, key)
}

func TestMarkFailedErrorStaysPermanent(t *testing.T) {
	content := &fakeContent{
		queue:   []contentclient.Post{samplePost("PENDING")},
		markErr: typedErr(http.StatusServiceUnavailable),
	}
	ai := &fakeAI{summaryErr: typedErr(http.StatusUnprocessableEntity)}

	err := newConsumer(content, ai).Handle(context.Background(), message("post.created", "evt-10"))
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent despite mark failure", err)
	}
}

func TestSetSummaryConflictSkipsIndexing(t *testing.T) {
	content := &fakeContent{
		queue:  []contentclient.Post{samplePost("PENDING")},
		setErr: typedErr(http.StatusPreconditionFailed),
	}
	ai := &fakeAI{}

	err := newConsumer(content, ai).Handle(context.Background(), message("post.created", "evt-11"))
	if err != nil {
		t.Fatalf("Handle: %v, want nil skip on 412", err)
	}
	if ai.indexCalls != 0 {
		t.Fatalf("index calls = %d, want 0", ai.indexCalls)
	}
}

func TestSetSummaryNotAppliedRefetchesCompleted(t *testing.T) {
	pending := samplePost("PENDING")
	completed := samplePost("COMPLETED")
	content := &fakeContent{queue: []contentclient.Post{pending, completed}, setApplied: false}
	ai := &fakeAI{}

	err := newConsumer(content, ai).Handle(context.Background(), message("post.created", "evt-12"))
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if content.getCalls != 2 {
		t.Fatalf("get calls = %d, want 2 (initial + refetch)", content.getCalls)
	}
	if ai.indexCalls != 1 || ai.indexInput.Summary != "Stored summary." {
		t.Fatalf("unexpected index: %+v calls %d", ai.indexInput, ai.indexCalls)
	}
}

func TestSetSummaryNotAppliedStillPendingIsTransient(t *testing.T) {
	pending := samplePost("PENDING")
	content := &fakeContent{queue: []contentclient.Post{pending, pending}, setApplied: false}
	ai := &fakeAI{}

	err := newConsumer(content, ai).Handle(context.Background(), message("post.created", "evt-13"))
	if err == nil || contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want transient", err)
	}
	if ai.indexCalls != 0 {
		t.Fatalf("index calls = %d, want 0", ai.indexCalls)
	}
}

func TestIndexConflictIsTransient(t *testing.T) {
	content := &fakeContent{queue: []contentclient.Post{samplePost("COMPLETED")}}
	ai := &fakeAI{indexErr: typedErr(http.StatusConflict)}

	err := newConsumer(content, ai).Handle(context.Background(), message("post.updated", "evt-14"))
	if err == nil || contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want transient on 409", err)
	}
}

func TestIndexValidationIsPermanent(t *testing.T) {
	content := &fakeContent{queue: []contentclient.Post{samplePost("COMPLETED")}}
	ai := &fakeAI{indexErr: typedErr(http.StatusUnprocessableEntity)}

	err := newConsumer(content, ai).Handle(context.Background(), message("post.updated", "evt-15"))
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent on 422", err)
	}
}

func TestMissingPostIDIsPermanent(t *testing.T) {
	msg := contracts.Message{Topic: "posts", Headers: map[string]string{"event_type": "post.created"}}
	err := newConsumer(&fakeContent{}, &fakeAI{}).Handle(context.Background(), msg)
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent", err)
	}
}

func TestUnknownEventTypeIsPermanent(t *testing.T) {
	err := newConsumer(&fakeContent{}, &fakeAI{}).Handle(context.Background(), message("post.published", "evt-16"))
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent", err)
	}
}

func TestUnknownSummaryStatusIsPermanent(t *testing.T) {
	content := &fakeContent{queue: []contentclient.Post{samplePost("BOGUS")}}
	err := newConsumer(content, &fakeAI{}).Handle(context.Background(), message("post.created", "evt-17"))
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent", err)
	}
}

func TestLegacyMessageWithoutHeadersFetchesByValue(t *testing.T) {
	content := &fakeContent{queue: []contentclient.Post{samplePost("COMPLETED")}}
	ai := &fakeAI{}
	msg := contracts.Message{Topic: "posts", Partition: 0, Offset: 3, Value: []byte("post-1")}

	err := newConsumer(content, ai).Handle(context.Background(), msg)
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if ai.indexCalls != 1 || ai.indexKey != "posts-0-3" {
		t.Fatalf("unexpected index: %+v key %q", ai.indexInput, ai.indexKey)
	}
}

func TestDeleteValidationIsPermanent(t *testing.T) {
	ai := &fakeAI{deleteErr: typedErr(http.StatusUnprocessableEntity)}
	msg := message("post.deleted", "evt-19")
	msg.Value = nil

	err := newConsumer(&fakeContent{}, ai).Handle(context.Background(), msg)
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent on 422", err)
	}
}

func TestSetSummaryServerErrorIsTransient(t *testing.T) {
	content := &fakeContent{
		queue:  []contentclient.Post{samplePost("PENDING")},
		setErr: typedErr(http.StatusServiceUnavailable),
	}
	ai := &fakeAI{}

	err := newConsumer(content, ai).Handle(context.Background(), message("post.created", "evt-20"))
	if err == nil || contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want transient on 503", err)
	}
	if ai.indexCalls != 0 {
		t.Fatalf("index calls = %d, want 0", ai.indexCalls)
	}
}

func TestSetSummaryValidationIsPermanent(t *testing.T) {
	content := &fakeContent{
		queue:  []contentclient.Post{samplePost("PENDING")},
		setErr: typedErr(http.StatusBadRequest),
	}
	ai := &fakeAI{}

	err := newConsumer(content, ai).Handle(context.Background(), message("post.created", "evt-21"))
	if err == nil || !contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want permanent on 400", err)
	}
}

func TestRefetchMissingPostSkips(t *testing.T) {
	content := &fakeContent{
		queue:      []contentclient.Post{samplePost("PENDING")},
		getErr:     typedErr(http.StatusNotFound),
		setApplied: false,
	}
	ai := &fakeAI{}

	err := newConsumer(content, ai).Handle(context.Background(), message("post.created", "evt-22"))
	if err != nil {
		t.Fatalf("Handle: %v, want nil skip when the refetch is 404", err)
	}
	if ai.indexCalls != 0 {
		t.Fatalf("index calls = %d, want 0", ai.indexCalls)
	}
}

func TestSummaryTransportErrorIsTransient(t *testing.T) {
	content := &fakeContent{queue: []contentclient.Post{samplePost("PENDING")}}
	ai := &fakeAI{summaryErr: errTransport}

	err := newConsumer(content, ai).Handle(context.Background(), message("post.created", "evt-23"))
	if err == nil || contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want transient on a transport error", err)
	}
	if content.markCalls != 0 {
		t.Fatalf("mark calls = %d, want 0", content.markCalls)
	}
}

var errTransport = errors.New("dial boom")

func TestDeleteServerErrorIsTransient(t *testing.T) {
	ai := &fakeAI{deleteErr: typedErr(http.StatusServiceUnavailable)}
	msg := message("post.deleted", "evt-18")
	msg.Value = nil

	err := newConsumer(&fakeContent{}, ai).Handle(context.Background(), msg)
	if err == nil || contracts.IsPermanent(err) {
		t.Fatalf("err = %v, want transient typed error", err)
	}
}
