package jwt

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTokenServiceImpl_Generate_ParseAccessToken(t *testing.T) {
	t.Parallel()

	svc := NewTokenService("test-secret", 900)

	t.Run("success_roundtrip", func(t *testing.T) {
		t.Parallel()
		token, exp, err := svc.Generate(1, "admin")
		assert.NoError(t, err)
		assert.NotEmpty(t, token)
		assert.Equal(t, int64(900), exp)

		claims, err := svc.ParseAccessToken(token)
		assert.NoError(t, err)
		assert.NotNil(t, claims)
		assert.Equal(t, int64(1), claims.UserID)
		assert.Equal(t, "admin", claims.Role)
	})

	t.Run("invalid_token", func(t *testing.T) {
		t.Parallel()
		claims, err := svc.ParseAccessToken("invalid.jwt.token")
		assert.Error(t, err)
		assert.Nil(t, claims)
	})

	t.Run("wrong_secret", func(t *testing.T) {
		t.Parallel()
		svc1 := NewTokenService("secret1", 900)
		svc2 := NewTokenService("secret2", 900)
		token, _, err := svc1.Generate(1, "admin")
		assert.NoError(t, err)
		_, err = svc2.ParseAccessToken(token)
		assert.Error(t, err)
	})
}

func TestClaims_RegisteredClaims(t *testing.T) {
	t.Parallel()

	svc := NewTokenService("secret", 60)
	token, _, err := svc.Generate(2, "viewer")
	assert.NoError(t, err)
	claims, err := svc.ParseAccessToken(token)
	assert.NoError(t, err)
	assert.NotNil(t, claims.ExpiresAt)
	assert.True(t, claims.ExpiresAt.Time.After(time.Now()))
}
