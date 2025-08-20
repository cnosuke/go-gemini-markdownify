package markdownify

const (
	// DefaultModelName is the default Gemini model to use
	DefaultModelName = "gemini-2.5-flash"

	// DefaultTemperature for factual content conversion
	DefaultTemperature = 0.0

	// DefaultMaxOutputTokens is the default maximum output tokens
	DefaultMaxOutputTokens = 8192

	// DefaultRequestTimeoutSeconds is the default request timeout
	DefaultRequestTimeoutSeconds = 60

	// Environment variable names
	EnvAPIKey = "GEMINI_API_KEY"
)
