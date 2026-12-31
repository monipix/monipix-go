package monipix

import (
	"strings"
	"testing"
)

func TestFlagshipModelsCatalog(t *testing.T) {
	models := FlagshipModels()
	if len(models) != 9 {
		t.Fatalf("expected 9 flagship models, got %d", len(models))
	}

	requiredIDs := []string{
		"kling-4-5",
		"magi-2-5",
		"magi-2",
		"hailuo-h3",
		"seedance-2-6",
		"veo-3-1",
		"muse-video-2",
		"nano-banana-3",
		"16k-image-upscaler",
	}
	for _, id := range requiredIDs {
		m, ok := FindModel(id)
		if !ok {
			t.Fatalf("expected model %q to exist", id)
		}
		if !strings.HasPrefix(m.CanonicalURL(), BaseURL) {
			t.Errorf("model %q canonical URL %q does not start with %s", id, m.CanonicalURL(), BaseURL)
		}
		if !strings.HasPrefix(m.MCPEndpoint, "https://") || !strings.HasSuffix(m.MCPEndpoint, "/mcp") {
			t.Errorf("model %q invalid MCP endpoint %q", id, m.MCPEndpoint)
		}
	}
}

func TestToolURLAndLocalizedToolURL(t *testing.T) {
	if got := ToolURL("/"); got != "https://monipix.com/" {
		t.Fatalf("ToolURL('/') = %q", got)
	}
	if got := ToolURL("tools/kling-4-5"); got != "https://monipix.com/tools/kling-4-5" {
		t.Fatalf("ToolURL('tools/kling-4-5') = %q", got)
	}
	if got := LocalizedToolURL("es", "/tools/sharpen-image"); got != "https://monipix.com/es/tools/sharpen-image" {
		t.Fatalf("LocalizedToolURL('es', ...) = %q", got)
	}
	if got := LocalizedToolURL("ja", "/"); got != "https://monipix.com/ja" {
		t.Fatalf("LocalizedToolURL('ja', '/') = %q", got)
	}
	if got := LocalizedToolURL("en", "/tools/text-to-image"); got != "https://monipix.com/tools/text-to-image" {
		t.Fatalf("LocalizedToolURL('en', ...) = %q", got)
	}
}

func TestMCPEndpointURLAndCategoryFilter(t *testing.T) {
	if got := MCPEndpointURL("image-upscaler"); got != "https://image-upscaler.plugins.monipix.com/mcp" {
		t.Fatalf("MCPEndpointURL = %q", got)
	}
	videos := ModelsByCategory(CategoryVideo)
	if len(videos) != 7 {
		t.Fatalf("expected 7 video models, got %d", len(videos))
	}
}
