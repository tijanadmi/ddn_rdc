package api

import (
	"context"
	"database/sql/driver"
	"errors"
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

type pdfReportTestStore struct {
	repository.DatabaseRepo
	calls  int
	err    error
	report *models.Report
}

func (s *pdfReportTestStore) GetPiMMReportByParams(_ context.Context, _ models.ListPiMMByParam) (*models.Report, error) {
	s.calls++
	return s.report, s.err
}

func TestPiMMReportPDFProtection(t *testing.T) {
	const path = "/reports/pi-mm/pdf"
	const query = "?start_date=01.03.2020&end_date=31.03.2020&tipd=1&komisija=0"
	for _, tt := range []struct {
		name   string
		cookie string
		query  string
		err    error
		status int
		calls  int
	}{
		{"anonymous", "", query, nil, 401, 0},
		{"invalid cookie", "invalid", query, nil, 401, 0},
		{"expired access", "expired", query, nil, 401, 0},
		{"refresh token", "refresh", query, nil, 401, 0},
		{"missing parameters", "access", "", nil, 400, 0},
		{"bad date", "access", "?start_date=31.02.2020&end_date=31.03.2020&tipd=1&komisija=0", nil, 400, 0},
		{"unsupported point", "access", "?start_date=01.03.2020&end_date=31.03.2020&tipd=5&komisija=0", nil, 400, 0},
		{"unsupported commission", "access", "?start_date=01.03.2020&end_date=31.03.2020&tipd=1&komisija=9", nil, 400, 0},
		{"same reading access without edit role", "access", query, errors.New("private Oracle detail"), 500, 1},
		{"database unavailable", "access", query, driver.ErrBadConn, 503, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store := &pdfReportTestStore{err: tt.err}
			server, err := NewServer(util.Config{TokenSymmetricKey: "test-key-for-pdf-route-authorization"}, store)
			require.NoError(t, err)
			request := httptest.NewRequest(http.MethodGet, path+tt.query, nil)
			raw := tt.cookie
			switch tt.cookie {
			case "access", "expired", "refresh":
				kind, duration := token.Access, time.Minute
				if tt.cookie == "expired" {
					duration = 100 * time.Millisecond
				}
				if tt.cookie == "refresh" {
					kind = token.Refresh
				}
				raw, _, err = server.tokenMaker.CreateToken(7, "test", nil, kind, duration)
				require.NoError(t, err)
				if tt.cookie == "expired" {
					time.Sleep(150 * time.Millisecond)
				}
			}
			if raw != "" {
				request.AddCookie(&http.Cookie{Name: "access_token", Value: raw})
			}
			response := httptest.NewRecorder()
			server.router.ServeHTTP(response, request)
			require.Equal(t, tt.status, response.Code)
			require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
			require.Equal(t, tt.calls, store.calls)
			require.NotContains(t, response.Body.String(), "private Oracle detail")
		})
	}
}

func TestPiMMReportPDFSuccess(t *testing.T) {
	t.Chdir("../..")
	store := &pdfReportTestStore{report: &models.Report{
		StartDate: "01.03.2020", EndDate: "31.03.2020",
	}}
	server, err := NewServer(util.Config{TokenSymmetricKey: "test-key-for-pdf-route-authorization"}, store)
	require.NoError(t, err)
	raw, _, err := server.tokenMaker.CreateToken(7, "test", nil, token.Access, time.Minute)
	require.NoError(t, err)
	request := httptest.NewRequest(http.MethodGet, "/reports/pi-mm/pdf?start_date=01.03.2020&end_date=31.03.2020&tipd=1&komisija=0", nil)
	request.AddCookie(&http.Cookie{Name: "access_token", Value: raw})
	response := httptest.NewRecorder()
	server.router.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
	require.Equal(t, "application/pdf", response.Header().Get("Content-Type"))
	require.Contains(t, response.Header().Get("Content-Disposition"), "inline")
	require.True(t, len(response.Body.Bytes()) > 4 && string(response.Body.Bytes()[:4]) == "%PDF")
	require.Equal(t, 1, store.calls)
}
