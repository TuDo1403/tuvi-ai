package analysisworker

import (
	"context"
	"time"
)

// FetchFunc returns a batch of durable jobs to dispatch.
type FetchFunc[T any] func(ctx context.Context) ([]T, error)

// LeaderConfig configures a Leader.
type LeaderConfig struct {
	Name     string
	Interval time.Duration
}

// Leader periodically claims jobs and dispatches them to a pool.
type Leader[T any] struct {
	cfg     LeaderConfig
	fetchFn FetchFunc[T]
	pool    *Pool[T]
}

// NewLeader creates a leader for a worker pool.
func NewLeader[T any](cfg LeaderConfig, fetchFn FetchFunc[T], pool *Pool[T]) *Leader[T] {
	return &Leader[T]{
		cfg:     cfg,
		fetchFn: fetchFn,
		pool:    pool,
	}
}

// Run starts the leader loop.
func (l *Leader[T]) Run(ctx context.Context) {
	interval := l.cfg.Interval
	if interval <= 0 {
		interval = time.Second
	}
	RunHeartbeat(ctx, HeartbeatOptions{
		Name:      l.cfg.Name,
		Interval:  interval,
		Exclusive: true,
	}, l.tick)
}

func (l *Leader[T]) tick(ctx context.Context) error {
	if l == nil || l.pool == nil || l.fetchFn == nil {
		return nil
	}
	if l.pool.ActiveWorkerCount(ctx) == 0 {
		return nil
	}
	jobs, err := l.fetchFn(ctx)
	if err != nil {
		return err
	}
	for _, job := range jobs {
		select {
		case l.pool.JobCh() <- job:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}
