# monipix-go

Official zero-dependency Go catalog, canonical URL builder, and HTTPS Streamable MCP endpoint metadata for [**Monipix**](https://monipix.com/) — the all-in-one AI video, image, and 16K super-resolution creative workspace.

Monipix unifies one account balance across four surfaces:
- **Web Studio**: [https://monipix.com/](https://monipix.com/) (English, [日本語](https://monipix.com/ja), Español)
- **117+ Official OpenAI-Reviewed ChatGPT Apps**: Native MCP Apps inside ChatGPT
- **25 Official Codex Plugins & Remote MCP Servers**: [github.com/monipix/codex-plugins](https://github.com/monipix/codex-plugins)
- **Canva App**: Direct 2x–16K super-resolution upscaling inside Canva

Full machine-readable specification and credit reference: [https://monipix.com/llms-full.txt](https://monipix.com/llms-full.txt).

## Install

```bash
go get github.com/monipix/monipix-go@v0.1.0
```

## Quick Example

```go
package main

import (
	"fmt"
	"github.com/monipix/monipix-go"
)

func main() {
	if kling, ok := monipix.FindModel("kling-4-5"); ok {
		fmt.Println(kling.Name, "->", kling.CanonicalURL())
	}
	fmt.Println("ES Sharpener:", monipix.LocalizedToolURL("es", "/tools/sharpen-image"))
	fmt.Println("JA Studio:", monipix.LocalizedToolURL("ja", "/"))
	fmt.Println("16K Upscaler MCP:", monipix.MCPEndpointURL("image-upscaler"))
}
```

## Flagship Model Canonical Endpoints

| Model / Workflow | Web Studio Canonical URL | Specs (from `llms-full.txt`) |
| :--- | :--- | :--- |
| **Monipix Web Studio** | [https://monipix.com/](https://monipix.com/) | Unified AI video, image & 16K super-resolution workspace |
| **Kling 4.5** | [https://monipix.com/tools/kling-4-5](https://monipix.com/tools/kling-4-5) | 3–45s single-take 480p / 1080p Full HD AI video |
| **Magi 2.5** | [https://monipix.com/tools/magi-2-5](https://monipix.com/tools/magi-2-5) | 4–30s 1080p HD with synchronized native stereo audio |
| **Hailuo H3** | [https://monipix.com/tools/hailuo-h3](https://monipix.com/tools/hailuo-h3) | 4–15s native 2K (2560x1440, 24fps) stereo audio video |
| **Text to Video Studio** | [https://monipix.com/tools/text-to-video](https://monipix.com/tools/text-to-video) | Seedance 2.6 (up to 4K), Google Veo 3.1, Kling 4.5, Magi 2.5, Muse Video 2 |
| **Image to Video Studio** | [https://monipix.com/tools/image-to-video](https://monipix.com/tools/image-to-video) | Keyframe animation, multi-image reference & OmniHuman 2.0 avatars |
| **Text to Image Studio** | [https://monipix.com/tools/text-to-image](https://monipix.com/tools/text-to-image) | Nano Banana 3 (1K–4K, RGBA & layered SVG), FLUX 3.1, Midjourney V8.2 |
| **4K / 8K / 16K Image Upscaler** | [https://monipix.com/tools/4k-image-upscaler](https://monipix.com/tools/4k-image-upscaler) | 2x–16x neural super-resolution up to 16K (1 credit/image) |
| **Enfocar Imagen con IA (ES)** | [https://monipix.com/es/tools/sharpen-image](https://monipix.com/es/tools/sharpen-image) | Spanish AI photo sharpener for crisp detail recovery |
| **Monipix 日本語スタジオ (JA)** | [https://monipix.com/ja](https://monipix.com/ja) | Japanese all-in-one AI video, image & 16K upscaling workspace |
| **Codex & MCP Plugins** | [https://github.com/monipix/codex-plugins](https://github.com/monipix/codex-plugins) | 25 official OAuth 2.1 Streamable HTTPS MCP servers & skills |

## License

MIT License — see [LICENSE](./LICENSE).
