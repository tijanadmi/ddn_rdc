package api

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
	"github.com/tijanadmi/ddn_rdc/token"
	"github.com/tijanadmi/ddn_rdc/util"
)

func TestPreparationIdentity(t *testing.T) {
	const maxID int64 = 1<<53 - 1
	for _, tc := range []struct {
		name      string
		user, kor int64
		err       error
		status    int
	}{
		{"unique", 7, 99, nil, 200},
		{"same commission new profile", 7, 101, nil, 200},
		{"new user", 8, 101, nil, 200},
		{"missing", 7, 0, repository.ErrNoPGIMonthlyProfile, 403},
		{"ambiguous", 7, 0, repository.ErrAmbiguousPGIMonthlyProfile, 409},
		{"no token", 0, 0, nil, 401},
		{"unavailable", 7, 0, driver.ErrBadConn, 503},
		{"internal", 7, 0, errors.New("private"), 500},
		{"max safe user", maxID, 99, nil, 200},
		{"unsafe user", maxID + 1, 99, nil, 500},
		{"unsafe profile", 7, maxID + 1, nil, 500},
		{"zero profile", 7, 0, nil, 500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			store := pgiAuthorizationStore{
				authStore: authStore{refresh: func(id int64) (*models.AuthUser, error) {
					require.Equal(t, tc.user, id)
					return &models.AuthUser{IDUser: id, Roles: []models.Role{{Code: "PGI"}}}, nil
				}},
				lookup: func(id int64) (*models.PGIMonthlyAuthorization, error) {
					calls++
					require.Equal(t, tc.user, id)
					if tc.err != nil {
						return nil, tc.err
					}
					return &models.PGIMonthlyAuthorization{IDUser: id, IDKor: int(tc.kor), IDSKom: 42, SifraKom: "2", NazivKom: "ZAM"}, nil
				},
			}
			server, err := NewServer(util.Config{TokenSymmetricKey: "test-key-for-preparation-http-routes"}, store)
			require.NoError(t, err)
			var cookie *http.Cookie
			if tc.user != 0 {
				raw, _, err := server.tokenMaker.CreateToken(tc.user, "test", nil, token.Access, time.Minute)
				require.NoError(t, err)
				cookie = &http.Cookie{Name: "access_token", Value: raw}
			}
			rec := authRequest(t, http.MethodGet, "/mesecni/priprema/komisije", "", server.router, cookie)
			require.Equal(t, tc.status, rec.Code)
			require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			if tc.user == 0 {
				require.Zero(t, calls)
			} else {
				require.Equal(t, 1, calls)
			}
			if tc.status != 200 {
				require.NotContains(t, rec.Body.String(), "aktivniProfil")
				require.NotContains(t, rec.Body.String(), "private")
				require.Contains(t, rec.Body.String(), `"error"`)
				return
			}
			require.JSONEq(t, fmt.Sprintf(`{"aktivnaKomisija":{"id":42,"sifra":"2","naziv":"ZAM"},"podrzaneTacke":[1,2,3,4],"identityBindingVersion":1,"aktivniProfil":{"idUser":%d,"idKor":%d}}`, tc.user, tc.kor), rec.Body.String())
		})
	}
}
