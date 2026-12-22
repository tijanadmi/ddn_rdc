package api

import (
	"bytes"
	"context"
	"database/sql/driver"
	"errors"
	"io"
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

const saveTestEmpty = `{"year":2020,"month":3,"tipd":1,"lockToken":"` + lockFixtureToken + `","dogadjaji":[]}`
const saveTestEvent = `{"kljuc":{"datizv":"2020-03-02T12:34:56","id_s_tipd":1,"id1":"9999999999999999998"},"izmene":[{"polje":"izborKomisije","original":" ","novo":"1"},{"polje":"tekst","original":"","novo":"  \u0409\uD83C\uDF3F\uFFFD  "}],"stavke":[{"id_pi_dd":"9999999999999999999","izmene":[{"polje":"vrstaDogadjaja","original":null,"novo":"51"}]}]}`

func saveTestBatch(event string) string {
	return strings.Replace(saveTestEmpty, "[]", "["+event+"]", 1)
}

type saveHTTPTestStore struct {
	pgiAuthorizationStore
	save func(context.Context, int64, models.PreparationSaveBatch) (models.PreparationSaveResult, error)
	lov  func(context.Context, int) ([]models.PreparationEventType, error)
}

func (s saveHTTPTestStore) SavePiMMPreparation(ctx context.Context, id int64, batch models.PreparationSaveBatch) (models.PreparationSaveResult, error) {
	return s.save(ctx, id, batch)
}

func (s saveHTTPTestStore) ListPiMMPreparationEventTypes(ctx context.Context, point int) ([]models.PreparationEventType, error) {
	return s.lov(ctx, point)
}

func saveHTTPTestServer(t *testing.T, store saveHTTPTestStore) (*Server, *http.Cookie) {
	t.Helper()
	server, err := NewServer(util.Config{TokenSymmetricKey: "preparation-save-http-tests-only-key"}, store)
	require.NoError(t, err)
	raw, _, err := server.tokenMaker.CreateToken(7, "test", nil, token.Access, time.Minute)
	require.NoError(t, err)
	return server, &http.Cookie{Name: "access_token", Value: raw}
}

func TestPreparationSaveHTTPRoutes(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	operation := "test-operation"
	calls := 0
	store := saveHTTPTestStore{save: func(actual context.Context, id int64, batch models.PreparationSaveBatch) (models.PreparationSaveResult, error) {
		calls++
		require.Equal(t, ctx.Done(), actual.Done())
		expected, bound := repository.ExpectedPreparationIdentity(actual)
		require.True(t, bound)
		require.Equal(t, repository.PreparationIdentity{IDUser: 7, IDKor: 99, IDSKom: 2}, expected)
		require.Equal(t, int64(7), id)
		require.Equal(t, models.PreparationLockPeriod{Year: 2020, Month: 3}, batch.Period)
		require.True(t, batch.LockToken == lockFixtureToken, "wrong lock token")
		if len(batch.Events) == 0 {
			return models.PreparationSaveResult{}, nil
		}
		require.Len(t, batch.Events, 1)
		event := batch.Events[0]
		require.Equal(t, models.PreparationEventKey{Datizv: "2020-03-02T12:34:56", Tipd: 1, ID1: "9999999999999999998"}, event.Key)
		require.Equal(t, " ", *event.Changes[0].Original)
		require.Equal(t, "", *event.Changes[1].Original)
		require.Equal(t, "  \u0409\U0001F33F\uFFFD  ", *event.Changes[1].New)
		require.Equal(t, "9999999999999999999", event.Items[0].IDPiDD)
		require.Nil(t, event.Items[0].Changes[0].Original)
		return models.PreparationSaveResult{OperationID: &operation, EventsChanged: 1, ItemsChanged: 1, FieldsChanged: 3}, nil
	}}
	server, cookie := saveHTTPTestServer(t, store)
	for _, tc := range []struct{ body, response string }{
		{saveTestBatch(saveTestEvent), `{"idOperacije":"test-operation","izmenjenoDogadjaja":1,"izmenjenoStavki":1,"izmenjenoPolja":3}`},
		{saveTestEmpty, `{"idOperacije":null,"izmenjenoDogadjaja":0,"izmenjenoStavki":0,"izmenjenoPolja":0}`},
	} {
		rec := boundPreparationRequest(t, "POST", preparationSavePath, tc.body, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			server.router.ServeHTTP(w, r.WithContext(ctx))
		}), cookie)
		require.Equal(t, 200, rec.Code)
		require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
		require.JSONEq(t, tc.response, rec.Body.String())
	}
	require.Equal(t, 2, calls)
}

