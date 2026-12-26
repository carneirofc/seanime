package goja_bindings

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"seanime/internal/goja/goja_runtime"
	"seanime/internal/security"
	"seanime/internal/stealth"
	"seanime/internal/util"
	"strings"
	"sync/atomic"
	"time"

	"github.com/dop251/goja"
	"github.com/imroc/req/v3"
	"github.com/rs/zerolog/log"
	"github.com/samber/lo"
)

const (
	maxConcurrentRequests = 50
	defaultTimeout        = 35 * time.Second
)

//////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Fetch
//////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

// Both clients dial through the hardened dialer. Extension code chooses the URL and
// follows redirects, so the pre-flight ValidateOutboundUrl below only covers the
// first hop and only the name as written; the dialer is what actually keeps an
// extension from reaching the machine's own network.
var (
	clientWithCloudFlareBypass = req.C().
					SetUserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36").
					SetTimeout(defaultTimeout).
					SetDial(security.HardenedDialContext(30*time.Second, 30*time.Second)).
					EnableInsecureSkipVerify().
					ImpersonateChrome()

	clientWithoutBypass = req.C().
				SetTimeout(defaultTimeout).
				SetDial(security.HardenedDialContext(30*time.Second, 30*time.Second))

	// clientViaStealth replays every request through the stealth gateway, which
	// applies its own SSRF guard to each hop and supplies the browser fingerprint.
	clientViaStealth = stealth.ForceReq(req.C().SetTimeout(defaultTimeout))
)

const maxResponseBytes = 256 << 20

func readResponse(resp *req.Response) error {
	if resp == nil || resp.Response == nil || resp.Body == nil {
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := util.ReadAllLimited(resp.Body, maxResponseBytes)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}
	resp.SetBody(body)
	return nil
}

// Fetch sends requests on other goroutines and settles their promises in callbacks given to post, which must run them
// with exclusive use of vm.
type Fetch struct {
	vm             *goja.Runtime
	post           func(fn func())
	fetchSem       chan struct{}
	closed         atomic.Bool
	allowedDomains []string // empty = allow all domains
	rules          []accessRule
	extensionId    string
}

// accessRule represents a pre-parsed allowed domain pattern
type accessRule struct {
	scheme     string
	host       string
	path       string
	wildcard   bool // matches *
	subdomain  bool // matches *.example.com
	pathPrefix bool // matches /path/* instead of exact /path
	port       string
}

var whitelistedDomains = []string{
	"api.github.com",
	"raw.githubusercontent.com",
	"shikimori.one",
	"anilist.co",
	"graphql.anilist.co",
	"myanimelist.net",
	"*.myanimelist.net",
	"seanime.app",
	"trakt.tv",
	"*.trakt.tv",
	"kitsu.io",
	"api.simkl.com",
	"simkl.com",
	"*.gstatic.com",
	"*.googleapis.com",
}

// NewFetch creates the fetch function of a runtime. post runs a callback with exclusive use of the runtime.
func NewFetch(extensionId string, vm *goja.Runtime, post func(fn func()), allowedDomains []string) *Fetch {
	f := &Fetch{
		vm:             vm,
		post:           post,
		fetchSem:       make(chan struct{}, maxConcurrentRequests),
		allowedDomains: allowedDomains,
		extensionId:    extensionId,
	}
	f.allowedDomains = lo.Uniq(append(f.allowedDomains, whitelistedDomains...))
	f.compileRules()

	return f
}

