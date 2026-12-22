package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
	"github.com/tijanadmi/ddn_rdc/token"
	"github.com/tijanadmi/ddn_rdc/util"
)

func boundPreparationRequest(t *testing.T, method, path, body string, handler http.Handler, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	return authRequest(t, method, path, body, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set(preparationIdentityHeader, "7:99:2")
		handler.ServeHTTP(w, r)
	}), cookie)
}

type boundPreparationTestStore struct {
	preparationLockTestStore
	save func(context.Context) error
	read func()
}

func (s boundPreparationTestStore) GetPiMMPreparation(context.Context, int, int, int) (models.PreparationResult, error) {
	s.read()
	return models.PreparationResult{}, nil
}

func (s boundPreparationTestStore) ListPiMMPreparationEventTypes(context.Context, int) ([]models.PreparationEventType, error) {
	s.read()
	return nil, nil
}

func (s boundPreparationTestStore) SavePiMMPreparation(ctx context.Context, _ int64, _ models.PreparationSaveBatch) (models.PreparationSaveResult, error) {
	return models.PreparationSaveResult{}, s.save(ctx)
}

func TestPreparationIdentityBinding(t *testing.T) {
	for _, route := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", "/mesecni/priprema?year=2020&month=3&tipd=1", "", 200},
		{"GET", preparationEventTypesPath + "?tipd=1", "", 200},
		{"GET", preparationLockPath + "?year=2020&month=3", "", 200},
		{"POST", preparationLockPath, lockFixtureBody, 201},
		{"PUT", preparationLockPath + "/heartbeat", lockFixtureTokenBody, 200},
		{"POST", preparationSavePath, saveTestEmpty, 200},
		{"POST", preparationLockPath + "/release", lockFixtureTokenBody, 204},
	} {
		t.Run(route.method+route.path, func(t *testing.T) {
			calls := 0
			var fault error
			store := boundPreparationTestStore{
				preparationLockTestStore: preparationLockTestStore{
					pgiAuthorizationStore: pgiAuthorizationStore{
						authStore: authStore{refresh: func(id int64) (*models.AuthUser, error) {
							user := &models.AuthUser{IDUser: id}
							if route.status != 204 {
								user.Roles = []models.Role{{Code: "PGI"}}
							}
							return user, nil
						}},
						lookup: func(id int64) (*models.PGIMonthlyAuthorization, error) {
							require.NotEqual(t, 204, route.status)
							return &models.PGIMonthlyAuthorization{IDUser: id, IDKor: 99, IDSKom: 2}, nil
						},
					},
					call: func(context.Context, string, models.PreparationLockPeriod, models.PGIMonthlyAuthorization, string) {
						calls++
					},
				},
				read: func() { calls++ },
				save: func(ctx context.Context) error {
					expected, ok := repository.ExpectedPreparationIdentity(ctx)
					require.True(t, ok)
					calls++
					if expected.IDKor != 99 || expected.IDSKom != 2 {
						return repository.ErrPreparationIdentityMismatch
					}
					return fault
				},
			}
			server, err := NewServer(util.Config{TokenSymmetricKey: "test-key-preparation-identity-binding"}, store)
			require.NoError(t, err)
			raw, _, err := server.tokenMaker.CreateToken(7, "test", nil, token.Access, time.Minute)
			require.NoError(t, err)
			cookie := &http.Cookie{Name: "access_token", Value: raw}
			request := func(values ...string) *httptest.ResponseRecorder {
				return authRequest(t, route.method, route.path, route.body, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					for _, value := range values {
						r.Header.Add(preparationIdentityHeader, value)
					}
					server.router.ServeHTTP(w, r)
				}), cookie)
			}
			for _, invalid := range [][]string{nil, {"7:99"}, {"7:0:2"}, {"07:99:2"}, {"7:99:9007199254740992"}, {"7:99:2", "7:99:2"}} {
				require.Equal(t, 400, request(invalid...).Code)
			}
			reject := func(value string) {
				rec := request(value)
				require.Equal(t, 409, rec.Code)
				require.JSONEq(t, `{"code":"preparation_identity_mismatch"}`, rec.Body.String())
			}
			reject("8:99:2")
			require.Zero(t, calls)
			if route.status != 204 {
				reject("7:100:2")
				reject("7:99:3")
			}
			if route.path == preparationSavePath {
				require.Equal(t, 2, calls, "SAVE profile comparison is delegated to the transaction")
				fault = repository.ErrPreparationIdentityMismatch
				reject("7:99:2")
				fault = nil
			} else {
				require.Zero(t, calls)
			}
			require.Equal(t, route.status, request("7:99:2").Code)
			if route.status == 204 {
				require.Equal(t, 204, request("7:99:2").Code)
				require.Equal(t, 2, calls)
			}
		})
	}
}
