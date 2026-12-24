package extension_repo

import (
	"context"
	"fmt"
	"seanime/internal/extension"
	"seanime/internal/goja/goja_runtime"
	"testing"
	"time"

	"github.com/dop251/goja"
	"github.com/stretchr/testify/require"
)

func loadConcurrencyTestPlugin(t *testing.T, payload string) (*GojaPlugin, error) {
	t.Helper()

	opts := DefaultTestPluginOptions()
	opts.ID = t.Name()
	opts.Payload = payload
	opts.SetupHooks = false
	opts.Permissions = extension.PluginPermissions{
		Allow: extension.PluginAllowlist{NetworkAccess: extension.PluginNetworkAcess{
			AllowedDomains: []string{"*"},
			Reasoning:      "the test server",
		}},
	}

	type loaded struct {
		plugin *GojaPlugin
		err    error
	}
	done := make(chan loaded, 1)
	go func() {
		p, _, _, _, _, err := InitTestPlugin(t, opts)
		done <- loaded{p, err}
	}()

	select {
	case l := <-done:
		if l.plugin != nil {
			t.Cleanup(l.plugin.ClearInterrupt)
		}
		return l.plugin, l.err
	case <-time.After(20 * time.Second):
		t.Fatal("the plugin did not finish loading")
		return nil, nil
	}
}

func requireStoreValue(t *testing.T, p *GojaPlugin, key string, expected any) {
	t.Helper()
	require.Eventually(t, func() bool { return p.store.Has(key) }, 5*time.Second, 5*time.Millisecond, "%q was never set", key)
	require.Equal(t, expected, p.store.Get(key))
}

// runInHookRuntime runs a script the way the handler of a hook runs.
func runInHookRuntime(t *testing.T, p *GojaPlugin, script string) any {
	t.Helper()

	var ret any
	done := make(chan error, 1)
	go func() {
		done <- p.runtimeManager.Run(context.Background(), p.ext.ID, func(vm *goja.Runtime) error {
			value, err := vm.RunString(script)
			if err == nil {
				ret = value.Export()
			}
			return err
		})
	}()

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(10 * time.Second):
		t.Fatal("the hook did not return")
	}
	return ret
}

func TestPluginHookAwaitsAsynchronousResults(t *testing.T) {
	server := newEchoServer(t)
	p, err := loadConcurrencyTestPlugin(t, `function init() {}`)
	require.NoError(t, err)

	ret := runInHookRuntime(t, p, fmt.Sprintf(`(() => {
		%s
		let watched = ""
		$store.watch("hook", value => { watched = value })
		const first = fetch(%q)
		const second = fetch(%q)
		for (let i = 0; i < 20; i++) work()
		$store.set("hook", "changed")
		$sleep(100)
		return [$await(first).json().path, $await(second).json().path, watched]
	})()`, busyLoop, server.URL+"/1", server.URL+"/2"))
	require.Equal(t, []any{"/1", "/2", "changed"}, ret)
}

func TestPluginHookPromisesSettleAfterTheHookReturned(t *testing.T) {
	server := newEchoServer(t)
	p, err := loadConcurrencyTestPlugin(t, `function init() {}`)
	require.NoError(t, err)

	for i := range 10 {
		runInHookRuntime(t, p, fmt.Sprintf(`(() => {
			%s
			fetch(%q).then(async r => { work(); await null; $store.set("path-%d", r.json().path) })
			work()
		})()`, busyLoop, fmt.Sprintf("%s/%d", server.URL, i), i))
	}
	for i := range 10 {
		requireStoreValue(t, p, fmt.Sprintf("path-%d", i), fmt.Sprintf("/%d", i))
	}
}

// The register callback runs on the goroutine that loads the plugin, while the scheduler already accepts jobs.
func TestPluginUIRegisterDoesNotOverlapWithJobs(t *testing.T) {
	server := newEchoServer(t)
	p, err := loadConcurrencyTestPlugin(t, fmt.Sprintf(`function init() {
		$ui.register((ctx) => {
			%s
			const order = []
			ctx.setTimeout(() => { work(); order.push("timeout") }, 0)
			ctx.fetch(%q).then(() => { work(); order.push("fetch"); $store.set("order", order.join()) })
			for (let i = 0; i < 40; i++) work()
			order.push("sync")
		})
	}`, busyLoop, server.URL))
	require.NoError(t, err)

	require.Eventually(t, func() bool { return p.store.Has("order") }, 5*time.Second, 5*time.Millisecond)
	require.Contains(t, []any{"sync,timeout,fetch", "sync,fetch"}, p.store.Get("order"))
}

