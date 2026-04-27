package config_test

import (
	"testing"

	"gophermart/internal/config"

	"github.com/stretchr/testify/assert"
)

func TestLoadSetsJWTDefaults(t *testing.T) {
	config.Load()
	assert.NotEmpty(t, config.Cfg.JWTSecret)
	assert.Greater(t, config.Cfg.JWTExpiration, 0)
}
