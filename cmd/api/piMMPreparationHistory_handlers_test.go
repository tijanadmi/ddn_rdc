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

type historyHTTPStore struct {
	pgiAuthorizationStore
	read func(models.PreparationHistoryTarget, string, *models.PreparationHistoryCursor) error
}

func (s historyHTTPStore) ListPreparationHistory(_ context.Context, target models.PreparationHistoryTarget, cursor *models.PreparationHistoryCursor) (models.PreparationHistoryPage, error) {
	return models.PreparationHistoryPage{}, s.read(target, "", cursor)
}

func (s historyHTTPStore) GetPreparationHistoryValues(_ context.Context, target models.PreparationHistoryTarget, id string) (models.PreparationHistoryValues, error) {
	space := " "
	return models.PreparationHistoryValues{ID: id, Before: models.PreparationHistoryValue{State: "null"},
		After: models.PreparationHistoryValue{State: "content", Value: &space}}, s.read(target, id, nil)
}

func TestPreparationHistoryHTTP(t *testing.T) {
	const id = "9999999999999999999"
	const params = "?datizv=2020-02-29T12%3A34%3A56&tipd=3&id1=9999999999999999998"
	cursor := models.PreparationHistoryCursor{Time: "2026-12-23T13:02:03.123456Z", OperationID: "test-op"}
	for _, tc := range []struct{ detail, item bool }{
		{false, false}, {true, false}, {false, true}, {true, true},
	} {
		detail := tc.detail
		target := models.PreparationHistoryTarget{Key: models.PreparationEventKey{Datizv: "2020-02-29T12:34:56", Tipd: 3, ID1: "9999999999999999998"}}
		query := params + "&obuhvat=dogadjaj"
		if tc.item {
			target.ItemID = id
			query = params + "&obuhvat=stavka&idPiDd=" + id
		}
		path := preparationHistoryPath + query
		if detail {
			path = preparationHistoryValuesPath + query + "&idIstorije=" + id
		}
		t.Run(path, func(t *testing.T) {
			calls := 0
			allowed := true
			var fault error
			store := historyHTTPStore{pgiAuthorizationStore: pgiAuthorizationStore{
				authStore: authStore{refresh: func(id int64) (*models.AuthUser, error) {
					user := &models.AuthUser{IDUser: id}
					if allowed {
						user.Roles = []models.Role{{Code: "PGI"}}
					}
					return user, nil
				}},
				lookup: func(id int64) (*models.PGIMonthlyAuthorization, error) {
					return &models.PGIMonthlyAuthorization{IDUser: id, IDKor: 99, IDSKom: 2}, nil
				},
			}, read: func(got models.PreparationHistoryTarget, historyID string, c *models.PreparationHistoryCursor) error {
				calls++
				require.Equal(t, target, got)
				if detail {
					require.Equal(t, id, historyID)
					require.Nil(t, c)
				} else {
					require.Empty(t, historyID)
					require.Equal(t, &cursor, c)
				}
				return fault
			}}
			server, err := NewServer(util.Config{TokenSymmetricKey: "history-http-isolated-test-secret"}, store)
			require.NoError(t, err)
			jwt, _, err := server.tokenMaker.CreateToken(7, "test", nil, token.Access, time.Minute)
			require.NoError(t, err)
			request := func(url, expected string, auth bool) *httptest.ResponseRecorder {
				req := httptest.NewRequest(http.MethodGet, url, nil)
				if auth {
					req.AddCookie(&http.Cookie{Name: "access_token", Value: jwt})
				}
				if expected != "" {
					req.Header.Set(preparationIdentityHeader, expected)
				}
				rec := httptest.NewRecorder()
				server.router.ServeHTTP(rec, req)
				require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
				return rec
			}
			require.Equal(t, 401, request(path, "7:99:2", false).Code)
			allowed = false
			require.Equal(t, 403, request(path, "7:99:2", true).Code)
			allowed = true
			require.Equal(t, 400, request(path, "", true).Code)
			for _, expected := range []string{"8:99:2", "7:98:2", "7:99:3"} {
				rec := request(path, expected, true)
				require.Equal(t, 409, rec.Code)
				require.JSONEq(t, `{"code":"preparation_identity_mismatch"}`, rec.Body.String())
			}
			require.Equal(t, 400, request(path+"&id1=3", "7:99:2", true).Code)
			if !detail {
				other := target
				other.Key.ID1 = "1"
				require.Equal(t, 400, request(path+"&cursor="+encodePreparationHistoryCursor(other, cursor), "7:99:2", true).Code)
				path += "&cursor=" + encodePreparationHistoryCursor(target, cursor)
			}
			require.Zero(t, calls)
			fault = repository.ErrPreparationHistoryNotFound
			rec := request(path, "7:99:2", true)
			require.Equal(t, 404, rec.Code)
			require.JSONEq(t, `{"code":"history_not_found"}`, rec.Body.String())
			fault = nil
			rec = request(path, "7:99:2", true)
			require.Equal(t, 200, rec.Code)
			if detail {
				require.JSONEq(t, `{"idIstorije":"9999999999999999999","prethodno":{"stanje":"null","vrednost":null},"novo":{"stanje":"content","vrednost":" "}}`, rec.Body.String())
			} else {
				require.JSONEq(t, `{"operacije":[],"sledeciKursor":null}`, rec.Body.String())
			}
		})
	}
}
