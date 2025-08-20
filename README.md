# gemini-markdownify

A Go library and CLI tool for converting web URLs to Markdown format using Google's Gemini API with URL context functionality.

## Features

- Convert any web URL to clean, readable Markdown
- Multiple Markdown styles: Standard, GitHub-flavored, and Structured
- Built-in CLI tool for easy command-line usage
- Comprehensive Go library API for programmatic use
- Support for custom generation parameters (temperature, max tokens)
- Metadata extraction and reporting
- Robust error handling and timeout management

## Installation

### Prerequisites

- Go 1.23 or later
- Google Gemini API key

### Install CLI

```bash
go install github.com/cnosuke/go-gemini-markdownify/cmd/gemini-markdownify@latest
```

### Install Library

```bash
go get github.com/cnosuke/go-gemini-markdownify
```

## Setup

Get your Gemini API key from [Google AI Studio](https://makersuite.google.com/app/apikey) and set it as an environment variable:

```bash
export GEMINI_API_KEY="your-api-key-here"
```

## CLI Usage

### Basic Usage

```bash
# Convert a URL to standard Markdown
gemini-markdownify https://golang.org/

# Convert with GitHub-flavored Markdown style
gemini-markdownify --style github https://github.com/google/go-github

# Save output to file
gemini-markdownify --output article.md https://example.com/article

# Include metadata in output
gemini-markdownify --metadata https://golang.org/doc/
```

### CLI Options

```bash
OPTIONS:
   --api-key value, -k value      Gemini API key (can also use GEMINI_API_KEY env var)
   --style value, -s value        Markdown style: standard, github, structured (default: "standard")
   --output value, -o value       Output file path (default: stdout)
   --model value, -m value        Gemini model to use (default: "gemini-2.5-flash")
   --temperature value, -t value  Generation temperature (0.0-2.0) (default: 0)
   --max-tokens value             Maximum output tokens (default: 8192)
   --metadata, --meta             Include metadata in output (default: false)
   --timeout value                Request timeout (default: 1m0s)
   --help, -h                     show help
   --version, -v                  print the version
```

### Markdown Styles

- **standard**: Clean, simple markdown with proper heading hierarchy
- **github**: GitHub-flavored markdown with task lists, tables, code blocks
- **structured**: Highly structured output with metadata sections

## Library Usage

### Basic Example

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/cnosuke/go-gemini-markdownify"
)

func main() {
    ctx := context.Background()

    // Create client (API key from GEMINI_API_KEY env var)
    client, err := markdownify.NewClient(ctx, "")
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    // Convert URL to Markdown
    result, err := client.URLToMarkdown(ctx, "https://golang.org/")
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Title: %s\n", result.Title)
    fmt.Println("Content:")
    fmt.Println(result.Content)
}
```

### Advanced Example

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/cnosuke/go-gemini-markdownify"
)

func main() {
    ctx := context.Background()

    // Create client with custom options
    client, err := markdownify.NewClient(ctx, "your-api-key",
        markdownify.WithModelName("gemini-2.5-flash"),
        markdownify.WithDefaultTemperature(0.1),
        markdownify.WithRequestTimeout(30*time.Second),
        markdownify.WithMarkdownStyle(markdownify.MarkdownStyleGitHub),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    // Convert with custom parameters
    params := &markdownify.ConversionParams{
        URL:             "https://github.com/google/go-github",
        MarkdownStyle:   markdownify.MarkdownStyleGitHub,
        IncludeMetadata: true,
        Temperature:     &[]float32{0.2}[0],
        MaxOutputTokens: &[]int32{4096}[0],
    }

    result, err := client.URLToMarkdownWithParams(ctx, params)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("URL: %s\n", result.OriginalURL)
    fmt.Printf("Title: %s\n", result.Title)
    fmt.Printf("Processed: %s\n", result.ProcessedAt.Format(time.RFC3339))

    if result.Metadata != nil {
        fmt.Printf("Model: %s\n", result.Metadata.ModelUsed)
        if result.Metadata.UsageMetadata != nil {
            fmt.Printf("Tokens: %d\n", result.Metadata.UsageMetadata.TotalTokenCount)
        }
    }

    fmt.Println("\nContent:")
    fmt.Println(result.Content)
}
```

## API Reference

### Types

#### MarkdownStyle

```go
type MarkdownStyle string

const (
    MarkdownStyleStandard   MarkdownStyle = "standard"
    MarkdownStyleGitHub     MarkdownStyle = "github"
    MarkdownStyleStructured MarkdownStyle = "structured"
)
```

#### ConversionParams

```go
type ConversionParams struct {
    URL             string        // Target URL
    MarkdownStyle   MarkdownStyle // Markdown style preference
    IncludeMetadata bool          // Include metadata in output
    Temperature     *float32      // Generation temperature (0.0-2.0)
    MaxOutputTokens *int32        // Max output tokens
}
```

#### MarkdownResult

```go
type MarkdownResult struct {
    Content     string              // Generated Markdown content
    OriginalURL string              // Original URL
    Title       string              // Page title if extractable
    Metadata    *URLContextMetadata // URL fetch metadata
    ProcessedAt time.Time           // Processing timestamp
}
```

### Client Methods

#### NewClient

```go
func NewClient(ctx context.Context, apiKey string, opts ...ClientOption) (*Client, error)
```

#### URLToMarkdown

```go
func (c *Client) URLToMarkdown(ctx context.Context, url string) (*MarkdownResult, error)
```

#### URLToMarkdownWithParams

```go
func (c *Client) URLToMarkdownWithParams(ctx context.Context, params *ConversionParams) (*MarkdownResult, error)
```

### Client Options

```go
func WithModelName(name string) ClientOption
func WithDefaultTemperature(temp float32) ClientOption
func WithDefaultMaxOutputTokens(tokens int32) ClientOption
func WithRequestTimeout(timeout time.Duration) ClientOption
func WithMarkdownStyle(style MarkdownStyle) ClientOption
func WithHTTPClient(client *http.Client) ClientOption
```

## Development

### Build

```bash
make build
```

### Test

```bash
make test
```

### Format and Lint

```bash
make fmt
make lint
```

### Run Examples

```bash
make example
make demo
```

## Error Handling

The library provides comprehensive error handling with specific error types:

- `ErrInvalidAPIKey`: Invalid or missing API key
- `ErrInvalidURL`: Invalid URL format
- `ErrEmptyURL`: Empty URL provided
- `ErrNetworkTimeout`: Network timeout occurred
- `ErrRateLimitExceeded`: API rate limit exceeded
- `ErrURLNotAccessible`: URL cannot be accessed

Use the provided error checking functions:

```go
if markdownify.IsAPIKeyError(err) {
    // Handle API key error
}
if markdownify.IsURLError(err) {
    // Handle URL error
}
if markdownify.IsRateLimitError(err) {
    // Handle rate limit error
}
```

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Acknowledgments

- Built with [Google Gemini API](https://ai.google.dev/)
- CLI powered by [urfave/cli](https://github.com/urfave/cli)
- Error handling by [cockroachdb/errors](https://github.com/cockroachdb/errors)
