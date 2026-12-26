package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/sync/singleflight"

	"ohmypieno/internal/cache"
	"ohmypieno/internal/models"
	"ohmypieno/internal/obs"
)

// Caps on buffered upstream responses, so a misbehaving upstream can't OOM us.
const (
	maxUpstreamBytes = 10 << 20 // 10 MiB
	maxErrorBytes    = 4 << 10  // 4 KiB
)

type StationProvider interface {
	SearchZone(ctx context.Context, lat, lng float64, radius int) (*models.SearchResponse, error)
	GetServiceArea(ctx context.Context, id int) (*models.GasStation, error)
	GetFuels() []models.FuelType
}

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	Stations   *cache.Cache[*models.SearchResponse]
	Details    *cache.Cache[*models.GasStation]
	sfGroup    singleflight.Group
}

var _ StationProvider = (*Client)(nil)

func NewClient(baseURL string, stations *cache.Cache[*models.SearchResponse], details *cache.Cache[*models.GasStation]) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
		Stations: stations,
		Details:  details,
	}
}

func (c *Client) doRequest(ctx context.Context, method, path string, body []byte, out any) error {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, bodyReader)
	if err != nil {
		return err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; OhMyPienoApp/1.0)")
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	start := time.Now()
	resp, err := c.HTTPClient.Do(req)
	obs.Record(ctx, time.Since(start))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBytes))
		return fmt.Errorf("upstream returned %d: %s", resp.StatusCode, string(b))
	}

	return json.NewDecoder(io.LimitReader(resp.Body, maxUpstreamBytes)).Decode(out)
}

func (c *Client) SearchZone(ctx context.Context, lat, lng float64, radius int) (*models.SearchResponse, error) {
	// Quantize coordinates to improve cache hits
	qLat := math.Round(lat*10000) / 10000
	qLng := math.Round(lng*10000) / 10000
	key := fmt.Sprintf("%f:%f:%d", qLat, qLng, radius)

	return cachedFetch(ctx, c.Stations, &c.sfGroup, key, 5*time.Minute, func(ctx context.Context) (*models.SearchResponse, error) {
		body, err := json.Marshal(models.SearchRequest{
			Points: []models.Location{{Lat: lat, Lng: lng}},
			Radius: radius,
		})
		if err != nil {
			return nil, err
		}
		var res models.SearchResponse
		if err := c.doRequest(ctx, "POST", "/search/zone", body, &res); err != nil {
			return nil, err
		}
		return &res, nil
	})
}

func (c *Client) GetServiceArea(ctx context.Context, id int) (*models.GasStation, error) {
	key := strconv.Itoa(id)
	return cachedFetch(ctx, c.Details, &c.sfGroup, key, 10*time.Minute, func(ctx context.Context) (*models.GasStation, error) {
		var station models.GasStation
		if err := c.doRequest(ctx, "GET", "/registry/servicearea/"+key, nil, &station); err != nil {
			return nil, err
		}
		return &station, nil
	})
}

func (c *Client) GetFuels() []models.FuelType {
	return []models.FuelType{
		{ID: 1, Name: "Benzina"},
		{ID: 2, Name: "Gasolio"},
		{ID: 3, Name: "HVO"},
		{ID: 4, Name: "GPL"},
		{ID: 5, Name: "Metano"},
	}
}
