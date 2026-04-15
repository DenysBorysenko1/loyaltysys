package logger_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"gophermart/internal/logger"

	"github.com/stretchr/testify/assert"
)

func TestWithLogging(t *testing.T) {
	_ = logger.Initialize("error")

	h := logger.WithLogging(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}
