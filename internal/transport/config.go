package transport

import (
	"fmt"
	"net/http"
	"time"

	"github.com/iamkanishka/solaris-go/pkg/telemetry"
)

// Environment selects the Solaris API tier.
type Environment string

const (
	// Sandbox targets https://api.solaris-sandbox.de — safe for testing.
	Sandbox Environment = "sandbox"
	// Production targets https://api.solarisbank.de.
	Production Environment = "production"
)

var baseURLs = map[Environment]string{
	Sandbox:    "https://api.solaris-sandbox.de",
	Production: "https://api.solarisbank.de",
}

// Config holds all configuration for the transport layer.
type Config struct {
	ClientID          string
	ClientSecret      string
	Environment       Environment
	BaseURL           string
	Timeout           time.Duration
	MaxRetries        int
	HTTPClient        *http.Client
	UserAgent         string
	DefaultAPIVersion string
	Tracer            telemetry.Tracer
}

// Validate returns an error if required fields are missing.
func (c *Config) Validate() error {
	if c.ClientID == "" {
		return fmt.Errorf("solaris: ClientID is required")
	}
	if c.ClientSecret == "" {
		return fmt.Errorf("solaris: ClientSecret is required")
	}
	return nil
}

// WithDefaults returns a copy of c with zero-value fields filled in.
func (c Config) WithDefaults() Config {
	if c.Environment == "" {
		c.Environment = Sandbox
	}
	if c.BaseURL == "" {
		c.BaseURL = baseURLs[c.Environment]
	}
	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}
	if c.MaxRetries == 0 {
		c.MaxRetries = 3
	}
	if c.UserAgent == "" {
		c.UserAgent = "solaris-go/1.0.0"
	}
	if c.HTTPClient == nil {
		c.HTTPClient = &http.Client{Timeout: c.Timeout}
	}
	if c.Tracer == nil {
		c.Tracer = telemetry.Noop{}
	}
	return c
}
