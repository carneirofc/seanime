package goja_bindings

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"seanime/internal/goja/goja_runtime"
	gojautil "seanime/internal/util/goja"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dop251/goja"
	"github.com/stretchr/testify/require"
)

func TestAbortContextStateAndReason(t *testing.T) {
	t.Run("default abort state and reason", func(t *testing.T) {
		rt := newAbortTestRuntime(t)

		val, err := rt.run(t, `
			(() => {
				const controller = new AbortContext();
				const signal = controller.signal;
				const initialAborted = signal.aborted;

				controller.abort();
				const defaultReason = String(signal.reason);

				controller.abort("ignored");

				return {
					initialAborted,
					finalAborted: signal.aborted,
					defaultReason,
					finalReason: String(signal.reason),
				};
			})()
		`)
		require.NoError(t, err)

		obj := val.(map[string]any)
		require.Equal(t, false, obj["initialAborted"])
		require.Equal(t, true, obj["finalAborted"])
		require.Contains(t, obj["defaultReason"], "context canceled")
		require.Equal(t, obj["defaultReason"], obj["finalReason"])
	})

	t.Run("custom abort reason", func(t *testing.T) {
		rt := newAbortTestRuntime(t)

		val, err := rt.run(t, `
			(() => {
				const controller = new AbortContext();
				controller.abort("Custom reason");
				return {
					aborted: controller.signal.aborted,
					reason: controller.signal.reason,
				};
			})()
		`)
		require.NoError(t, err)

		require.Equal(t, map[string]any{"aborted": true, "reason": "Custom reason"}, val)
	})
}

func TestAbortContextAbortListeners(t *testing.T) {
	t.Run("listener fires once when registered before abort", func(t *testing.T) {
		rt := newAbortTestRuntime(t)

		var count atomic.Int32
		reasons := make(chan string, 1)
		_ = rt.vm.Set("recordAbort", func(reason string) {
			count.Add(1)
			reasons <- reason
		})

		_, err := rt.run(t, `
			(() => {
				const controller = new AbortContext();
				controller.signal.addEventListener("abort", () => {
					recordAbort(String(controller.signal.reason));
				});
				controller.abort("first");
				controller.abort("second");
			})();
		`)
		require.NoError(t, err)

		select {
		case reason := <-reasons:
			require.Equal(t, "first", reason)
		case <-time.After(time.Second):
			t.Fatal("abort listener was not called")
		}

		require.Eventually(t, func() bool {
			return count.Load() == 1
		}, time.Second, 10*time.Millisecond)
		time.Sleep(50 * time.Millisecond)
		require.Equal(t, int32(1), count.Load())
	})

	t.Run("listener added after abort fires asynchronously", func(t *testing.T) {
		rt := newAbortTestRuntime(t)

		reasons := make(chan string, 1)
		_ = rt.vm.Set("recordAbort", func(reason string) {
			reasons <- reason
		})

		_, err := rt.run(t, `
			(() => {
				const controller = new AbortContext();
				controller.abort("late-reason");
				controller.signal.addEventListener("abort", () => {
					recordAbort(String(controller.signal.reason));
				});
			})();
		`)
		require.NoError(t, err)

		select {
		case reason := <-reasons:
			require.Equal(t, "late-reason", reason)
		case <-time.After(time.Second):
			t.Fatal("late abort listener was not called")
		}
	})
}

func TestAbortContextWithFetch(t *testing.T) {
	t.Run("already aborted signal rejects before request starts", func(t *testing.T) {
		rt := newAbortTestRuntime(t)

		var requestCount atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestCount.Add(1)
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		fetch := BindFetch("", rt.vm, rt.owner, []string{"*"})
		defer fetch.Close()

		reason, err := rt.run(t, fmt.Sprintf(`
			(() => {
				const controller = new AbortContext();
				controller.abort("request aborted");
				return fetch(%q, {
					signal: controller.signal,
				});
			})()
		`, server.URL))
		require.ErrorContains(t, err, "rejected")
		require.Equal(t, "request aborted", reason)
		require.Equal(t, int32(0), requestCount.Load())
	})

	t.Run("in-flight request is canceled through signal context", func(t *testing.T) {
		rt := newAbortTestRuntime(t)

		started := make(chan struct{})
		canceled := make(chan struct{})
		var startedOnce sync.Once
		var canceledOnce sync.Once

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			startedOnce.Do(func() { close(started) })

			select {
			case <-r.Context().Done():
				canceledOnce.Do(func() { close(canceled) })
			case <-time.After(2 * time.Second):
				w.WriteHeader(http.StatusGatewayTimeout)
			}
		}))
		defer server.Close()

		fetch := BindFetch("", rt.vm, rt.owner, []string{"*"})
		defer fetch.Close()

		_, err := rt.run(t, fmt.Sprintf(`
			globalThis.controller = new AbortContext();
			globalThis.request = fetch(%q, {
				signal: controller.signal,
			});
			null
		`, server.URL))
		require.NoError(t, err)

		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("request never reached test server")
		}

		_, err = rt.run(t, `controller.abort("stop-now")`)
		require.NoError(t, err)

		select {
		case <-canceled:
		case <-time.After(2 * time.Second):
			t.Fatal("request context was not canceled")
		}

		_, err = rt.run(t, `request`)
		require.ErrorContains(t, err, "canceled")
	})

	t.Run("request that still waits for its turn is not sent", func(t *testing.T) {
		rt := newAbortTestRuntime(t)

		fetch := BindFetch("", rt.vm, rt.owner, []string{"*"})
		defer fetch.Close()
		for range maxConcurrentRequests {
			fetch.fetchSem <- struct{}{}
		}

		_, err := rt.run(t, `
			const controller = new AbortContext();
			globalThis.request = fetch("http://127.0.0.1:1", { signal: controller.signal });
			controller.abort("changed my mind");
		`)
		require.NoError(t, err)
		<-fetch.fetchSem

		reason, err := rt.run(t, `request`)
		require.ErrorContains(t, err, "rejected")
		require.Equal(t, "changed my mind", reason)
	})
}

// abortTestRuntime is a runtime whose scheduler runs everything, as in the UI of a plugin.
type abortTestRuntime struct {
	vm        *goja.Runtime
	scheduler *gojautil.Scheduler
	owner     *goja_runtime.ScheduledVM
}

func newAbortTestRuntime(t *testing.T) *abortTestRuntime {
	t.Helper()

	vm := goja.New()
	scheduler := gojautil.NewScheduler()
	BindAbortContext(vm, scheduler)
	t.Cleanup(scheduler.Stop)

	return &abortTestRuntime{vm: vm, scheduler: scheduler, owner: goja_runtime.NewScheduledVM(scheduler)}
}

// run runs a script and waits for the promise it returns, if it does.
func (r *abortTestRuntime) run(t *testing.T, script string) (ret any, err error) {
	t.Helper()

	err = r.scheduler.Schedule(func() error {
		value, err := r.vm.RunString(script)
		if err != nil {
			return err
		}
		promise, ok := value.Export().(*goja.Promise)
		if !ok {
			ret = value.Export()
			return nil
		}
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		if err := r.owner.Await(ctx, promise); err != nil {
			return err
		}
		ret = promise.Result().Export()
		if promise.State() == goja.PromiseStateRejected {
			return fmt.Errorf("rejected: %s", promise.Result())
		}
		return nil
	})
	return ret, err
}
