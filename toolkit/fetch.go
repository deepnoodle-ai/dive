package toolkit

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"

	"github.com/deepnoodle-ai/dive"
	"github.com/deepnoodle-ai/wonton/fetch"
	"github.com/deepnoodle-ai/wonton/retry"
	"github.com/deepnoodle-ai/wonton/schema"
)

const (
	// DefaultFetchMaxSize is the default maximum content size in runes (500k).
	DefaultFetchMaxSize = 1024 * 500

	// DefaultFetchMaxRetries is a suggested retry budget for callers that opt in.
	DefaultFetchMaxRetries = 1

	// DefaultFetchTimeout is the default request timeout duration.
	DefaultFetchTimeout = 15 * time.Second
)

// DefaultFetchExcludeTags lists HTML tags that are stripped from fetched content
// by default. These are typically non-content elements that add noise.
var DefaultFetchExcludeTags = []string{
	"script",
	"style",
	"hr",
	"noscript",
	"iframe",
	"select",
	"input",
	"button",
	"svg",
	"form",
	"header",
	"nav",
	"footer",
}

var _ dive.TypedTool[*fetch.Request] = &FetchTool{}
var _ dive.TypedToolPreviewer[*fetch.Request] = &FetchTool{}

// FetchTool fetches web pages and extracts their content as markdown.
//
// This tool is useful for giving LLMs access to web content. It converts
// HTML to clean markdown, strips non-content elements (scripts, styles,
// navigation), and optionally extracts only the main content area.
//
// Security: The tool validates URLs to prevent SSRF attacks. It blocks:
//   - Non-HTTP(S) schemes (file://, javascript://, etc.)
//   - Localhost and private IP addresses
//   - URLs that resolve to internal networks
//
// With the default fetcher, IP validation is also enforced at connect time
// on every connection (see [SafeHTTPClient]), so DNS rebinding between the
// pre-flight check and the actual dial cannot bypass the policy.
type FetchTool struct {
	fetcher         fetch.Fetcher
	maxSize         int
	maxRetries      int
	timeout         time.Duration
	onlyMainContent bool
}

// FetchToolOptions configures the behavior of [FetchTool].
type FetchToolOptions struct {
	// MaxSize limits the extracted content size in runes.
	// Defaults to [DefaultFetchMaxSize] (500k runes).
	MaxSize int `json:"max_size,omitempty"`

	// MaxRetries is the number of retry attempts on transient failures.
	// Zero disables retries. Use [DefaultFetchMaxRetries] for one retry.
	MaxRetries int `json:"max_retries,omitempty"`

	// Timeout is the maximum duration for the HTTP request.
	// Defaults to [DefaultFetchTimeout] (15 seconds).
	Timeout time.Duration `json:"timeout,omitempty"`

	// OnlyMainContent extracts only the main content area when true,
	// ignoring sidebars, headers, and footers.
	OnlyMainContent bool `json:"only_main_content,omitempty"`

	// Fetcher is the underlying HTTP fetcher implementation.
	// If not provided, a default HTTPFetcher with SSRF-safe redirect
	// validation is used.
	Fetcher fetch.Fetcher `json:"-"`
}

// validateConnAddress is a [net.Dialer] Control function that validates the
// IP address actually being connected to, after DNS resolution. Pre-connect
// hostname validation alone is bypassable via DNS rebinding (the transport
// re-resolves at connect time); pinning validation to the connection closes
// that window and naturally covers redirects, since every connection the
// client opens passes through here.
func validateConnAddress(network, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("invalid dial address %q: %w", address, err)
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("dial address %q is not an IP address", host)
	}
	if isPrivateIP(ip) {
		return fmt.Errorf("access to private/internal IP address %s is not allowed", ip.String())
	}
	return nil
}