func TestPreparationSaveHTTPValidation(t *testing.T) {
	valid := saveTestBatch(saveTestEvent)
	for _, tc := range []struct{ name, path, contentType, body string }{
		{"missing original", preparationSavePath, "", strings.Replace(valid, `"original":" ",`, "", 1)},
		{"missing new", preparationSavePath, "", strings.Replace(valid, `,"novo":"1"`, "", 1)},
		{"escaped duplicate", preparationSavePath, "", strings.Replace(valid, `"original":" ",`, `"original":" ","\u006friginal":null,`, 1)},
		{"case sensitive", preparationSavePath, "", strings.Replace(valid, `"year"`, `"Year"`, 1)},
		{"unknown nested key", preparationSavePath, "", strings.Replace(valid, `"id1"`, `"id_user"`, 1)},
		{"unknown field", preparationSavePath, "", strings.Replace(valid, "izborKomisije", "KOM2", 1)},
		{"numeric ID", preparationSavePath, "", strings.Replace(valid, `"9999999999999999999"`, `9999999999999999999`, 1)},
		{"fractional seconds", preparationSavePath, "", strings.Replace(valid, "12:34:56", "12:34:56.1", 1)},
		{"outside period", preparationSavePath, "", strings.Replace(valid, "2020-03-02", "2020-04-02", 1)},
		{"mismatched tipd", preparationSavePath, "", strings.Replace(valid, `"id_s_tipd":1`, `"id_s_tipd":3`, 1)},
		{"T4 details", preparationSavePath, "", strings.NewReplacer(`"tipd":1`, `"tipd":4`, `"id_s_tipd":1`, `"id_s_tipd":4`).Replace(valid)},
		{"duplicate event", preparationSavePath, "", saveTestBatch(saveTestEvent + "," + saveTestEvent)},
		{"duplicate item", preparationSavePath, "", strings.Replace(valid, `{"id_pi_dd"`, `{"id_pi_dd":"9999999999999999999"},{"id_pi_dd"`, 1)},
		{"duplicate logical field", preparationSavePath, "", strings.Replace(valid, `{"polje":"tekst"`, `{"polje":"izborKomisije","original":null,"novo":"1"},{"polje":"tekst"`, 1)},
		{"null array", preparationSavePath, "", strings.Replace(saveTestEmpty, "[]", "null", 1)},
		{"null item", preparationSavePath, "", strings.Replace(valid, `"stavke":[`, `"stavke":[null,`, 1)},
		{"invalid UTF8", preparationSavePath, "", strings.Replace(valid, "izborKomisije", string([]byte{0xff}), 1)},
		{"unpaired high surrogate", preparationSavePath, "", strings.Replace(valid, `\uD83C\uDF3F`, `\uD83C`, 1)},
		{"unpaired low surrogate", preparationSavePath, "", strings.Replace(valid, `\uD83C\uDF3F`, `\uDF3F`, 1)},
		{"broken JSON", preparationSavePath, "", saveTestEmpty[:len(saveTestEmpty)-1]},
		{"extra JSON", preparationSavePath, "", saveTestEmpty + " {}"},
		{"missing events", preparationSavePath, "", strings.Replace(saveTestEmpty, `,"dogadjaji":[]`, "", 1)},
		{"bad period", preparationSavePath, "", strings.Replace(saveTestEmpty, `"month":3`, `"month":13`, 1)},
		{"bad token", preparationSavePath, "", strings.Replace(saveTestEmpty, lockFixtureToken, "bad", 1)},
		{"wrong media type", preparationSavePath, "text/plain", saveTestEmpty},
		{"query", preparationSavePath + "?lockToken=" + lockFixtureToken, "", saveTestEmpty},
		{"encoded path", preparationSavePath + "%252F" + lockFixtureToken, "", saveTestEmpty},
		{"encoded route", "/mesecni/priprema/%69zmene", "", saveTestEmpty},
		{"trailing slash", preparationSavePath + "/", "", saveTestEmpty},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			oldAccess, oldError := gin.DefaultWriter, gin.DefaultErrorWriter
			gin.DefaultWriter, gin.DefaultErrorWriter = &logs, &logs
			t.Cleanup(func() { gin.DefaultWriter, gin.DefaultErrorWriter = oldAccess, oldError })
			server, cookie := saveHTTPTestServer(t, saveHTTPTestStore{})
			req := httptest.NewRequest("POST", tc.path, strings.NewReader(tc.body))
			mediaType := tc.contentType
			if mediaType == "" {
				mediaType = "application/json"
			}
			req.Header.Set("Content-Type", mediaType)
			req.AddCookie(cookie)
			rec := httptest.NewRecorder()
			server.router.ServeHTTP(rec, req)
			require.Equal(t, 400, rec.Code)
			require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			require.Empty(t, rec.Header().Get("Location"))
			require.JSONEq(t, `{"code":"invalid_request"}`, rec.Body.String())
			require.NotContains(t, logs.String(), lockFixtureToken)
		})
	}
}

