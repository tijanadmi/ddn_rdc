package token

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPasetoMaker(t *testing.T) {
	maker, err := NewPasetoMaker("12345678901234567890123456789012")
	require.NoError(t, err)
	raw, issued, err := maker.CreateToken(42, "ad.user", []string{"PGI"}, Access, time.Minute)
	require.NoError(t, err)
	got, err := maker.VerifyToken(raw, Access)
	require.NoError(t, err)
	require.Equal(t, issued.ID, got.ID)
	require.Equal(t, issued.IDUser, got.IDUser)
	require.Equal(t, issued.Username, got.Username)
	require.Equal(t, issued.Role, got.Role)
	_, err = maker.VerifyToken(raw, Refresh)
	require.ErrorIs(t, err, ErrInvalidToken)
}
