package goja_bindings

import (
	"fmt"
	"net/url"
	"seanime/internal/security"
	"strings"
)

// The browser driven by an extension runs as the server's user, and a page opened through
// the DevTools protocol is not held to the rules of one opened by a link: it may be a
// file:// URL. Extensions get the browser to load web pages, so that is what is left open.

func validateBrowserLaunch() error {
	if security.IsStrict() && !security.Allows(security.CapabilityExec) {
		return fmt.Errorf("the scripted browser needs the %q capability in strict mode", security.CapabilityExec)
	}
	return nil
}

// validateBrowserURL reports whether an extension may open rawURL.
func validateBrowserURL(rawURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("invalid browser url: %w", err)
	}

	switch parsed.Scheme {
	case "about", "data":
		return nil
	case "http", "https":
		return security.ValidateOutboundUrl(parsed.String())
	default:
		return fmt.Errorf("browser url scheme %q is not allowed", parsed.Scheme)
	}
}

// blockedCDPDomains act on the browser process instead of the extension's own page.
// They can save downloads anywhere, install a browser extension, open a listening port,
// or attach to another page to bypass the checks here.
var blockedCDPDomains = map[string]struct{}{
	"browser":    {},
	"extensions": {},
	"systeminfo": {},
	"target":     {},
	"tethering":  {},
	"tracing":    {},
}

// blockedCDPMethods read or write local files from an otherwise harmless domain.
var blockedCDPMethods = map[string]struct{}{
	"dom.setfileinputfiles":    {},
	"page.setdownloadbehavior": {},
}

// validateCDPCommand reports whether an extension may send a DevTools command.
func validateCDPCommand(method string, params interface{}) error {
	normalized := strings.ToLower(strings.TrimSpace(method))
	domain, _, _ := strings.Cut(normalized, ".")

	_, blockedDomain := blockedCDPDomains[domain]
	_, blockedMethod := blockedCDPMethods[normalized]
	if (blockedDomain && normalized != "browser.getversion") || blockedMethod {
		return fmt.Errorf("devtools command %s is not allowed", method)
	}

	// The commands that load something: Page.navigate, Network.loadNetworkResource...
	if normalized == "page.navigate" || normalized == "network.loadnetworkresource" {
		fields, _ := params.(map[string]interface{})
		target, _ := fields["url"].(string)
		return validateBrowserURL(target)
	}
	return nil
}
