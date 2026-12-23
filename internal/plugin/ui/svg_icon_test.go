package plugin_ui

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSanitizeIconKeepsDrawing(t *testing.T) {
	icon := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" style="color:red">` +
		`<defs><linearGradient id="g"><stop offset="0" stop-color="#fff"/></linearGradient></defs>` +
		`<style>.a{fill:url(#g)}</style><path class="a" d="M0 0h24"/><use href="#g"/></svg>`

	out := sanitizeIcon(icon)
	// The browser restores the case of SVG names when it parses markup
	require.Equal(t, strings.ToLower(icon), strings.ToLower(out))
	require.Equal(t, "🎬 <3", strings.ReplaceAll(sanitizeIcon("🎬 <3"), "&lt;", "<"))
}

func TestSanitizeIconDropsScript(t *testing.T) {
	for _, payload := range []string{
		`<svg onload=alert(1)></svg>`,
		"<svg><image href=x onerror\n=alert(1)></svg>",
		`<svg><script>alert(1)</script></svg>`,
		`<svg><style><img src=x onerror=alert(1)></style></svg>`,
		`<svg><style>&lt;img src=x onerror=alert(1)&gt;</style></svg>`,
		`<svg><style>a{background:url(https://example.com/x)}</style></svg>`,
		`<svg><style>@import "https://example.com/x";</style></svg>`,
		`<svg><title><img src=x onerror=alert(1)></title></svg>`,
		`<svg><desc><img src=x onerror=alert(1)></desc></svg>`,
		`<svg><foreignObject><iframe srcdoc="<script>alert(1)</script>"></iframe></foreignObject></svg>`,
		`<svg><a href="java&#10;script:alert(1)"><text>x</text></a></svg>`,
		`<svg><use href="data:image/svg+xml,<svg onload=alert(1)>"/></svg>`,
		`<svg><animate attributeName="href" to="javascript:alert(1)"/></svg>`,
		`<svg><path d=""><![CDATA[<img src=x onerror=alert(1)>]]></svg>`,
		`<img src=x onerror=alert(1)>`,
		`<noscript><p title="</noscript><img src=x onerror=alert(1)>">`,
	} {
		out := strings.ToLower(sanitizeIcon(payload))
		for _, forbidden := range []string{
			"<img", "<image", "<script", "<iframe", "<a ", "<title", "<desc", "<foreign", "<animate",
			"url(h", "@import", "javascript", " on", "srcdoc=", "data:",
		} {
			require.NotContains(t, out, forbidden, payload)
		}
	}
}

func TestNormalizeSidebarIcon(t *testing.T) {
	const svg = `<svg><path d="M0"/></svg>`
	encoded := base64.StdEncoding.EncodeToString([]byte(svg))

	require.Equal(t, svg, normalizeSidebarIcon(svg))
	require.Equal(t, svg, normalizeSidebarIcon(encoded))
	require.Equal(t, svg, normalizeSidebarIcon("data:image/svg+xml;base64,"+encoded))
	require.Empty(t, normalizeSidebarIcon("not an icon"))
	require.Empty(t, normalizeSidebarIcon(base64.StdEncoding.EncodeToString([]byte("<img src=x onerror=alert(1)>"))))
}
