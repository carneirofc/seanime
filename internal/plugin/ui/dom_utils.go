package plugin_ui

import (
	"regexp"
	"slices"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/net/html"
)

// eventHandlerNames lists the event handler attributes. Parsed markup is checked for any
// attribute starting with "on"; this list is for the raw text, where that would also match
// words such as "one = 1".
var eventHandlerNames = regexp.MustCompile(`\bon(?:abort|afterprint|animation(?:cancel|end|iteration|start)|auxclick|before(?:copy|cut|input|match|paste|print|toggle|unload|xrselect)|begin|blur|cancel|canplay(?:through)?|change|click|close|command|content(?:visibilityautostatechange)|contextmenu|copy|cuechange|cut|dblclick|drag(?:end|enter|exit|leave|over|start)?|drop|durationchange|emptied|end(?:ed)?|error|focus(?:in|out)?|formdata|fullscreen(?:change|error)|gotpointercapture|hashchange|input|invalid|key(?:down|press|up)|languagechange|load(?:eddata|edmetadata|start)?|lostpointercapture|message(?:error)?|mouse(?:down|enter|leave|move|out|over|up|wheel)|offline|online|page(?:hide|reveal|show|swap)|paste|pause|play(?:ing)?|pointer(?:cancel|down|enter|leave|move|out|over|rawupdate|up)|popstate|progress|ratechange|repeat|reset|resize|scroll(?:end|snapchange|snapchanging)?|search|securitypolicyviolation|seek(?:ed|ing)|select(?:ionchange|start)?|slotchange|stalled|storage|submit|suspend|timeupdate|toggle|touch(?:cancel|end|move|start)|transition(?:cancel|end|run|start)|unhandledrejection|unload|volumechange|waiting|webkit(?:animation(?:end|iteration|start)|transitionend)|wheel)[\s\x00]*=`)

// bufferPool reuses byte slices for lowercasing
var bufferPool = sync.Pool{
	New: func() interface{} {
		return make([]byte, 0, 64)
	},
}

// unsafeString converts a byte slice to a string without allocation.
// DEVNOTE: The byte slice must not be modified while the string is in use.
func unsafeString(b []byte) string {
	return unsafe.String(unsafe.SliceData(b), len(b))
}

// toLowerBuffer writes the lowercase version of s into buf and returns buf.
// buf is grown if needed.
func toLowerBuffer(s string, buf []byte) []byte {
	// grow if needed
	if cap(buf) < len(s) {
		buf = make([]byte, 0, len(s))
	}
	buf = buf[:len(s)]

	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		buf[i] = c
	}
	return buf
}

// isDangerousAttribute checks if an attribute runs script: an event handler, or the
// document of an iframe, which shares the origin of the page.
func isDangerousAttribute(name string) bool {
	return isEventHandlerName(name) || strings.EqualFold(name, "srcdoc")
}

// isDangerousProperty checks if a property name is dangerous
func isDangerousProperty(name string) bool {
	return isDangerousAttribute(name) || strings.EqualFold(name, "innerHTML") || strings.EqualFold(name, "outerHTML")
}

// isEventHandlerName matches by prefix, since browsers keep adding events and no other
// attribute starts with "on".
func isEventHandlerName(name string) bool {
	return len(name) > 2 && name[0]|0x20 == 'o' && name[1]|0x20 == 'n'
}

// containsDangerousHTML checks if HTML contains script tags or event handlers
func containsDangerousHTML(markup string) bool {
	if !strings.ContainsAny(markup, "<=jJ") {
		return false
	}

	lower := strings.ToLower(markup)
	if strings.Contains(lower, "<script") || strings.Contains(lower, "javascript:") {
		return true
	}

	// The text is searched as well as the parsed tags because the two can disagree: what is
	// raw text to the tokenizer, such as a style element, is markup inside an SVG.
	if eventHandlerNames.MatchString(lower) {
		return true
	}

	tokenizer := html.NewTokenizer(strings.NewReader(markup))
	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			return false
		case html.StartTagToken, html.SelfClosingTagToken:
			token := tokenizer.Token()
			// Lazy loaded scripts are requested relative to the document base
			if token.Data == "base" {
				return true
			}
			for _, attr := range token.Attr {
				if isDangerousAttribute(attr.Key) || isDangerousAttributeValue(attr.Key, attr.Val) {
					return true
				}
			}
		}
	}
}

// isLinkAttribute reports whether browsers navigate to the value of an attribute. The last
// three set the link of an SVG element through an animation.
func isLinkAttribute(name string) bool {
	switch strings.ToLower(name) {
	case "href", "src", "xlink:href", "action", "formaction", "data", "to", "from", "values":
		return true
	}
	return false
}

// hasScriptURL checks if a value is a script URL. Browsers drop control characters and
// whitespace from a scheme, so "java\nscript:" is one too.
func hasScriptURL(value string) bool {
	scheme, _, found := strings.Cut(value, ":")
	if !found {
		return false
	}
	scheme = strings.Map(func(r rune) rune {
		if r <= ' ' {
			return -1
		}
		return r
	}, scheme)
	return strings.EqualFold(scheme, "javascript") || strings.EqualFold(scheme, "vbscript")
}

// isDangerousAttributeValue checks if an attribute value contains dangerous content
func isDangerousAttributeValue(name, value string) bool {
	if isLinkAttribute(name) && slices.ContainsFunc(strings.Split(value, ";"), hasScriptURL) {
		return true
	}

	nameLen := len(name)
	isTargetAttr := false

	// check for "src" or "href" without allocation
	if nameLen == 3 && (name[0]|0x20 == 's') && (name[1]|0x20 == 'r') && (name[2]|0x20 == 'c') {
		isTargetAttr = true
	} else if nameLen == 4 && (name[0]|0x20 == 'h') && (name[1]|0x20 == 'r') && (name[2]|0x20 == 'e') && (name[3]|0x20 == 'f') {
		isTargetAttr = true
	}

	if !isTargetAttr {
		return false
	}

	start := 0
	for start < len(value) && value[start] <= ' ' {
		start++
	}
	valTrimmed := value[start:]

	if hasPrefixCaseInsensitive(valTrimmed, "data:") {
		// If data protocol, check for html content type
		bufPtr := bufferPool.Get().([]byte)
		defer bufferPool.Put(bufPtr)

		lowerVal := toLowerBuffer(valTrimmed, bufPtr)
		return strings.Contains(unsafeString(lowerVal), "text/html")
	}

	return false
}

func isDangerousPropertyValue(name string, value any) bool {
	switch typed := value.(type) {
	case nil, bool, int64, float64:
		return false
	case string:
		return isDangerousAttributeValue(name, typed)
	default:
		return isLinkAttribute(name)
	}
}

func hasPrefixCaseInsensitive(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		sb := s[i]
		pb := prefix[i]
		if (sb | 0x20) != (pb | 0x20) {
			return false
		}
	}
	return true
}

// containsDangerousCSS checks if CSS contains dangerous expressions
func containsDangerousCSS(css string) bool {
	if len(css) == 0 {
		return false
	}

	bufPtr := bufferPool.Get().([]byte)
	defer bufferPool.Put(bufPtr)

	lowerBuf := toLowerBuffer(css, bufPtr)
	lowerCSS := unsafeString(lowerBuf)

	if strings.Contains(lowerCSS, "javascript:") {
		return true
	}
	if strings.Contains(lowerCSS, "expression(") {
		return true
	}
	if strings.Contains(lowerCSS, "-moz-binding") {
		return true
	}
	return false
}
