package models

import "testing"

func TestCodexClientModelsResponse_GPT63AstraVersionGating(t *testing.T) {
	hasEffort := func(model map[string]any, target string) bool {
		levels, ok := model["supported_reasoning_levels"].([]any)
		if !ok {
			return false
		}
		for _, raw := range levels {
			entry, ok := raw.(map[string]any)
			if ok && stringModelValue(entry, "effort") == target {
				return true
			}
		}
		return false
	}
	hasModality := func(model map[string]any, target string) bool {
		mods, ok := model["input_modalities"].([]any)
		if !ok {
			return false
		}
		for _, raw := range mods {
			if s, ok := raw.(string); ok && s == target {
				return true
			}
		}
		return false
	}

	t.Run("codex 0.177.1 gets persistent effort and audio modality", func(t *testing.T) {
		resp := BuildResponseForClient([]map[string]any{{"id": "gpt-6.3-astra"}}, nil, false, "0.177.1")
		models := resp["models"].([]map[string]any)
		if len(models) != 1 {
			t.Fatalf("len(models) = %d, want 1", len(models))
		}
		m := models[0]
		if !hasEffort(m, "persistent") {
			t.Fatalf("expected persistent effort for 0.177.1: %#v", m["supported_reasoning_levels"])
		}
		if !hasEffort(m, "ultra") {
			t.Fatalf("expected ultra effort for 0.177.1: %#v", m["supported_reasoning_levels"])
		}
		if !hasModality(m, "audio") {
			t.Fatalf("expected audio input modality for 0.177.1: %#v", m["input_modalities"])
		}
	})

	t.Run("codex 0.176.0 filters persistent and audio but keeps ultra", func(t *testing.T) {
		resp := BuildResponseForClient([]map[string]any{{"id": "gpt-6.3-astra"}}, nil, false, "0.176.0")
		m := resp["models"].([]map[string]any)[0]
		if hasEffort(m, "persistent") {
			t.Fatalf("unexpected persistent effort for 0.176.0: %#v", m["supported_reasoning_levels"])
		}
		if !hasEffort(m, "ultra") {
			t.Fatalf("expected ultra effort for 0.176.0: %#v", m["supported_reasoning_levels"])
		}
		if hasModality(m, "audio") {
			t.Fatalf("unexpected audio modality for 0.176.0: %#v", m["input_modalities"])
		}
	})

	t.Run("codex 0.137.0 filters max ultra persistent and audio", func(t *testing.T) {
		resp := BuildResponseForClient([]map[string]any{{"id": "gpt-6.3-astra"}}, nil, false, "0.137.0")
		m := resp["models"].([]map[string]any)[0]
		for _, effort := range []string{"max", "ultra", "persistent"} {
			if hasEffort(m, effort) {
				t.Fatalf("unexpected %s effort for 0.137.0: %#v", effort, m["supported_reasoning_levels"])
			}
		}
		if hasModality(m, "audio") {
			t.Fatalf("unexpected audio modality for 0.137.0: %#v", m["input_modalities"])
		}
	})
}
