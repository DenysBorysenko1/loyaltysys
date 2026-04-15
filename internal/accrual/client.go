package accrual

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gophermart/internal/logger"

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

func NewClient(baseURL string) *Client {
	baseURL = strings.TrimRight(baseURL, "/")
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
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
		}
	}

	if resp.StatusCode == http.StatusOK {
		if err := json.Unmarshal(body, &result.Order); err != nil {
			logger.Log.Info("accrual client decode", zap.String("order", orderNumber), zap.Error(err))
			return result, fmt.Errorf("decode accrual response: %w", err)
		}
	}

	return result, nil
}
