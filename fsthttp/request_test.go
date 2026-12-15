// Copyright 2022 Fastly, Inc.

package fsthttp

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/fastly/compute-sdk-go/internal/abi/fastly"
)

// TestRequestHost validates a Host field is set on the Request type.
func TestRequestHost(t *testing.T) {
	t.Parallel()

	uri := "http://example.com:8080/"
	want := "example.com:8080"

	r, err := NewRequest("GET", uri, nil)
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}

	if want, have := want, r.Host; want != have {
		t.Errorf("Host: want %q, have %q", want, have)
	}

	if want, have := want, r.URL.Host; want != have {
		t.Errorf("Host: want %q, have %q", want, have)
	}
}

type scriptedPendingRequest struct {
	awaitReady func(uint32) (bool, error)
	wait       func() (*fastly.HTTPResponse, *fastly.HTTPBody, error)
}

func (p scriptedPendingRequest) AwaitReady(timeoutMs uint32) (bool, error) {
	return p.awaitReady(timeoutMs)
}

func (p scriptedPendingRequest) Wait() (*fastly.HTTPResponse, *fastly.HTTPBody, error) {
	return p.wait()
}

func TestPendingToABIResponse(t *testing.T) {
	selectErr := errors.New("select failed")
	waitErr := errors.New("wait failed")
	copyErr := errors.New("copy failed")
	type step struct {
		interval  time.Duration
		timeoutMs uint32
		ready     bool
		err       error
		cancel    bool
	}
	ready := step{interval: 2500 * time.Microsecond, timeoutMs: 3, ready: true}
	for _, tc := range []struct {
		name    string
		steps   []step
		waitErr error
		copyErr error
		wantErr error
	}{
		{name: "timeout then ready", steps: []step{
			{interval: 0, timeoutMs: 1},
			{interval: 2 * time.Second, timeoutMs: 1000, ready: true},
		}},
		{name: "interval bounds and rounding", steps: []step{
			{interval: -time.Millisecond, timeoutMs: 1},
			{interval: 500 * time.Microsecond, timeoutMs: 1},
			{interval: time.Millisecond - time.Nanosecond, timeoutMs: 1},
			{interval: time.Millisecond, timeoutMs: 1},
			{interval: time.Millisecond + time.Nanosecond, timeoutMs: 2},
			{interval: 1500 * time.Microsecond, timeoutMs: 2},
			{interval: 2 * time.Millisecond, timeoutMs: 2},
			{interval: time.Second - time.Nanosecond, timeoutMs: 1000},
			{interval: time.Second, timeoutMs: 1000},
			{interval: time.Second + time.Nanosecond, timeoutMs: 1000, ready: true},
		}},
		{name: "immediately ready", steps: []step{ready}},
		{name: "select error", steps: []step{{timeoutMs: 1, err: selectErr}}, wantErr: selectErr},
		{name: "wait error", steps: []step{ready}, waitErr: waitErr, wantErr: waitErr},
		{name: "cancel after timeout", steps: []step{{timeoutMs: 1, cancel: true}}, wantErr: context.Canceled},
		{name: "queued copy error", copyErr: copyErr, wantErr: copyErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			errc := make(chan error, 2)
			if tc.copyErr != nil {
				errc <- nil
				errc <- tc.copyErr
			}
			var wantResp *fastly.HTTPResponse
			var wantBody *fastly.HTTPBody
			if tc.wantErr == nil {
				wantResp, wantBody = &fastly.HTTPResponse{}, &fastly.HTTPBody{}
			}

			var calls int
			var haveInterval, canWait bool
			interval := func(i int) time.Duration {
				if haveInterval || i != calls || i >= len(tc.steps) {
					t.Fatalf("unexpected interval callback at iteration %d", i)
				}
				haveInterval = true
				return tc.steps[i].interval
			}
			pending := scriptedPendingRequest{
				awaitReady: func(ms uint32) (bool, error) {
					if !haveInterval {
						t.Fatalf("unexpected AwaitReady(%d)", ms)
					}
					s := tc.steps[calls]
					if ms != s.timeoutMs {
						t.Fatalf("iteration %d: timeout = %d ms, want %d", calls, ms, s.timeoutMs)
					}
					calls++
					haveInterval = false
					canWait = s.ready
					if s.cancel {
						cancel()
					}
					return s.ready, s.err
				},
				wait: func() (*fastly.HTTPResponse, *fastly.HTTPBody, error) {
					if !canWait {
						t.Fatal("unexpected Wait")
					}
					canWait = false
					return wantResp, wantBody, tc.waitErr
				},
			}

			resp, body, err := pendingToABIResponse(ctx, errc, pending, interval)
			if calls != len(tc.steps) || haveInterval || canWait {
				t.Fatalf("incomplete script after %d calls to AwaitReady", calls)
			}
			if resp != wantResp || body != wantBody || err != tc.wantErr {
				t.Fatalf("got (%p, %p, %v), want (%p, %p, %v)", resp, body, err, wantResp, wantBody, tc.wantErr)
			}
		})
	}
}
