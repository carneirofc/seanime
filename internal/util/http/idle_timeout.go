package httputil

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ErrIdleTimeout is returned by DoWithIdleTimeout, and by reads of its response body, when the
// server stayed silent for too long.
var ErrIdleTimeout = errors.New("the server stopped responding")

// DoWithIdleTimeout sends req and gives up when the server sends nothing for idle, either before
// the response headers or during a read of the body. Unlike http.Client.Timeout it does not limit
// how long a large transfer takes.
//
// The time between two reads does not count, so a caller that is slow to consume the body, such
// as a paused player, cannot cause a timeout.
func DoWithIdleTimeout(client *http.Client, req *http.Request, idle time.Duration) (*http.Response, error) {
	ctx, cancel := context.WithCancelCause(req.Context())
	timer := time.AfterFunc(idle, func() { cancel(ErrIdleTimeout) })

	resp, err := client.Do(req.WithContext(ctx))
	timer.Stop()
	if err != nil {
		err = idleTimeoutError(ctx, idle, err)
		cancel(nil)
		return nil, err
	}

	resp.Body = &idleTimeoutBody{ReadCloser: resp.Body, ctx: ctx, cancel: cancel, timer: timer, idle: idle}
	return resp, nil
}

type idleTimeoutBody struct {
	io.ReadCloser
	ctx    context.Context
	cancel context.CancelCauseFunc
	timer  *time.Timer
	idle   time.Duration
}

func (b *idleTimeoutBody) Read(p []byte) (int, error) {
	b.timer.Reset(b.idle)
	n, err := b.ReadCloser.Read(p)
	b.timer.Stop()
	if err != nil && err != io.EOF {
		err = idleTimeoutError(b.ctx, b.idle, err)
	}
	return n, err
}

func (b *idleTimeoutBody) Close() error {
	err := b.ReadCloser.Close()
	b.cancel(nil)
	return err
}

// idleTimeoutError replaces the cancellation error that a timeout surfaces as. Callers would take
// it for the user cancelling the request.
func idleTimeoutError(ctx context.Context, idle time.Duration, err error) error {
	if errors.Is(context.Cause(ctx), ErrIdleTimeout) {
		return fmt.Errorf("%w for %s", ErrIdleTimeout, idle)
	}
	return err
}
