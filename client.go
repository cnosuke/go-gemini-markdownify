package markdownify

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/cockroachdb/errors"
	"google.golang.org/genai"
)

// Client represents a Gemini client for URL-to-Markdown conversion
type Client struct {
	config    *ClientConfig
	genClient *genai.Client
}

// NewClient creates a new Gemini client with the provided API key and options
func NewClient(ctx context.Context, apiKey string, opts ...ClientOption) (*Client, error) {
	// Use environment variable if apiKey is empty
	if apiKey == "" {
		apiKey = os.Getenv(EnvAPIKey)
	}

	if apiKey == "" {
		return nil, ErrInvalidAPIKey
	}

	// Create configuration with defaults
	config := NewDefaultConfig(apiKey)

	// Apply options
	for _, opt := range opts {
		opt(config)
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, err
	}

	// Create Gemini client with proper backend specification
	genClient, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  config.APIKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, WrapAPIError(err, "creating Gemini client")
	}

	return &Client{
		config:    config,
		genClient: genClient,
	}, nil
}

// URLToMarkdown converts a URL to Markdown using default parameters
func (c *Client) URLToMarkdown(ctx context.Context, url string) (*MarkdownResult, error) {
	params := &ConversionParams{
		URL:           url,
		MarkdownStyle: c.config.DefaultMarkdownStyle,
	}
	return c.URLToMarkdownWithParams(ctx, params)
}

// URLToMarkdownWithParams converts a URL to Markdown using the provided parameters
func (c *Client) URLToMarkdownWithParams(ctx context.Context, params *ConversionParams) (*MarkdownResult, error) {
	if params == nil {
		return nil, WrapConfigError(ErrInvalidResponse, "ConversionParams")
	}

	if err := validateURL(params.URL); err != nil {
		return nil, err
	}

	// Create a context with timeout
	timeoutCtx, cancel := context.WithTimeout(ctx, c.config.RequestTimeout)
	defer cancel()

	// Build prompt for URL analysis
	prompt, err := buildPromptForURL(params.URL, params.MarkdownStyle)
	if err != nil {
		return nil, err
	}

	// Create content for the request
	var contents []*genai.Content

	// Create prompt that includes the URL for analysis
	finalPrompt := prompt + "\n\nPlease analyze the content from: " + params.URL

	// Create content with text only (URL will be handled by URL Context Tool)
	content := &genai.Content{
		Parts: []*genai.Part{
			genai.NewPartFromText(finalPrompt),
		},
	}
	contents = append(contents, content)

	// Create generation config with URL Context Tool
	generateConfig := &genai.GenerateContentConfig{
		Tools: []*genai.Tool{
			{
				URLContext: &genai.URLContext{}, // Enable URL Context Tool
			},
		},
	}

	// Fix type conversion for Temperature (float64 -> float32)
	if params.Temperature != nil {
		temp := float32(*params.Temperature)
		generateConfig.Temperature = &temp
	} else {
		temp := float32(c.config.DefaultTemperature)
		generateConfig.Temperature = &temp
	}

	// Fix type conversion for MaxOutputTokens (int64 -> int32)
	if params.MaxOutputTokens != nil {
		maxTokens := int32(*params.MaxOutputTokens)
		generateConfig.MaxOutputTokens = maxTokens
	} else {
		maxTokens := int32(c.config.DefaultMaxOutputTokens)
		generateConfig.MaxOutputTokens = maxTokens
	}

	resp, err := c.genClient.Models.GenerateContent(timeoutCtx, c.config.ModelName, contents, generateConfig)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, WrapAPIError(ErrNetworkTimeout, "generate content")
		}
		return nil, WrapAPIError(err, "generate content")
	}

	// Extract content from response
	if len(resp.Candidates) == 0 {
		return nil, WrapAPIError(ErrInvalidResponse, "no candidates in response")
	}

	var contentBuilder strings.Builder
	for _, part := range resp.Candidates[0].Content.Parts {
		if part.Text != "" {
			contentBuilder.WriteString(part.Text)
		}
	}

	markdownContent := cleanMarkdownContent(contentBuilder.String())
	if markdownContent == "" {
		return nil, WrapAPIError(ErrInvalidResponse, "empty content generated")
	}

	// Extract title from markdown
	title := extractTitleFromMarkdown(markdownContent)

	// Build metadata
	var metadata *URLContextMetadata
	if params.IncludeMetadata {
		metadata = &URLContextMetadata{
			UsageMetadata: resp.UsageMetadata,
			ModelUsed:     c.config.ModelName,
		}
	}

	return &MarkdownResult{
		Content:     markdownContent,
		OriginalURL: params.URL,
		Title:       title,
		Metadata:    metadata,
		ProcessedAt: time.Now(),
	}, nil
}

// Close closes the client and releases resources
func (c *Client) Close() error {
	// The genai.Client doesn't appear to have a Close method
	// This method is kept for API compatibility
	return nil
}
