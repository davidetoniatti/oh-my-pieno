package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ohmypieno/internal/app"
)

func TestSmoke_FullApp(t *testing.T) {
	// Set up a full app instance
	cfg := &app.Config{
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  5 * time.Second,
	}

	application := app.New(cfg, staticFiles)
	defer application.Close()

	ts := httptest.NewServer(application.Handler())
	defer ts.Close()

	// Frontend serving
	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("failed to fetch index: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 for index, got %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "<div id=\"app\">") {
		t.Error("index.html doesn't contain expected app div")
	}
}
