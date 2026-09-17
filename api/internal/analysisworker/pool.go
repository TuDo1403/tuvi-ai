package analysisworker

import (
	"context"
	"sync"
	"time"
)

// ProcessFunc processes one job.
type ProcessFunc[T any] func(ctx context.Context, job T)

// PoolConfig configures a Pool.
type PoolConfig struct {
	Name            string
	ChannelBuffer   int
	ShutdownTimeout time.Duration
	CanReceive      func(ctx context.Context, workerID int) bool
}

// Pool dispatches jobs to worker goroutines.
type Pool[T any] struct {
	name            string
	jobCh           chan T
	workers         []ProcessFunc[T]
	canReceive      func(ctx context.Context, workerID int) bool
	wg              sync.WaitGroup
	shutdownTimeout time.Duration
}

// NewPool creates a worker pool.
func NewPool[T any](cfg PoolConfig, workers []ProcessFunc[T]) *Pool[T] {
	bufSize := cfg.ChannelBuffer
	if bufSize <= 0 {
		bufSize = len(workers)
	}
	shutdownTimeout := cfg.ShutdownTimeout
	if shutdownTimeout == 0 {
		shutdownTimeout = 30 * time.Second
	}
	return &Pool[T]{
		name:            cfg.Name,
		jobCh:           make(chan T, bufSize),
		workers:         workers,
		canReceive:      cfg.CanReceive,
		shutdownTimeout: shutdownTimeout,
	}
}

// JobCh returns the leader-facing job channel.
func (p *Pool[T]) JobCh() chan<- T {
	return p.jobCh
}

// ActiveWorkerCount returns workers currently eligible to receive work.
func (p *Pool[T]) ActiveWorkerCount(ctx context.Context) int {
	if p == nil {
		return 0
	}
	if p.canReceive == nil {
		return len(p.workers)
	}
	count := 0
	for i := range p.workers {
		if p.canReceive(ctx, i) {
			count++
		}
	}
	return count
}

// Run starts all worker goroutines and waits for shutdown.
func (p *Pool[T]) Run(ctx context.Context) {
	if p == nil {
		return
	}
	for i, fn := range p.workers {
		p.wg.Add(1)
		go func(id int, process ProcessFunc[T]) {
			defer p.wg.Done()
			p.runWorker(ctx, id, process)
		}(i, fn)
	}

	<-ctx.Done()
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(p.shutdownTimeout):
	}
}

func (p *Pool[T]) runWorker(ctx context.Context, id int, process ProcessFunc[T]) {
	for {
		if !p.waitUntilCanReceive(ctx, id) {
			return
		}
		select {
		case <-ctx.Done():
			return
		case job := <-p.jobCh:
			if ctx.Err() != nil {
				return
			}
			if p.canReceive != nil && !p.canReceive(ctx, id) {
				if !p.requeueJob(ctx, job) {
					return
				}
				continue
			}
			func() {
				defer func() {
					_ = recover()
				}()
				process(ctx, job)
			}()
		}
	}
}

func (p *Pool[T]) waitUntilCanReceive(ctx context.Context, id int) bool {
	if p.canReceive == nil || p.canReceive(ctx, id) {
		return true
	}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
			if p.canReceive(ctx, id) {
				return true
			}
		}
	}
}

func (p *Pool[T]) requeueJob(ctx context.Context, job T) bool {
	select {
	case p.jobCh <- job:
		return true
	case <-ctx.Done():
		return false
	}
}
