package goja_runtime

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/dop251/goja"
)

// ErrSchedulerStopped is returned to a goroutine that waits for the use of a runtime whose scheduler has stopped.
var ErrSchedulerStopped = errors.New("scheduler stopped")

// ScheduledVM is the Owner of a runtime that belongs to a scheduler: everything that uses the runtime runs in a job
// of that scheduler, and so do the posted callbacks.
//
// Another goroutine can borrow the runtime with Borrow. The scheduler is parked for that time. While the borrower
// waits for a promise the scheduler runs its queue, which is what settles most promises.
type ScheduledVM struct {
	scheduler AsyncScheduler
	callbacks callbackQueue

	// loan is set while a goroutine borrows the runtime. Only the goroutine that has the use of the runtime reads or
	// writes it.
	loan *loan

	stopOnce sync.Once
	stopped  chan struct{}
}

// loan is one period in which the scheduler is parked for a borrower.
type loan struct {
	granted  chan struct{}
	returned chan struct{}
	onPause  func()
	onResume func()
}

func newLoan(onPause, onResume func()) *loan {
	return &loan{
		granted:  make(chan struct{}),
		returned: make(chan struct{}),
		onPause:  onPause,
		onResume: onResume,
	}
}

// NewScheduledVM returns the owner of a runtime that is used by the scheduler's jobs.
func NewScheduledVM(scheduler AsyncScheduler) *ScheduledVM {
	return &ScheduledVM{
		scheduler: scheduler,
		callbacks: newCallbackQueue(),
		stopped:   make(chan struct{}),
	}
}

// Stop releases the goroutines that wait to borrow the runtime. Call it when the scheduler is stopped.
func (s *ScheduledVM) Stop() {
	s.stopOnce.Do(func() { close(s.stopped) })
}

// Borrow runs fn on the calling goroutine with exclusive use of the runtime. It must not be called from a job.
//
// onPause and onResume are called around the periods in which fn waits and other jobs can run. A caller that holds a
// lock those jobs may need releases it there.
func (s *ScheduledVM) Borrow(fn func() error, onPause, onResume func()) error {
	l, err := s.park(onPause, onResume)
	if err != nil {
		return err
	}
	s.loan = l
	defer s.unpark()
	return fn()
}

// park makes the scheduler stop at a job of ours and returns once it is there.
func (s *ScheduledVM) park(onPause, onResume func()) (*loan, error) {
	l := newLoan(onPause, onResume)
	s.scheduler.ScheduleAsync(func() error {
		close(l.granted)
		<-l.returned
		return nil
	})
	select {
	case <-l.granted:
		return l, nil
	case <-s.stopped:
		// The scheduler may still reach the job. It must not park for a borrower that is gone.
		close(l.returned)
		return nil, ErrSchedulerStopped
	}
}

// unpark ends the current loan, if there is one.
func (s *ScheduledVM) unpark() {
	if l := s.loan; l != nil {
		s.loan = nil
		close(l.returned)
	}
}

// pause lets the scheduler run its queue for at least d, then takes the runtime back.
func (s *ScheduledVM) pause(ctx context.Context, d time.Duration) error {
	onPause, onResume := s.loan.onPause, s.loan.onResume
	s.unpark()

	onPause()
	defer onResume()

	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
	}

	l, err := s.park(onPause, onResume)
	if err != nil {
		// Keep the borrower marked as one, so that its next wait fails too instead of blocking for good.
		s.loan = newLoan(onPause, onResume)
		return err
	}
	s.loan = l
	return nil
}

// Post implements Owner.
func (s *ScheduledVM) Post(fn func()) {
	s.callbacks.mu.Lock()
	s.callbacks.pending = append(s.callbacks.pending, fn)
	s.callbacks.mu.Unlock()

	// The job finds nothing to do when a waiting owner was faster.
	s.callbacks.signal()
	s.scheduler.ScheduleAsync(func() error {
		s.callbacks.runNext()
		return nil
	})
}

// Await implements Owner.
func (s *ScheduledVM) Await(ctx context.Context, promise *goja.Promise) error {
	if promise == nil {
		return errNilPromise
	}
	if s.loan == nil {
		return s.callbacks.await(ctx, promise)
	}
	for promise.State() == goja.PromiseStatePending {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.pause(ctx, promisePollInterval); err != nil {
			return err
		}
	}
	return nil
}

// Sleep implements Owner.
func (s *ScheduledVM) Sleep(d time.Duration) {
	if s.loan == nil {
		s.callbacks.sleep(d)
		return
	}
	_ = s.pause(context.Background(), d)
}
