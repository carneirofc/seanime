package extension_repo

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"seanime/internal/events"
	"seanime/internal/extension"
	"seanime/internal/goja/goja_runtime"
	"seanime/internal/util"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// These tests are about the race detector as much as about their assertions: a goja runtime that is used by two
// goroutines usually still gives the right answer.

func newConcurrencyTestProvider(t *testing.T, payload string) *gojaProviderBase {
	t.Helper()

	logger := util.NewLogger()
	ext := &extension.Extension{
		ID:       strings.ReplaceAll(t.Name(), "/", "-"),
		Name:     "Concurrency",
		Language: extension.LanguageJavascript,
		Type:     extension.TypeAnimeTorrentProvider,
		Payload:  payload,
	}
	provider, err := initializeProviderBase(ext, ext.Language, logger, goja_runtime.NewManager(logger), events.NewMockWSEventManager(logger))
	require.NoError(t, err)
	t.Cleanup(provider.ClearInterrupt)
	return provider
}

func callProvider(t *testing.T, provider *gojaProviderBase, method string, args ...any) any {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	ret, err := provider.callClassMethod(ctx, method, args...)
	require.NoError(t, err)
	return ret
}

func newEchoServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, `{"path": %q}`, r.URL.Path)
	}))
	t.Cleanup(server.Close)
	return server
}

const busyLoop = `
function work() {
	let total = 0
	const seen = {}
	for (let i = 0; i < 20000; i++) {
		seen["k" + (i % 50)] = i
		total += i
	}
	return total
}
`

func TestProviderKeepsRunningWhileResponsesArrive(t *testing.T) {
	server := newEchoServer(t)
	provider := newConcurrencyTestProvider(t, busyLoop+`
class Provider {
	async run(base) {
		const order = []
		const first = fetch(base + "/1").then(r => { order.push("first"); work(); return r.json().path })
		work()
		const second = fetch(base + "/2").then(r => { order.push("second"); work(); return r.json().path })
		for (let i = 0; i < 20; i++) work()
		order.push("sync")
		const paths = await Promise.all([first, second])
		return { paths, startedWith: order[0], count: order.length }
	}
}
`)

	ret := callProvider(t, provider, "run", server.URL)
	require.Equal(t, map[string]any{
		"paths":       []any{"/1", "/2"},
		"startedWith": "sync", // a callback never interrupts the code that is running
		"count":       int64(3),
	}, ret)
}

func TestProviderRuntimeIsReusedWhilePromisesArePending(t *testing.T) {
	server := newEchoServer(t)
	provider := newConcurrencyTestProvider(t, busyLoop+`
class Provider {
	fireAndForget(base) {
		fetch(base + "/ignored").then(r => { work(); $store.set("done-" + Math.random(), r.json().path) })
		return "returned"
	}
	busy() {
		return work()
	}
	finished() {
		return $store.values().length
	}
}
`)

	const calls = 20
	var wg sync.WaitGroup
	for range calls {
		wg.Go(func() {
			ret, err := provider.callClassMethod(t.Context(), "fireAndForget", server.URL)
			if err != nil || ret != "returned" {
				t.Errorf("fireAndForget returned %v, %v", ret, err)
			}
			if _, err := provider.callClassMethod(t.Context(), "busy"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	require.Eventually(t, func() bool {
		return callProvider(t, provider, "finished") == int64(calls)
	}, 5*time.Second, 20*time.Millisecond, "promises nobody waited for still have to settle")
}

func TestProviderStoreWatchRunsOnTheRuntimeThatRegisteredIt(t *testing.T) {
	provider := newConcurrencyTestProvider(t, busyLoop+`
class Provider {
	async run() {
		const seen = []
		await new Promise(resolve => {
			$store.watch("key", value => { work(); seen.push(value); resolve() })
			$store.set("key", "changed")
			for (let i = 0; i < 20; i++) work()
			seen.push("sync")
		})
		return seen
	}
}
`)

	require.Equal(t, []any{"sync", "changed"}, callProvider(t, provider, "run"))
}
