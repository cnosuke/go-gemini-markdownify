package markdownify

import (
	"net/http"
	"time"
)

// ClientConfig holds the configuration for the Gemini client
type ClientConfig struct {
	// APIKey is the Gemini API key
	APIKey string

	// ModelName is the Gemini model to use
	ModelName string

	// DefaultTemperature is the default temperature for generation
	DefaultTemperature float32

	// DefaultMaxOutputTokens is the default maximum output tokens
	DefaultMaxOutputTokens int32

	// RequestTimeout is the timeout for API requests
	RequestTimeout time.Duration

	// DefaultMarkdownStyle is the default markdown style
	DefaultMarkdownStyle MarkdownStyle

	// HTTPClient is the HTTP client to use for requests
	HTTPClient *http.Client
}

// NewDefaultConfig creates a new configuration with default values
func NewDefaultConfig(apiKey string) *ClientConfig {
	return &ClientConfig{
		APIKey:                 apiKey,
		ModelName:              DefaultModelName,
		DefaultTemperature:     DefaultTemperature,
		DefaultMaxOutputTokens: DefaultMaxOutputTokens,
		RequestTimeout:         time.Duration(DefaultRequestTimeoutSeconds) * time.Second,
		DefaultMarkdownStyle:   MarkdownStyleStandard,
		HTTPClient:             &http.Client{},
	}
}

// Validate validates the configuration
func (c *ClientConfig) Validate() error {
	if c.APIKey == "" {
		return ErrInvalidAPIKey
	}

	if c.ModelName == "" {
		return WrapConfigError(ErrInvalidResponse, "ModelName")
	}

	if c.DefaultTemperature < 0.0 || c.DefaultTemperature > 2.0 {
		return WrapConfigError(ErrInvalidResponse, "DefaultTemperature")
	}

	if c.DefaultMaxOutputTokens <= 0 {
		return WrapConfigError(ErrInvalidResponse, "DefaultMaxOutputTokens")
	}

	if c.RequestTimeout <= 0 {
		return WrapConfigError(ErrInvalidResponse, "RequestTimeout")
	}

	return nil
}
