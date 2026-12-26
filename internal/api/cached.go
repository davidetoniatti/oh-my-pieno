package api

import (
	"context"
	"time"

	"golang.org/x/sync/singleflight"

	"ohmypieno/internal/cache"
)

// cachedFetch returns the cached value for key, or loads and caches it.
// Concurrent callers for the same key share one load. The load is detached
// from the caller's cancellation, so a caller that leaves doesn't fail the
// others; it keeps the context values (e.g. the obs.Timing tracker), and the
// HTTP client's timeout bounds it.
func cachedFetch[T any](
	ctx context.Context,
	c *cache.Cache[T],
	group *singleflight.Group,
	key string,
	ttl time.Duration,
	load func(context.Context) (T, error),
) (T, error) {
	if val, found := c.Get(key); found {
		return val, nil
	}

	ch := group.DoChan(key, func() (any, error) {
		val, err := load(context.WithoutCancel(ctx))
		if err != nil {
			return nil, err
		}
		c.Set(key, val, ttl)
		return val, nil
	})

	var zero T
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case res := <-ch:
		if res.Err != nil {
			return zero, res.Err
		}
		return res.Val.(T), nil
	}
}
