package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/sync/singleflight"
	"golang.org/x/time/rate"

	"ohmypieno/internal/cache"
	"ohmypieno/internal/obs"
)

// ErrRateLimited signals the Nominatim budget is exhausted; distinct from
// upstream failures so the HTTP layer can map it to 429 rather than 502.
var ErrRateLimited = errors.New("geocoding rate limit exceeded")

// Nominatim's usage policy caps a single application at ~1 req/s, so we keep a
// global bucket regardless of user count.
const (
	nominatimRatePerSec = 1
	nominatimRateBurst  = 2
	maxNominatimBytes   = 1 << 20 // 1 MiB
)

// DefaultUserAgent identifies the application to Nominatim, whose usage policy
// requires a User-Agent that names the app and offers a way to reach its
// operator. Deployments should override it with their own contact via
// OHMYPIENO_USER_AGENT.
const DefaultUserAgent = "OhMyPieno/1.0 (+https://github.com/davidetoniatti/oh-my-pieno)"

type Geocoder interface {
	Geocode(ctx context.Context, query, lang string) ([]any, error)
}

type NominatimClient struct {
	HTTPClient *http.Client
	Cache      *cache.Cache[[]any]
	UserAgent  string
	limiter    *rate.Limiter
	sfGroup    singleflight.Group
}

func NewNominatimClient(c *cache.Cache[[]any], userAgent string) *NominatimClient {
	if userAgent == "" {
		userAgent = DefaultUserAgent
	}
	return &NominatimClient{
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		Cache:     c,
		UserAgent: userAgent,
		limiter:   rate.NewLimiter(nominatimRatePerSec, nominatimRateBurst),
	}
}

func (c *NominatimClient) Geocode(ctx context.Context, query, lang string) ([]any, error) {
	// Reduce Accept-Language to it/en/empty, to keep the cache key space small.
	safeLang := ""
	if len(lang) > 2 {
		lang = lang[:2]
	}
	if lang == "it" || lang == "en" {
		safeLang = lang
	}

	// Use a non-colliding separator \x00
	cacheKey := fmt.Sprintf("%s\x00%s", query, safeLang)
	return cachedFetch(ctx, c.Cache, &c.sfGroup, cacheKey, 24*time.Hour, func(ctx context.Context) ([]any, error) {
		// Gate only the outbound call: cache hits and coalesced duplicates
		// never reach here, so they don't consume the Nominatim budget.
		if !c.limiter.Allow() {
			return nil, ErrRateLimited
		}

		u := fmt.Sprintf("https://nominatim.openstreetmap.org/search?format=json&q=%s&countrycodes=it&limit=1",
			url.QueryEscape(query))

		req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
		if err != nil {
			return nil, err
		}
		if safeLang != "" {
			req.Header.Set("Accept-Language", safeLang)
		}
		req.Header.Set("User-Agent", c.UserAgent)

		start := time.Now()
		resp, err := c.HTTPClient.Do(req)
		obs.Record(ctx, time.Since(start))
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("nominatim returned %d", resp.StatusCode)
		}

		var results []any
		if err := json.NewDecoder(io.LimitReader(resp.Body, maxNominatimBytes)).Decode(&results); err != nil {
			return nil, err
		}

		return results, nil
	})
}
