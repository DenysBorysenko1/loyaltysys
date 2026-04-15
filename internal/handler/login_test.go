package handler_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gophermart/internal/config"
	"gophermart/internal/handler"
	"gophermart/internal/service"
	"gophermart/internal/service/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestLogin(t *testing.T) {
	config.Load()

	tests := []struct {
		name    string
		method  string
		body    string
		loginFn func(login, password string) (string, error)
		want    int
	}{
		{
			name:   "success",
			method: http.MethodPost,
			body:   `{"login":"u1","password":"p1"}`,
			loginFn: func(login, password string) (string, error) {
				return "tok", nil
			},
			want: http.StatusOK,
		},
		{
			name:   "unauthorized",
			method: http.MethodPost,
			body:   `{"login":"u1","password":"p1"}`,
			loginFn: func(login, password string) (string, error) {
				return "", service.ErrInvalidCredentials
			},
			want: http.StatusUnauthorized,
		},
		{
			name:   "internal",
			method: http.MethodPost,
			body:   `{"login":"u1","password":"p1"}`,
			loginFn: func(login, password string) (string, error) {
				return "", errors.New("db")
			},
			want: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &mocks.MockAuthService{LoginFunc: tt.loginFn}
			req := httptest.NewRequest(tt.method, "/api/user/login", strings.NewReader(tt.body))
			w := httptest.NewRecorder()
			handler.Login(auth, zap.NewNop())(w, req)

			res := w.Result()
			defer res.Body.Close()
			_, _ = io.ReadAll(res.Body)
			assert.Equal(t, tt.want, res.StatusCode)
		})
	}
}

func TestLoginSetsCookie(t *testing.T) {
	config.Load()

	auth := &mocks.MockAuthService{
		LoginFunc: func(login, password string) (string, error) {
			return "jwt-token-value", nil
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/user/login", strings.NewReader(`{"login":"a","password":"b"}`))
	w := httptest.NewRecorder()
	handler.Login(auth, zap.NewNop())(w, req)

	res := w.Result()
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Len(t, res.Cookies(), 1)
	assert.Equal(t, "jwt-token-value", res.Cookies()[0].Value)
}
