package utils

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func Duration(source Source, key string, target *time.Duration) error {
	raw, ok := source.Get(key)
	if !ok {
		return nil
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	value, err := time.ParseDuration(trimmed)
	if err != nil || value <= 0 {
		return fmt.Errorf("config: %s must be a positive duration; got %q", key, trimmed)
	}
	*target = value
	return nil
}

func PositiveInt(source Source, key string, fallback int) (int, error) {
	raw, ok := source.Get(key)
	if !ok {
		return fallback, nil
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fallback, nil
	}
	value, err := strconv.ParseInt(trimmed, 10, 32)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("config: %s must be a positive integer; got %q", key, trimmed)
	}
	return int(value), nil
}

func CappedInt(source Source, key string, fallback, max int) (int, error) {
	value, err := PositiveInt(source, key, fallback)
	if err != nil {
		return 0, err
	}
	if value > max {
		return 0, fmt.Errorf("config: %s must not exceed %d; got %d", key, max, value)
	}
	return value, nil
}

func Trimmed(source Source, key string) string {
	raw, _ := source.Get(key)
	return strings.TrimSpace(raw)
}
