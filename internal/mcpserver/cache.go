package mcpserver

import (
	"context"
	"time"

	"github.com/jellydator/ttlcache/v3"
	"golang.org/x/sync/singleflight"
)

const defaultCacheMaxBytes = 64 << 20

// responseCache is a byte-bounded TTL cache for Rocket.Chat JSON responses.
//
// Keys are paths plus encoded query strings. Values are trimmed JSON, so the
// cache holds the same shape that the tools return. The cache never stores an
// error.
type responseCache struct {
	items       *ttlcache.Cache[string, []byte]
	group       singleflight.Group
	loadTimeout time.Duration
}

func newResponseCache(maxBytes int64) *responseCache {
	if maxBytes <= 0 {
		maxBytes = defaultCacheMaxBytes
	}
	return &responseCache{
		items: ttlcache.New(
			ttlcache.WithTTL[string, []byte](time.Hour),
			ttlcache.WithDisableTouchOnHit[string, []byte](),
			ttlcache.WithMaxCost[string, []byte](uint64(maxBytes), func(item ttlcache.CostItem[string, []byte]) uint64 {
				return uint64(len(item.Value))
			}),
		),
		loadTimeout: defaultRetryBudget,
	}
}

func (c *responseCache) get(key string) ([]byte, bool) {
	item := c.items.Get(key)
	if item == nil {
		return nil, false
	}
	return item.Value(), true
}

func (c *responseCache) set(key string, body []byte, ttl time.Duration) {
	c.items.Set(key, body, ttl)
}

// getOrLoad returns the cached body or runs load once for all concurrent
// callers of the same key. A failed load is not stored.
func (c *responseCache) getOrLoad(ctx context.Context, key string, ttl time.Duration, load func(context.Context) ([]byte, error)) ([]byte, error) {
	if body, ok := c.get(key); ok {
		return body, nil
	}

	result := c.group.DoChan(key, func() (any, error) {
		// Another caller may have filled the entry while this one queued.
		if body, ok := c.get(key); ok {
			return body, nil
		}

		loadCtx := context.WithoutCancel(ctx)
		if c.loadTimeout > 0 {
			var cancel context.CancelFunc
			loadCtx, cancel = context.WithTimeout(loadCtx, c.loadTimeout)
			defer cancel()
		}

		body, err := load(loadCtx)
		if err != nil {
			return nil, err
		}
		c.set(key, body, ttl)
		return body, nil
	})

	select {
	case out := <-result:
		if out.Err != nil {
			return nil, out.Err
		}
		body, _ := out.Val.([]byte)
		return body, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
