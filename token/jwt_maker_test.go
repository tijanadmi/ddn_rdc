package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/stretchr/testify/require"
)

const testKey = "test-key-for-unit-testing-only-12345"

func TestJWTMaker(t *testing.T) {
	maker, err := NewJWTMaker(testKey)
	require.NoError(t, err)
	access, a, err := maker.CreateToken(42, "ad.user", []string{"PGI"}, Access, time.Minute)
	require.NoError(t, err)
	refresh, r, err := maker.CreateToken(42, "ad.user", nil, Refresh, time.Hour)
	require.NoError(t, err)
	require.NotEqual(t, a.ID, r.ID)

	got, err := maker.VerifyToken(access, Access)
	require.NoError(t, err)
	require.Equal(t, int64(42), got.IDUser)
	require.Equal(t, "ad.user", got.Username)
	require.Equal(t, []string{"PGI"}, got.Role)
	require.True(t, a.IssuedAt.Equal(got.IssuedAt))
	require.Equal(t, time.Minute, got.ExpiredAt.Sub(got.IssuedAt))
	got, err = maker.VerifyToken(refresh, Refresh)
	require.NoError(t, err)
	require.Equal(t, []string{}, got.Role)
	_, err = maker.VerifyToken(access, Refresh)
	require.ErrorIs(t, err, ErrInvalidToken)
	_, err = maker.VerifyToken(refresh, Access)
	require.ErrorIs(t, err, ErrInvalidToken)
}

func TestJWTRejectsInvalidClaims(t *testing.T) {
	maker, err := NewJWTMaker(testKey)
	require.NoError(t, err)
	now := time.Now().UTC()
	cases := []struct {
		name   string
		change func(jwt.MapClaims)
		want   error
	}{
		{"legacy", func(c jwt.MapClaims) { delete(c, "user_id"); delete(c, "token_type") }, ErrInvalidToken},
		{"missing user", func(c jwt.MapClaims) { delete(c, "user_id") }, ErrInvalidToken},
		{"zero user", func(c jwt.MapClaims) { c["user_id"] = 0 }, ErrInvalidToken},
		{"noninteger user", func(c jwt.MapClaims) { c["user_id"] = 1.5 }, ErrInvalidToken},
		{"unknown type", func(c jwt.MapClaims) { c["token_type"] = "unknown" }, ErrInvalidToken},
		{"missing type", func(c jwt.MapClaims) { delete(c, "token_type") }, ErrInvalidToken},
		{"missing roles", func(c jwt.MapClaims) { delete(c, "role") }, ErrInvalidToken},
		{"missing username", func(c jwt.MapClaims) { delete(c, "username") }, ErrInvalidToken},
		{"missing id", func(c jwt.MapClaims) { delete(c, "id") }, ErrInvalidToken},
		{"missing issued", func(c jwt.MapClaims) { delete(c, "issued_at") }, ErrInvalidToken},
		{"missing expiry", func(c jwt.MapClaims) { delete(c, "expired_at") }, ErrInvalidToken},
		{"future issue", func(c jwt.MapClaims) { c["issued_at"] = now.Add(time.Minute / 2) }, ErrInvalidToken},
		{"same issue and expiry", func(c jwt.MapClaims) { c["expired_at"] = now }, ErrInvalidToken},
		{"expired", func(c jwt.MapClaims) { c["issued_at"] = now.Add(-time.Hour); c["expired_at"] = now.Add(-time.Minute) }, ErrExpiredToken},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			claims := jwt.MapClaims{
				"id": "4316de00-2220-45f2-ade1-bc55c05335d7", "user_id": 42,
				"username": "ad.user", "role": []string{}, "token_type": "access",
				"issued_at": now, "expired_at": now.Add(time.Minute),
			}
			tc.change(claims)
			raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testKey))
			require.NoError(t, err)
			_, err = maker.VerifyToken(raw, Access)
			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestJWTRejectsUnexpectedAlgorithmOrSignature(t *testing.T) {
	maker, err := NewJWTMaker(testKey)
	require.NoError(t, err)
	payload, err := NewPayload(42, "ad.user", nil, Access, time.Minute)
	require.NoError(t, err)
	for _, tc := range []struct {
		method jwt.SigningMethod
		key    any
	}{
		{jwt.SigningMethodHS384, []byte(testKey)},
		{jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType},
		{jwt.SigningMethodHS256, []byte("different-key-for-unit-test-only")},
	} {
		raw, err := jwt.NewWithClaims(tc.method, payload).SignedString(tc.key)
		require.NoError(t, err)
		_, err = maker.VerifyToken(raw, Access)
		require.ErrorIs(t, err, ErrInvalidToken)
	}
}
