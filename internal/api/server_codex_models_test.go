package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
)

func TestBackendAPICodexModels_FiltersToCodexProvidersOnly(t *testing.T) {
	codexClientID := "test-backend-codex-models-codex"
	claudeClientID := "test-backend-codex-models-claude"
	geminiClientID := "test-backend-codex-models-gemini"

	modelRegistry := registry.GetGlobalRegistry()
	modelRegistry.RegisterClient(codexClientID, "codex", []*registry.ModelInfo{
		{
			ID:      "gpt-6.3-astra",
			Object:  "model",
			OwnedBy: "openai",
			Type:    "openai",
		},
		{
			ID:      "gpt-6.2-sol",
			Object:  "model",
			OwnedBy: "openai",
			Type:    "openai",
		},
	})
	modelRegistry.RegisterClient(claudeClientID, "claude", []*registry.ModelInfo{
		{
			ID:      "claude-opus-5-5",
			Object:  "model",
			OwnedBy: "anthropic",
			Type:    "claude",
		},
	})
	modelRegistry.RegisterClient(geminiClientID, "gemini", []*registry.ModelInfo{
		{
			ID:      "gemini-4-neon",
			Object:  "model",
			OwnedBy: "google",
			Type:    "gemini",
		},
	})
	t.Cleanup(func() {
		modelRegistry.UnregisterClient(codexClientID)
		modelRegistry.UnregisterClient(claudeClientID)
		modelRegistry.UnregisterClient(geminiClientID)
	})

	server := newTestServer(t)

	codexReq := httptest.NewRequest(http.MethodGet, "/backend-api/codex/models?client_version=0.177.1", nil)
	codexReq.Header.Set("Authorization", "Bearer test-key")
	codexRR := httptest.NewRecorder()
	server.engine.ServeHTTP(codexRR, codexReq)
	if codexRR.Code != http.StatusOK {
		t.Fatalf("/backend-api/codex/models status = %d, want %d body=%s", codexRR.Code, http.StatusOK, codexRR.Body.String())
	}

	var codexResp struct {
		Models []map[string]any `json:"models"`
	}
	if err := json.Unmarshal(codexRR.Body.Bytes(), &codexResp); err != nil {
		t.Fatalf("failed to parse /backend-api/codex/models JSON: %v", err)
	}

	codexSlugs := make(map[string]bool, len(codexResp.Models))
	for _, model := range codexResp.Models {
		slug, _ := model["slug"].(string)
		codexSlugs[slug] = true
	}

	for _, want := range []string{"gpt-6.3-astra", "gpt-6.2-sol"} {
		if !codexSlugs[want] {
			t.Fatalf("expected Codex model %q in /backend-api/codex/models response, got %v", want, codexSlugs)
		}
	}
	for _, unwanted := range []string{"claude-opus-5-5", "gemini-4-neon"} {
		if codexSlugs[unwanted] {
			t.Fatalf("unexpected non-Codex model %q in /backend-api/codex/models response", unwanted)
		}
	}

	// Ensure /v1/models?client_version=... continues to include all providers.
	allReq := httptest.NewRequest(http.MethodGet, "/v1/models?client_version=0.177.1", nil)
	allReq.Header.Set("Authorization", "Bearer test-key")
	allRR := httptest.NewRecorder()
	server.engine.ServeHTTP(allRR, allReq)
	if allRR.Code != http.StatusOK {
		t.Fatalf("/v1/models status = %d, want %d body=%s", allRR.Code, http.StatusOK, allRR.Body.String())
	}

	var allResp struct {
		Models []map[string]any `json:"models"`
	}
	if err := json.Unmarshal(allRR.Body.Bytes(), &allResp); err != nil {
		t.Fatalf("failed to parse /v1/models JSON: %v", err)
	}

	allSlugs := make(map[string]bool, len(allResp.Models))
	for _, model := range allResp.Models {
		slug, _ := model["slug"].(string)
		allSlugs[slug] = true
	}
	for _, want := range []string{"gpt-6.3-astra", "claude-opus-5-5", "gemini-4-neon"} {
		if !allSlugs[want] {
			t.Fatalf("expected model %q in /v1/models?client_version=0.177.1 response", want)
		}
	}
}
