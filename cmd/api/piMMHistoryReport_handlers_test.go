package api

import (
	"bytes"
	"context"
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

const reportParams = "year=2024&month=2&komisija=0&tipd=0"
const detailParams = "&eventTipd=3&datizv=2024-02-29T23:59:59&id1=1&obuhvat=stavka&idPiDd=9007199254740993&idIstorije=31"

func TestReportQuery(t *testing.T) {
	f := models.MonthlyHistoryFilter{Year: 2024, Month: 2}
	k := models.MonthlyHistoryKey{Datizv: "2024-02-29T23:59:59", Tipd: 3, ID1: "1"}
	cursor := reportCursor{f, k}.encode()
	var q reportRequest
	require.True(t, q.parse(reportParams+"&cursor="+cursor, false))
	require.Equal(t, k, *q.after)
	for _, s := range []string{"year=9999&month=12&komisija=0&tipd=0", "year=2024&month=2&tipd=0", reportParams + "&cursor=bad", reportParams + "&bad=1", reportParams + "&month=2", "year=2024&month=2&komisija=1&tipd=0&cursor=" + cursor, reportParams + detailParams} {
		require.False(t, new(reportRequest).parse(s, false), s)
	}
	for _, s := range []string{"eventTipd=4&datizv=2024-02-29T23:59:59&id1=1&obuhvat=stavka&idPiDd=7", "eventTipd=3&datizv=2024-03-01T00:00:00&id1=1&obuhvat=dogadjaj", "eventTipd=3&datizv=2024-02-01T00:00:00&id1=01&obuhvat=dogadjaj"} {
		require.False(t, new(reportRequest).parse(reportParams+"&idIstorije=31&"+s, true))
	}
}

type monthlyHTTPStore struct {
	pgiAuthorizationStore
	calls int
	fault error
}

func (s *monthlyHTTPStore) ListMonthlyHistoryReport(context.Context, models.MonthlyHistoryFilter, *models.MonthlyHistoryKey) (models.MonthlyHistoryPage, error) {
	s.calls++
	return models.MonthlyHistoryPage{}, s.fault
}

func (s *monthlyHTTPStore) GetMonthlyHistoryReportValues(_ context.Context, _ models.MonthlyHistoryFilter, d models.MonthlyHistoryDetail) (models.PreparationHistoryValues, error) {
	s.calls++
	return models.PreparationHistoryValues{ID: d.ID}, s.fault
}

func TestMonthlyHistoryHTTP(t *testing.T) {
	t.Setenv("TIS_MONTHLY_HISTORY_TIMING", "1")
	var logs bytes.Buffer
	old := gin.DefaultWriter
	gin.DefaultWriter = &logs
	t.Cleanup(func() { gin.DefaultWriter = old })
	allowed := true
	store := &monthlyHTTPStore{pgiAuthorizationStore: pgiAuthorizationStore{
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
	}}
	server, err := NewServer(util.Config{TokenSymmetricKey: "history-http-isolated-test-secret"}, store)
	require.NoError(t, err)
	jwt, _, err := server.tokenMaker.CreateToken(7, "test", nil, token.Access, time.Minute)
	require.NoError(t, err)
	for _, path := range []string{monthlyHistoryPath + "?" + reportParams, monthlyHistoryValuesPath + "?" + reportParams + detailParams} {
		store.calls = 0
		request := func(identity string, auth bool, status int) string {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			if auth {
				req.AddCookie(&http.Cookie{Name: "access_token", Value: jwt})
			}
			if identity != "" {
				req.Header.Set(preparationIdentityHeader, identity)
			}
			rec := httptest.NewRecorder()
			server.router.ServeHTTP(rec, req)
			require.Equal(t, status, rec.Code)
			require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			require.NotContains(t, rec.Body.String(), "private error")
			return rec.Body.String()
		}
		const identity = "7:99:2"
		request(identity, false, 401)
		allowed = false
		request(identity, true, 403)
		allowed = true
		request("", true, 400)
		request("7:99:3", true, 409)
		require.Zero(t, store.calls)
		store.fault = repository.ErrPreparationHistoryNotFound
		request(identity, true, 404)
		store.fault = context.DeadlineExceeded
		request(identity, true, 503)
		store.fault = errors.New("private error")
		request(identity, true, 500)
		store.fault = nil
		body := request(identity, true, 200)
		if path == monthlyHistoryPath+"?"+reportParams {
			require.JSONEq(t, `{"period":{"year":2024,"month":2},"tipd":0,"komisija":0,"totalGroups":0,"groupsWithHistory":0,"pageSize":20,"nextCursor":null,"dogadjaji":[]}`, body)
		} else {
			require.Contains(t, body, `"idIstorije":"31"`)
		}
		require.Equal(t, 4, store.calls)
		require.Contains(t, logs.String(), "GET "+strings.Split(path, "?")[0]+" status=200")
		require.Contains(t, logs.String(), "auth_identity_ms=")
		require.Contains(t, logs.String(), "json_ms=")
		require.Contains(t, logs.String(), "write_ms=")
		for _, secret := range []string{"?year=", "idPiDd=", "idIstorije=", identity, jwt, "private error"} {
			require.NotContains(t, logs.String(), secret)
		}
		logs.Reset()
	}
}
