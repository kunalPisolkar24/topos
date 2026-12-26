package utils

import (
	"encoding/json"
	"fmt"
)

func DecodeResponse(raw []byte, service string, path string, target any) error {
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("%s: decode %s response: %w", service, path, err)
	}
	return nil
}
