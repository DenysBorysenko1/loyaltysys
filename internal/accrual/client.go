package accrual

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gophermart/internal/logger"

	"github.com/hashicorp/go-retryablehttp"
	"go.uber.org/zap"
)

type AccrualOrderResponse struct {
	Order   string   `json:"order"`
	Status  string   `json:"status"`
	Accrual *float64 `json:"accrual,omitempty"`
}

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type RateLimitError struct {
	RetryAfter int
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("accrual rate limit exceeded, retry after %d seconds", e.RetryAfter)
}

func NewClient(baseURL string) *Client {
	baseURL = strings.TrimRight(baseURL, "/")
	retryClient := retryablehttp.NewClient()
	retryClient.Logger = nil
	retryClient.RetryWaitMin = 200 * time.Millisecond
	retryClient.RetryWaitMax = 2 * time.Second
	retryClient.RetryMax = 3
	retryClient.CheckRetry = func(ctx context.Context, resp *http.Response, err error) (bool, error) {
		shouldRetry, checkErr := retryablehttp.DefaultRetryPolicy(ctx, resp, err)
		if resp != nil && resp.StatusCode == http.StatusTooManyRequests {
			return false, checkErr
		}
		return shouldRetry, checkErr
	}

	return &Client{
		baseURL:    baseURL,
		httpClient: retryClient.StandardClient(),
	}
}

type FetchOrderResult struct {
	HTTPStatus  int
	BodySnippet string
	Order       AccrualOrderResponse
	RetryAfter  int
}

func (c *Client) GetOrder(orderNumber string) (FetchOrderResult, error) {
	url := fmt.Sprintf("%s/api/orders/%s", c.baseURL, orderNumber)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return FetchOrderResult{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		logger.Log.Info("accrual client request", zap.String("order", orderNumber), zap.Error(err))
		return FetchOrderResult{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		logger.Log.Info("accrual client read body", zap.String("order", orderNumber), zap.Error(err))
		return FetchOrderResult{}, err
	}

	result := FetchOrderResult{
		HTTPStatus:  resp.StatusCode,
		BodySnippet: string(body),
	}

	if ra := resp.Header.Get("Retry-After"); ra != "" {
		if sec, err := strconv.Atoi(strings.TrimSpace(ra)); err == nil {
			result.RetryAfter = sec
		} else {
			logger.Log.Info("accrual client invalid Retry-After header",
				zap.String("order", orderNumber), zap.String("retry_after", ra), zap.Error(err))
		}
	}

	if result.RetryAfter <= 0 {
		result.RetryAfter = 60
	}

	if resp.StatusCode == http.StatusTooManyRequests {
		return result, &RateLimitError{RetryAfter: result.RetryAfter}
	}

	if resp.StatusCode == http.StatusOK {
		if err := json.Unmarshal(body, &result.Order); err != nil {
			logger.Log.Info("accrual client decode", zap.String("order", orderNumber), zap.Error(err))
			return result, fmt.Errorf("decode accrual response: %w", err)
		}
	}

	return result, nil
}
