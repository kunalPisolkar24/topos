package otel

import "strings"

func signalURL(endpoint, signal string) string {
	return strings.TrimSuffix(endpoint, "/") + signal
}

func authHeaders(licenseKey string) map[string]string {
	return map[string]string{NewRelicKeyHeader: licenseKey}
}
