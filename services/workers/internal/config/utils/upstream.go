package utils

import (
	"fmt"
	"net/url"
	"strings"
)

const MinCredentialChars = 16

func Upstream(source Source, urlKey, credentialKey, purpose string) (string, string, error) {
	base, err := baseURL(source, urlKey)
	if err != nil {
		return "", "", err
	}
	apiKey, err := credential(source, credentialKey, purpose)
	if err != nil {
		return "", "", err
	}
	return base, apiKey, nil
}

func Brokers(source Source, key string) ([]string, error) {
	raw, _ := source.Get(key)
	var brokers []string
	for _, broker := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(broker); trimmed != "" {
			brokers = append(brokers, trimmed)
		}
	}
	if len(brokers) == 0 {
		return nil, fmt.Errorf("config: %s is required; set it in infra/environments/.env (dev) or the SSM plane (prod)", key)
	}
	return brokers, nil
}

func baseURL(source Source, key string) (string, error) {
	raw, _ := source.Get(key)
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", fmt.Errorf("config: %s must be an http(s) URL; got %q", key, raw)
	}
	return strings.TrimSuffix(parsed.String(), "/"), nil
}

func credential(source Source, key, purpose string) (string, error) {
	raw, _ := source.Get(key)
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("config: %s is mandatory in every plane; export the %s before the boot", key, purpose)
	}
	if len(trimmed) < MinCredentialChars {
		return "", fmt.Errorf("config: %s must be at least %d characters", key, MinCredentialChars)
	}
	return trimmed, nil
}
