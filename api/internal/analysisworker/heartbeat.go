package analysisworker

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync/atomic"
	"time"
)

// HeartbeatFunc is called on every heartbeat tick.
type HeartbeatFunc func(ctx context.Context) error

// HeartbeatOptions configures RunHeartbeat.
type HeartbeatOptions struct {
	Name                 string
	Interval             time.Duration
	Jitter               time.Duration
	Exclusive            bool
	MaxConsecutiveErrors int
}

// RunHeartbeat executes fn on a jittered interval until ctx is cancelled.
func RunHeartbeat(ctx context.Context, opts HeartbeatOptions, fn HeartbeatFunc) {
	if opts.Interval <= 0 {
		opts.Interval = time.Second
	}
	if opts.Jitter == 0 {
		opts.Jitter = opts.Interval / 10
	}
	maxConsecutiveErrors := opts.MaxConsecutiveErrors
	if maxConsecutiveErrors == 0 {
		maxConsecutiveErrors = 5
	}

	ticker := time.NewTicker(jitteredInterval(opts.Interval, opts.Jitter))
	defer ticker.Stop()

	var running atomic.Bool
	var consecutiveErrors int
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if opts.Exclusive && !running.CompareAndSwap(false, true) {
				ticker.Reset(jitteredInterval(opts.Interval, opts.Jitter))
				continue
			}

			err := callHeartbeat(ctx, fn)
			if err != nil && !errors.Is(err, context.Canceled) {
				consecutiveErrors++
			} else {
				consecutiveErrors = 0
			}

			next := opts.Interval
			if consecutiveErrors >= maxConsecutiveErrors {
				backoff := min(consecutiveErrors-maxConsecutiveErrors+1, 6)
				next = opts.Interval * time.Duration(1<<uint(backoff))
			}
			ticker.Reset(jitteredInterval(next, opts.Jitter))

			if opts.Exclusive {
				running.Store(false)
			}
		}
	}
}

func callHeartbeat(ctx context.Context, fn HeartbeatFunc) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = errors.New("analysisworker: heartbeat panic")
		}
	}()
	return fn(ctx)
}

func jitteredInterval(interval, jitter time.Duration) time.Duration {
	if jitter <= 0 {
		return interval
	}
	delta := time.Duration(rand.Int64N(int64(2*jitter+1))) - jitter
	result := interval + delta
	if result <= 0 {
		return interval
	}
	return result
}