// CompileRules parses allowedDomains into efficient accessRules.
// Call this once when initializing Fetch or updating configuration.
func (f *Fetch) compileRules() {
	f.rules = make([]accessRule, 0, len(f.allowedDomains))

	for _, pattern := range f.allowedDomains {
		if pattern == "*" {
			f.rules = append(f.rules, accessRule{wildcard: true})
			continue
		}

		// Ensure we can parse it by adding a scheme if missing
		parseStr := pattern
		if !strings.Contains(pattern, "://") {
			parseStr = "https://" + pattern
		}

		u, err := url.Parse(parseStr)
		if err != nil {
			continue
		}

		rule := accessRule{
			host: u.Hostname(),
			path: u.Path,
			port: u.Port(),
		}

		// If the original pattern had a scheme, enforce it
		if strings.Contains(pattern, "://") {
			rule.scheme = u.Scheme
		}

		// Check for subdomain wildcard (*.example.com)
		// We check the original string because url.Parse might mess up the asterisk
		if strings.HasPrefix(pattern, "*.") || strings.HasPrefix(u.Hostname(), "*.") {
			rule.subdomain = true
			rule.host = strings.TrimPrefix(rule.host, "*.")
		}

		// Trailing slash indicates a prefix match for paths
		if strings.HasSuffix(pattern, "/") {
			rule.pathPrefix = true
		}

		f.rules = append(f.rules, rule)
	}
}

// Close stops the delivery of responses. Promises that are still pending stay pending.
func (f *Fetch) Close() {
	f.closed.Store(true)
}

// respond runs fn with exclusive use of the runtime, unless the fetch was closed.
func (f *Fetch) respond(fn func()) {
	if f.closed.Load() {
		return
	}
	f.post(fn)
}

type fetchOptions struct {
	Method             string
	Body               goja.Value
	Headers            map[string]string
	Timeout            int // seconds
	NoCloudFlareBypass bool
	Redirect           string
	Signal             *goja.Object // AbortSignal
	Stealth            *bool        // nil = follow the configured stealth mode
}

type fetchResult struct {
	body        []byte
	request     *req.Request
	response    *req.Response
	originalURL string
	json        interface{}
}

// BindFetch binds the fetch function to the VM. The owner settles its promises.
func BindFetch(extensionId string, vm *goja.Runtime, owner goja_runtime.Owner, allowedDomains ...[]string) *Fetch {

	ad := []string{"*"}
	if len(allowedDomains) > 0 {
		ad = allowedDomains[0]
	}

	// Create a new Fetch instance
	f := NewFetch(extensionId, vm, owner.Post, ad)
	_ = vm.Set("fetch", f.Fetch)

	return f
}

func (f *Fetch) redirectWithinAllowedDomains(next *http.Request, _ []*http.Request) error {
	if !f.isURLAllowed(next.URL.String()) {
		return fmt.Errorf("network access denied: redirect to '%s' does not match any allowed domain patterns", next.URL.Host)
	}
	return nil
}

func (f *Fetch) isURLAllowed(urlStr string) bool {
	if len(f.rules) == 0 {
		return false
	}

	u, err := url.Parse(urlStr)
	if err != nil {
		return false
	}

	targetHost := u.Hostname()
	targetPort := u.Port()

	for _, rule := range f.rules {
		if rule.wildcard {
			return true
		}

		// 1. Scheme Check (only if rule specifies one)
		if rule.scheme != "" && rule.scheme != u.Scheme {
			continue
		}

		// 2. Host Check
		hostMatches := false
		if rule.subdomain {
			// Matches domain.com or sub.domain.com
			if targetHost == rule.host || strings.HasSuffix(targetHost, "."+rule.host) {
				hostMatches = true
			}
		} else {
			// Exact match or localhost special handling
			if targetHost == rule.host {
				hostMatches = true
			} else if rule.host == "localhost" && (targetHost == "127.0.0.1" || targetHost == "::1") {
				// simple localhost alias handling
				hostMatches = true
			}
		}

		if !hostMatches {
			continue
		}

		// 3. Port Check (only if rule specifies one)
		if rule.port != "" && rule.port != targetPort {
			continue
		}

		// 4. Path Check
		if rule.path != "" && rule.path != "/" {
			if rule.pathPrefix {
				// /api/ allows /api/v1
				if !strings.HasPrefix(u.Path, rule.path) {
					continue
				}
			} else {
				// /api allows /api but not /api/v1
				// handle trailing slash ambiguity for exact matches
				cleanRule := strings.TrimSuffix(rule.path, "/")
				cleanTarget := strings.TrimSuffix(u.Path, "/")
				if cleanRule != cleanTarget {
					continue
				}
			}
		}

		return true
	}

	return false
}

