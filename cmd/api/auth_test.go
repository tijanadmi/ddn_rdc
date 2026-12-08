package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
	"github.com/tijanadmi/ddn_rdc/token"
	"github.com/tijanadmi/ddn_rdc/util"
)

type authStore struct {
	repository.DatabaseRepo
	login   func(string) (*models.User, error)
	profile func(int64) (*models.User, error)
	refresh func(int64) (*models.AuthUser, error)
}

func (s authStore) GetUserByUsername(_ context.Context, username string) (*models.User, error) {
	return s.login(username)
}
func (s authStore) GetUserByID(_ context.Context, id int64) (*models.User, error) {
	return s.profile(id)
}
func (s authStore) GetAuthUserByID(_ context.Context, id int64) (*models.AuthUser, error) {
	return s.refresh(id)
}

func authRequest(t *testing.T, method, path, body string, handler http.Handler, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestAuthenticationFlow(t *testing.T) {
	maker, err := token.NewJWTMaker("unit-test-key-for-auth-handlers-only")
	require.NoError(t, err)
	user := models.User{
		AuthUser: models.AuthUser{IDUser: 42, Username: "ad.user", FullName: "Test User", Roles: []models.Role{{Code: "PGI"}}},
		PGI:      &models.PGIData{TipPrivPrip: "TEH", IdSKom: 2},
	}
	storeErr := error(nil)
	ldapErr := error(nil)
	ldapCalled := false
	server := &Server{
		config:     util.Config{AccessTokenDuration: time.Minute, RefreshTokenDuration: time.Hour, FrontendDomain: "example.test", SecureCookie: true},
		tokenMaker: maker,
		authenticateLDAP: func(_ util.LDAPConfig, username, password string) error {
			require.Equal(t, "ad.user", username)
			require.Equal(t, "test-password", password)
			ldapCalled = true
			return ldapErr
		},
		store: authStore{
			login: func(name string) (*models.User, error) {
				require.True(t, ldapCalled)
				require.NoError(t, ldapErr)
				require.Equal(t, "ad.user", name)
				return &user, storeErr
			},
			profile: func(id int64) (*models.User, error) {
				require.Equal(t, int64(42), id)
				return &user, storeErr
			},
			refresh: func(id int64) (*models.AuthUser, error) {
				require.Equal(t, int64(42), id)
				return &models.AuthUser{IDUser: id, Username: "ad.user", Roles: []models.Role{{Code: "DDN"}}}, storeErr
			},
		},
	}
	router := gin.New()
	router.POST("/login", server.loginUser)
	router.POST("/refresh", server.renewAccessToken)
	router.POST("/logout", server.logoutUser)
	router.GET("/profile", authMiddleware(maker), server.GetUserByToken)
	router.GET("/legacy", authMiddleware(maker), func(c *gin.Context) {
		p := c.MustGet(authorizationPayloadKey).(*token.Payload)
		require.Equal(t, "ad.user", p.Username)
		require.Equal(t, []string{"PGI"}, p.Role)
		require.Equal(t, int64(42), p.IDUser)
		c.Status(http.StatusNoContent)
	})
	login := func() *httptest.ResponseRecorder {
		return authRequest(t, "POST", "/login", `{"username":"ad.user","password":"test-password"}`, router, nil)
	}
	rec := login()
	require.Equal(t, http.StatusOK, rec.Code)
	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 2)
	access, refresh := cookies[0], cookies[1]
	require.Equal(t, "access_token", access.Name)
	require.Equal(t, "refresh_token", refresh.Name)
	for _, c := range cookies {
		require.True(t, c.HttpOnly)
		require.True(t, c.Secure)
		require.Equal(t, "/", c.Path)
		require.Equal(t, "example.test", c.Domain)
		require.Equal(t, http.SameSiteLaxMode, c.SameSite)
	}
	require.Equal(t, 60, access.MaxAge)
	require.Equal(t, 3600, refresh.MaxAge)

	var body struct {
		User json.RawMessage `json:"user"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	rec = authRequest(t, "GET", "/profile", "", router, access)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	require.JSONEq(t, string(body.User), rec.Body.String())
	require.JSONEq(t, `{"user_id":42,"username":"ad.user","full_name":"Test User","user_role":["PGI"],"tis_sifre":[],"pgi":{"TipPrivPrip":"TEH","TipIzvP":"","TipIzvD":"","TipIzvM":"","IdSKom":2,"TipAkc":"","IdSMrc":0,"T1":"","T2":"","T3":"","T4":"","T5":"","T6":"","T7":"","T8":"","T9":"","T10":""}}`, rec.Body.String())
	require.Equal(t, http.StatusNoContent, authRequest(t, "GET", "/legacy", "", router, access).Code)

	require.Equal(t, http.StatusUnauthorized, authRequest(t, "GET", "/profile", "", router, &http.Cookie{Name: access.Name, Value: refresh.Value}).Code)
	rec = authRequest(t, "POST", "/refresh", "", router, &http.Cookie{Name: refresh.Name, Value: access.Value})
	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.Len(t, rec.Result().Cookies(), 2)
	require.Equal(t, -1, rec.Result().Cookies()[0].MaxAge)

	rec = authRequest(t, "POST", "/refresh", "", router, refresh)
	require.Equal(t, http.StatusOK, rec.Code)
	renewed, err := maker.VerifyToken(rec.Result().Cookies()[0].Value, token.Access)
	require.NoError(t, err)
	require.Equal(t, []string{"DDN"}, renewed.Role)
	var refreshResponse struct {
		Message   string    `json:"message"`
		ExpiresAt time.Time `json:"access_token_expires_at"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &refreshResponse))
	require.Equal(t, "Tokens refreshed", refreshResponse.Message)
	require.True(t, renewed.ExpiredAt.Equal(refreshResponse.ExpiresAt))

	for _, denied := range []error{sql.ErrNoRows, repository.ErrInactiveUser, repository.ErrAmbiguousUser} {
		storeErr = denied
		require.Equal(t, http.StatusUnauthorized, login().Code)
	}
	storeErr = repository.ErrInactiveUser
	require.Equal(t, http.StatusUnauthorized, authRequest(t, "POST", "/refresh", "", router, refresh).Code)
	storeErr = errors.New("internal Oracle detail")
	for _, req := range []struct {
		method, path string
		cookie       *http.Cookie
	}{
		{"GET", "/profile", access}, {"POST", "/refresh", refresh},
	} {
		rec = authRequest(t, req.method, req.path, "", router, req.cookie)
		require.Equal(t, http.StatusServiceUnavailable, rec.Code)
		require.Empty(t, rec.Result().Cookies())
		require.NotContains(t, rec.Body.String(), "internal Oracle detail")
	}
	require.Equal(t, http.StatusServiceUnavailable, login().Code)
	ldapErr = util.ErrInvalidCredentials
	require.Equal(t, http.StatusUnauthorized, login().Code)
	ldapErr = util.ErrLDAPUnavailable
	require.Equal(t, http.StatusServiceUnavailable, login().Code)

	rec = authRequest(t, "POST", "/logout", "", router, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Len(t, rec.Result().Cookies(), 2)
	for _, c := range rec.Result().Cookies() {
		require.Equal(t, -1, c.MaxAge)
		require.True(t, c.HttpOnly)
		require.Equal(t, http.SameSiteLaxMode, c.SameSite)
	}
}
