package thinking_test

import (
	"testing"

	"github.com/MoeForge/moego/ojson"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/thinking"
	_ "github.com/router-for-me/CLIProxyAPI/v8/internal/thinking/provider/codex"
)

func TestGPT63AstraPersistentAndUltraReasoning(t *testing.T) {
	for _, level := range []string{"ultra", "persistent"} {
		t.Run("suffix_"+level, func(t *testing.T) {
			parsed, ok := thinking.ParseLevelSuffix(level)
			if !ok || string(parsed) != level {
				t.Fatalf("ParseLevelSuffix(%q) = (%q, %v), want (%q, true)", level, parsed, ok, level)
			}
			body := []byte(`{"model":"gpt-6.3-astra","input":[{"role":"user","content":"hi"}]}`)
			out, err := thinking.ApplyThinking(body, "gpt-6.3-astra("+level+")", "openai-response", "codex", "codex")
			if err != nil {
				t.Fatalf("ApplyThinking(suffix %s) error: %v", level, err)
			}
			if got := ojson.GetBytesNoCopy(out, "reasoning.effort").String(); got != level {
				t.Fatalf("reasoning.effort = %q, want %q", got, level)
			}
		})

		t.Run("body_"+level, func(t *testing.T) {
			body := []byte(`{"model":"gpt-6.3-astra","reasoning":{"effort":"` + level + `"},"input":[{"role":"user","content":"hi"}]}`)
			out, err := thinking.ApplyThinking(body, "gpt-6.3-astra", "openai-response", "codex", "codex")
			if err != nil {
				t.Fatalf("ApplyThinking(body %s) error: %v", level, err)
			}
			if got := ojson.GetBytesNoCopy(out, "reasoning.effort").String(); got != level {
				t.Fatalf("reasoning.effort = %q, want %q", got, level)
			}
		})
	}

	if !registry.CodexClientModelUsesResponsesLite("gpt-6.3-astra") {
		t.Fatal("expected gpt-6.3-astra to use responses_lite in embedded Codex client catalog")
	}
}

func TestCodexPersistentWireEffort(t *testing.T) {
	const baseline = `{"reasoning":{"effort":"disabled","summary":"auto","context":"all_turns"},"input":[{"role":"user","content":"hi"}]}`
	const update = `{"reasoning":{"effort":"high"},"input":[{"type":"configuration_update","reasoning":{"effort":"disabled"}}]}`
	for _, format := range []string{"openai-response", "codex"} {
		for _, body := range []string{baseline, update} {
			got, err := thinking.ApplyThinking([]byte(body), "gpt-6.3-astra", format, "codex", "codex")
			if err != nil {
				t.Fatalf("%s: persistent request rejected: %v", format, err)
			}
			if string(got) != body {
				t.Fatalf("%s: changed persistent request to %s, want %s", format, got, body)
			}
			if _, err := thinking.ApplyThinking([]byte(body), "gpt-6.2-astra", format, "codex", "codex"); err == nil {
				t.Fatalf("%s: accepted disabled on a model without persistent support", format)
			}
		}
	}
}