func (f *Fetch) Fetch(call goja.FunctionCall) goja.Value {
	defer func() {
		if r := recover(); r != nil {
			log.Warn().Str("id", f.extensionId).Msgf("extension: fetch panic: %v", r)
		}
	}()

	promise, resolve, reject := f.vm.NewPromise()

	// Input validation
	if len(call.Arguments) == 0 {
		PanicThrowTypeError(f.vm, "fetch requires at least 1 argument")
	}

	url, ok := call.Argument(0).Export().(string)
	if !ok {
		PanicThrowTypeError(f.vm, "URL parameter must be a string")
	}

	// Parse options
	options := fetchOptions{
		Method:             "GET",
		Timeout:            int(defaultTimeout.Seconds()),
		NoCloudFlareBypass: false,
		Redirect:           "follow",
	}

	var reqBody interface{}
	var reqContentType string

	if len(call.Arguments) > 1 {
		rawOpts := call.Argument(1).ToObject(f.vm)
		if rawOpts != nil && !goja.IsUndefined(rawOpts) {

			if o := rawOpts.Get("method"); o != nil && !goja.IsUndefined(o) {
				if v, ok := o.Export().(string); ok {
					options.Method = strings.ToUpper(v)
				}
			}
			if o := rawOpts.Get("timeout"); o != nil && !goja.IsUndefined(o) {
				if v, ok := o.Export().(int); ok {
					options.Timeout = v
				}
			}
			if o := rawOpts.Get("headers"); o != nil && !goja.IsUndefined(o) {
				if v, ok := o.Export().(map[string]interface{}); ok {
					for k, interf := range v {
						if str, ok := interf.(string); ok {
							if options.Headers == nil {
								options.Headers = make(map[string]string)
							}
							options.Headers[k] = str
						}
					}
				}
			}

			options.Body = rawOpts.Get("body")

			if o := rawOpts.Get("noCloudflareBypass"); o != nil && !goja.IsUndefined(o) {
				if v, ok := o.Export().(bool); ok {
					options.NoCloudFlareBypass = v
				}
			}

			if o := rawOpts.Get("stealth"); o != nil && !goja.IsUndefined(o) && !goja.IsNull(o) {
				v := o.ToBoolean()
				options.Stealth = &v
			}

			if o := rawOpts.Get("redirect"); o != nil && !goja.IsUndefined(o) {
				if v, ok := o.Export().(string); ok {
					options.Redirect = v
				}
			}

			if o := rawOpts.Get("signal"); o != nil && !goja.IsUndefined(o) {
				if signalObj := o.ToObject(f.vm); signalObj != nil {
					options.Signal = signalObj
				}
			}
		}
	}

	switch options.Redirect {
	case "follow", "manual", "error":
	default:
		reject(NewError(f.vm, fmt.Errorf("invalid redirect option: %s", options.Redirect)))
		return f.vm.ToValue(promise)
	}

	// Check if URL is allowed based on domain restrictions
	if !f.isURLAllowed(url) {
		reject(NewError(f.vm, fmt.Errorf("network access denied: URL '%s' does not match any allowed domain patterns", url)))
		return f.vm.ToValue(promise)
	}

	if err := security.ValidateOutboundUrl(url); err != nil {
		reject(NewError(f.vm, err))
		return f.vm.ToValue(promise)
	}

	if options.Body != nil && !goja.IsUndefined(options.Body) {
		if fd, ok := getFormDataFromValue(f.vm, options.Body); ok {
			body, mp := fd.GetBuffer()
			reqBody = body
			reqContentType = mp.FormDataContentType()
		} else {
			switch v := options.Body.Export().(type) {
			case string:
				reqBody = v
			case io.Reader:
				reqBody = v
			// The buffers are copied because the script can keep writing to them while the request is sent
			case []byte:
				reqBody = bytes.Clone(v)
			case *goja.ArrayBuffer:
				reqBody = bytes.Clone(v.Bytes())
			case goja.ArrayBuffer:
				reqBody = bytes.Clone(v.Bytes())
			case map[string]interface{}:
				reqBody = v
				reqContentType = "application/json"
			default:
				reqBody = options.Body.String()
			}
		}
	}

	// Read here what the request needs from the signal: the goroutine below must not use the VM
	signalCtx, aborted := readAbortSignal(options.Signal)

	go func() {
		defer util.HandlePanicInModuleThen("goja/goja_bindings/Fetch", func() {})
		if f.closed.Load() {
			return
		}
		// Acquire semaphore
		f.fetchSem <- struct{}{}
		defer func() { <-f.fetchSem }()

		// Check if signal is already aborted
		if aborted || (signalCtx != nil && signalCtx.Err() != nil) {
			f.respond(func() {
				if reason := options.Signal.Get("reason"); gojaValueIsDefined(reason) {
					_ = reject(reason)
				} else {
					_ = reject(NewError(f.vm, fmt.Errorf("AbortError: The operation was aborted")))
				}
			})
			return
		}

		log.Trace().Str("id", f.extensionId).Str("url", url).Str("method", options.Method).Msgf("extension: Network request")

		directClient := clientWithCloudFlareBypass
		if options.NoCloudFlareBypass {
			directClient = clientWithoutBypass
		}

		send := func(client *req.Client) (*req.Request, *req.Response, error) {
			// Create request with timeout
			reqClient := client.Clone().SetTimeout(time.Duration(options.Timeout) * time.Second)
			switch options.Redirect {
			case "manual":
				reqClient.SetRedirectPolicy(req.NoRedirectPolicy())
			case "error":
				reqClient.SetRedirectPolicy(func(req *http.Request, via []*http.Request) error {
					return fmt.Errorf("redirect mode error: received redirect to %s", req.URL.String())
				})
			default:
				reqClient.SetRedirectPolicy(req.DefaultRedirectPolicy(), f.redirectWithinAllowedDomains)
			}

			request := reqClient.R().DisableAutoReadResponse()

			// Set headers
			for k, v := range options.Headers {
				request.SetHeader(k, v)
			}

			if reqContentType != "" {
				request.SetContentType(reqContentType)
			}

			// Set body if present
			if reqBody != nil {
				request.SetBody(reqBody)
			}

			// Set context from AbortSignal if provided
			if signalCtx != nil {
				request.SetContext(signalCtx)
			}

			var resp *req.Response
			var err error
			switch options.Method {
			case "GET":
				resp, err = request.Get(url)
			case "POST":
				resp, err = request.Post(url)
			case "PUT":
				resp, err = request.Put(url)
			case "DELETE":
				resp, err = request.Delete(url)
			case "PATCH":
				resp, err = request.Patch(url)
			case "HEAD":
				resp, err = request.Head(url)
			case "OPTIONS":
				resp, err = request.Options(url)
			default:
				resp, err = request.Send(options.Method, url)
			}
			if err == nil {
				err = readResponse(resp)
			}
			return request, resp, err
		}

		var result fetchResult
		var request *req.Request
		var resp *req.Response
		var err error

		switch decideStealth(options.Stealth) {
		case stealthRoute:
			request, resp, err = send(clientViaStealth)
		case stealthFallback:
			request, resp, err = send(directClient)
			if err == nil && resp.Response != nil && bodyIsReplayable(reqBody) &&
				stealth.IsChallenge(resp.StatusCode, resp.Header, resp.Bytes()) {
				log.Debug().Str("id", f.extensionId).Str("url", url).Msg("extension: Challenge detected, retrying through stealth gateway")
				if sReq, sResp, sErr := send(clientViaStealth); sErr == nil {
					request, resp = sReq, sResp
				} else {
					log.Warn().Err(sErr).Str("id", f.extensionId).Str("url", url).Msg("extension: Stealth gateway retry failed")
				}
			}
		default:
			request, resp, err = send(directClient)
		}

		if err != nil {
			f.respond(func() {
				_ = reject(NewError(f.vm, err))
			})
			return
		}

		rawBody := resp.Bytes()
		result.body = rawBody
		result.response = resp
		result.request = request
		result.originalURL = url

		if len(rawBody) > 0 {
			var data interface{}
			if err := json.Unmarshal(rawBody, &data); err != nil {
				result.json = nil
			} else {
				result.json = data
			}
		}

		f.respond(func() {
			_ = resolve(result.toGojaObject(f.vm))
		})
	}()

	return f.vm.ToValue(promise)
}

