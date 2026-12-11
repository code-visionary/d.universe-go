package core

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Environment selects a preset d. Universe Management API base URL.
type Environment string

const (
	// EnvProduction targets the production d. Universe Management API.
	EnvProduction Environment = "production"
	// EnvStaging targets the staging d. Universe Management API.
	EnvStaging Environment = "staging"

	// ProductionBaseURL is the production d. Universe Management API origin.
	ProductionBaseURL = "https://management.vaidapp.com.br"
	// StagingBaseURL is the staging d. Universe Management API origin.
	StagingBaseURL = "https://management.dgas.app"

	defaultTimeout     = 30 * time.Second
	defaultMaxRetries  = 3
	defaultBaseBackoff = 250 * time.Millisecond
	defaultMaxBackoff  = 10 * time.Second
)

// ErrInvalidConfig indicates an invalid client or transport configuration option.
var ErrInvalidConfig = errors.New("d.universe: invalid configuration")

// BaseURL returns the origin URL for the environment preset.
func (e Environment) BaseURL() (string, error) {
	switch e {
	case "", EnvProduction:
		return ProductionBaseURL, nil
	case EnvStaging:
		return StagingBaseURL, nil
	default:
		return "", fmt.Errorf("%w: unknown environment %q", ErrInvalidConfig, e)
	}
}

// Config holds resolved runtime configuration for Transport and OAuthTokenManager.
type Config struct {
	Environment Environment
	BaseURL     string
	HTTPClient  *http.Client
	MaxRetries  int
	Scopes      []string
	UserAgent   string
	Timeout     time.Duration
	Clock       func() time.Time
	BaseBackoff time.Duration
	MaxBackoff  time.Duration
}

// Option customizes a Config via functional options.
type Option func(*Config)

// WithEnvironment selects a preset environment (EnvProduction or EnvStaging).
// Ignored when WithBaseURL is also set.
func WithEnvironment(env Environment) Option {
	return func(c *Config) {
		c.Environment = env
	}
}

// WithBaseURL overrides the API origin URL (for local development, proxies, or tests).
func WithBaseURL(baseURL string) Option {
	return func(c *Config) {
		c.BaseURL = strings.TrimSpace(baseURL)
	}
}

// WithHTTPClient supplies a custom *http.Client used for API and OAuth requests.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Config) {
		c.HTTPClient = client
	}
}

// WithMaxRetries sets the maximum number of retry attempts after the initial request
// for retry-eligible failures (429, 5xx, transient transport errors). Values < 0 are clamped to 0.
func WithMaxRetries(n int) Option {
	return func(c *Config) {
		if n < 0 {
			n = 0
		}
		c.MaxRetries = n
	}
}

// WithScopes configures optional RFC 6749 scope downscoping when minting OAuth tokens.
func WithScopes(scopes ...string) Option {
	return func(c *Config) {
		cleaned := make([]string, 0, len(scopes))
		for _, s := range scopes {
			for _, tok := range strings.Fields(s) {
				cleaned = append(cleaned, tok)
			}
		}
		c.Scopes = cleaned
	}
}

// WithUserAgent overrides the default User-Agent header.
func WithUserAgent(ua string) Option {
	return func(c *Config) {
		c.UserAgent = strings.TrimSpace(ua)
	}
}

// WithTimeout configures the request timeout (default 30s).
func WithTimeout(d time.Duration) Option {
	return func(c *Config) {
		if d > 0 {
			c.Timeout = d
		}
	}
}

// WithClock supplies a custom time source for deterministic OAuth refresh and Retry-After handling.
func WithClock(now func() time.Time) Option {
	return func(c *Config) {
		if now != nil {
			c.Clock = now
		}
	}
}

// WithBaseBackoff overrides the initial exponential backoff duration (default 250ms).
func WithBaseBackoff(d time.Duration) Option {
	return func(c *Config) {
		if d > 0 {
			c.BaseBackoff = d
		}
	}
}

// WithMaxBackoff overrides the maximum backoff cap (default 10s).
func WithMaxBackoff(d time.Duration) Option {
	return func(c *Config) {
		if d > 0 {
			c.MaxBackoff = d
		}
	}
}

// ResolveConfig applies options over defaults and validates the resulting Config.
func ResolveConfig(opts ...Option) (Config, error) {
	cfg := Config{
		Environment: EnvProduction,
		MaxRetries:  defaultMaxRetries,
		UserAgent:   DefaultUserAgent(),
		Timeout:     defaultTimeout,
		Clock:       time.Now,
		BaseBackoff: defaultBaseBackoff,
		MaxBackoff:  defaultMaxBackoff,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	if cfg.BaseURL == "" {
		resolved, err := cfg.Environment.BaseURL()
		if err != nil {
			return Config{}, err
		}
		cfg.BaseURL = resolved
	} else {
		u, err := url.Parse(cfg.BaseURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return Config{}, fmt.Errorf("%w: invalid base URL %q", ErrInvalidConfig, cfg.BaseURL)
		}
		cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")
	}

	if cfg.UserAgent == "" {
		cfg.UserAgent = DefaultUserAgent()
	}
	if cfg.Clock == nil {
		cfg.Clock = time.Now
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: cfg.Timeout}
	}
	if cfg.MaxBackoff < cfg.BaseBackoff {
		cfg.MaxBackoff = cfg.BaseBackoff
	}

	return cfg, nil
}

// Ptr returns a pointer to v, useful for populating optional request fields.
func Ptr[T any](v T) *T {
	return &v
}