// SafeHTTPClient returns an *http.Client that enforces SSRF rules at two
// layers:
//
//   - Connect time: a custom dialer validates the resolved IP for every
//     connection (including redirect targets), preventing DNS-rebinding
//     bypasses of hostname-based checks.
//   - Redirects: each redirect URL is additionally checked for blocked
//     schemes, localhost, and private IP addresses using the same rules
//     as the initial URL validation.
func SafeHTTPClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
		Control:   validateConnAddress,
	}
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("stopped after 10 redirects")
			}
			return validateFetchURL(req.URL.String())
		},
	}
}

// NewFetchTool creates a new FetchTool with the given options.
//
// If no Fetcher is provided, a default HTTPFetcher with SSRF-safe redirect
// validation is used.
func NewFetchTool(opts ...FetchToolOptions) *dive.TypedToolAdapter[*fetch.Request] {
	var options FetchToolOptions
	if len(opts) > 0 {
		options = opts[0]
	}
	if options.MaxSize <= 0 {
		options.MaxSize = DefaultFetchMaxSize
	}
	if options.Timeout <= 0 {
		options.Timeout = DefaultFetchTimeout
	}
	if options.Fetcher == nil {
		options.Fetcher = fetch.NewHTTPFetcher(fetch.HTTPFetcherOptions{
			Client:  SafeHTTPClient(options.Timeout),
			Timeout: options.Timeout,
		})
	}
	return dive.ToolAdapter(&FetchTool{
		fetcher:         options.Fetcher,
		maxSize:         options.MaxSize,
		maxRetries:      options.MaxRetries,
		timeout:         options.Timeout,
		onlyMainContent: options.OnlyMainContent,
	})
}

// Name returns "WebFetch" as the tool identifier.
func (t *FetchTool) Name() string {
	return "WebFetch"
}

// Description returns usage instructions for the LLM.
func (t *FetchTool) Description() string {
	return "Fetches the contents of the webpage at the given URL."
}

// Schema returns the JSON schema describing the tool's input parameters.
func (t *FetchTool) Schema() *schema.Schema {
	return &schema.Schema{
		Type:     "object",
		Required: []string{"url"},
		Properties: map[string]*schema.Property{
			"url": {
				Type:        "string",
				Description: "The URL of the webpage to fetch, e.g. https://www.example.com",
			},
		},
	}
}

// PreviewCall returns a summary of the fetch operation for permission prompts.
func (t *FetchTool) PreviewCall(ctx context.Context, req *fetch.Request) *dive.ToolCallPreview {
	return &dive.ToolCallPreview{
		Summary: fmt.Sprintf("Fetch %s", req.URL),
	}
}

// Call fetches the URL and returns its content as markdown.
//
// The response includes the page title and description (if available)
// followed by the converted markdown content. Content is truncated
// if it exceeds the configured MaxSize.
func (t *FetchTool) Call(ctx context.Context, req *fetch.Request) (*dive.ToolResult, error) {
	// Validate URL to prevent SSRF attacks
	if err := validateFetchURL(req.URL); err != nil {
		return NewToolResultError(fmt.Sprintf("URL validation failed: %s", err)), nil
	}

	if t.fetcher == nil {
		return NewToolResultError("fetch tool has no fetcher configured"), nil
	}

	req.Formats = []string{"markdown"}

	if req.ExcludeTags == nil {
		req.ExcludeTags = DefaultFetchExcludeTags
	}
	if t.onlyMainContent {
		req.OnlyMainContent = true
	}

	if t.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, t.timeout)
		defer cancel()
	}

	// Apply the same transient-status policy whether the fetcher returned
	// the status as an error or as a parsed response.
	var response *fetch.Response
	attempts := 0
	err := retry.DoSimple(ctx, func() error {
		attempts++
		var err error
		response, err = t.fetcher.Fetch(ctx, req)
		if err == nil && response != nil {
			statusErr := &fetch.Error{StatusCode: response.StatusCode, URL: req.URL}
			if statusErr.Retryable() {
				return statusErr
			}
		}
		return err
	}, retry.WithMaxAttempts(t.maxRetries+1), retry.WithRetryIf(fetch.IsRetryable))

	if err != nil {
		return NewToolResultError(fmt.Sprintf("failed to fetch url after %d attempts: %s", attempts, err)), nil
	}

	var sb strings.Builder
	if value := response.Metadata.Title; value != "" {
		sb.WriteString(fmt.Sprintf("# %s\n\n", value))
	}
	if value := response.Metadata.Description; value != "" {
		sb.WriteString(fmt.Sprintf("## %s\n\n", value))
	}
	sb.WriteString(response.Markdown)

	content := truncateText(sb.String(), t.maxSize)
	contentLen := len([]rune(content))

	// Build display summary
	display := fmt.Sprintf("Fetched %s", req.URL)
	if title := response.Metadata.Title; title != "" {
		display = fmt.Sprintf("Fetched %s (%s)", req.URL, title)
	}
	display = fmt.Sprintf("%s - %d chars", display, contentLen)

	return NewToolResultText(content).WithDisplay(display), nil
}

