package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"gophermart/internal/config"
	"gophermart/internal/service/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRouterRegister(t *testing.T) {
	config.Load()
	config.Cfg.JWTSecret = "test"

	auth := &mocks.MockAuthService{
		RegisterFunc: func(login, password string) (string, error) {
			return "t", nil
		},
	}
	loyalty := &mocks.MockLoyaltyService{}

	r := newRouter(auth, loyalty)
	srv := httptest.NewServer(r)
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/user/register", "application/json", nil)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestNewRouterProtectedUnauthorized(t *testing.T) {
	config.Load()

	auth := &mocks.MockAuthService{}
	loyalty := &mocks.MockLoyaltyService{}

	r := newRouter(auth, loyalty)
	srv := httptest.NewServer(r)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/user/balance")
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}
