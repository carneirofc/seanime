//go:build e2e

package e2e

import (
	"context"
	"net/http"
	"os/exec"
	"strconv"
	"testing"
	"time"

	cdppage "github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/stretchr/testify/require"
)

const recordPolicyViolations = `
	window.policyViolations = []
	document.addEventListener("securitypolicyviolation", e => window.policyViolations.push(e.effectiveDirective + " " + e.blockedURI + " " + e.sourceFile))
`

const injectScript = `new Promise(resolve => {
	window.injected = false
	const host = document.createElement("div")
	host.innerHTML = '<img src="/no-such-image" onerror="window.injected = true"><a id="script-link" href="javascript:window.injected=true">x</a>'
	document.body.append(host)
	document.getElementById("script-link").click()
	const inline = document.createElement("script")
	inline.textContent = "window.injected = true"
	document.body.append(inline)
	setTimeout(() => { host.remove(); inline.remove(); resolve(window.injected) }, 500)
})`

const openWebview = `new Promise((resolve, reject) => {
	const frame = document.createElement("iframe")
	frame.sandbox = "allow-scripts allow-forms"
	frame.src = "/shell/webview-frame.html"
	let loads = 0
	frame.onload = () => {
		loads++
		if (loads === 1) {
			frame.contentWindow.postMessage({ type: "seanime-webview-document", html:
				"<body onload=\"parent.postMessage({ from: 'webview', origin: self.origin }, '*')\"><script>window.ready = true<" + "/script></body>" }, "*")
		}
	}
	window.addEventListener("message", e => {
		if (e.data?.from !== "webview") return
		setTimeout(() => { frame.remove(); resolve(e.data.origin + " " + loads) }, 200)
	})
	setTimeout(() => reject(new Error("the webview did not run, loads: " + loads)), 5000)
	document.body.append(frame)
})`

const completeSetup = `fetch("/api/v1/start", {
	method: "POST",
	headers: { "Content-Type": "application/json" },
	body: JSON.stringify({ library: {}, mediaPlayer: {}, torrent: {}, anilist: {}, discord: {}, manga: {}, notifications: {}, nakama: {} }),
}).then(response => response.status)`

func awaitResult(params *runtime.EvaluateParams) *runtime.EvaluateParams {
	return params.WithAwaitPromise(true)
}

func TestWebAppInABrowser(t *testing.T) {
	t.Parallel()
	chromium, err := exec.LookPath("chromium")
	if err != nil {
		t.Skip("chromium is not installed")
	}
	env := newEnvironment(t)

	options := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.ExecPath(chromium), chromedp.Flag("ignore-certificate-errors", true))
	allocator, stopBrowser := chromedp.NewExecAllocator(t.Context(), options...)
	defer stopBrowser()
	tab, closeTab := chromedp.NewContext(allocator)
	defer closeTab()
	tab, cancel := context.WithTimeout(tab, 150*time.Second)
	defer cancel()
	require.NoError(t, chromedp.Run(tab, chromedp.ActionFunc(func(ctx context.Context) error {
		_, err := cdppage.AddScriptToEvaluateOnNewDocument(recordPolicyViolations).Do(ctx)
		return err
	})))

	account := env.keycloak.allowed
	var label string
	var violations []string
	require.NoError(t, chromedp.Run(tab,
		chromedp.EmulateViewport(1280, 800),
		chromedp.Navigate(env.seanime.proxy.URL),
		chromedp.WaitVisible("#signin"),
		chromedp.Poll(`document.getElementById("signin").textContent.includes("Test provider")`, nil),
		chromedp.Text("#signin", &label),
		chromedp.Evaluate("window.policyViolations", &violations),
	))
	require.Equal(t, "Sign in with Test provider", label)
	require.Empty(t, violations, "the login page violates its own policy")

	require.NoError(t, chromedp.Run(tab,
		chromedp.Click("#signin"),
		chromedp.WaitVisible("#username"),
		chromedp.SendKeys("#username", account.username),
		chromedp.SendKeys("#password", account.password),
		chromedp.Click("#kc-login"),
		chromedp.WaitVisible("#root button"),
	))

	var setupStatus int
	require.NoError(t, chromedp.Run(tab, chromedp.Evaluate(completeSetup, &setupStatus, awaitResult)))
	require.Equal(t, http.StatusOK, setupStatus)

	for path, heading := range map[string]string{
		"/schedule":        "Release schedule",
		"/settings":        "Local Anime Library",
		"/search":          "Discover series",
		"/lists":           "All lists",
		"/manga":           "No manga found",
		"/extensions":      "Manage your plugins and content providers.",
		"/auto-downloader": "Automatically download new episodes",
		"/torrent-list":    "Active torrents",
		"/scan-summaries":  "Scan summaries",
	} {
		require.NoError(t, chromedp.Run(tab,
			chromedp.Navigate(env.seanime.proxy.URL+path),
			chromedp.Poll(`document.getElementById("root")?.innerText.includes(`+strconv.Quote(heading)+`)`, nil, chromedp.WithPollingTimeout(20*time.Second)),
			chromedp.Sleep(time.Second),
			chromedp.Evaluate("window.policyViolations", &violations),
		), path)
		require.Empty(t, violations, path)
	}

	var isolated, injected bool
	var webview string
	require.NoError(t, chromedp.Run(tab,
		chromedp.Evaluate("window.crossOriginIsolated", &isolated),
		chromedp.Evaluate(injectScript, &injected, awaitResult),
		chromedp.Evaluate("window.policyViolations", &violations),
		chromedp.Evaluate(openWebview, &webview, awaitResult),
	))
	require.True(t, isolated, "the subtitle renderer needs cross-origin isolation")
	require.False(t, injected, "injected markup ran script on the app's origin")
	require.GreaterOrEqual(t, len(violations), 3)
	require.Equal(t, "null 2", webview, "a plugin webview runs script in an origin of its own")
}
