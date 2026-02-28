package password

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBCryptHasher_Hash(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"success", "secret123", false},
		{"empty", "", true},
		{"unicode", "пароль", false},
		{"too_long", strings.Repeat("a", 73), true},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := NewBCryptHasher(0, "")
			got, err := h.Hash(tt.password)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, got)
				return
			}
			assert.NoError(t, err)
			assert.NotEmpty(t, got)
			assert.NotEqual(t, tt.password, got)
		})
	}
}

func TestBCryptHasher_Check(t *testing.T) {
	t.Parallel()

	h := NewBCryptHasher(0, "")
	hash, err := h.Hash("secret")
	assert.NoError(t, err)

	tests := []struct {
		name     string
		hash     string
		password string
		wantOk   bool
		wantErr  bool
	}{
		{"match", hash, "secret", true, false},
		{"mismatch", hash, "wrong", false, false},
		{"empty_hash", "", "secret", false, true},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ok, err := h.Check(tt.hash, tt.password)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.wantOk, ok)
		})
	}
}

func TestBCryptHasher_pepper(t *testing.T) {
	t.Parallel()

	h := NewBCryptHasher(0, "pepper")
	hash, err := h.Hash("secret")
	assert.NoError(t, err)

	ok, err := h.Check(hash, "secret")
	assert.NoError(t, err)
	assert.True(t, ok)

	hNoPepper := NewBCryptHasher(0, "")
	ok2, _ := hNoPepper.Check(hash, "secret")
	assert.False(t, ok2, "hash was created with pepper, so hasher without pepper should not match")
}
