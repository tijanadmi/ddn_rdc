package api

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
	"github.com/tijanadmi/ddn_rdc/token"
)

func TestAuthorizeUser(t *testing.T) {
	pgiUser := &models.AuthUser{IDUser: 42, Username: "current", Roles: []models.Role{{Code: "PGI"}}}
	ddnUser := &models.AuthUser{IDUser: 42, Roles: []models.Role{{Code: "DDN"}}}
	maker, err := token.NewJWTMaker("unit-test-key-for-authorization-only")
	require.NoError(t, err)
	raw, _, err := maker.CreateToken(42, "stale", []string{"PGI"}, token.Access, time.Minute)
	require.NoError(t, err)
	cookie := &http.Cookie{Name: "access_token", Value: raw}

	for _, tc := range []struct {
		name   string
		role   string
		user   *models.AuthUser
		err    error
		status int
		lookup bool
	}{
		{"missing context", "PGI", nil, nil, 401, false},
		{"invalid central ID", "PGI", nil, nil, 401, false},
		{"absent account", "PGI", nil, sql.ErrNoRows, 401, true},
		{"inactive account", "PGI", nil, repository.ErrInactiveUser, 401, true},
		{"ambiguous account", "PGI", nil, repository.ErrAmbiguousUser, 401, true},
		{"current role", "PGI", pgiUser, nil, 204, true},
		{"missing required role", "BI", pgiUser, nil, 403, true},
		{"JWT role removed", "PGI", ddnUser, nil, 403, true},
		{"identity only", "", ddnUser, nil, 204, true},
		{"database unavailable", "PGI", nil, fmt.Errorf("private detail: %w", driver.ErrBadConn), 503, true},
		{"lookup timeout", "PGI", nil, context.DeadlineExceeded, 503, true},
		{"unexpected repository failure", "PGI", nil, errors.New("private detail"), 500, true},
		{"inconsistent repository identity", "PGI", &models.AuthUser{IDUser: 99}, nil, 500, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := &Server{store: authStore{refresh: func(id int64) (*models.AuthUser, error) {
				calls++
				require.Equal(t, int64(42), id)
				return tc.user, tc.err
			}}}
			router := gin.New()
			if tc.lookup {
				router.Use(authMiddleware(maker))
			} else if tc.name == "invalid central ID" {
				router.Use(func(ctx *gin.Context) {
					ctx.Set(authorizationPayloadKey, &token.Payload{IDUser: -1})
				})
			}
			router.GET("/operation", func(ctx *gin.Context) {
				user, ok := server.authorizeUser(ctx, tc.role)
				require.Equal(t, tc.status == http.StatusNoContent, ok)
				if ok {
					require.Same(t, tc.user, user)
					ctx.Status(http.StatusNoContent)
				} else {
					require.Nil(t, user)
				}
			}, func(ctx *gin.Context) {
				require.Equal(t, http.StatusNoContent, tc.status, "denied operation must be aborted")
			})

			rec := authRequest(t, http.MethodGet, "/operation", "", router, cookie)
			require.Equal(t, tc.status, rec.Code)
			require.NotContains(t, rec.Body.String(), "private detail")
			if tc.lookup {
				require.Equal(t, 1, calls)
			} else {
				require.Zero(t, calls)
			}
		})
	}
}
