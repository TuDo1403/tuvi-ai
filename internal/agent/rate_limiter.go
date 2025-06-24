package agent

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/log"
)

// RateLimiter manages concurrent requests and rate limiting
type RateLimiter struct {
	maxConcurrent int
	rateLimit     int           // requests per second
	burstLimit    int           // burst capacity
	queueTimeout  time.Duration // max time to wait

	// Internal state
	semaphore       chan struct{}
	tokenBucket     chan struct{}
	tokenRefillTick *time.Ticker
	logger          log.Logger
	mu              sync.RWMutex
	isShutdown      bool
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(maxConcurrent, rateLimit, burstLimit int, queueTimeout time.Duration, logger log.Logger) *RateLimiter {
	rl := &RateLimiter{
		maxConcurrent: maxConcurrent,
		rateLimit:     rateLimit,
		burstLimit:    burstLimit,
		queueTimeout:  queueTimeout,
		semaphore:     make(chan struct{}, maxConcurrent),
		tokenBucket:   make(chan struct{}, burstLimit),
		logger:        logger,
	}

	// Fill initial tokens
	for i := 0; i < burstLimit; i++ {
		rl.tokenBucket <- struct{}{}
	}

	// Start token refill routine
	if rateLimit > 0 {
		refillInterval := time.Second / time.Duration(rateLimit)
		rl.tokenRefillTick = time.NewTicker(refillInterval)
		go rl.refillTokens()
	}

	rl.logger.Info("Rate limiter initialized",
		"maxConcurrent", maxConcurrent,
		"rateLimit", rateLimit,
		"burstLimit", burstLimit,
		"queueTimeout", queueTimeout)

	return rl
}

// Acquire attempts to acquire a permit to proceed with a request
func (rl *RateLimiter) Acquire(ctx context.Context) error {
	rl.mu.RLock()
	if rl.isShutdown {
		rl.mu.RUnlock()
		return fmt.Errorf("rate limiter is shutdown")
	}
	rl.mu.RUnlock()

	// Create timeout context
	timeoutCtx, cancel := context.WithTimeout(ctx, rl.queueTimeout)
	defer cancel()

	// Try to acquire semaphore (concurrent request limit)
	select {
	case rl.semaphore <- struct{}{}:
		// Successfully acquired semaphore
	case <-timeoutCtx.Done():
		return fmt.Errorf("timeout waiting for concurrent request slot: %w", timeoutCtx.Err())
	case <-ctx.Done():
		return fmt.Errorf("context cancelled while waiting for concurrent request slot: %w", ctx.Err())
	}

	// Try to acquire token (rate limit)
	if rl.rateLimit > 0 {
		select {
		case <-rl.tokenBucket:
			// Successfully acquired token
			rl.logger.Trace("Rate limit token acquired")
		case <-timeoutCtx.Done():
			// Release semaphore on timeout
			<-rl.semaphore
			return fmt.Errorf("timeout waiting for rate limit token: %w", timeoutCtx.Err())
		case <-ctx.Done():
			// Release semaphore on cancellation
			<-rl.semaphore
			return fmt.Errorf("context cancelled while waiting for rate limit token: %w", ctx.Err())
		}
	}

	rl.logger.Trace("Rate limiter permit acquired")
	return nil
}

// Release releases a permit, allowing another request to proceed
func (rl *RateLimiter) Release() {
	select {
	case <-rl.semaphore:
		rl.logger.Trace("Rate limiter permit released")
	default:
		rl.logger.Warn("Attempted to release rate limiter permit, but none were held")
	}
}

// GetStats returns current rate limiter statistics
func (rl *RateLimiter) GetStats() (int, int) {
	availableConcurrent := len(rl.semaphore)
	availableTokens := len(rl.tokenBucket)
	return availableConcurrent, availableTokens
}

// Close shuts down the rate limiter
func (rl *RateLimiter) Close() error {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	if rl.isShutdown {
		return nil
	}

	rl.isShutdown = true

	if rl.tokenRefillTick != nil {
		rl.tokenRefillTick.Stop()
	}

	close(rl.semaphore)
	close(rl.tokenBucket)

	rl.logger.Info("Rate limiter shutdown")
	return nil
}

// refillTokens runs in a goroutine to refill the token bucket
func (rl *RateLimiter) refillTokens() {
	for range rl.tokenRefillTick.C {
		rl.mu.RLock()
		if rl.isShutdown {
			rl.mu.RUnlock()
			return
		}
		rl.mu.RUnlock()

		select {
		case rl.tokenBucket <- struct{}{}:
			rl.logger.Trace("Token refilled")
		default:
			// Bucket is full, skip this refill
			rl.logger.Trace("Token bucket full, skipping refill")
		}
	}
}