type saveTestPadding struct{}

func (saveTestPadding) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = ' '
	}
	return len(p), nil
}

func TestPreparationSaveHTTPBodyLimit(t *testing.T) {
	for _, tc := range []struct {
		name    string
		size    int64
		unknown bool
		status  int
	}{
		{"at limit", maxPreparationSaveBodyBytes, false, 200},
		{"over limit", maxPreparationSaveBodyBytes + 1, false, 413},
		{"over limit without content length", maxPreparationSaveBodyBytes + 1, true, 413},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server, cookie := saveHTTPTestServer(t, saveHTTPTestStore{save: func(context.Context, int64, models.PreparationSaveBatch) (models.PreparationSaveResult, error) {
				calls++
				return models.PreparationSaveResult{}, nil
			}})
			body := io.MultiReader(strings.NewReader(saveTestEmpty), io.LimitReader(saveTestPadding{}, tc.size-int64(len(saveTestEmpty))))
			req := httptest.NewRequest("POST", preparationSavePath, body)
			req.Header.Set(preparationIdentityHeader, "7:99:2")
			if tc.unknown {
				req.ContentLength = -1
				req.TransferEncoding = []string{"chunked"}
			} else {
				req.ContentLength = tc.size
			}
			req.Header.Set("Content-Type", "application/json")
			req.AddCookie(cookie)
			rec := httptest.NewRecorder()
			server.router.ServeHTTP(rec, req)
			require.Equal(t, tc.status, rec.Code)
			require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			if tc.status == 413 {
				require.Zero(t, calls)
				require.JSONEq(t, `{"code":"payload_too_large"}`, rec.Body.String())
			} else {
				require.Equal(t, 1, calls)
			}
		})
	}
}