// Annotations returns metadata hints about the tool's behavior.
// WebFetch is marked as read-only, idempotent, and open-world (accesses external systems).
func (t *FetchTool) Annotations() *dive.ToolAnnotations {
	return &dive.ToolAnnotations{
		Title:           "WebFetch",
		ReadOnlyHint:    true,
		DestructiveHint: false,
		IdempotentHint:  true,
		OpenWorldHint:   true,
	}
}

// truncateText limits text to maxSize runes, appending "..." if truncated.
func truncateText(text string, maxSize int) string {
	runes := []rune(text)
	if len(runes) <= maxSize {
		return text
	}
	return string(runes[:maxSize]) + "..."
}

// isPrivateIP checks if an IP address is in a private or reserved range
func isPrivateIP(ip net.IP) bool {
	if ip == nil {
		return false
	}

	// Check for loopback (127.0.0.0/8, ::1)
	if ip.IsLoopback() {
		return true
	}

	// Check for link-local (169.254.0.0/16, fe80::/10)
	if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return true
	}

	// Check for private ranges
	if ip.IsPrivate() {
		return true
	}

	// Check for unspecified (0.0.0.0, ::)
	if ip.IsUnspecified() {
		return true
	}

	// Additional check for IPv4-mapped IPv6 addresses
	if ip4 := ip.To4(); ip4 != nil {
		// Check if it starts with 0 (0.0.0.0/8)
		if ip4[0] == 0 {
			return true
		}
	}

	return false
}

// validateFetchURL validates a URL for safe fetching, preventing SSRF attacks.
// This is a pre-flight check (scheme, hostname, and a DNS lookup); the
// connect-time enforcement that closes the DNS-rebinding window lives in
// validateConnAddress.
func validateFetchURL(rawURL string) error {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	// Only allow http and https schemes
	scheme := strings.ToLower(parsedURL.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("invalid URL scheme %q: only http and https are allowed", parsedURL.Scheme)
	}

	// Get the hostname
	hostname := parsedURL.Hostname()
	if hostname == "" {
		return fmt.Errorf("URL must include a hostname")
	}

	// Block localhost variations
	lowerHost := strings.ToLower(hostname)
	if lowerHost == "localhost" || strings.HasSuffix(lowerHost, ".localhost") {
		return fmt.Errorf("access to localhost is not allowed")
	}

	// Resolve hostname to IP addresses
	ips, err := net.LookupIP(hostname)
	if err != nil {
		// Fail closed: DNS resolution failure blocks the request
		return fmt.Errorf("DNS resolution failed for %q: %w", hostname, err)
	}

	// Check if any resolved IP is private
	for _, ip := range ips {
		if isPrivateIP(ip) {
			return fmt.Errorf("access to private/internal IP address %s is not allowed", ip.String())
		}
	}

	return nil
}
