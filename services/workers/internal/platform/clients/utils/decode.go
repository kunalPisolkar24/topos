package utils

import (
	"encoding/json"
	"fmt"
)

func DecodeResponse(raw []byte, service string, label string, target any) error {
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("%s: decode %s response: %w", service, label, err)
	}
	return nil
}
