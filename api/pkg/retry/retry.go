package retry

import (
	"context"
	"time"

	backoff "github.com/cenkalti/backoff/v5"
)

type Config struct {
	InitialInterval time.Duration
	MaxInterval     time.Duration
	MaxElapsedTime  time.Duration
	MaxTries        uint
}

func DefaultConfig() Config {
	return Config{
		InitialInterval: 100 * time.Millisecond,
		MaxInterval:     time.Second,
		MaxElapsedTime:  5 * time.Second,
	}
}

func Do(ctx context.Context, cfg Config, operation func() error, notify backoff.Notify) error {
	_, err := Value(ctx, cfg, func() (struct{}, error) {
		return struct{}{}, operation()
	}, notify)
	return err
}

func Value[T any](ctx context.Context, cfg Config, operation func() (T, error), notify backoff.Notify) (T, error) {
	return backoff.Retry(ctx, operation, options(cfg, notify)...)
}

func options(cfg Config, notify backoff.Notify) []backoff.RetryOption {
	defaults := DefaultConfig()
	if cfg.InitialInterval <= 0 {
		cfg.InitialInterval = defaults.InitialInterval
	}
	if cfg.MaxInterval <= 0 {
		cfg.MaxInterval = defaults.MaxInterval
	}
	if cfg.MaxElapsedTime <= 0 {
		cfg.MaxElapsedTime = defaults.MaxElapsedTime
	}

	b := backoff.NewExponentialBackOff()
	b.InitialInterval = cfg.InitialInterval
	b.MaxInterval = cfg.MaxInterval

	opts := []backoff.RetryOption{
		backoff.WithBackOff(b),
		backoff.WithMaxElapsedTime(cfg.MaxElapsedTime),
	}
	if cfg.MaxTries > 0 {
		opts = append(opts, backoff.WithMaxTries(cfg.MaxTries))
	}
	if notify != nil {
		opts = append(opts, backoff.WithNotify(notify))
	}
	return opts
}