func TestPluginUIAwait(t *testing.T) {
	server := newEchoServer(t)

	t.Run("in the register callback", func(t *testing.T) {
		p, err := loadConcurrencyTestPlugin(t, fmt.Sprintf(`function init() {
			$ui.register((ctx) => {
				let slept = false
				ctx.setTimeout(() => { slept = true }, 1)
				$sleep(100)
				$store.set("slept", slept)
				$store.set("global", $await(fetch(%q)).json().path)
				$store.set("context", $await(ctx.fetch(%q)).json().path)
			})
		}`, server.URL+"/global", server.URL+"/context"))
		require.NoError(t, err)
		requireStoreValue(t, p, "slept", true)
		requireStoreValue(t, p, "global", "/global")
		requireStoreValue(t, p, "context", "/context")
	})

	t.Run("in a job", func(t *testing.T) {
		p, err := loadConcurrencyTestPlugin(t, fmt.Sprintf(`function init() {
			$ui.register((ctx) => {
				ctx.setTimeout(() => {
					$store.set("global", $await(fetch(%q)).json().path)
					$store.set("context", $await(ctx.fetch(%q)).json().path)
				}, 1)
			})
		}`, server.URL+"/global", server.URL+"/context"))
		require.NoError(t, err)
		requireStoreValue(t, p, "global", "/global")
		requireStoreValue(t, p, "context", "/context")
	})

	t.Run("while the plugin is unloaded", func(t *testing.T) {
		_, err := loadConcurrencyTestPlugin(t, `function init() {
			$ui.register((ctx) => {
				for (let i = 0; i < 5; i++) ctx.setTimeout(() => { throw new Error("broken") }, 1)
				try { $await(new Promise(() => {})) } catch (e) {}
				$await(new Promise(() => {}))
			})
		}`)
		require.ErrorContains(t, err, goja_runtime.ErrSchedulerStopped.Error())
	})
}

func TestPluginUIChromeDPSettles(t *testing.T) {
	p, err := loadConcurrencyTestPlugin(t, `function init() {
		$ui.register((ctx) => {
			ctx.chromeDP.scrape("http://127.0.0.1:1", { timeout: 1 }).then(
				() => $store.set("settled", true),
				() => $store.set("settled", true),
			)
		})
	}`)
	require.NoError(t, err)
	requireStoreValue(t, p, "settled", true)
}

// An effect that changes its own dependency while it runs must not run again because of it.
func TestPluginUIEffectIgnoresChangesMadeWhileItRuns(t *testing.T) {
	p, err := loadConcurrencyTestPlugin(t, `function init() {
		$ui.register((ctx) => {
			const state = ctx.state({ n: 0 })
			let runs = 0
			ctx.effect(() => {
				runs++
				state.set({ n: runs })
				$sleep(60)
				$store.set("runs", runs)
			}, [state])
			state.set({ n: -1 })
		})
	}`)
	require.NoError(t, err)
	time.Sleep(400 * time.Millisecond)
	requireStoreValue(t, p, "runs", int64(1))
}

func TestPluginUIStatesAreReadOnlyInJobs(t *testing.T) {
	p, err := loadConcurrencyTestPlugin(t, `function init() {
		$ui.register((ctx) => {
			const value = { n: 0 }
			const state = ctx.state(value)
			const double = ctx.computed(() => state.get().n * 2, [state])
			ctx.effect(() => { $store.set("effect", true) }, [state])

			// Subscribers compare the state while this keeps changing the object it holds
			ctx.setTimeout(() => {
				state.set(value)
				const end = Date.now() + 200
				while (Date.now() < end) {
					value.n++
					value["key" + value.n % 50] = value.n
				}
				value.n = 21
				state.set({ n: 21 })
			}, 10)
			ctx.setTimeout(() => { $store.set("double", double.get()) }, 600)
		})
	}`)
	require.NoError(t, err)
	requireStoreValue(t, p, "double", int64(42))
	requireStoreValue(t, p, "effect", true)
}
