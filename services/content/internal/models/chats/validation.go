package chats

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func ValidateChatTitle(title string) error {
	return validateText("title", title, MaxTitleLen)
}

func ValidateChatID(chatID string) error {
	return nonEmpty("chat_id", chatID)
}

func ValidateContent(content string) error {
	return validateText("content", content, MaxContentLen)
}

func (msg Message) ValidateUser() error {
	if err := msg.checkEnvelope(RoleUser, "a user message"); err != nil {
		return err
	}
	if len(msg.CitedPostIDs) > 0 {
		return newValidationError("cited_post_ids", "must be unset on a user message")
	}
	return ValidateContent(msg.Content)
}

func (msg Message) ValidateAssistant() error {
	if err := msg.checkEnvelope(RoleAssistant, "an assistant message"); err != nil {
		return err
	}
	if err := ValidateContent(msg.Content); err != nil {
		return err
	}
	return validateCitedPostIDs(msg.CitedPostIDs)
}

// checkEnvelope is the shared start of both message validators: the chat id
// must be present and the role must be the one the validator is for.
func (msg Message) checkEnvelope(want Role, where string) error {
	if err := ValidateChatID(msg.ChatID); err != nil {
		return err
	}
	if msg.Role != want {
		return newValidationError("role", fmt.Sprintf("must be %q on %s; got %q", want, where, msg.Role))
	}
	return nil
}

// NormalizeCitedPostIDs trims each id, drops blanks, and removes duplicates
// while preserving first-seen order, so a stored message carries each cited
// post exactly once. It returns nil when nothing survives.
func NormalizeCitedPostIDs(ids []string) []string {
	normalized, _ := normalizeCitedPostIDs(ids)
	return normalized
}

// normalizeCitedPostIDs is the single-pass core of NormalizeCitedPostIDs; it
// also reports whether any entry was blank, which validation must reject
// even though normalization itself drops blanks.
func normalizeCitedPostIDs(ids []string) ([]string, bool) {
	var normalized []string
	blank := false
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			blank = true
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		normalized = append(normalized, id)
	}
	return normalized, blank
}

func validateCitedPostIDs(ids []string) error {
	normalized, blank := normalizeCitedPostIDs(ids)
	if blank {
		return newValidationError("cited_post_ids", "entries must not be empty")
	}
	if count := len(normalized); count > MaxCitedPostIDs {
		return newValidationError("cited_post_ids", fmt.Sprintf("must list at most %d posts; got %d", MaxCitedPostIDs, count))
	}
	return nil
}

func validateText(field, value string, maximum int) error {
	if err := nonEmpty(field, value); err != nil {
		return err
	}
	return bounded(field, value, maximum)
}

func nonEmpty(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return newValidationError(field, "must not be empty")
	}
	return nil
}

func bounded(field, value string, maximum int) error {
	if utf8.RuneCountInString(value) > maximum {
		return newValidationError(field, fmt.Sprintf("must be at most %d characters", maximum))
	}
	return nil
}