func TestPreparationSaveHTTPErrorsAndLogs(t *testing.T) {
	const secret = "private business text"
	conflictID := "9999999999999999999"
	op := "unknown-operation"
	for _, tc := range []struct {
		repoCode, code       string
		status               int
		temporary, panicCase bool
	}{
		{"invalid_request", "invalid_request", 400, false, false},
		{"invalid_field_value", "invalid_field_value", 400, false, false},
		{"unauthenticated", "unauthenticated", 401, false, false},
		{"preparation_forbidden", "preparation_forbidden", 403, false, false},
		{"field_forbidden", "field_forbidden", 403, false, false},
		{"ambiguous_profile", "ambiguous_profile", 409, false, false},
		{"lock_invalid_or_expired", "lock_invalid_or_expired", 409, false, false},
		{"lock_busy", "lock_busy", 409, false, false},
		{"target_not_editable", "target_not_editable", 409, false, false},
		{"original_value_conflict", "original_value_conflict", 409, false, false},
		{"service_unavailable", "service_unavailable", 503, true, false},
		{"save_commit_failed", "save_commit_failed", 500, false, false},
		{"save_commit_failed", "save_commit_failed", 503, true, false},
		{"operation_canceled", "internal_error", 500, false, false},
		{"internal_error", "internal_error", 500, false, false},
		{"", "internal_error", 500, false, false},
		{"panic", "internal_error", 500, false, true},
	} {
		t.Run(tc.repoCode, func(t *testing.T) {
			var logs bytes.Buffer
			oldAccess, oldError := gin.DefaultWriter, gin.DefaultErrorWriter
			gin.DefaultWriter, gin.DefaultErrorWriter = &logs, &logs
			t.Cleanup(func() { gin.DefaultWriter, gin.DefaultErrorWriter = oldAccess, oldError })
			calls := 0
			conflict := models.PreparationSaveConflict{
				Key: models.PreparationEventKey{Datizv: "2020-03-02T12:34:56", Tipd: 1, ID1: "7"}, IDPiDD: &conflictID, Field: models.PreparationSaveEventType,
			}
			server, cookie := saveHTTPTestServer(t, saveHTTPTestStore{save: func(context.Context, int64, models.PreparationSaveBatch) (models.PreparationSaveResult, error) {
				calls++
				raw := errors.New(secret + lockFixtureToken)
				if tc.panicCase {
					panic(raw)
				}
				if tc.repoCode == "" {
					return models.PreparationSaveResult{}, raw
				}
				failure := &repository.PreparationSaveError{Code: repository.PreparationSaveErrorCode(tc.repoCode), Temporary: tc.temporary, Conflict: &conflict}
				if tc.temporary {
					failure.OperationID = &op
				}
				return models.PreparationSaveResult{}, errors.Join(raw, failure)
			}})
			body := strings.Replace(saveTestBatch(saveTestEvent), `"novo":"1"`, `"novo":"`+secret+`"`, 1)
			rec := boundPreparationRequest(t, "POST", preparationSavePath, body, server.router, cookie)
			require.Equal(t, tc.status, rec.Code)
			require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			require.Equal(t, 1, calls)
			switch tc.code {
			case "original_value_conflict":
				require.JSONEq(t, `{"code":"original_value_conflict","konflikti":[{"kljuc":{"datizv":"2020-03-02T12:34:56","id_s_tipd":1,"id1":"7"},"id_pi_dd":"9999999999999999999","polje":"vrstaDogadjaja"}]}`, rec.Body.String())
			case "save_commit_failed":
				id := "null"
				if tc.temporary {
					id = `"unknown-operation"`
				}
				require.JSONEq(t, `{"code":"save_commit_failed","ishod":"unknown","idOperacije":`+id+`}`, rec.Body.String())
			default:
				require.JSONEq(t, `{"code":"`+tc.code+`"}`, rec.Body.String())
			}
			for _, value := range []string{lockFixtureToken, secret} {
				require.NotContains(t, logs.String(), value)
				require.NotContains(t, rec.Body.String(), value)
			}
		})
	}
}

