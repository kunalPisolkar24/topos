package posts

import (
	"fmt"
	"strings"

	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
)

// NormalizeTitle trims a post title and bounds-checks it in bytes.
func NormalizeTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", newValidationError("title", "must not be empty")
	}
	if len(title) > MaxTitleLen {
		return "", newValidationError("title", fmt.Sprintf("must be at most %d bytes", MaxTitleLen))
	}
	return title, nil
}

// NormalizeBody trims a post body and bounds-checks it in bytes.
func NormalizeBody(body string) (string, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return "", newValidationError("body", "must not be empty")
	}
	if len(body) > MaxBodyLen {
		return "", newValidationError("body", fmt.Sprintf("must be at most %d bytes", MaxBodyLen))
	}
	return body, nil
}

// SummaryStatusFor derives the status a create settles into: a
// supplied summary is already completed, anything else waits for the
// summary worker.
func SummaryStatusFor(summary string) SummaryStatus {
	if strings.TrimSpace(summary) != "" {
		return SummaryStatusCompleted
	}
	return SummaryStatusPending
}

// Validate checks the stored shape of a post: the trimmed title and
// body bounds, normalized tags, a known summary status, and an
// author. Slug uniqueness is the repository's concern, not checked here.
func (p Post) Validate() error {
	if _, err := NormalizeTitle(p.Title); err != nil {
		return err
	}
	if _, err := NormalizeBody(p.Body); err != nil {
		return err
	}
	if _, err := tagmodels.NormalizeTags(p.Tags); err != nil {
		return err
	}
	if p.SummaryStatus != "" && !p.SummaryStatus.Valid() {
		return newValidationError("summary_status", fmt.Sprintf("must be a known summary status; got %q", p.SummaryStatus))
	}
	if strings.TrimSpace(p.AuthorID) == "" {
		return newValidationError("author_id", "must not be empty")
	}
	return nil
}
