package management

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/router-for-me/CLIProxyAPI/v6/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v6/internal/usage"
)

func TestImportUsageStatisticsRejectsOversizedBody(t *testing.T) {
	t.Setenv("MANAGEMENT_PASSWORD", "")
	gin.SetMode(gin.TestMode)

	prevMaxBytes := usageImportMaxBytes
	usageImportMaxBytes = 8
	t.Cleanup(func() {
		usageImportMaxBytes = prevMaxBytes
	})

	h := NewHandlerWithoutConfigFilePath(&config.Config{AuthDir: t.TempDir()}, nil)

	rec := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(rec)
	ginCtx.Request = httptest.NewRequest(
		http.MethodPost,
		"/v0/management/usage/import",
		strings.NewReader(`{"version":1,"usage":{"total_requests":1}}`),
	)

	h.ImportUsageStatistics(ginCtx)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d body=%s", rec.Code, http.StatusRequestEntityTooLarge, rec.Body.String())
	}
}

func TestGetUsageStatisticsIncludesAPIKeyDisplayMetadata(t *testing.T) {
	t.Setenv("MANAGEMENT_PASSWORD", "")
	gin.SetMode(gin.TestMode)

	stats := usage.NewRequestStatistics()
	snapshot := usage.StatisticsSnapshot{
		TotalRequests: 2,
		SuccessCount:  2,
		FailureCount:  0,
		TotalTokens:   123,
		APIs: map[string]usage.APISnapshot{
			"api-key:" + config.APIKeyFingerprint("codex-key"): {
				TotalRequests: 2,
				TotalTokens:   123,
				Models: map[string]usage.ModelSnapshot{
					"gpt-5": {TotalRequests: 2, TotalTokens: 123},
				},
			},
		},
	}
	stats.RestoreSnapshot(snapshot)

	h := NewHandlerWithoutConfigFilePath(&config.Config{
		AuthDir: t.TempDir(),
		APIKeyMetadata: []config.APIKeyMetadataEntry{
			{Fingerprint: config.APIKeyFingerprint("codex-key"), Name: "team-a"},
		},
	}, nil)
	h.SetUsageStatistics(stats)

	rec := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(rec)
	ginCtx.Request = httptest.NewRequest(http.MethodGet, "/v0/management/usage", nil)
	h.GetUsageStatistics(ginCtx)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var payload struct {
		Usage struct {
			APIs map[string]struct {
				DisplayName string `json:"display_name"`
				Fingerprint string `json:"fingerprint"`
				MaskedKey   string `json:"masked_key"`
			} `json:"apis"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode payload: %v body=%s", err, rec.Body.String())
	}

	apiEntry, ok := payload.Usage.APIs["api-key:"+config.APIKeyFingerprint("codex-key")]
	if !ok {
		t.Fatalf("missing API bucket in payload: %s", rec.Body.String())
	}
	if apiEntry.DisplayName != "team-a" {
		t.Fatalf("display name = %q, want %q", apiEntry.DisplayName, "team-a")
	}
	if apiEntry.Fingerprint != config.APIKeyFingerprint("codex-key") {
		t.Fatalf("fingerprint = %q, want %q", apiEntry.Fingerprint, config.APIKeyFingerprint("codex-key"))
	}
	if apiEntry.MaskedKey != "api-key:"+config.APIKeyFingerprint("codex-key") {
		t.Fatalf("masked_key = %q, want bucket key", apiEntry.MaskedKey)
	}
}
