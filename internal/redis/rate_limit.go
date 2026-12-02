package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var incrementScript = redis.NewScript(`
	local count = redis.call("INCR", KEYS[1])

	if count == 1 then
		redis.call("PEXPIRE", KEYS[1], ARGV[1])
	end

	local ttl = redis.call("PTTL", KEYS[1])

	return {count, ttl}
`)

func (c *Client) Increment(
	ctx context.Context,
	key string,
	ttl time.Duration,
) (int64, time.Duration, error) {
	if key == "" {
		return 0, 0, errors.New("key is empty")
	}

	if ttl <= 0 {
		return 0, 0, errors.New("ttl must be greater than zero")
	}

	result, err := incrementScript.Run(
		ctx,
		c.rdb,
		[]string{key},
		ttl.Milliseconds(),
	).Int64Slice()

	if err != nil {
		return 0, 0, fmt.Errorf("redis increment script: %w", err)
	}

	if len(result) != 2 {
		return 0, 0, errors.New("unexpected redis script response")
	}

	count := result[0]
	retryAfter := time.Duration(result[1]) * time.Millisecond

	return count, retryAfter, nil
}
