package app

import (
	"os"
	"time"
)

type Config struct {
	BaseURL      string
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration

	// TrustProxyHeaders controls whether X-Forwarded-For and X-Real-IP are honored for
	// client IP detection (used by the rate limiter). Enable only when
	// deployed behind a trusted reverse proxy.
	TrustProxyHeaders bool

	// UserAgent identifies this deployment to Nominatim, whose usage policy
	// demands a User-Agent naming the app and a way to reach its operator.
	UserAgent string
}

func LoadConfig() *Config {
	baseURL := os.Getenv("OHMYPIENO_API_URL")
	if baseURL == "" {
		baseURL = "https://carburanti.mise.gov.it/ospzApi"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	return &Config{
		BaseURL:     baseURL,
		UserAgent:   os.Getenv("OHMYPIENO_USER_AGENT"),
		Port:        port,
		ReadTimeout: 5 * time.Second,
		// Must exceed the longest upstream client timeout (stations: 15s) or a
		// slow MIMIT reply gets truncated by the write deadline.
		WriteTimeout: 20 * time.Second,
		IdleTimeout:  120 * time.Second,

		TrustProxyHeaders: os.Getenv("TRUST_PROXY_HEADERS") == "true",
	}
}
