package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/cnosuke/go-gemini-markdownify"
	"github.com/cockroachdb/errors"
	"github.com/urfave/cli/v3"
)

func main() {
	app := &cli.Command{
		Name:    "gemini-markdownify",
		Usage:   "Convert web URLs to Markdown format using Gemini API",
		Version: "1.0.0",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "api-key",
				Aliases: []string{"k"},
				Usage:   "Gemini API key (can also use GEMINI_API_KEY env var)",
				Sources: cli.EnvVars("GEMINI_API_KEY"),
			},
			&cli.StringFlag{
				Name:    "style",
				Aliases: []string{"s"},
				Usage:   "Markdown style: standard, github, structured",
				Value:   "standard",
			},
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Output file path (default: stdout)",
			},
			&cli.StringFlag{
				Name:    "model",
				Aliases: []string{"m"},
				Usage:   "Gemini model to use",
				Value:   markdownify.DefaultModelName,
			},
			&cli.FloatFlag{
				Name:    "temperature",
				Aliases: []string{"t"},
				Usage:   "Generation temperature (0.0-2.0)",
				Value:   markdownify.DefaultTemperature,
			},
			&cli.IntFlag{
				Name:  "max-tokens",
				Usage: "Maximum output tokens",
				Value: markdownify.DefaultMaxOutputTokens,
			},
			&cli.BoolFlag{
				Name:    "metadata",
				Aliases: []string{"meta"},
				Usage:   "Include metadata in output",
			},
			&cli.DurationFlag{
				Name:  "timeout",
				Usage: "Request timeout",
				Value: time.Duration(markdownify.DefaultRequestTimeoutSeconds) * time.Second,
			},
		},
		Action: convertURL,
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func convertURL(ctx context.Context, cmd *cli.Command) error {
	args := cmd.Args()
	if args.Len() == 0 {
		return errors.New("URL is required")
	}

	url := args.First()
	apiKey := cmd.String("api-key")

	// Validate style
	styleStr := cmd.String("style")
	var style markdownify.MarkdownStyle
	switch strings.ToLower(styleStr) {
	case "standard":
		style = markdownify.MarkdownStyleStandard
	case "github":
		style = markdownify.MarkdownStyleGitHub
	case "structured":
		style = markdownify.MarkdownStyleStructured
	default:
		return fmt.Errorf("invalid style: %s (must be: standard, github, structured)", styleStr)
	}

	// Create client options
	var opts []markdownify.ClientOption

	if model := cmd.String("model"); model != markdownify.DefaultModelName {
		opts = append(opts, markdownify.WithModelName(model))
	}

	if temp := cmd.Float("temperature"); temp != markdownify.DefaultTemperature {
		tempFloat32 := float32(temp)
		opts = append(opts, markdownify.WithDefaultTemperature(tempFloat32))
	}

	if maxTokens := cmd.Int("max-tokens"); maxTokens != markdownify.DefaultMaxOutputTokens {
		opts = append(opts, markdownify.WithDefaultMaxOutputTokens(int32(maxTokens)))
	}

	if timeout := cmd.Duration("timeout"); timeout != time.Duration(markdownify.DefaultRequestTimeoutSeconds)*time.Second {
		opts = append(opts, markdownify.WithRequestTimeout(timeout))
	}

	opts = append(opts, markdownify.WithMarkdownStyle(style))

	// Create client
	client, err := markdownify.NewClient(ctx, apiKey, opts...)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer func() {
		if closeErr := client.Close(); closeErr != nil {
			// Log close error but don't fail the operation
			fmt.Fprintf(os.Stderr, "Warning: failed to close client: %v\n", closeErr)
		}
	}()

	// Convert URL
	params := &markdownify.ConversionParams{
		URL:             url,
		MarkdownStyle:   style,
		IncludeMetadata: cmd.Bool("metadata"),
	}

	if temp := cmd.Float("temperature"); temp != markdownify.DefaultTemperature {
		tempFloat32 := float32(temp)
		params.Temperature = &tempFloat32
	}

	if maxTokens := cmd.Int("max-tokens"); maxTokens != markdownify.DefaultMaxOutputTokens {
		maxTokensInt32 := int32(maxTokens)
		params.MaxOutputTokens = &maxTokensInt32
	}

	result, err := client.URLToMarkdownWithParams(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to convert URL: %w", err)
	}

	// Output result
	output := cmd.String("output")
	if output == "" {
		fmt.Print(result.Content)

		if cmd.Bool("metadata") && result.Metadata != nil {
			fmt.Printf("\n<!-- Metadata:\n")
			fmt.Printf("URL: %s\n", result.OriginalURL)
			fmt.Printf("Title: %s\n", result.Title)
			fmt.Printf("Model: %s\n", result.Metadata.ModelUsed)
			fmt.Printf("Processed at: %s\n", result.ProcessedAt.Format(time.RFC3339))
			if result.Metadata.UsageMetadata != nil {
				fmt.Printf("Prompt tokens: %d\n", result.Metadata.UsageMetadata.PromptTokenCount)
				fmt.Printf("Candidates tokens: %d\n", result.Metadata.UsageMetadata.CandidatesTokenCount)
				fmt.Printf("Total tokens: %d\n", result.Metadata.UsageMetadata.TotalTokenCount)
			}
			fmt.Printf("-->\n")
		}
	} else {
		content := result.Content
		if cmd.Bool("metadata") && result.Metadata != nil {
			content += "\n<!-- Metadata:\n"
			content += fmt.Sprintf("URL: %s\n", result.OriginalURL)
			content += fmt.Sprintf("Title: %s\n", result.Title)
			content += fmt.Sprintf("Model: %s\n", result.Metadata.ModelUsed)
			content += fmt.Sprintf("Processed at: %s\n", result.ProcessedAt.Format(time.RFC3339))
			if result.Metadata.UsageMetadata != nil {
				content += fmt.Sprintf("Prompt tokens: %d\n", result.Metadata.UsageMetadata.PromptTokenCount)
				content += fmt.Sprintf("Candidates tokens: %d\n", result.Metadata.UsageMetadata.CandidatesTokenCount)
				content += fmt.Sprintf("Total tokens: %d\n", result.Metadata.UsageMetadata.TotalTokenCount)
			}
			content += "-->\n"
		}

		if err := os.WriteFile(output, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write output file: %w", err)
		}
		fmt.Printf("Markdown content saved to: %s\n", output)
	}

	return nil
}
