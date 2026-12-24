package models_test

import (
	"strings"
	"testing"

	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
)

func validPost() postmodels.Post {
	return postmodels.Post{
		Title:         "Shipping a GraphQL Gateway",
		Body:          "Apollo Router composes the subgraphs.",
		Slug:          "shipping-a-graphql-gateway-20261224101530.123456789",
		AuthorID:      "user-1",
		Tags:          []string{"graphql", "golang"},
		Summary:       "How Apollo Router federates subgraphs.",
		SummaryStatus: postmodels.SummaryStatusCompleted,
	}
}

func TestNormalizeTitle(t *testing.T) {
	for name, tc := range map[string]struct {
		title   string
		want    string
		wantErr string
	}{
		"a plain title rides":       {title: "Hello", want: "Hello"},
		"a padded title trims":      {title: "  Hello  ", want: "Hello"},
		"the exact bound serves":    {title: strings.Repeat("a", postmodels.MaxTitleLen), want: strings.Repeat("a", postmodels.MaxTitleLen)},
		"over the bound fails":      {title: strings.Repeat("a", postmodels.MaxTitleLen+1), wantErr: "title must be at most 200 bytes"},
		"over the byte bound fails": {title: strings.Repeat("é", 101), wantErr: "title must be at most 200 bytes"},
		"an empty title fails":      {title: "", wantErr: "title must not be empty"},
		"a whitespace title fails":  {title: "   ", wantErr: "title must not be empty"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := postmodels.NormalizeTitle(tc.title)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("NormalizeTitle err = %v, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeTitle(%q) err = %v, want nil", tc.title, err)
			}
			if got != tc.want {
				t.Errorf("NormalizeTitle(%q) = %q, want %q", tc.title, got, tc.want)
			}
		})
	}
}

func TestNormalizeBody(t *testing.T) {
	for name, tc := range map[string]struct {
		body    string
		want    string
		wantErr string
	}{
		"a plain body rides":      {body: "content", want: "content"},
		"a padded body trims":     {body: "  content  ", want: "content"},
		"the exact bound serves":  {body: strings.Repeat("a", postmodels.MaxBodyLen), want: strings.Repeat("a", postmodels.MaxBodyLen)},
		"over the bound fails":    {body: strings.Repeat("a", postmodels.MaxBodyLen+1), wantErr: "body must be at most 1048576 bytes"},
		"an empty body fails":     {body: "", wantErr: "body must not be empty"},
		"a whitespace body fails": {body: "   ", wantErr: "body must not be empty"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := postmodels.NormalizeBody(tc.body)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("NormalizeBody err = %v, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeBody err = %v, want nil", err)
			}
			if got != tc.want {
				t.Errorf("NormalizeBody = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSummaryStatusFor(t *testing.T) {
	for name, tc := range map[string]struct {
		summary string
		want    postmodels.SummaryStatus
	}{
		"a supplied summary is completed": {summary: "already written", want: postmodels.SummaryStatusCompleted},
		"a padded summary is completed":   {summary: "  already written  ", want: postmodels.SummaryStatusCompleted},
		"an empty summary is pending":     {summary: "", want: postmodels.SummaryStatusPending},
		"a whitespace summary is pending": {summary: "   ", want: postmodels.SummaryStatusPending},
	} {
		t.Run(name, func(t *testing.T) {
			if got := postmodels.SummaryStatusFor(tc.summary); got != tc.want {
				t.Errorf("SummaryStatusFor(%q) = %q, want %q", tc.summary, got, tc.want)
			}
		})
	}
}

func TestSummaryStatusValid(t *testing.T) {
	for status, want := range map[postmodels.SummaryStatus]bool{
		postmodels.SummaryStatusPending:   true,
		postmodels.SummaryStatusCompleted: true,
		postmodels.SummaryStatusFailed:    true,
		"":                                false,
		"pending":                         false,
		"DONE":                            false,
	} {
		if got := status.Valid(); got != want {
			t.Errorf("SummaryStatus(%q).Valid() = %v, want %v", status, got, want)
		}
	}
}

func TestPostValidate(t *testing.T) {
	for name, tc := range map[string]struct {
		mutate  func(*postmodels.Post)
		wantErr string
	}{
		"a well-formed post serves": {},
		"an empty summary status serves": {mutate: func(p *postmodels.Post) {
			p.SummaryStatus = ""
		}},
		"an empty title fails": {mutate: func(p *postmodels.Post) {
			p.Title = "  "
		}, wantErr: "title must not be empty"},
		"an empty body fails": {mutate: func(p *postmodels.Post) {
			p.Body = ""
		}, wantErr: "body must not be empty"},
		"an overlong tag fails": {mutate: func(p *postmodels.Post) {
			p.Tags = []string{strings.Repeat("a", 65)}
		}, wantErr: "tags each tag must be at most 64 bytes"},
		"an unknown summary status fails": {mutate: func(p *postmodels.Post) {
			p.SummaryStatus = "DONE"
		}, wantErr: "summary_status must be a known summary status"},
		"an empty author fails": {mutate: func(p *postmodels.Post) {
			p.AuthorID = "  "
		}, wantErr: "author_id must not be empty"},
	} {
		t.Run(name, func(t *testing.T) {
			post := validPost()
			if tc.mutate != nil {
				tc.mutate(&post)
			}
			err := post.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("Validate() = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}
