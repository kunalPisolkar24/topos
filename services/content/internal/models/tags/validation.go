package tags

import (
	"fmt"
	"strings"
)

// ValidateTagName checks one tag name after trimming: it must be
// non-empty and at most MaxTagLen bytes.
func ValidateTagName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return newValidationError("name", "must not be empty")
	}
	if len(name) > MaxTagLen {
		return newValidationError("name", fmt.Sprintf("must be at most %d bytes", MaxTagLen))
	}
	return nil
}

// NormalizeTags trims each tag, drops blanks, and removes duplicates
// while preserving first-seen order, so a stored post carries each tag
// exactly once. It returns a non-nil slice so an untagged post stores
// an empty array rather than null.
func NormalizeTags(tags []string) ([]string, error) {
	cleaned := make([]string, 0, len(tags))
	seen := make(map[string]struct{}, len(tags))
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		if len(tag) > MaxTagLen {
			return nil, newValidationError("tags", fmt.Sprintf("each tag must be at most %d bytes", MaxTagLen))
		}
		if _, dup := seen[tag]; dup {
			continue
		}
		seen[tag] = struct{}{}
		cleaned = append(cleaned, tag)
	}
	if len(cleaned) > MaxTagCount {
		return nil, newValidationError("tags", fmt.Sprintf("must list at most %d tags; got %d", MaxTagCount, len(cleaned)))
	}
	return cleaned, nil
}
