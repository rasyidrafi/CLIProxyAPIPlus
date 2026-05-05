package config

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

const apiKeyMetadataFingerprintLength = 8

// APIKeyFingerprint returns the stable short fingerprint used by usage stats.
func APIKeyFingerprint(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(trimmed))
	return hex.EncodeToString(sum[:])[:apiKeyMetadataFingerprintLength]
}

// NormalizeAPIKeyMetadata canonicalizes metadata entries and removes unusable ones.
func NormalizeAPIKeyMetadata(entries []APIKeyMetadataEntry) []APIKeyMetadataEntry {
	if len(entries) == 0 {
		return nil
	}

	normalized := make([]APIKeyMetadataEntry, 0, len(entries))
	seen := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		name := strings.TrimSpace(entry.Name)
		fingerprint := strings.ToLower(strings.TrimSpace(entry.Fingerprint))
		if name == "" || fingerprint == "" {
			continue
		}
		if _, exists := seen[fingerprint]; exists {
			continue
		}
		seen[fingerprint] = struct{}{}
		normalized = append(normalized, APIKeyMetadataEntry{
			Fingerprint: fingerprint,
			Name:        name,
		})
	}

	if len(normalized) == 0 {
		return nil
	}
	return normalized
}

// APIKeyMetadataLookup builds a fingerprint->name lookup map.
func APIKeyMetadataLookup(entries []APIKeyMetadataEntry) map[string]string {
	normalized := NormalizeAPIKeyMetadata(entries)
	if len(normalized) == 0 {
		return nil
	}
	lookup := make(map[string]string, len(normalized))
	for _, entry := range normalized {
		lookup[entry.Fingerprint] = entry.Name
	}
	return lookup
}
