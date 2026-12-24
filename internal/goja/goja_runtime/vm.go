package goja_runtime

import (
	"context"
	"fmt"
	"time"

	"github.com/dop251/goja"
)

// VM is a pooled runtime and its Owner.
//
// The goroutine that takes it from the pool has exclusive use of the runtime until it puts it back. Callbacks posted
// in the meantime run on that goroutine while it waits for a promise. The ones that arrive later, because the code
// did not wait for its promises, run on a goroutine of their own as soon as the runtime is free.
type VM struct {
	Runtime   *goja.Runtime
	callbacks callbackQueue
	busy      bool // guarded by callbacks.mu
}

// NewVM returns an owner for a runtime that nothing uses yet.
func NewVM(runtime *goja.Runtime) *VM {
	return &VM{Runtime: runtime, callbacks: newCallbackQueue()}
}

// TryAcquire takes exclusive use of the runtime unless something else has it.
func (v *VM) TryAcquire() bool {
	v.callbacks.mu.Lock()
	defer v.callbacks.mu.Unlock()
	if v.busy {
		return false
	}
	v.busy = true
	return true
}

// Release gives up the use of the runtime. Callbacks that are still queued run on another goroutine, so that the
// caller does not wait for work it did not ask for.
func (v *VM) Release() {
	v.callbacks.mu.Lock()
	defer v.callbacks.mu.Unlock()
	if len(v.callbacks.pending) > 0 {
		go v.drain()
		return
	}
	v.busy = false
}

// Post implements Owner.
func (v *VM) Post(fn func()) {
	v.callbacks.mu.Lock()
	v.callbacks.pending = append(v.callbacks.pending, fn)
	idle := !v.busy
	v.busy = true
	v.callbacks.mu.Unlock()

	if idle {
		go v.drain()
		return
	}
	v.callbacks.signal()
}

// Await implements Owner.
func (v *VM) Await(ctx context.Context, promise *goja.Promise) error {
	if promise == nil {
		return errNilPromise
	}
	return v.callbacks.await(ctx, promise)
}

// Sleep implements Owner.
func (v *VM) Sleep(d time.Duration) {
	v.callbacks.sleep(d)
}

// drain runs the queued callbacks and releases the runtime. The caller hands over its exclusive use.
func (v *VM) drain() {
	for {
		v.callbacks.mu.Lock()
		fn := v.callbacks.popLocked()
		if fn == nil {
			v.busy = false
		}
		v.callbacks.mu.Unlock()

		if fn == nil {
			return
		}
		runCallback(fn)
	}
}

// Scheduler returns a scheduler that runs its jobs on this runtime. onException receives their errors and panics; it
// may be nil and must not use the runtime.
func (v *VM) Scheduler(onException func(err error)) AsyncScheduler {
	return &vmScheduler{vm: v, onException: onException}
}

type vmScheduler struct {
	vm          *VM
	onException func(err error)
}

func (s *vmScheduler) ScheduleAsync(job func() error) {
	s.vm.Post(func() {
		if err := runJob(job); err != nil && s.onException != nil {
			s.onException(err)
		}
	})
}

func runJob(job func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic in async job: %v", r)
		}
	}()
	return job()
}
