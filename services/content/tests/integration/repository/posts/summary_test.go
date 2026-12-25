package repository_test

import (
	"testing"
	"time"

	"github.com/kunalPisolkar24/topos/services/content/internal/models"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
	postsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/posts"
	"github.com/kunalPisolkar24/topos/services/content/tests/integration/support"
)

func TestSetSummaryAppliesOnceAndRedeliveryNoops(t *testing.T) {
	repo := newRepository(t)
	ctx := support.TestContext(t)
	created := createPost(t, repo, newPost(author(), "summary-target"))
	if created.SummaryStatus != postmodels.SummaryStatusPending {
		t.Fatalf("created summary_status = %q, want PENDING", created.SummaryStatus)
	}

	applied, err := repo.SetSummary(ctx, created.ID, postsrepo.SetSummaryInput{
		Summary:       "A generated summary.",
		BaseUpdatedAt: created.UpdatedAt,
	})
	if err != nil {
		t.Fatalf("SetSummary: %v", err)
	}
	if !applied {
		t.Fatalf("SetSummary applied = false, want true")
	}

	stored, err := repo.Post(ctx, created.ID)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if stored.Summary != "A generated summary." || stored.SummaryStatus != postmodels.SummaryStatusCompleted {
		t.Errorf("stored summary = (%q, %q), want the generated text COMPLETED", stored.Summary, stored.SummaryStatus)
	}
	if !stored.UpdatedAt.Equal(created.UpdatedAt) {
		t.Errorf("updated_at = %v, want unchanged %v (summary writes are not author edits)", stored.UpdatedAt, created.UpdatedAt)
	}

	// A redelivery carrying different generated text must not overwrite.
	applied, err = repo.SetSummary(ctx, created.ID, postsrepo.SetSummaryInput{
		Summary:       "A different summary.",
		BaseUpdatedAt: created.UpdatedAt,
	})
	if err != nil {
		t.Fatalf("SetSummary(redelivery): %v", err)
	}
	if applied {
		t.Fatalf("SetSummary(redelivery) applied = true, want false")
	}
	stored, err = repo.Post(ctx, created.ID)
	if err != nil {
		t.Fatalf("Post(after redelivery): %v", err)
	}
	if stored.Summary != "A generated summary." {
		t.Errorf("summary after redelivery = %q, want the first writer's text", stored.Summary)
	}
}

func TestSetSummaryStaleBaseConflicts(t *testing.T) {
	repo := newRepository(t)
	ctx := support.TestContext(t)
	created := createPost(t, repo, newPost(author(), "summary-stale"))

	_, err := repo.SetSummary(ctx, created.ID, postsrepo.SetSummaryInput{
		Summary:       "Too late.",
		BaseUpdatedAt: created.UpdatedAt.Add(-time.Minute),
	})
	assertErrorIs(t, err, models.ErrConflict)

	stored, err := repo.Post(ctx, created.ID)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if stored.Summary != "" || stored.SummaryStatus != postmodels.SummaryStatusPending {
		t.Errorf("stored summary = (%q, %q), want untouched PENDING", stored.Summary, stored.SummaryStatus)
	}
}

func TestSetSummaryNotFound(t *testing.T) {
	repo := newRepository(t)
	ctx := support.TestContext(t)

	_, err := repo.SetSummary(ctx, "post-that-does-not-exist", postsrepo.SetSummaryInput{
		Summary:       "Nobody home.",
		BaseUpdatedAt: time.Now(),
	})
	assertErrorIs(t, err, models.ErrNotFound)
}

func TestSetSummaryAlreadyCompletedNoops(t *testing.T) {
	repo := newRepository(t)
	ctx := support.TestContext(t)

	post := newPost(author(), "summary-preset")
	post.Summary = "Preset summary."
	post.SummaryStatus = postmodels.SummaryStatusCompleted
	created := createPost(t, repo, post)

	applied, err := repo.SetSummary(ctx, created.ID, postsrepo.SetSummaryInput{
		Summary:       "Late generation.",
		BaseUpdatedAt: created.UpdatedAt,
	})
	if err != nil {
		t.Fatalf("SetSummary: %v", err)
	}
	if applied {
		t.Fatalf("SetSummary applied = true, want false for an already-completed post")
	}
	stored, err := repo.Post(ctx, created.ID)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if stored.Summary != "Preset summary." {
		t.Errorf("summary = %q, want the preset text untouched", stored.Summary)
	}
}

func TestSetSummaryValidation(t *testing.T) {
	repo := newRepository(t)
	ctx := support.TestContext(t)
	created := createPost(t, repo, newPost(author(), "summary-invalid"))

	for name, in := range map[string]postsrepo.SetSummaryInput{
		"an empty summary fails": {
			Summary:       "",
			BaseUpdatedAt: created.UpdatedAt,
		},
		"a whitespace summary fails": {
			Summary:       "   ",
			BaseUpdatedAt: created.UpdatedAt,
		},
		"a zero base fails": {
			Summary: "Fine text.",
		},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := repo.SetSummary(ctx, created.ID, in); err == nil {
				t.Fatalf("SetSummary(%+v) err = nil, want a validation refusal", in)
			}
		})
	}

	stored, err := repo.Post(ctx, created.ID)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if stored.Summary != "" || stored.SummaryStatus != postmodels.SummaryStatusPending {
		t.Errorf("stored summary = (%q, %q), want untouched PENDING after refused writes", stored.Summary, stored.SummaryStatus)
	}
}
