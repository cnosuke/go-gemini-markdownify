package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/cnosuke/go-gemini-markdownify"
)

func main() {
	// Get API key from environment variable
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("GEMINI_API_KEY environment variable is required")
	}

	// Create client with default options
	ctx := context.Background()
	client, err := markdownify.NewClient(ctx, apiKey)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer func() {
		if closeErr := client.Close(); closeErr != nil {
			log.Printf("Warning: failed to close client: %v", closeErr)
		}
	}()

	// Example URLs to convert
	urls := []string{
		"https://golang.org/",
		"https://github.com/google/go-github",
	}

	for _, url := range urls {
		fmt.Printf("Converting URL: %s\n", url)
		fmt.Println(strings.Repeat("=", 50))

		// Simple conversion with default settings
		result, err := client.URLToMarkdown(ctx, url)
		if err != nil {
			log.Printf("Error converting %s: %v", url, err)
			continue
		}

		fmt.Printf("Title: %s\n", result.Title)
		fmt.Printf("Processed at: %s\n", result.ProcessedAt.Format("2006-01-02 15:04:05"))
		fmt.Println()
		fmt.Println("Content:")
		fmt.Println(result.Content)
		fmt.Println()
	}

	// Example with custom parameters
	fmt.Println("Example with GitHub style and metadata:")
	fmt.Println(strings.Repeat("=", 50))

	params := &markdownify.ConversionParams{
		URL:             "https://golang.org/doc/",
		MarkdownStyle:   markdownify.MarkdownStyleGitHub,
		IncludeMetadata: true,
	}

	result, err := client.URLToMarkdownWithParams(ctx, params)
	if err != nil {
		log.Fatalf("Error converting with params: %v", err)
	}

	fmt.Printf("Title: %s\n", result.Title)
	fmt.Printf("Original URL: %s\n", result.OriginalURL)
	fmt.Printf("Style: %s\n", params.MarkdownStyle)

	if result.Metadata != nil {
		fmt.Printf("Model used: %s\n", result.Metadata.ModelUsed)
		if result.Metadata.UsageMetadata != nil {
			fmt.Printf("Total tokens: %d\n", result.Metadata.UsageMetadata.TotalTokenCount)
		}
	}

	fmt.Println()
	fmt.Println("Content:")
	fmt.Println(result.Content)
}
