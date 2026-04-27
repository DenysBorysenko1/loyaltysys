package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"gophermart/internal/authjwt"
	"gophermart/internal/config"
	appctx "gophermart/internal/context"
	"gophermart/internal/middleware"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestRequireAuthMissingToken(t *testing.T) {
	config.Load()
	config.Cfg.JWTSecret = "test-secret"

	h := middleware.RequireAuth(zap.NewNop())(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRequireAuthSuccess(t *testing.T) {
	config.Load()
	config.Cfg.JWTSecret = "test-secret"

	token, err := authjwt.BuildJWTString("uid-42")
	require.NoError(t, err)

	var got string
	h := middleware.RequireAuth(zap.NewNop())(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := appctx.UserID(r.Context())
		require.True(t, ok)
		got = id
		w.WriteHeader(http.StatusTeapot)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusTeapot, w.Code)
	assert.Equal(t, "uid-42", got)
}
