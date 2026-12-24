package models_test

import (
	"testing"

	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
)

func TestMarkSummaryStale(t *testing.T) {
	post := validPost()
	post.MarkSummaryStale()

	if post.Summary != "" {
		t.Errorf("summary = %q, want cleared", post.Summary)
	}
	if post.SummaryStatus != postmodels.SummaryStatusPending {
		t.Errorf("summary status = %q, want %q", post.SummaryStatus, postmodels.SummaryStatusPending)
	}
}

func TestNormalizePage(t *testing.T) {
	for name, tc := range map[string]struct {
		page      int
		limit     int
		wantPage  int
		wantLimit int
	}{
		"an unset page and limit take the defaults":   {page: 0, limit: 0, wantPage: postmodels.DefaultPage, wantLimit: postmodels.DefaultPostsLimit},
		"a negative page and limit take the defaults": {page: -3, limit: -5, wantPage: postmodels.DefaultPage, wantLimit: postmodels.DefaultPostsLimit},
		"an in-range request rides unchanged":         {page: 3, limit: 10, wantPage: 3, wantLimit: 10},
		"the first page at the limit cap rides":       {page: postmodels.DefaultPage, limit: postmodels.MaxPostsLimit, wantPage: postmodels.DefaultPage, wantLimit: postmodels.MaxPostsLimit},
		"a page over the cap clamps":                  {page: postmodels.MaxPage + 1, limit: 10, wantPage: postmodels.MaxPage, wantLimit: 10},
		"a limit over the cap clamps":                 {page: 1, limit: postmodels.MaxPostsLimit + 1, wantPage: 1, wantLimit: postmodels.MaxPostsLimit},
		"the page cap holds exactly":                  {page: postmodels.MaxPage, limit: 1, wantPage: postmodels.MaxPage, wantLimit: 1},
	} {
		t.Run(name, func(t *testing.T) {
			page, limit := postmodels.NormalizePage(tc.page, tc.limit)
			if page != tc.wantPage || limit != tc.wantLimit {
				t.Errorf("NormalizePage(%d, %d) = (%d, %d), want (%d, %d)", tc.page, tc.limit, page, limit, tc.wantPage, tc.wantLimit)
			}
		})
	}
}
