package ratelimit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

var (
	ErrInvalidLimit  = errors.New("limit must be greater than zero")
	ErrInvalidWindow = errors.New("window must be greater than zero")
)

type Store interface {
	Increment(
		ctx context.Context,
		key string,
		ttl time.Duration,
	) (count int64, retryAfter time.Duration, err error)
}

type Limiter struct {
	store Store
}

func New(store Store) (*Limiter, error) {
	if store == nil {
		return nil, errors.New("rate limit store is nil")
	}

	return &Limiter{
		store: store,
	}, nil
}

func (l *Limiter) Allow(
	ctx context.Context,
	scope string,
	identity string,
	limit int,
	window time.Duration,
) (bool, time.Duration, error) {
	if limit <= 0 {
		return false, 0, ErrInvalidLimit
	}

	if window <= 0 {
		return false, 0, ErrInvalidWindow
	}

	if scope == "" || identity == "" {
		return false, 0, errors.New("scope and identity must not be empty")
	}

	key := buildKey(scope, identity)

	count, retryAfter, err := l.store.Increment(ctx, key, window)
	if err != nil {
		return false, 0, fmt.Errorf("increment rate limit counter: %w", err)
	}

	return count <= int64(limit), retryAfter, nil
}

func buildKey(scope, identity string) string {
	hash := sha256.Sum256([]byte(identity))

	return fmt.Sprintf(
		"ratelimit:%s:%s",
		scope,
		hex.EncodeToString(hash[:]),
	)
}
