package interactions

import (
	"fmt"
	"strings"
)

// Validate checks the stored shape of an interaction: a user, a post,
// and a known kind. The server id and timestamp are filled by the
// repository and not checked here.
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