// readAbortSignal returns the context that the signal cancels, if it has one, and whether it is already aborted.
func readAbortSignal(signal *goja.Object) (ctx context.Context, aborted bool) {
	if signal == nil {
		return nil, false
	}
	if v := signal.Get("aborted"); gojaValueIsDefined(v) {
		aborted = v.ToBoolean()
	}
	if getContext, ok := goja.AssertFunction(signal.Get("_getContext")); ok {
		if v, err := getContext(goja.Undefined()); err == nil {
			ctx, _ = v.Export().(context.Context)
		}
	}
	return ctx, aborted
}

// finalURL returns the URL that answered, after any redirects.
// response.Request is the request as it was first sent; only the embedded http.Response has the last one.
func (f *fetchResult) finalURL() string {
	if last := f.response.Response.Request; last != nil && last.URL != nil {
		return last.URL.String()
	}
	return f.originalURL
}

func (f *fetchResult) toGojaObject(vm *goja.Runtime) *goja.Object {
	obj := vm.NewObject()
	_ = obj.Set("status", f.response.StatusCode)
	_ = obj.Set("statusText", f.response.Status)
	_ = obj.Set("method", f.request.Method)
	_ = obj.Set("rawHeaders", f.response.Header)
	_ = obj.Set("ok", f.response.IsSuccessState())
	_ = obj.Set("url", f.finalURL())
	_ = obj.Set("body", f.body)

	headers := make(map[string]string)
	for k, v := range f.response.Header {
		if len(v) > 0 {
			headers[k] = v[0]
		}
	}
	_ = obj.Set("headers", headers)

	cookies := make(map[string]string)
	for _, cookie := range f.response.Cookies() {
		cookies[cookie.Name] = cookie.Value
	}
	_ = obj.Set("cookies", cookies)
	_ = obj.Set("redirected", f.originalURL != "" && f.finalURL() != f.originalURL)
	_ = obj.Set("contentType", f.response.Header.Get("Content-Type"))
	_ = obj.Set("contentLength", f.response.ContentLength)

	_ = obj.Set("text", func() string {
		return string(f.body)
	})

	_ = obj.Set("json", func(call goja.FunctionCall) (ret goja.Value) {
		return vm.ToValue(f.json)
	})

	return obj
}

type stealthDecision int

const (
	stealthDirect stealthDecision = iota
	stealthFallback
	stealthRoute
)

// decideStealth resolves the per-call `stealth` option against the configured mode.
// An explicit `stealth: true` needs the gateway to be enabled; `stealth: false` always
// goes direct.
func decideStealth(override *bool) stealthDecision {
	if override != nil {
		if *override && stealth.Available() {
			return stealthRoute
		}
		return stealthDirect
	}
	if stealth.Routed(stealth.CategoryExtension) {
		return stealthRoute
	}
	if stealth.FallbackEnabled() {
		return stealthFallback
	}
	return stealthDirect
}

// bodyIsReplayable reports whether a request body can be sent a second time. Readers
// (including FormData buffers) are consumed by the first attempt.
func bodyIsReplayable(body interface{}) bool {
	switch body.(type) {
	case nil, string, []byte, map[string]interface{}:
		return true
	}
	return false
}
