package api

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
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
	calls     int
	err       error
	report    *models.Report
	userErr   error
	noPGIRole bool
}

func (s *pdfReportTestStore) GetAuthUserByID(_ context.Context, id int64) (*models.AuthUser, error) {
	if s.userErr != nil {
		return nil, s.userErr
	}
	roles := []models.Role{{Code: "PGI"}}
	if s.noPGIRole {
		roles = []models.Role{{Code: "DDN"}}
	}
	return &models.AuthUser{IDUser: id, Roles: roles}, nil
}

func (s *pdfReportTestStore) GetPiMMByParams(context.Context, models.ListPiMMParams) ([]*models.PiMM, int, error) {
	s.calls++
	return nil, 0, s.err
}
func (s *pdfReportTestStore) GetPiMMByParamsByPage(context.Context, models.ListPiMMParamsByPage) ([]*models.PiMM, int, error) {
	s.calls++
	return nil, 0, s.err
}
func (s *pdfReportTestStore) GetPiMMT4ByParams(context.Context, models.ListPiMMT4Params) ([]*models.PiMMT4, int, error) {
	s.calls++
	return nil, 0, s.err
}
func (s *pdfReportTestStore) GetPiMMT4ByParamsByPage(context.Context, models.ListPiMMT4ParamsByPage) ([]*models.PiMMT4, int, error) {
	s.calls++
	return nil, 0, s.err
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
		{"PGI access without preparation profile", "access", query, errors.New("private Oracle detail"), 500, 1},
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
	for commission := 0; commission <= 8; commission++ {
		request := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/reports/pi-mm/pdf?start_date=01.03.2020&end_date=31.03.2020&tipd=1&komisija=%d", commission), nil)
		request.AddCookie(&http.Cookie{Name: "access_token", Value: raw})
		if commission != 0 {
			request.Header.Set(reportIdentityHeader, "7")
		}
		response := httptest.NewRecorder()
		server.router.ServeHTTP(response, request)
		require.Equal(t, http.StatusOK, response.Code)
		require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
		require.Equal(t, "application/pdf", response.Header().Get("Content-Type"))
		require.Contains(t, response.Header().Get("Content-Disposition"), "inline")
		require.True(t, len(response.Body.Bytes()) > 4 && string(response.Body.Bytes()[:4]) == "%PDF")
		if commission != 0 {
			require.Equal(t, "7", response.Header().Get(reportIdentityHeader))
		}
	}
	require.Equal(t, 9, store.calls)
}

func TestPGIMonthlyReportAuthorization(t *testing.T) {
	const dates = "?start_date=01.03.2020&end_date=31.03.2020"
	routes := []string{
		"/mesecni" + dates + "&tipd=1&fup=all",
		"/mesecnip" + dates + "&tipd=1&fup=all&page_id=1&page_size=10",
		"/mesecnit4" + dates,
		"/mesecnit4p" + dates + "&page_id=1&page_size=10",
		"/reports/pi-mm/pdf" + dates + "&tipd=1&komisija=8",
	}
	for _, route := range routes {
		for _, tc := range []struct {
			name     string
			userID   int64
			expected []string
			noRole   bool
			userErr  error
			want     int
			calls    int
		}{
			{"anonymous", 0, nil, false, nil, 401, 0},
			{"revoked role despite JWT PGI", 7, nil, true, nil, 403, 0},
			{"inactive user", 7, nil, false, repository.ErrInactiveUser, 401, 0},
			{"central unavailable", 7, nil, false, driver.ErrBadConn, 503, 0},
			{"ABA mismatched verified user", 8, []string{"7"}, false, nil, 409, 0},
			{"duplicate binding", 7, []string{"7", "7"}, false, nil, 409, 0},
			{"empty binding", 7, []string{""}, false, nil, 409, 0},
			{"PGI read rights", 7, []string{"7"}, false, nil, 500, 1},
		} {
			t.Run(route+"/"+tc.name, func(t *testing.T) {
				store := &pdfReportTestStore{err: errors.New("synthetic failure"), userErr: tc.userErr, noPGIRole: tc.noRole}
				server, err := NewServer(util.Config{TokenSymmetricKey: "test-key-for-pdf-route-authorization"}, store)
				require.NoError(t, err)
				req := httptest.NewRequest(http.MethodGet, route, nil)
				if tc.userID != 0 {
					raw, _, err := server.tokenMaker.CreateToken(tc.userID, "test", []string{"PGI"}, token.Access, time.Minute)
					require.NoError(t, err)
					req.AddCookie(&http.Cookie{Name: "access_token", Value: raw})
				}
				for _, value := range tc.expected {
					req.Header.Add(reportIdentityHeader, value)
				}
				res := httptest.NewRecorder()
				server.router.ServeHTTP(res, req)
				require.Equal(t, tc.want, res.Code)
				require.Equal(t, "no-store", res.Header().Get("Cache-Control"))
				require.Equal(t, tc.calls, store.calls)
			})
		}
	}
}

func TestPGIMonthlyReportReadAndCORS(t *testing.T) {
	store := &pdfReportTestStore{}
	server, err := NewServer(util.Config{TokenSymmetricKey: "test-key-for-pdf-route-authorization", AllowedOrigins: "http://localhost:5102"}, store)
	require.NoError(t, err)
	raw, _, err := server.tokenMaker.CreateToken(7, "test", []string{"PGI"}, token.Access, time.Minute)
	require.NoError(t, err)
	const dates = "?start_date=01.03.2020&end_date=31.03.2020"
	for _, path := range []string{
		"/mesecni" + dates + "&tipd=1&fup=all",
		"/mesecnip" + dates + "&tipd=2&fup=all&page_id=1&page_size=10",
		"/mesecnit4" + dates,
		"/mesecnit4p" + dates + "&page_id=1&page_size=10",
	} {
		res := authRequest(t, http.MethodGet, path, "", server.router, &http.Cookie{Name: "access_token", Value: raw})
		require.Equal(t, 200, res.Code)
		require.Equal(t, "no-store", res.Header().Get("Cache-Control"))
	}
	require.Equal(t, 4, store.calls)

	req := httptest.NewRequest(http.MethodOptions, "/reports/pi-mm/pdf", nil)
	req.Header.Set("Origin", "http://localhost:5102")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", reportIdentityHeader)
	res := httptest.NewRecorder()
	server.router.ServeHTTP(res, req)
	require.Equal(t, 204, res.Code)
	require.Contains(t, strings.ToLower(res.Header().Get("Access-Control-Allow-Headers")), strings.ToLower(reportIdentityHeader))
	require.Equal(t, "true", res.Header().Get("Access-Control-Allow-Credentials"))
	require.Equal(t, 4, store.calls)
}
