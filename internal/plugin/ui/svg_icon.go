package plugin_ui

import (
	"encoding/base64"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// svgIconElements are the elements an icon may be made of. Anything that can run script,
// embed a document or switch the parser back to HTML (foreignObject, title, desc) is
// absent on purpose.
var svgIconElements = map[string]struct{}{
	"svg": {}, "g": {}, "defs": {}, "symbol": {}, "use": {},
	"path": {}, "circle": {}, "ellipse": {}, "line": {}, "polygon": {}, "polyline": {}, "rect": {},
	"text": {}, "tspan": {},
	"lineargradient": {}, "radialgradient": {}, "stop": {}, "pattern": {}, "clippath": {}, "mask": {}, "marker": {},
	"filter": {}, "feblend": {}, "fecolormatrix": {}, "fecomposite": {}, "fedropshadow": {}, "feflood": {},
	"fegaussianblur": {}, "femerge": {}, "femergenode": {}, "feoffset": {},
}

var svgIconAttribute = regexp.MustCompile(`^[a-z][a-z0-9:._-]*$`)

// isIconURL reports whether the web UI shows the icon as an image. Scripts in an SVG loaded
// that way do not run, so these need no sanitizing.
func isIconURL(icon string) bool {
	for _, prefix := range []string{"http://", "https://", "data:image/", "/"} {
		if strings.HasPrefix(icon, prefix) {
			return true
		}
	}
	return false
}

// sanitizeIcon returns the parts of a plugin's inline icon that are safe to insert into the
// page: SVG shapes and text. It is an allowlist because the result is rendered as HTML in
// the app's own origin, for a plugin that was not granted script access.
func sanitizeIcon(icon string) string {
	var out strings.Builder
	tokenizer := html.NewTokenizer(strings.NewReader(icon))

	skipText := false
	inStyle := false
	for {
		tokenType := tokenizer.Next()
		if tokenType == html.ErrorToken {
			return out.String()
		}
		token := tokenizer.Token()

		switch tokenType {
		case html.TextToken:
			if inStyle {
				if isSafeIconCSS(token.Data) {
					out.WriteString("<style>" + token.Data + "</style>")
				}
			} else if !skipText {
				out.WriteString(html.EscapeString(token.Data))
			}
			inStyle, skipText = false, false
		case html.StartTagToken, html.SelfClosingTagToken:
			inStyle, skipText = false, false
			if token.Data == "style" {
				inStyle = tokenType == html.StartTagToken
				continue
			}
			if _, ok := svgIconElements[token.Data]; !ok {
				// The text of a dropped element is only worth keeping if it was meant to be
				// read. The tokenizer returns the source of these ones as text.
				switch token.Data {
				case "script", "iframe", "noembed", "noframes", "noscript", "xmp", "title", "textarea", "plaintext":
					skipText = true
				}
				continue
			}
			writeIconTag(&out, token, tokenType == html.SelfClosingTagToken)
		case html.EndTagToken:
			inStyle, skipText = false, false
			if _, ok := svgIconElements[token.Data]; ok {
				out.WriteString("</" + token.Data + ">")
			}
		}
	}
}

func writeIconTag(out *strings.Builder, token html.Token, selfClosing bool) {
	out.WriteString("<" + token.Data)
	for _, attr := range token.Attr {
		if !isSafeIconAttribute(attr.Key, attr.Val) {
			continue
		}
		out.WriteString(" " + attr.Key + `="` + html.EscapeString(attr.Val) + `"`)
	}
	if selfClosing {
		out.WriteString("/")
	}
	out.WriteString(">")
}

func isSafeIconAttribute(name, value string) bool {
	if !svgIconAttribute.MatchString(name) || isDangerousAttribute(name) || hasScriptURL(value) {
		return false
	}
	switch name {
	case "href", "xlink:href":
		// Only references to a shape inside the icon
		return strings.HasPrefix(strings.TrimSpace(value), "#")
	case "style":
		return isSafeIconCSS(value)
	}
	return true
}

// isSafeIconCSS accepts styling that loads nothing. "<" and "&" are refused because a style
// element inside an SVG is parsed as markup, not as raw text.
func isSafeIconCSS(css string) bool {
	if strings.ContainsAny(css, `<&\`) || strings.Contains(css, "@") {
		return false
	}
	compact := strings.ReplaceAll(strings.Join(strings.Fields(strings.ToLower(css)), ""), `"`, "")
	compact = strings.ReplaceAll(compact, "'", "")
	return !containsDangerousCSS(css) && strings.Count(compact, "url(") == strings.Count(compact, "url(#")
}

// normalizeSidebarIcon returns the sanitized SVG of a sidebar icon, which plugins give
// either as markup or as base64 with an optional data URI prefix. It returns "" when there
// is no SVG in it.
func normalizeSidebarIcon(icon string) string {
	icon = strings.TrimSpace(icon)
	if !strings.HasPrefix(icon, "<") {
		encoded := strings.TrimPrefix(icon, "data:image/svg+xml;base64,")
		decoded, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			if decoded, err = base64.RawStdEncoding.DecodeString(encoded); err != nil {
				return ""
			}
		}
		icon = string(decoded)
	}

	sanitized := sanitizeIcon(icon)
	if start := strings.Index(sanitized, "<svg"); start >= 0 {
		return sanitized[start:]
	}
	return ""
}
