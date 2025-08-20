package markdownify

import (
	"time"

	"google.golang.org/genai"
)

// MarkdownStyle defines the style of markdown output
type MarkdownStyle string

const (
	// MarkdownStyleStandard generates clean, simple markdown with proper heading hierarchy
	MarkdownStyleStandard MarkdownStyle = "standard"
	// MarkdownStyleGitHub generates GitHub-flavored markdown with task lists, tables, code blocks
	MarkdownStyleGitHub MarkdownStyle = "github"
	// MarkdownStyleStructured generates highly structured output with metadata sections
	MarkdownStyleStructured MarkdownStyle = "structured"
)

// String returns the string representation of MarkdownStyle
func (ms MarkdownStyle) String() string {
	return string(ms)
}

// MarkdownResult contains the result of URL-to-Markdown conversion
type MarkdownResult struct {
	// Content is the generated Markdown content
	Content string `json:"content"`
	// OriginalURL is the original URL that was processed
	OriginalURL string `json:"original_url"`
	// Title is the page title if extractable
	Title string `json:"title"`
	// Metadata contains URL fetch metadata
	Metadata *URLContextMetadata `json:"metadata,omitempty"`
	// ProcessedAt is the processing timestamp
	ProcessedAt time.Time `json:"processed_at"`
}

// ConversionParams contains parameters for URL-to-Markdown conversion
type ConversionParams struct {
	// URL is the target URL to convert
	URL string `json:"url"`
	// MarkdownStyle specifies the markdown style preference
	MarkdownStyle MarkdownStyle `json:"markdown_style"`
	// IncludeMetadata specifies whether to include metadata in output
	IncludeMetadata bool `json:"include_metadata"`
	// Temperature controls the randomness of generation (0.0 = deterministic)
	Temperature *float32 `json:"temperature,omitempty"`
	// MaxOutputTokens limits the maximum output tokens
	MaxOutputTokens *int32 `json:"max_output_tokens,omitempty"`
}

// URLContextMetadata contains metadata about the URL context processing
type URLContextMetadata struct {
	// UsageMetadata contains token usage information
	UsageMetadata *genai.GenerateContentResponseUsageMetadata `json:"usage_metadata,omitempty"`
	// ModelUsed is the model that was used for generation
	ModelUsed string `json:"model_used"`
	// RequestID is the unique identifier for this request
	RequestID string `json:"request_id,omitempty"`
}
