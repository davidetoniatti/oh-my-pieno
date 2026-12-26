package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"ohmypieno/internal/api"
	"ohmypieno/internal/models"
)

// Sanity ceiling for station ids — far above any real MIMIT id, just to
// reject absurd input.
const maxStationID = 100_000_000

// Search limits: a box around Italy, and radii in km.
const (
	latMin, latMax = 35.0, 48.0
	lngMin, lngMax = 6.0, 19.0
	defaultRadius  = 5
	maxRadius      = 50
)

type Server struct {
	Client   api.StationProvider
	Geocoder api.Geocoder
}

func NewServer(client api.StationProvider, geocoder api.Geocoder) *Server {
	return &Server{
		Client:   client,
		Geocoder: geocoder,
	}
}

// GetOnly rejects every other method. Method patterns on the mux would not:
// the catch-all "/" route would answer those requests instead.
func (s *Server) GetOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			s.handleError(w, http.StatusMethodNotAllowed, "method not allowed", nil)
			return
		}
		next(w, r)
	}
}

// parseCoord accepts a number within [min, max]. The comparison is written so
// that NaN, for which every comparison is false, is rejected too.
func parseCoord(s string, min, max float64) (float64, bool) {
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil && v >= min && v <= max
}

func (s *Server) SearchHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("lat") == "" || q.Get("lng") == "" {
		s.handleError(w, http.StatusBadRequest, "lat and lng are required", nil)
		return
	}
	lat, ok := parseCoord(q.Get("lat"), latMin, latMax)
	if !ok {
		s.handleError(w, http.StatusBadRequest, "invalid or out of range lat", nil)
		return
	}
	lng, ok := parseCoord(q.Get("lng"), lngMin, lngMax)
	if !ok {
		s.handleError(w, http.StatusBadRequest, "invalid or out of range lng", nil)
		return
	}
	radius, _ := strconv.Atoi(q.Get("radius"))
	if radius <= 0 {
		radius = defaultRadius
	}
	if radius > maxRadius {
		s.handleError(w, http.StatusBadRequest, "radius too large", nil)
		return
	}

	fuelID, _ := strconv.Atoi(q.Get("fuel"))

	result, err := s.Client.SearchZone(r.Context(), lat, lng, radius)
	if err != nil {
		s.handleError(w, http.StatusBadGateway, "upstream service error", err)
		return
	}

	// Without fuel filter we don't enrich: stream the upstream results as-is.
	results := result.Results
	if fuelID > 0 {
		results = make([]models.GasStation, len(result.Results))
		for i := range result.Results {
			results[i] = result.Results[i]
			price, name := s.calculateSelectedPrice(&results[i], fuelID)
			results[i].SelectedPrice = price
			results[i].SelectedFuelName = name
		}
	}

	s.writeJSON(w, models.SearchResponse{
		Success: result.Success,
		Center:  result.Center,
		Results: results,
	})
}

func (s *Server) writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("json encode error", "error", err)
	}
}

func (s *Server) calculateSelectedPrice(station *models.GasStation, fuelID int) (float64, string) {
	var bestPrice float64
	var fuelName string

	for _, f := range station.Fuels {
		if f.FuelID != fuelID {
			continue
		}

		if bestPrice == 0 || f.Price < bestPrice {
			bestPrice = f.Price
			fuelName = f.Name
		}
	}
	return bestPrice, fuelName
}

func (s *Server) StationHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		s.handleError(w, http.StatusBadRequest, "id required", nil)
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 || id > maxStationID {
		s.handleError(w, http.StatusBadRequest, "invalid station id", err)
		return
	}
	station, err := s.Client.GetServiceArea(r.Context(), id)
	if err != nil {
		s.handleError(w, http.StatusBadGateway, "upstream service error", err)
		return
	}
	s.writeJSON(w, station)
}

func (s *Server) FuelsHandler(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, s.Client.GetFuels())
}

func (s *Server) GeocodeHandler(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		s.handleError(w, http.StatusBadRequest, "query required", nil)
		return
	}
	if len(q) > 200 {
		s.handleError(w, http.StatusBadRequest, "query too long", nil)
		return
	}

	results, err := s.Geocoder.Geocode(r.Context(), q, r.Header.Get("Accept-Language"))
	if err != nil {
		if errors.Is(err, api.ErrRateLimited) {
			w.Header().Set("Retry-After", "1")
			s.handleError(w, http.StatusTooManyRequests, "rate limit exceeded", err)
			return
		}
		s.handleError(w, http.StatusBadGateway, "geocoding service error", err)
		return
	}
	s.writeJSON(w, results)
}
