package goja_bindings

import (
	"seanime/internal/security"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBrowserURLPolicy(t *testing.T) {
	for _, allowed := range []string{"https://example.com/a", "http://127.0.0.1:8080/", "about:blank", "data:text/html,hi"} {
		require.NoError(t, validateBrowserURL(allowed), allowed)
	}
	for _, denied := range []string{
		"file:///etc/passwd", " FILE:///etc/passwd", "fi\nle:///etc/passwd", "view-source:file:///etc/passwd",
		"chrome://settings", "devtools://devtools", "/etc/passwd", "",
	} {
		require.Error(t, validateBrowserURL(denied), denied)
	}

	security.SetSecureMode(security.SecureModeHardened)
	t.Cleanup(func() { security.SetSecureMode("") })
	require.Error(t, validateBrowserURL("http://127.0.0.1:8080/"))
}

func TestBrowserNeedsTheExecCapabilityInStrictMode(t *testing.T) {
	t.Cleanup(func() {
		security.SetSecureMode("")
		security.SetCapabilities(nil, false)
	})
	browsers := &ChromeDP{browsers: make(map[string]*Browser)}

	security.SetSecureMode(security.SecureModeStrict)
	security.SetCapabilities(nil, true)
	_, err := browsers.createBrowser(chromeOptions{})
	require.ErrorContains(t, err, "exec")

	security.SetCapabilities([]string{security.CapabilityExec}, true)
	require.NoError(t, validateBrowserLaunch())
}

func TestCDPCommandPolicy(t *testing.T) {
	require.NoError(t, validateCDPCommand("Network.setUserAgentOverride", nil))
	require.NoError(t, validateCDPCommand("Browser.getVersion", nil))
	require.NoError(t, validateCDPCommand("Page.navigate", map[string]interface{}{"url": "https://example.com"}))

	require.Error(t, validateCDPCommand("Page.navigate", map[string]interface{}{"url": "file:///etc/passwd"}))
	require.Error(t, validateCDPCommand("Page.navigate", nil))
	for _, method := range []string{
		"Browser.setDownloadBehavior", "Page.setDownloadBehavior", "DOM.setFileInputFiles",
		"Target.createTarget", "Extensions.loadUnpacked", "Tethering.bind",
	} {
		require.Error(t, validateCDPCommand(method, nil), method)
	}
}

// The policy has to hold on the functions scripts call, not just in the helper.
func TestChromeDPRefusesLocalFiles(t *testing.T) {
	owner := newTestVM(t)
	vm := owner.Runtime
	chrome := BindChromeDP(vm, owner)
	defer chrome.Close()

	for _, script := range []string{
		`ChromeDP.scrape("file:///etc/passwd")`,
		`ChromeDP.screenshot("file:///etc/passwd")`,
		`ChromeDP.evaluate("file:///etc/passwd", "document.body.innerText")`,
	} {
		_, err := vm.RunString(script)
		require.ErrorContains(t, err, "not allowed", script)
	}
}
