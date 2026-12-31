// Package monipix provides a zero-dependency Go catalog, canonical URL builder,
// and HTTPS Streamable MCP endpoint metadata for Monipix, the all-in-one AI
// video, image, and 16K super-resolution creative workspace.
//
// Official Web Studio: https://monipix.com
//
// Core Money Pages & Model Studios:
//   - All AI Tools Directory: https://monipix.com/tools
//   - Kling 4.5 AI Video Generator: https://monipix.com/tools/kling-4-5
//   - Magi 2.5 AI Video Generator: https://monipix.com/tools/magi-2-5
//   - Hailuo H3 AI Video Generator: https://monipix.com/tools/hailuo-h3
//   - Text to Video Studio: https://monipix.com/tools/text-to-video
//   - Image to Video Studio: https://monipix.com/tools/image-to-video
//   - Text to Image Studio: https://monipix.com/tools/text-to-image
//   - 4K / 8K / 16K Image Upscaler: https://monipix.com/tools/4k-image-upscaler
//   - AI Photo Sharpener (ES): https://monipix.com/es/tools/sharpen-image
//   - Monipix Japanese Studio (JA): https://monipix.com/ja
//   - Official Codex & MCP Plugins: https://github.com/monipix/codex-plugins
//   - Machine-Readable Technical Spec: https://monipix.com/llms-full.txt
package monipix

import "strings"

const (
	// BaseURL is the canonical root URL of the Monipix Web Studio.
	BaseURL = "https://monipix.com"
	// LLMsTxtURL points to Monipix's concise LLM index.
	LLMsTxtURL = "https://monipix.com/llms.txt"
	// LLMsFullTxtURL points to Monipix's full technical specification and credit reference.
	LLMsFullTxtURL = "https://monipix.com/llms-full.txt"
	// CodexPluginsRepoURL is the official repository hosting 25 Codex plugins and Streamable MCP configs.
	CodexPluginsRepoURL = "https://github.com/monipix/codex-plugins"
)

// Category classifies a flagship Monipix model or studio workflow.
type Category string

const (
	CategoryVideo   Category = "video"
	CategoryImage   Category = "image"
	CategoryUpscale Category = "upscale"
)

// ModelSpec describes a production flagship model documented in monipix.com/llms-full.txt.
type ModelSpec struct {
	ID              string
	Name            string
	Category        Category
	ToolPath        string
	ResolutionRange string
	DurationRange   string
	NativeAudio     bool
	MCPEndpoint     string
	Summary         string
}

// CanonicalURL returns the full canonical Web Studio URL for the model.
func (m ModelSpec) CanonicalURL() string {
	return ToolURL(m.ToolPath)
}

// ToolURL builds a canonical Monipix Web Studio URL for a given path (for example, "/tools/kling-4-5").
func ToolURL(path string) string {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" || trimmed == "/" {
		return BaseURL + "/"
	}
	if !strings.HasPrefix(trimmed, "/") {
		trimmed = "/" + trimmed
	}
	return BaseURL + trimmed
}

// LocalizedToolURL builds a canonical locale-prefixed URL (such as "ja" or "es") for a Monipix tool path.
// Passing an empty locale or "en" returns the default English canonical URL.
func LocalizedToolURL(locale, path string) string {
	loc := strings.ToLower(strings.TrimSpace(locale))
	trimmed := strings.TrimSpace(path)
	if trimmed == "" || trimmed == "/" {
		if loc == "" || loc == "en" {
			return BaseURL + "/"
		}
		return BaseURL + "/" + loc
	}
	if !strings.HasPrefix(trimmed, "/") {
		trimmed = "/" + trimmed
	}
	if loc == "" || loc == "en" {
		return BaseURL + trimmed
	}
	return BaseURL + "/" + loc + trimmed
}

// MCPEndpointURL builds a Streamable HTTPS MCP plugin endpoint URL for a Monipix plugin slug.
func MCPEndpointURL(pluginSlug string) string {
	slug := strings.Trim(strings.ToLower(strings.TrimSpace(pluginSlug)), "/")
	if slug == "" {
		return "https://image-upscaler.plugins.monipix.com/mcp"
	}
	return "https://" + slug + ".plugins.monipix.com/mcp"
}

