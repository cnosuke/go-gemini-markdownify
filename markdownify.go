package markdownify

import (
	"strings"
)

// generatePromptForStyle creates a prompt based on the specified markdown style
func generatePromptForStyle(style MarkdownStyle) string {
	basePrompt := "Convert the content from the provided URL to Markdown format. "

	switch style {
	case MarkdownStyleStandard:
		return basePrompt + `Please follow these guidelines:
- Use proper heading hierarchy (# ## ### etc.)
- Preserve the main content structure and meaning
- Convert images to markdown image syntax with alt text
- Convert links to markdown link syntax
- Use bullet points and numbered lists appropriately
- Preserve code blocks with proper syntax highlighting
- Keep the content clean and readable
- Focus on the main content, excluding navigation, ads, and sidebars when possible

Output only the markdown content without any explanations or metadata.`

	case MarkdownStyleGitHub:
		return basePrompt + `Please follow GitHub-flavored Markdown guidelines:
- Use proper heading hierarchy (# ## ### etc.)
- Convert tables to GitHub markdown table format
- Use task lists with - [ ] and - [x] for checkboxes
- Use code blocks with language specification for syntax highlighting
- Use blockquotes for quoted content with >
- Convert images to markdown with descriptive alt text
- Use emoji when appropriate (:emoji_name:)
- Preserve links in markdown format
- Use horizontal rules (---) to separate sections when needed
- Focus on the main content, excluding navigation and ads

Output only the markdown content without any explanations or metadata.`

	case MarkdownStyleStructured:
		return basePrompt + `Please create a highly structured markdown document with these sections:

# [Page Title]

## Summary
Brief summary of the content.

## Main Content
[Convert the main content here with proper structure]

## Key Points
- List important points from the content

## Links and References
- List any important links mentioned in the content

## Additional Information
- Any other relevant information

Follow these formatting rules:
- Use clear heading hierarchy
- Include a table of contents if the content is long
- Use proper markdown syntax for all elements
- Add metadata like author, date if available
- Focus on the main content while preserving structure

Output only the markdown content without any explanations.`

	default:
		return basePrompt + "Convert to clean, readable markdown format."
	}
}

// extractTitleFromMarkdown attempts to extract the title from markdown content
func extractTitleFromMarkdown(content string) string {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "# "))
		}
	}
	return ""
}

// cleanMarkdownContent performs basic cleanup of the generated markdown
func cleanMarkdownContent(content string) string {
	// Remove excessive empty lines
	lines := strings.Split(content, "\n")
	var cleaned []string
	var lastWasEmpty bool

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		isEmpty := trimmed == ""

		if isEmpty && lastWasEmpty {
			continue // Skip consecutive empty lines
		}

		cleaned = append(cleaned, line)
		lastWasEmpty = isEmpty
	}

	result := strings.Join(cleaned, "\n")

	// Ensure the content ends with a single newline
	result = strings.TrimRight(result, "\n") + "\n"

	return result
}

// validateURL performs basic URL validation
func validateURL(url string) error {
	if url == "" {
		return ErrEmptyURL
	}

	// Basic URL format validation
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return WrapURLError(ErrInvalidURL, url)
	}

	// Check for obviously invalid URLs
	if strings.Contains(url, " ") {
		return WrapURLError(ErrInvalidURL, url)
	}

	return nil
}

// buildPromptForURL creates a complete prompt for URL analysis
func buildPromptForURL(url string, style MarkdownStyle) (string, error) {
	if err := validateURL(url); err != nil {
		return "", err
	}

	prompt := generatePromptForStyle(style)

	return prompt, nil
}
