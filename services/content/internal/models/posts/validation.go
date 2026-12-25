package posts

import (
	"fmt"
	"strings"

	tagmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/tags"
)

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

func SummaryStatusFor(summary string) SummaryStatus {
	if strings.TrimSpace(summary) != "" {
		return SummaryStatusCompleted
	}
	return SummaryStatusPending
}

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
