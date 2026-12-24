package chat

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func ValidateChatTitle(title string) error {
	if err := nonEmpty("title", title); err != nil {
		return err
	}
	return bounded("title", title, MaxTitleLen)
}

func ValidateChatID(chatID string) error {
	return nonEmpty("chat_id", chatID)
}

func ValidateContent(content string) error {
	if err := nonEmpty("content", content); err != nil {
		return err
	}
	return bounded("content", content, MaxContentLen)
}

func (msg Message) ValidateUser() error {
	if err := ValidateChatID(msg.ChatID); err != nil {
		return err
	}
	if msg.Role != RoleUser {
		return &ValidationError{Field: "role", Reason: fmt.Sprintf("must be %q on a user message; got %q", RoleUser, msg.Role)}
	}
	if msg.Analysis != nil {
		return &ValidationError{Field: "analysis", Reason: "must be unset on a user message"}
	}
	return ValidateContent(msg.Content)
}

func (msg Message) ValidateAnalysis() error {
	if err := ValidateChatID(msg.ChatID); err != nil {
		return err
	}
	if msg.Role != RoleAssistant {
		return &ValidationError{Field: "role", Reason: fmt.Sprintf("must be %q on an analysis message; got %q", RoleAssistant, msg.Role)}
	}
	if msg.Content != "" {
		return &ValidationError{Field: "content", Reason: "must be empty on an analysis message"}
	}
	if msg.Analysis == nil {
		return &ValidationError{Field: "analysis", Reason: "is required on an analysis message"}
	}
	if err := nonEmpty("source_message_id", msg.Analysis.SourceMessageID); err != nil {
		return err
	}
	if !msg.Analysis.State.Valid() {
		return &ValidationError{Field: "state", Reason: fmt.Sprintf("must be running, completed, failed, or cancelled; got %q", msg.Analysis.State)}
	}
	if msg.Analysis.Model != ModelSpark && msg.Analysis.Model != ModelFlare {
		return &ValidationError{Field: "model", Reason: fmt.Sprintf("must be spark or flare; got %q", msg.Analysis.Model)}
	}
	if msg.Analysis.State == StateCompleted && msg.Analysis.Result == nil {
		return &ValidationError{Field: "result", Reason: "is required when the state is completed"}
	}
	if msg.Analysis.State == StateFailed && msg.Analysis.Error == "" {
		return &ValidationError{Field: "error", Reason: "is required when the state is failed"}
	}
	return nil
}

func nonEmpty(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return &ValidationError{Field: field, Reason: "must not be empty"}
	}
	return nil
}

func bounded(field, value string, maximum int) error {
	if utf8.RuneCountInString(value) > maximum {
		return &ValidationError{Field: field, Reason: fmt.Sprintf("must be at most %d characters", maximum)}
	}
	return nil
}
