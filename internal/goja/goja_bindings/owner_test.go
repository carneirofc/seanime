package goja_bindings

import (
	"context"
	"seanime/internal/goja/goja_runtime"
	"testing"
	"time"

	"github.com/dop251/goja"
	"github.com/stretchr/testify/require"
)

// newTestVM returns a runtime that belongs to the test until it ends.
func newTestVM(t *testing.T) *goja_runtime.VM {
	t.Helper()

	vm := goja_runtime.NewVM(goja.New())
	require.True(t, vm.TryAcquire())
	t.Cleanup(vm.Release)
	return vm
}

func requirePromise(t *testing.T, value goja.Value) *goja.Promise {
	t.Helper()

	promise, ok := value.Export().(*goja.Promise)
	require.True(t, ok, "value should export to a promise")
	return promise
}

// awaitPromiseState waits as the current user of the runtime, which is when its callbacks run.
func awaitPromiseState(t *testing.T, owner goja_runtime.Owner, promise *goja.Promise, expected goja.PromiseState) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	require.NoError(t, owner.Await(ctx, promise))
	require.Equal(t, expected, promise.State(), "%v", promise.Result())
}
