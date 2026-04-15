package context_test

import (
	"context"
	"testing"

	appctx "gophermart/internal/context"

	"github.com/stretchr/testify/assert"
)

func TestUserID(t *testing.T) {
	ctx := context.Background()
	_, ok := appctx.UserID(ctx)
	assert.False(t, ok)

	ctx = appctx.WithUserID(ctx, "u1")
	id, ok := appctx.UserID(ctx)
	assert.True(t, ok)
	assert.Equal(t, "u1", id)
}
