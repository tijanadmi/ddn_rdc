package api

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/token"
	"github.com/tijanadmi/ddn_rdc/util"
)

func TestLogoutStatus(t *testing.T) {
	const origin = "https://app.example.test"
	const key = "test-key-for-preparation-http-routes"
	server, err := NewServer(util.Config{TokenSymmetricKey: key, AllowedOrigins: origin}, nil)
	require.NoError(t, err)
	payload, err := token.NewPayload(7, "private", nil, token.Access, time.Minute)
	require.NoError(t, err)
	payload.IssuedAt = time.Now().Add(-2 * time.Hour)
	payload.ExpiredAt = time.Now().Add(-time.Hour)
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, payload).SignedString([]byte(key))
	require.NoError(t, err)
	access, _, err := server.tokenMaker.CreateToken(7, "private", nil, token.Access, time.Minute)
	require.NoError(t, err)
	refresh, _, err := server.tokenMaker.CreateToken(7, "private", nil, token.Refresh, time.Hour)
	require.NoError(t, err)
	// No store or token issuer is available to this handler.
	server.tokenMaker = nil
	for _, tc := range []struct{ name, header, status string }{
		{"absent", "", "signed_out"},
		{"unrelated", "other=access_token", "signed_out"},
		{"access", "access_token=" + access, "session_present"},
		{"refresh", "refresh_token=" + refresh, "session_present"},
		{"both", "access_token=" + access + "; refresh_token=" + refresh, "session_present"},
		{"expired", "access_token=" + expired, "session_present"},
		{"invalid", "refresh_token=invalid", "session_present"},
		{"empty", "access_token=", "session_present"},
		{"empty refresh", "refresh_token=", "session_present"},
		{"malformed", `other=x; refresh_token="broken`, "session_present"},
		{"bare name", "access_token", "session_present"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/users/logout-status", nil)
			req.Header.Set("Origin", origin)
			if tc.header != "" {
				req.Header.Add("Cookie", tc.header)
			}
			rec := httptest.NewRecorder()
			server.router.ServeHTTP(rec, req)
			require.Equal(t, 200, rec.Code)
			require.JSONEq(t, `{"status":"`+tc.status+`"}`, rec.Body.String())
			require.Empty(t, rec.Header().Values("Set-Cookie"))
			require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			require.Equal(t, origin, rec.Header().Get("Access-Control-Allow-Origin"))
			require.Equal(t, "true", rec.Header().Get("Access-Control-Allow-Credentials"))
		})
	}
	t.Run("untrusted origin", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users/logout-status", nil)
		req.Header.Set("Origin", "https://untrusted.test")
		rec := httptest.NewRecorder()
		server.router.ServeHTTP(rec, req)
		require.Equal(t, 403, rec.Code)
		require.Empty(t, rec.Header().Get("Access-Control-Allow-Origin"))
	})
}

func TestLogoutStatusCookieScope(t *testing.T) {
	server := Server{config: util.Config{FrontendDomain: "example.test", SecureCookie: true}}
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	for _, name := range []string{"access_token", "refresh_token"} {
		server.setAuthCookie(ctx, name, "test", 300)
	}
	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 2)
	for _, c := range cookies {
		require.Equal(t, "example.test", c.Domain)
		require.Equal(t, "/", c.Path)
		require.Equal(t, http.SameSiteLaxMode, c.SameSite)
		require.True(t, c.Secure && c.HttpOnly)
	}
	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	login, err := url.Parse("https://api.example.test/users/login")
	require.NoError(t, err)
	jar.SetCookies(login, cookies)
	req := httptest.NewRequest(http.MethodGet, "https://api.example.test/users/logout-status", nil)
	for _, c := range jar.Cookies(req.URL) {
		req.AddCookie(c)
	}
	for _, name := range []string{"access_token", "refresh_token"} {
		_, err := req.Cookie(name)
		require.NoError(t, err)
	}
}
