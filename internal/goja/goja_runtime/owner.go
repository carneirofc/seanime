package goja_runtime

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/dop251/goja"
	"github.com/rs/zerolog/log"
)

// promisePollInterval is how often a waiting owner looks at its promise when no callback arrives.
// It only matters for promises that are settled without a callback.
const promisePollInterval = 10 * time.Millisecond

var errNilPromise = errors.New("cannot wait for nil promise")

// Owner serialises the use of one goja runtime, which must never be used by two goroutines at once.
//
// A binding that finishes its work on another goroutine hands the result over with Post and must not touch the
// runtime, or a value that belongs to it, outside the callback.
type Owner interface {
	// Post queues fn to run with exclusive use of the runtime. It never blocks and can be called from any goroutine.
	Post(fn func())
	// Await blocks until the promise settles or ctx is done, running the posted callbacks in the meantime.
	// Only the goroutine that is using the runtime may call it.
	Await(ctx context.Context, promise *goja.Promise) error
	// Sleep blocks for d, running the posted callbacks in the meantime.
	// Only the goroutine that is using the runtime may call it.
	Sleep(d time.Duration)
}

// AsyncScheduler runs jobs that need a runtime without waiting for them.
type AsyncScheduler interface {
	ScheduleAsync(job func() error)
}

// BindAwait binds $await, which blocks the calling JavaScript until a promise settles.
// Hooks return without waiting for promises, so they need it to use an asynchronous result.
func BindAwait(runtime *goja.Runtime, owner Owner) {
	_ = runtime.Set("$await", func(value goja.Value) (goja.Value, error) {
		promise, ok := value.Export().(*goja.Promise)
		if !ok {
			return value, nil
		}
		if err := owner.Await(context.Background(), promise); err != nil {
			return nil, err
		}
		if promise.State() == goja.PromiseStateRejected {
			return nil, fmt.Errorf("promise rejected: %v", promise.Result())
		}
		return promise.Result(), nil
	})
}

// callbackQueue holds the callbacks posted to a runtime, in order.
type callbackQueue struct {
	mu      sync.Mutex
	pending []func()
	wake    chan struct{}
}

func newCallbackQueue() callbackQueue {
	return callbackQueue{wake: make(chan struct{}, 1)}
}

// signal wakes the owner if it is waiting.
func (q *callbackQueue) signal() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

// popLocked removes the first callback. The caller holds mu.
func (q *callbackQueue) popLocked() func() {
	if len(q.pending) == 0 {
		q.pending = nil
		return nil
	}
	fn := q.pending[0]
	q.pending[0] = nil
	q.pending = q.pending[1:]
	return fn
}

// runNext runs the first callback and reports whether there was one.
func (q *callbackQueue) runNext() bool {
	q.mu.Lock()
	fn := q.popLocked()
	q.mu.Unlock()
	if fn == nil {
		return false
	}
	runCallback(fn)
	return true
}

func (q *callbackQueue) await(ctx context.Context, promise *goja.Promise) error {
	ticker := time.NewTicker(promisePollInterval)
	defer ticker.Stop()

	for promise.State() == goja.PromiseStatePending {
		if err := ctx.Err(); err != nil {
			return err
		}
		if q.runNext() {
			continue
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-q.wake:
		case <-ticker.C:
		}
	}
	return nil
}

func (q *callbackQueue) sleep(d time.Duration) {
	timer := time.NewTimer(d)
	defer timer.Stop()

	for {
		select {
		case <-timer.C:
			return
		default:
		}
		if q.runNext() {
			continue
		}
		select {
		case <-timer.C:
			return
		case <-q.wake:
		}
	}
}

// runCallback runs one callback and recovers from its panic, so that it cannot take the owner down with it.
func runCallback(fn func()) {
	defer func() {
		if r := recover(); r != nil {
			log.Warn().Msgf("extension: response callback panic: %v", r)
		}
	}()
	fn()
}
