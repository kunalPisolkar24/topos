package interactions

import (
	"fmt"
	"strings"
)

func (i PostInteraction) Validate() error {
	if strings.TrimSpace(i.UserID) == "" {
		return newValidationError("user_id", "must not be empty")
	}
	if strings.TrimSpace(i.PostID) == "" {
		return newValidationError("post_id", "must not be empty")
	}
	if !i.Kind.Valid() {
		return newValidationError("kind", fmt.Sprintf("must be a known interaction kind; got %q", i.Kind))
	}
	return nil
}