func TestPreparationEventTypesHTTP(t *testing.T) {
	for _, tc := range []struct {
		name, query, code           string
		status                      int
		anonymous, noRole, empty    bool
		authErr, profileErr, lovErr error
	}{
		{name: "success", query: "?tipd=3", status: 200},
		{name: "empty", query: "?tipd=3", status: 200, empty: true},
		{name: "missing", status: 400, code: "invalid_request"},
		{name: "duplicate", query: "?tipd=3&tipd=3", status: 400, code: "invalid_request"},
		{name: "extra", query: "?tipd=3&year=2020", status: 400, code: "invalid_request"},
		{name: "T4", query: "?tipd=4", status: 400, code: "invalid_request"},
		{name: "anonymous", query: "?tipd=3", status: 401, code: "unauthenticated", anonymous: true},
		{name: "inactive", query: "?tipd=3", status: 401, code: "unauthenticated", authErr: repository.ErrInactiveUser},
		{name: "role", query: "?tipd=3", status: 403, code: "preparation_forbidden", noRole: true},
		{name: "profile", query: "?tipd=3", status: 403, code: "preparation_forbidden", profileErr: repository.ErrNoPGIMonthlyProfile},
		{name: "ambiguous", query: "?tipd=3", status: 409, code: "ambiguous_profile", profileErr: repository.ErrAmbiguousPGIMonthlyProfile},
		{name: "auth unavailable", query: "?tipd=3", status: 503, code: "service_unavailable", authErr: driver.ErrBadConn},
		{name: "LOV unavailable", query: "?tipd=3", status: 503, code: "service_unavailable", lovErr: &repository.PreparationSaveError{Code: repository.PreparationSaveUnavailable}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			store := saveHTTPTestStore{
				pgiAuthorizationStore: pgiAuthorizationStore{
					authStore: authStore{refresh: func(id int64) (*models.AuthUser, error) {
						user := &models.AuthUser{IDUser: id}
						if !tc.noRole {
							user.Roles = []models.Role{{Code: "PGI"}}
						}
						return user, tc.authErr
					}},
					lookup: func(id int64) (*models.PGIMonthlyAuthorization, error) {
						return &models.PGIMonthlyAuthorization{IDUser: id, IDKor: 99, IDSKom: 2}, tc.profileErr
					},
				},
				lov: func(_ context.Context, point int) ([]models.PreparationEventType, error) {
					calls++
					require.Equal(t, 3, point)
					if tc.empty || tc.lovErr != nil {
						return nil, tc.lovErr
					}
					return []models.PreparationEventType{{ID: "9999999999999999999", Sifra: "A", Naziv: "Example"}}, nil
				},
			}
			server, cookie := saveHTTPTestServer(t, store)
			if tc.anonymous {
				cookie = nil
			}
			rec := boundPreparationRequest(t, "GET", preparationEventTypesPath+tc.query, "", server.router, cookie)
			require.Equal(t, tc.status, rec.Code)
			require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			if tc.status == 200 || tc.lovErr != nil {
				require.Equal(t, 1, calls)
			} else {
				require.Zero(t, calls)
			}
			if tc.code != "" {
				require.JSONEq(t, `{"code":"`+tc.code+`"}`, rec.Body.String())
			} else if tc.empty {
				require.JSONEq(t, `{"tipd":3,"vrste":[]}`, rec.Body.String())
			} else {
				require.JSONEq(t, `{"tipd":3,"vrste":[{"id":"9999999999999999999","sifra":"A","naziv":"Example"}]}`, rec.Body.String())
			}
		})
	}
}

func TestPreparationSaveHTTPMiddlewareRegression(t *testing.T) {
	server, _ := saveHTTPTestServer(t, saveHTTPTestStore{})
	for _, tc := range []struct {
		method, path string
		stable       bool
	}{
		{"POST", preparationSavePath, true},
		{"GET", preparationEventTypesPath + "?tipd=1", true},
		{"GET", preparationLockPath + "?year=2020&month=3", false},
		{"GET", "/mesecni/priprema/komisije", false},
	} {
		rec := boundPreparationRequest(t, tc.method, tc.path, saveTestEmpty, server.router, nil)
		require.Equal(t, 401, rec.Code)
		if tc.stable {
			require.JSONEq(t, `{"code":"unauthenticated"}`, rec.Body.String())
			require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
		} else {
			require.Contains(t, rec.Body.String(), `"error":`)
			require.NotContains(t, rec.Body.String(), `"code":`)
		}
	}
	for _, route := range []struct{ path, method string }{
		{preparationSavePath, "POST"}, {preparationEventTypesPath, "GET"},
	} {
		req := httptest.NewRequest("OPTIONS", route.path, nil)
		req.Header.Set("Origin", "http://localhost:5173")
		req.Header.Set("Access-Control-Request-Method", route.method)
		req.Header.Set("Access-Control-Request-Headers", "content-type, "+preparationIdentityHeader)
		rec := httptest.NewRecorder()
		server.router.ServeHTTP(rec, req)
		require.Equal(t, 204, rec.Code)
		require.Equal(t, "http://localhost:5173", rec.Header().Get("Access-Control-Allow-Origin"))
		require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	}
}

