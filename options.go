package markdownify

import (
	"net/http"
	"time"
)

// ClientOption is a functional option for configuring the Client
type ClientOption func(*ClientConfig)

// WithModelName sets the Gemini model name to use
func WithModelName(name string) ClientOption {
	return func(config *ClientConfig) {
		config.ModelName = name
	}
}

// WithDefaultTemperature sets the default temperature for generation
func WithDefaultTemperature(temp float32) ClientOption {
	return func(config *ClientConfig) {
		config.DefaultTemperature = temp
	}
}

// WithDefaultMaxOutputTokens sets the default maximum output tokens
func WithDefaultMaxOutputTokens(tokens int32) ClientOption {
	return func(config *ClientConfig) {
		config.DefaultMaxOutputTokens = tokens
	}
}

// WithRequestTimeout sets the request timeout
func WithRequestTimeout(timeout time.Duration) ClientOption {
	return func(config *ClientConfig) {
		config.RequestTimeout = timeout
	}
}

// WithMarkdownStyle sets the default markdown style
func WithMarkdownStyle(style MarkdownStyle) ClientOption {
	return func(config *ClientConfig) {
		config.DefaultMarkdownStyle = style
	}
}

// WithHTTPClient sets the HTTP client to use
func WithHTTPClient(client *http.Client) ClientOption {
	return func(config *ClientConfig) {
		config.HTTPClient = client
	}
}
