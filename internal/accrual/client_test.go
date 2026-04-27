package accrual_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"gophermart/internal/accrual"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientGetOrderProcessed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/orders/123", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(`{"order":"123","status":"PROCESSED","accrual":500}`)); err != nil {
			t.Fatal(err)
		}
	}))
	defer srv.Close()

	c := accrual.NewClient(srv.URL)
	res, err := c.GetOrder("123")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.HTTPStatus)
	assert.Equal(t, "PROCESSED", res.Order.Status)
	require.NotNil(t, res.Order.Accrual)
	assert.Equal(t, 500.0, *res.Order.Accrual)
}

func TestClientGetOrder204(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := accrual.NewClient(srv.URL)
	res, err := c.GetOrder("999")
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, res.HTTPStatus)
}

func TestClientRetryAfter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
		if _, err := w.Write([]byte("No more than N requests per minute allowed")); err != nil {
			t.Fatal(err)
		}
	}))
	defer srv.Close()

	c := accrual.NewClient(srv.URL)
	res, err := c.GetOrder("1")
	require.Error(t, err)
	var rateLimitErr *accrual.RateLimitError
	require.True(t, errors.As(err, &rateLimitErr))
	assert.Equal(t, http.StatusTooManyRequests, res.HTTPStatus)
	assert.Equal(t, 60, res.RetryAfter)
	assert.Equal(t, 60, rateLimitErr.RetryAfter)
}