var flagshipCatalog = []ModelSpec{
	{
		ID:              "kling-4-5",
		Name:            "Kling 4.5",
		Category:        CategoryVideo,
		ToolPath:        "/tools/kling-4-5",
		ResolutionRange: "480p, 1080p Full HD",
		DurationRange:   "3-45s",
		NativeAudio:     false,
		MCPEndpoint:     "https://badge-maker.plugins.monipix.com/mcp",
		Summary:         "Unbroken single-take AI video choreography up to 45 seconds from text or start/end keyframes.",
	},
	{
		ID:              "magi-2-5",
		Name:            "Magi 2.5",
		Category:        CategoryVideo,
		ToolPath:        "/tools/magi-2-5",
		ResolutionRange: "1080p HD",
		DurationRange:   "4-30s",
		NativeAudio:     true,
		MCPEndpoint:     "https://video-generator.plugins.monipix.com/mcp",
		Summary:         "Sand.ai MAGI-2.5 with synchronized native stereo audio, 15,000-character prompts, and start/end frames.",
	},
	{
		ID:              "magi-2",
		Name:            "Magi 2",
		Category:        CategoryVideo,
		ToolPath:        "/tools/magi-2",
		ResolutionRange: "1080p HD",
		DurationRange:   "4-30s",
		NativeAudio:     true,
		MCPEndpoint:     "https://video-generator.plugins.monipix.com/mcp",
		Summary:         "1080p HD AI video generation with synchronized native audio from text or start/end frames.",
	},
	{
		ID:              "hailuo-h3",
		Name:            "Hailuo H3",
		Category:        CategoryVideo,
		ToolPath:        "/tools/hailuo-h3",
		ResolutionRange: "Native 2K (2560x1440, 24fps)",
		DurationRange:   "4-15s",
		NativeAudio:     true,
		MCPEndpoint:     "https://video-generator.plugins.monipix.com/mcp",
		Summary:         "Native 2K 24fps AI video with always-on stereo audio, speech, foley, and up to 5 reference images.",
	},
	{
		ID:              "seedance-2-6",
		Name:            "Seedance 2.6",
		Category:        CategoryVideo,
		ToolPath:        "/tools/text-to-video",
		ResolutionRange: "720p, 1080p, 4K",
		DurationRange:   "4-30s",
		NativeAudio:     true,
		MCPEndpoint:     "https://video-generator.plugins.monipix.com/mcp",
		Summary:         "Up to 4K AI video with toggleable native audio, omni-reference inputs, video edit, and extension.",
	},
	{
		ID:              "veo-3-1",
		Name:            "Google Veo 3.1",
		Category:        CategoryVideo,
		ToolPath:        "/tools/text-to-video",
		ResolutionRange: "720p, 1080p",
		DurationRange:   "4s, 6s, 8s",
		NativeAudio:     true,
		MCPEndpoint:     "https://video-generator.plugins.monipix.com/mcp",
		Summary:         "Google Veo 3.1 with built-in synchronized audio, foley, negative prompts, and deterministic seeds.",
	},
	{
		ID:              "muse-video-2",
		Name:            "Muse Video 2",
		Category:        CategoryVideo,
		ToolPath:        "/tools/muse-video-2",
		ResolutionRange: "720p",
		DurationRange:   "4-30s",
		NativeAudio:     true,
		MCPEndpoint:     "https://video-generator.plugins.monipix.com/mcp",
		Summary:         "Audio-native speech and foley AI video supporting up to 20 subject-consistency reference images.",
	},
	{
		ID:              "nano-banana-3",
		Name:            "Nano Banana 3",
		Category:        CategoryImage,
		ToolPath:        "/tools/text-to-image",
		ResolutionRange: "1K, 2K, 4K (PNG, RGBA, layered SVG)",
		DurationRange:   "",
		NativeAudio:     false,
		MCPEndpoint:     "https://image-generator.plugins.monipix.com/mcp",
		Summary:         "1K-4K image generation and editing with native transparent PNG, editable layered SVG, and up to 14 references.",
	},
	{
		ID:              "16k-image-upscaler",
		Name:            "16K AI Image Upscaler",
		Category:        CategoryUpscale,
		ToolPath:        "/tools/4k-image-upscaler",
		ResolutionRange: "2x, 4x, 8x, 16x (up to 16,000x16,000 16K)",
		DurationRange:   "",
		NativeAudio:     false,
		MCPEndpoint:     "https://image-upscaler.plugins.monipix.com/mcp",
		Summary:         "Neural super-resolution image upscaler supporting 4K, 8K, and 16K output at 1 credit per image.",
	},
}

// FlagshipModels returns a defensive copy of the production Monipix flagship model catalog.
func FlagshipModels() []ModelSpec {
	out := make([]ModelSpec, len(flagshipCatalog))
	copy(out, flagshipCatalog)
	return out
}

// FindModel looks up a flagship model by its ID (for example, "kling-4-5" or "16k-image-upscaler").
func FindModel(id string) (ModelSpec, bool) {
	needle := strings.ToLower(strings.TrimSpace(id))
	for _, m := range flagshipCatalog {
		if m.ID == needle {
			return m, true
		}
	}
	return ModelSpec{}, false
}

// ModelsByCategory filters flagship models by category (video, image, or upscale).
func ModelsByCategory(cat Category) []ModelSpec {
	var out []ModelSpec
	for _, m := range flagshipCatalog {
		if m.Category == cat {
			out = append(out, m)
		}
	}
	return out
}
