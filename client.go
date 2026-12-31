package nansen

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://api.nansen.ai"
	defaultTimeout = 30 * time.Second
	userAgent      = "nansen-go/1.0 (+https://github.com/tigusigalpa/nansen-go)"
)

type retryConfig struct {
	maxAttempts    int
	initialDelay   time.Duration
	maxDelay       time.Duration
	retryRateLimit bool
}

// Client provides access to the Nansen AI API services.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
	retry      retryConfig

	SmartMoney        *SmartMoneyService
	TokenGodMode      *TokenGodModeService
	Profiler          *ProfilerService
	Portfolio         *PortfolioService
	Historical        *HistoricalService
	Account           *AccountService
	Funds             *FundsService
	Perps             *PerpsService
	ProjectFinancials *ProjectFinancialsService
}

// New creates a Client using apiKey and applies the supplied options.
func New(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("nansen: API key is required")
	}

	c := &Client{
		apiKey:     apiKey,
		baseURL:    defaultBaseURL,
		httpClient: &http.Client{Timeout: defaultTimeout},
		timeout:    defaultTimeout,
	}

	for _, opt := range opts {
		if opt == nil {
			return nil, fmt.Errorf("nansen: option cannot be nil")
		}
		if err := opt(c); err != nil {
			return nil, err
		}
	}

	c.SmartMoney = &SmartMoneyService{client: c}
	c.TokenGodMode = &TokenGodModeService{client: c}
	c.Profiler = &ProfilerService{client: c}
	c.Portfolio = &PortfolioService{client: c}
	c.Historical = &HistoricalService{client: c}
	c.Account = &AccountService{client: c}
	c.Funds = &FundsService{client: c}
	c.Perps = &PerpsService{client: c}
	c.ProjectFinancials = &ProjectFinancialsService{client: c}

	return c, nil
}

func normalizeBaseURL(rawURL string) (string, error) {
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("nansen: base URL must be an absolute HTTP(S) URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("nansen: base URL must use HTTP or HTTPS")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("nansen: base URL cannot include a query or fragment")
	}

	return strings.TrimRight(rawURL, "/"), nil
}

func (c *Client) doRequest(ctx context.Context, method, path string, body, out interface{}) error {
	if ctx == nil {
		ctx = context.Background()
	}

	var bodyBytes []byte
	var marshalErr error
	if body != nil {
		bodyBytes, marshalErr = json.Marshal(body)
		if marshalErr != nil {
			return fmt.Errorf("nansen: failed to marshal request body: %w", marshalErr)
		}
	}

	if err := validateRequestChains(path, bodyBytes, time.Now()); err != nil {
		return err
	}

	url := c.baseURL + path

	baseCtx := ctx
	if _, ok := ctx.Deadline(); !ok && c.timeout > 0 {
		var cancel context.CancelFunc
		baseCtx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}

	for attempt := 0; attempt <= c.retry.maxAttempts; attempt++ {
		req, err := http.NewRequestWithContext(baseCtx, method, url, bytes.NewReader(bodyBytes))
		if err != nil {
			return fmt.Errorf("nansen: failed to create request: %w", err)
		}
		req.Header.Set("apiKey", c.apiKey)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", userAgent)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			if baseCtx.Err() != nil {
				return baseCtx.Err()
			}
			if attempt == c.retry.maxAttempts {
				return fmt.Errorf("nansen: request failed: %w", err)
			}
			if err := c.wait(baseCtx, attempt); err != nil {
				return err
			}
			continue
		}

		notifyResponse(ctx, method, path, attempt+1, resp)

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if out == nil {
				if _, err := io.Copy(io.Discard, resp.Body); err != nil {
					return fmt.Errorf("nansen: failed to read response body: %w", errors.Join(err, closeResponseBody(resp.Body)))
				}
				if err := closeResponseBody(resp.Body); err != nil {
					return err
				}
				return nil
			}
			if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
				return fmt.Errorf("nansen: failed to decode response: %w", errors.Join(err, closeResponseBody(resp.Body)))
			}
			if err := closeResponseBody(resp.Body); err != nil {
				return err
			}
			return nil
		}

		apiErr := newAPIError(resp)
		if err := closeResponseBody(resp.Body); err != nil {
			return errors.Join(apiErr, err)
		}

		if c.retry.retryRateLimit && resp.StatusCode == http.StatusTooManyRequests && !errors.Is(apiErr, ErrCreditLimitReached) && attempt < c.retry.maxAttempts {
			wait := parseRetryAfter(resp, c.backoff(attempt))
			if apiErr.RetryAfter != nil && *apiErr.RetryAfter > wait {
				wait = *apiErr.RetryAfter
			}
			if err := c.sleep(baseCtx, wait); err != nil {
				return err
			}
			continue
		}

		if resp.StatusCode >= 500 && attempt < c.retry.maxAttempts {
			wait := c.backoff(attempt)
			if apiErr.RetryAfter != nil && *apiErr.RetryAfter > wait {
				wait = *apiErr.RetryAfter
			}
			if err := c.sleep(baseCtx, wait); err != nil {
				return err
			}
			continue
		}

		return apiErr
	}

	return fmt.Errorf("nansen: request exceeded maximum retry attempts")
}

func closeResponseBody(body io.Closer) error {
	if err := body.Close(); err != nil {
		return fmt.Errorf("nansen: failed to close response body: %w", err)
	}
	return nil
}

func (c *Client) backoff(attempt int) time.Duration {
	delay := c.retry.initialDelay * (1 << attempt)
	if delay > c.retry.maxDelay || delay <= 0 {
		return c.retry.maxDelay
	}
	return delay
}

func (c *Client) wait(ctx context.Context, attempt int) error {
	return c.sleep(ctx, c.backoff(attempt))
}

func (c *Client) sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
