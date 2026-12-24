package goja_runtime

import (
	"context"
	gojautil "seanime/internal/util/goja"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/dop251/goja"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func acquiredVM(t *testing.T) *VM {
	t.Helper()
	vm := NewVM(goja.New())
	require.True(t, vm.TryAcquire())
	return vm
}

func TestVMRunsCallbacksInOrderWhileItsOwnerWaits(t *testing.T) {
	vm := acquiredVM(t)
	promise, resolve, _ := vm.Runtime.NewPromise()

	var order []int // not guarded: the callbacks must run on this goroutine
	for i := range 3 {
		vm.Post(func() { order = append(order, i) })
	}
	vm.Post(func() { panic("broken callback") })
	vm.Post(func() { _ = resolve("done") })

	require.Empty(t, order, "a callback ran while the runtime was in use")
	require.NoError(t, vm.Await(t.Context(), promise))
	require.Equal(t, []int{0, 1, 2}, order)
	require.Equal(t, "done", promise.Result().Export())
}

func TestVMAwaitHonorsContext(t *testing.T) {
	vm := acquiredVM(t)
	promise, _, _ := vm.Runtime.NewPromise()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()

	require.ErrorIs(t, vm.Await(ctx, promise), context.DeadlineExceeded)
	require.Error(t, vm.Await(t.Context(), nil))
}

func TestVMSleepRunsCallbacks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		vm := acquiredVM(t)
		ran := 0
		vm.Post(func() { ran++ })
		go func() {
			time.Sleep(time.Second)
			vm.Post(func() { ran++ })
		}()

		start := time.Now()
		vm.Sleep(5 * time.Second)
		require.Equal(t, 5*time.Second, time.Since(start))
		require.Equal(t, 2, ran)
	})
}

func TestVMIsExclusive(t *testing.T) {
	vm := NewVM(goja.New())
	_, err := vm.Runtime.RunString(`let count = 0; function increment() { count++ }`)
	require.NoError(t, err)
	increment, _ := goja.AssertFunction(vm.Runtime.Get("increment"))

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 200 {
				vm.Post(func() { _, _ = increment(goja.Undefined()) })
				if vm.TryAcquire() {
					_, _ = increment(goja.Undefined())
					vm.Release()
				} else {
					vm.Post(func() { _, _ = increment(goja.Undefined()) })
				}
			}
		})
	}
	wg.Wait()

	require.Eventually(t, vm.TryAcquire, 5*time.Second, time.Millisecond, "the runtime was never released")
	require.Equal(t, int64(2*8*200), mustRun(t, vm.Runtime, `count`))
}

// Nothing may outlive the callbacks: a goroutine per runtime would keep every runtime the pool drops in memory.
func TestVMHasNoGoroutineOfItsOwn(t *testing.T) {
	synctest.Test(t, func(*testing.T) {
		for range 5 {
			vm := NewVM(goja.New())
			vm.Post(func() {})
			vm.Scheduler(nil).ScheduleAsync(func() error { return nil })
		}
	}) // panics if a goroutine is still blocked here
}

func TestVMSchedulerReportsErrorsAndPanics(t *testing.T) {
	vm := acquiredVM(t)
	var errs []string
	scheduler := vm.Scheduler(func(err error) { errs = append(errs, err.Error()) })
	scheduler.ScheduleAsync(func() error { return context.Canceled })
	scheduler.ScheduleAsync(func() error { panic("broken job") })
	scheduler.ScheduleAsync(func() error { return nil })

	vm.Sleep(time.Millisecond)
	require.Equal(t, []string{"context canceled", "panic in async job: broken job"}, errs)
}

func TestPoolSkipsRuntimesThatStillRunCallbacks(t *testing.T) {
	logger := zerolog.Nop()
	pool := newPool(0, func(*VM) {}, &logger)

	first, err := pool.Get(t.Context())
	require.NoError(t, err)

	entered, finish := make(chan struct{}), make(chan struct{})
	first.Post(func() { close(entered); <-finish })
	pool.Put(first)
	<-entered

	second, err := pool.Get(t.Context())
	require.NoError(t, err)
	require.NotSame(t, first, second)

	close(finish)
	require.Eventually(t, first.TryAcquire, time.Second, time.Millisecond)
}

func TestScheduledVMBorrowExcludesJobs(t *testing.T) {
	scheduler := gojautil.NewScheduler()
	defer scheduler.Stop()
	owner := NewScheduledVM(scheduler)
	vm := goja.New()
	promise, resolve, _ := vm.NewPromise()

	var order []string // not guarded: the jobs must not overlap with the borrower
	pauses, resumes := 0, 0
	err := owner.Borrow(func() error {
		owner.Post(func() { order = append(order, "callback") })
		scheduler.ScheduleAsync(func() error { order = append(order, "job"); return resolve("done") })
		time.Sleep(20 * time.Millisecond)
		order = append(order, "borrower")
		return owner.Await(t.Context(), promise)
	}, func() { pauses++ }, func() { resumes++ })

	require.NoError(t, err)
	require.Equal(t, []string{"borrower", "callback", "job"}, order)
	require.Positive(t, pauses)
	require.Equal(t, pauses, resumes)
}

func TestScheduledVMJobAwaitsPostedCallbacks(t *testing.T) {
	scheduler := gojautil.NewScheduler()
	defer scheduler.Stop()
	owner := NewScheduledVM(scheduler)

	require.NoError(t, scheduler.Schedule(func() error {
		promise, resolve, _ := goja.New().NewPromise()
		go owner.Post(func() { _ = resolve("done") })
		return owner.Await(t.Context(), promise)
	}))
}

func TestScheduledVMStopReleasesTheBorrower(t *testing.T) {
	scheduler := gojautil.NewScheduler()
	owner := NewScheduledVM(scheduler)
	promise, _, _ := goja.New().NewPromise()

	err := owner.Borrow(func() error {
		require.ErrorIs(t, owner.Await(t.Context(), promise), ErrSchedulerStopped)
		return owner.Await(t.Context(), promise)
	}, func() { scheduler.Stop(); owner.Stop() }, func() {})
	require.ErrorIs(t, err, ErrSchedulerStopped)
	require.ErrorIs(t, owner.Borrow(func() error { return nil }, nil, nil), ErrSchedulerStopped)
}

func TestBindAwait(t *testing.T) {
	vm := acquiredVM(t)
	BindAwait(vm.Runtime, vm)
	_ = vm.Runtime.Set("later", func(value string, fail bool) goja.Value {
		promise, resolve, reject := vm.Runtime.NewPromise()
		go vm.Post(func() {
			if fail {
				_ = reject(value)
				return
			}
			_ = resolve(value)
		})
		return vm.Runtime.ToValue(promise)
	})

	require.Equal(t, "ab", mustRun(t, vm.Runtime, `$await(later("a", false)) + $await(later("b", false))`))
	require.Equal(t, "plain", mustRun(t, vm.Runtime, `$await("plain")`))
	_, err := vm.Runtime.RunString(`$await(later("broken", true))`)
	require.ErrorContains(t, err, "promise rejected: broken")
}

func mustRun(t *testing.T, vm *goja.Runtime, script string) any {
	t.Helper()
	value, err := vm.RunString(script)
	require.NoError(t, err)
	return value.Export()
}
