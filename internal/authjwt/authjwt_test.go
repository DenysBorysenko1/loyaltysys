package authjwt_test

import (
	"testing"

	"gophermart/internal/authjwt"
	"gophermart/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWTRoundTrip(t *testing.T) {
	config.Load()
	config.Cfg.JWTSecret = "test-secret"
	config.Cfg.JWTExpiration = 3600

	token, err := authjwt.BuildJWTString("user-uid-1")
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	id, err := authjwt.ParseUserID(token)
	require.NoError(t, err)
	assert.Equal(t, "user-uid-1", id)
}

func TestParseUserIDInvalid(t *testing.T) {
	config.Load()
	config.Cfg.JWTSecret = "test-secret"

	_, err := authjwt.ParseUserID("not-a-jwt")
	assert.Error(t, err)
}
