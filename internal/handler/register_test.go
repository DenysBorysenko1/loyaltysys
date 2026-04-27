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

func TestRegister(t *testing.T) {
	config.Load()

	tests := []struct {
		name       string
		method     string
		body       string
		registerFn func(login, password string) (string, error)
		wantCode   int
	}{
		{
			name:   "success",
			method: http.MethodPost,
			body:   `{"login":"u1","password":"p1"}`,
			registerFn: func(login, password string) (string, error) {
				assert.Equal(t, "u1", login)
				assert.Equal(t, "p1", password)
				return "token", nil
			},
			wantCode: http.StatusOK,
		},
		{
			name:     "bad json",
			method:   http.MethodPost,
			body:     `{`,
			wantCode: http.StatusBadRequest,
		},
		{
			name:     "empty login",
			method:   http.MethodPost,
			body:     `{"login":"","password":"p"}`,
			wantCode: http.StatusBadRequest,
		},
		{
			name:   "login taken",
			method: http.MethodPost,
			body:   `{"login":"u1","password":"p1"}`,
			registerFn: func(login, password string) (string, error) {
				return "", service.ErrLoginTaken
			},
			wantCode: http.StatusConflict,
		},
		{
			name:   "internal error",
			method: http.MethodPost,
			body:   `{"login":"u1","password":"p1"}`,
			registerFn: func(login, password string) (string, error) {
				return "", errors.New("db")
			},
			wantCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := &mocks.MockAuthService{
				RegisterFunc: tt.registerFn,
			}
			req := httptest.NewRequest(tt.method, "/api/user/register", strings.NewReader(tt.body))
			w := httptest.NewRecorder()
			handler.Register(auth, zap.NewNop())(w, req)

			res := w.Result()
			defer res.Body.Close()
			_, _ = io.ReadAll(res.Body)
			assert.Equal(t, tt.wantCode, res.StatusCode)
		})
	}
}

func TestRegisterSetsCookie(t *testing.T) {
	config.Load()

	auth := &mocks.MockAuthService{
		RegisterFunc: func(login, password string) (string, error) {
			return "jwt-token-value", nil
		},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/user/register", strings.NewReader(`{"login":"a","password":"b"}`))
	w := httptest.NewRecorder()
	handler.Register(auth, zap.NewNop())(w, req)

	res := w.Result()
	require.Equal(t, http.StatusOK, res.StatusCode)
	cookies := res.Cookies()
	require.Len(t, cookies, 1)
	assert.Equal(t, "token", cookies[0].Name)
	assert.Equal(t, "jwt-token-value", cookies[0].Value)
}
