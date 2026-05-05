package management

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/router-for-me/CLIProxyAPI/v6/internal/usage"
)

var usageImportMaxBytes int64 = 20 << 20

type usageExportPayload struct {
	Version    int                      `json:"version"`
	ExportedAt time.Time                `json:"exported_at"`
	Usage      usage.StatisticsSnapshot `json:"usage"`
}

type usageImportPayload struct {
	Version int                      `json:"version"`
	Usage   usage.StatisticsSnapshot `json:"usage"`
}

type managementAPISnapshot struct {
	usage.APISnapshot
	Fingerprint string `json:"fingerprint,omitempty"`
	MaskedKey   string `json:"masked_key,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
}

type managementUsageSnapshot struct {
	TotalRequests int64 `json:"total_requests"`
	SuccessCount  int64 `json:"success_count"`
	FailureCount  int64 `json:"failure_count"`
	TotalTokens   int64 `json:"total_tokens"`

	APIs map[string]managementAPISnapshot `json:"apis"`

	RequestsByDay  map[string]int64 `json:"requests_by_day"`
	RequestsByHour map[string]int64 `json:"requests_by_hour"`
	TokensByDay    map[string]int64 `json:"tokens_by_day"`
	TokensByHour   map[string]int64 `json:"tokens_by_hour"`
}

func buildManagementUsageSnapshot(
	snapshot usage.StatisticsSnapshot,
	metadataLookup map[string]string
) managementUsageSnapshot {
	apis := make(map[string]managementAPISnapshot, len(snapshot.APIs))
	for apiKey, apiSnapshot := range snapshot.APIs {
		fingerprint := fingerprintFromUsageBucket(apiKey)
		apis[apiKey] = managementAPISnapshot{
			APISnapshot: apiSnapshot,
			Fingerprint: fingerprint,
			MaskedKey:   apiKey,
			DisplayName: resolveAPIKeyDisplayName(metadataLookup, fingerprint),
		}
	}

	return managementUsageSnapshot{
		TotalRequests:  snapshot.TotalRequests,
		SuccessCount:   snapshot.SuccessCount,
		FailureCount:   snapshot.FailureCount,
		TotalTokens:    snapshot.TotalTokens,
		APIs:           apis,
		RequestsByDay:  snapshot.RequestsByDay,
		RequestsByHour: snapshot.RequestsByHour,
		TokensByDay:    snapshot.TokensByDay,
		TokensByHour:   snapshot.TokensByHour,
	}
}

// GetUsageStatistics returns the in-memory request statistics snapshot.
func (h *Handler) GetUsageStatistics(c *gin.Context) {
	var snapshot usage.StatisticsSnapshot
	var metadataLookup map[string]string
	if h != nil && h.usageStats != nil {
		snapshot = h.usageStats.Snapshot()
		if h.cfg != nil {
			metadataLookup = buildAPIKeyMetadataLookup(h.cfg.APIKeyMetadata)
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"usage":           buildManagementUsageSnapshot(snapshot, metadataLookup),
		"failed_requests": snapshot.FailureCount,
	})
}

// ExportUsageStatistics returns a complete usage snapshot for backup/migration.
func (h *Handler) ExportUsageStatistics(c *gin.Context) {
	var snapshot usage.StatisticsSnapshot
	if h != nil && h.usageStats != nil {
		snapshot = h.usageStats.Snapshot()
	}
	c.JSON(http.StatusOK, usageExportPayload{
		Version:    1,
		ExportedAt: time.Now().UTC(),
		Usage:      snapshot,
	})
}

// ImportUsageStatistics restores a previously exported usage snapshot into memory.
func (h *Handler) ImportUsageStatistics(c *gin.Context) {
	if h == nil || h.usageStats == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "usage statistics unavailable"})
		return
	}

	data, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, usageImportMaxBytes))
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "usage import payload too large"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
		return
	}

	var payload usageImportPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}
	if payload.Version != 0 && payload.Version != 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported version"})
		return
	}

	result := h.usageStats.RestoreSnapshot(payload.Usage)
	snapshot := h.usageStats.Snapshot()
	c.JSON(http.StatusOK, gin.H{
		"added":           result.Added,
		"skipped":         result.Skipped,
		"total_requests":  snapshot.TotalRequests,
		"failed_requests": snapshot.FailureCount,
	})
}