func TestPreparationSaveDTOUnicodeEscapes(t *testing.T) {
	for _, sample := range []struct {
		wire, want string
		valid      bool
	}{
		{`"\uD800"`, "", false},
		{`"\uDC00"`, "", false},
		{`"\uD800\u0041"`, "", false},
		{`"\uD83C\uDF3F"`, "\U0001F33F", true},
		{`"\\uD800"`, `\uD800`, true},
	} {
		body := strings.Replace(saveTestBatch(saveTestEvent), `"novo":"1"`, `"novo":`+sample.wire, 1)
		batch, err := decodePreparationSaveBatch([]byte(body))
		if sample.valid {
			require.NoError(t, err)
			require.Equal(t, sample.want, *batch.Events[0].Changes[0].New)
		} else {
			require.ErrorIs(t, err, errInvalidPreparationSaveJSON)
		}
	}
}

func TestPreparationSaveHTTPLegacyAuthorizationErrors(t *testing.T) {
	for _, profileErr := range []error{repository.ErrNoPGIMonthlyProfile, repository.ErrAmbiguousPGIMonthlyProfile, driver.ErrBadConn} {
		store := saveHTTPTestStore{pgiAuthorizationStore: pgiAuthorizationStore{
			authStore: authStore{refresh: func(id int64) (*models.AuthUser, error) {
				return &models.AuthUser{IDUser: id, Roles: []models.Role{{Code: "PGI"}}}, nil
			}},
			lookup: func(int64) (*models.PGIMonthlyAuthorization, error) { return nil, profileErr },
		}}
		server, cookie := saveHTTPTestServer(t, store)
		lock := boundPreparationRequest(t, "GET", preparationLockPath+"?year=2020&month=3", "", server.router, cookie)
		lov := boundPreparationRequest(t, "GET", preparationEventTypesPath+"?tipd=1", "", server.router, cookie)
		require.Equal(t, lock.Code, lov.Code)
		require.Contains(t, lock.Body.String(), `"error":`)
		require.NotContains(t, lock.Body.String(), `"code":`)
		require.Contains(t, lov.Body.String(), `"code":`)
		require.NotContains(t, lov.Body.String(), `"error":`)
	}
}

func TestPreparationSaveHTTPContentType(t *testing.T) {
	for _, tc := range []struct {
		name, header string
		valid        bool
	}{
		{"no charset", "application/json", true},
		{"lowercase UTF-8", "application/json; charset=utf-8", true},
		{"uppercase UTF-8", "application/json; charset=UTF-8", true},
		{"ISO-8859-1", "application/json; charset=iso-8859-1", false},
		{"UTF-16", "application/json; charset=utf-16", false},
		{"explicit empty charset", `application/json; charset=""`, false},
		{"malformed header", "application/json; charset", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server, cookie := saveHTTPTestServer(t, saveHTTPTestStore{
				save: func(context.Context, int64, models.PreparationSaveBatch) (models.PreparationSaveResult, error) {
					calls++
					return models.PreparationSaveResult{}, nil
				},
			})
			request := httptest.NewRequest(http.MethodPost, preparationSavePath, strings.NewReader(saveTestEmpty))
			request.Header.Set(preparationIdentityHeader, "7:99:2")
			request.Header.Set("Content-Type", tc.header)
			request.AddCookie(cookie)
			response := httptest.NewRecorder()
			server.router.ServeHTTP(response, request)
			require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
			if tc.valid {
				require.Equal(t, http.StatusOK, response.Code)
				require.Equal(t, 1, calls)
			} else {
				require.Equal(t, http.StatusBadRequest, response.Code)
				require.JSONEq(t, `{"code":"invalid_request"}`, response.Body.String())
				require.Zero(t, calls)
			}
		})
	}
}
