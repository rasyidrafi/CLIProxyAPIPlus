package management

import (
	"strings"

	"github.com/router-for-me/CLIProxyAPI/v6/internal/config"
)

func maskedAPIKey(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}
	runes := []rune(trimmed)
	if len(runes) <= 8 {
		return trimmed
	}
	return string(runes[:4]) + "******" + string(runes[len(runes)-2:])
}

func fingerprintFromUsageBucket(bucket string) string {
	lower := strings.ToLower(strings.TrimSpace(bucket))
	if !strings.HasPrefix(lower, "api-key:") {
		return ""
	}
	return strings.TrimPrefix(lower, "api-key:")
}

func fingerprintFromCompositeKey(compositeKey string) string {
	apiKey := compositeKey
	if idx := strings.LastIndex(compositeKey, "|"); idx >= 0 {
		apiKey = compositeKey[idx+1:]
	}
	return config.APIKeyFingerprint(apiKey)
}

func buildAPIKeyMetadataLookup(entries []config.APIKeyMetadataEntry) map[string]string {
	return config.APIKeyMetadataLookup(entries)
}

func resolveAPIKeyDisplayName(lookup map[string]string, fingerprint string) string {
	if len(lookup) == 0 {
		return ""
	}
	return strings.TrimSpace(lookup[strings.ToLower(strings.TrimSpace(fingerprint))])
}
