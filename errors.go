package markdownify

import (
	"github.com/cockroachdb/errors"
)

// Error types for different failure scenarios
var (
	// ErrInvalidAPIKey indicates that the API key is invalid or missing
	ErrInvalidAPIKey = errors.New("invalid or missing API key")

	// ErrInvalidURL indicates that the provided URL is invalid
	ErrInvalidURL = errors.New("invalid URL provided")

	// ErrEmptyURL indicates that an empty URL was provided
	ErrEmptyURL = errors.New("empty URL provided")

	// ErrModelNotFound indicates that the specified model is not available
	ErrModelNotFound = errors.New("model not found")

	// ErrNetworkTimeout indicates a network timeout occurred
	ErrNetworkTimeout = errors.New("network timeout")

	// ErrRateLimitExceeded indicates API rate limit was exceeded
	ErrRateLimitExceeded = errors.New("API rate limit exceeded")

	// ErrInvalidResponse indicates an invalid response from the API
	ErrInvalidResponse = errors.New("invalid response from API")

	// ErrContentTooLarge indicates the content is too large to process
	ErrContentTooLarge = errors.New("content too large to process")

	// ErrURLNotAccessible indicates the URL cannot be accessed
	ErrURLNotAccessible = errors.New("URL not accessible")
)

// WrapAPIError wraps API errors with additional context
func WrapAPIError(err error, operation string) error {
	if err == nil {
		return nil
	}
	return errors.Wrapf(err, "API operation failed: %s", operation)
}

// WrapURLError wraps URL-related errors with the URL context
func WrapURLError(err error, url string) error {
	if err == nil {
		return nil
	}
	return errors.Wrapf(err, "URL processing failed: %s", url)
}

// WrapConfigError wraps configuration errors
func WrapConfigError(err error, field string) error {
	if err == nil {
		return nil
	}
	return errors.Wrapf(err, "configuration error in field: %s", field)
}

// IsAPIKeyError checks if the error is related to API key issues
func IsAPIKeyError(err error) bool {
	return errors.Is(err, ErrInvalidAPIKey)
}

// IsURLError checks if the error is related to URL issues
func IsURLError(err error) bool {
	return errors.Is(err, ErrInvalidURL) || errors.Is(err, ErrEmptyURL) || errors.Is(err, ErrURLNotAccessible)
}

// IsRateLimitError checks if the error is related to rate limiting
func IsRateLimitError(err error) bool {
	return errors.Is(err, ErrRateLimitExceeded)
}

// IsNetworkError checks if the error is related to network issues
func IsNetworkError(err error) bool {
	return errors.Is(err, ErrNetworkTimeout)
}
