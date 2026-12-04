package api

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
	"github.com/tijanadmi/ddn_rdc/token"
)

type pgiAuthorizationStore struct {
	authStore
	lookup func(int64) (*models.PGIMonthlyAuthorization, error)
}

func (s pgiAuthorizationStore) GetPGIMonthlyAuthorization(_ context.Context, id int64) (*models.PGIMonthlyAuthorization, error) {
	return s.lookup(id)
}

func TestAuthorizePGIMonthlyPreparation(t *testing.T) {
	maker, err := token.NewJWTMaker("unit-test-key-for-monthly-preparation")
	require.NoError(t, err)
	raw, _, err := maker.CreateToken(7, "test-user", []string{"PGI"}, token.Access, time.Minute)
	require.NoError(t, err)
	cookie := &http.Cookie{Name: "access_token", Value: raw}
	profile := &models.PGIMonthlyAuthorization{IDUser: 7, IDKor: 21, TISSifra: "MONTHLY", IDSKom: 42, SifraKom: "2", NazivKom: "ZAM"}

	for _, tc := range []struct {
		name       string
		role       string
		accountErr error
		profileErr error
		want       int
	}{
		{"allowed", "PGI", nil, nil, http.StatusOK},
		{"no profile", "PGI", nil, repository.ErrNoPGIMonthlyProfile, http.StatusForbidden},
		{"ambiguous", "PGI", nil, repository.ErrAmbiguousPGIMonthlyProfile, http.StatusConflict},
		{"revoked JWT role", "DDN", nil, nil, http.StatusForbidden},
		{"no current role", "", nil, nil, http.StatusForbidden},
		{"missing account", "", sql.ErrNoRows, nil, http.StatusUnauthorized},
		{"inactive account", "", repository.ErrInactiveUser, nil, http.StatusUnauthorized},
		{"database unavailable", "PGI", nil, driver.ErrBadConn, http.StatusServiceUnavailable},
		{"unexpected error", "PGI", nil, errors.New("private detail"), http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lookups := 0
			server := &Server{store: pgiAuthorizationStore{
				authStore: authStore{refresh: func(id int64) (*models.AuthUser, error) {
					require.Equal(t, int64(7), id)
					user := &models.AuthUser{IDUser: id}
					if tc.role != "" {
						user.Roles = []models.Role{{Code: tc.role}}
					}
					return user, tc.accountErr
				}},
				lookup: func(id int64) (*models.PGIMonthlyAuthorization, error) {
					lookups++
					require.Equal(t, int64(7), id)
					return profile, tc.profileErr
				},
			}}
			router := gin.New()
			router.GET("/test", authMiddleware(maker), func(ctx *gin.Context) {
				got, ok := server.authorizePGIMonthlyPreparation(ctx)
				require.Equal(t, tc.want == http.StatusOK, ok)
				if ok {
					require.Same(t, profile, got)
					ctx.Status(http.StatusOK)
				} else {
					require.Nil(t, got)
				}
			})
			rec := authRequest(t, http.MethodGet, "/test?user_id=99&id_s_kom=8&id_kor=88", "", router, cookie)
			require.Equal(t, tc.want, rec.Code)
			require.NotContains(t, rec.Body.String(), "private detail")
			if tc.role == "PGI" {
				require.Equal(t, 1, lookups)
			} else {
				require.Zero(t, lookups)
			}
		})
	}
}
