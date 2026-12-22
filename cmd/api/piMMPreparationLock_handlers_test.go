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

const lockFixtureToken = "0123456789ABCDEF0123456789ABCDEF"
const lockFixtureBody = `{"year":2020,"month":3}`
const lockFixtureTokenBody = `{"year":2020,"month":3,"lockToken":"` + lockFixtureToken + `"}`

type preparationLockTestStore struct {
	pgiAuthorizationStore
	call   func(context.Context, string, models.PreparationLockPeriod, models.PGIMonthlyAuthorization, string)
	status models.PreparationLockStatus
	err    error
}

func (s preparationLockTestStore) GetPiMMPreparationLock(ctx context.Context, period models.PreparationLockPeriod, profile models.PGIMonthlyAuthorization) (models.PreparationLockStatus, error) {
	s.call(ctx, "get", period, profile, "")
	return s.status, s.err
}
func (s preparationLockTestStore) AcquirePiMMPreparationLock(ctx context.Context, period models.PreparationLockPeriod, profile models.PGIMonthlyAuthorization) (models.PreparationLockAcquisition, error) {
	s.call(ctx, "acquire", period, profile, "")
	return models.PreparationLockAcquisition{PreparationLockStatus: s.status, LockToken: lockFixtureToken}, s.err
}
func (s preparationLockTestStore) HeartbeatPiMMPreparationLock(ctx context.Context, period models.PreparationLockPeriod, profile models.PGIMonthlyAuthorization, value string) (models.PreparationLockStatus, error) {
	s.call(ctx, "heartbeat", period, profile, value)
	return s.status, s.err
}
func (s preparationLockTestStore) ReleasePiMMPreparationLock(ctx context.Context, period models.PreparationLockPeriod, id int64, value string) error {
	s.call(ctx, "release", period, models.PGIMonthlyAuthorization{IDUser: id}, value)
	return s.err
}

func TestPiMMPreparationLockRoutes(t *testing.T) {
	const lock = preparationLockPath
	const heartbeat = lock + "/heartbeat"
	const release = lock + "/release"
	const query = lock + "?year=2020&month=3"
	const lockedJSON = `{"period":{"year":2020,"month":3},"locked":true,"owner":{"fullName":"Test User"},"expiresInSeconds":247}`
	const freeJSON = `{"period":{"year":2020,"month":3},"locked":false,"owner":null,"expiresInSeconds":null}`
	for _, tc := range []struct {
		name, method, path, body, contentType, operation, response string
		status                                                     int
		free, noToken, noRole                                      bool
		accountErr, profileErr                                     error
	}{
		{name: "locked", method: "GET", path: query, operation: "get", status: 200, response: lockedJSON},
		{name: "free", method: "GET", path: query, operation: "get", status: 200, response: freeJSON, free: true},
		{name: "acquire", method: "POST", path: lock, body: lockFixtureBody, operation: "acquire", status: 201, response: lockedJSON[:len(lockedJSON)-1] + `,"lockToken":"` + lockFixtureToken + `"}`},
		{name: "heartbeat", method: "PUT", path: heartbeat, body: lockFixtureTokenBody, operation: "heartbeat", status: 200, response: lockedJSON},
		{name: "release twice without role or profile lookup", method: "POST", path: release, body: lockFixtureTokenBody, operation: "release", status: 204, noRole: true},
		{name: "no JWT", method: "GET", path: query, status: 401, noToken: true},
		{name: "inactive central account", method: "POST", path: release, body: lockFixtureTokenBody, status: 401, accountErr: repository.ErrInactiveUser},
		{name: "no role", method: "POST", path: lock, body: lockFixtureBody, status: 403, noRole: true},
		{name: "no profile", method: "PUT", path: heartbeat, body: lockFixtureTokenBody, status: 403, profileErr: repository.ErrNoPGIMonthlyProfile},
		{name: "ambiguous profile", method: "POST", path: lock, body: lockFixtureBody, status: 409, profileErr: repository.ErrAmbiguousPGIMonthlyProfile},
		{name: "missing query", method: "GET", path: lock + "?year=2020", status: 400},
		{name: "duplicate query", method: "GET", path: query + "&year=2020", status: 400},
		{name: "unknown query", method: "GET", path: query + "&tipd=1", status: 400},
		{name: "malformed query", method: "GET", path: query + "&%ZZ=1", status: 400},
		{name: "bad month", method: "GET", path: lock + "?year=2020&month=13", status: 400},
		{name: "bad year", method: "GET", path: lock + "?year=0&month=3", status: 400},
		{name: "end outside range", method: "GET", path: lock + "?year=9999&month=12", status: 400},
		{name: "mutation query", method: "POST", path: lock + "?lockToken=" + lockFixtureToken, body: lockFixtureBody, status: 400},
		{name: "query before auth", method: "POST", path: lock + "?lockToken=" + lockFixtureToken, status: 401, noToken: true},
		{name: "no redirect with token", method: "GET", path: lock + "/?lockToken=" + lockFixtureToken, status: 400, noToken: true},
		{name: "token as path segment", method: "GET", path: lock + "/" + lockFixtureToken, status: 400, noToken: true},
		{name: "unknown JSON key", method: "POST", path: lock, body: `{"year":2020,"month":3,"ID_USER":99}`, status: 400},
		{name: "duplicate escaped JSON key", method: "POST", path: lock, body: `{"year":2020,"month":3,"\u0079ear":2020}`, status: 400},
		{name: "duplicate token", method: "POST", path: release, body: `{"year":2020,"month":3,"lockToken":"a","lockToken":"b"}`, status: 400},
		{name: "missing month", method: "POST", path: lock, body: `{"year":2020}`, status: 400},
		{name: "missing token", method: "PUT", path: heartbeat, body: lockFixtureBody, status: 400},
		{name: "bad token", method: "PUT", path: heartbeat, body: `{"year":2020,"month":3,"lockToken":"ZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZ"}`, status: 400},
		{name: "null year", method: "POST", path: lock, body: `{"year":null,"month":3}`, status: 400},
		{name: "noninteger", method: "POST", path: lock, body: `{"year":2020,"month":3.0}`, status: 400},
		{name: "bad JSON", method: "POST", path: lock, body: `{"year":2020`, status: 400},
		{name: "extra JSON", method: "POST", path: lock, body: lockFixtureBody + ` {}`, status: 400},
		{name: "invalid body type", method: "POST", path: lock, body: `[]`, status: 400},
		{name: "wrong content type", method: "POST", path: lock, body: lockFixtureBody, contentType: "text/plain", status: 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logOutput bytes.Buffer
			previousWriter := gin.DefaultWriter
			gin.DefaultWriter = &logOutput
			t.Cleanup(func() { gin.DefaultWriter = previousWriter })

			calls, lookups := 0, 0
			requestCtx, cancel := context.WithCancel(context.Background())
			defer cancel()
			period := models.PreparationLockPeriod{Year: 2020, Month: 3}
			profile := models.PGIMonthlyAuthorization{IDUser: 7, IDKor: 99, IDSKom: 2}
			status := models.PreparationLockStatus{Period: period}
			if !tc.free {
				seconds := 247
				status.Locked = true
				status.Owner = &models.PreparationLockOwner{FullName: "Test User"}
				status.ExpiresInSeconds = &seconds
			}
			store := preparationLockTestStore{
				status: status,
				pgiAuthorizationStore: pgiAuthorizationStore{
					authStore: authStore{refresh: func(id int64) (*models.AuthUser, error) {
						require.Equal(t, int64(7), id)
						user := &models.AuthUser{IDUser: id}
						if !tc.noRole {
							user.Roles = []models.Role{{Code: "PGI"}}
						}
						return user, tc.accountErr
					}},
					lookup: func(id int64) (*models.PGIMonthlyAuthorization, error) {
						lookups++
						require.Equal(t, int64(7), id)
						return &profile, tc.profileErr
					},
				},
				call: func(ctx context.Context, op string, gotPeriod models.PreparationLockPeriod, gotProfile models.PGIMonthlyAuthorization, gotToken string) {
					calls++
					require.Equal(t, requestCtx.Done(), ctx.Done())
					require.Equal(t, tc.operation, op)
					require.Equal(t, period, gotPeriod)
					if op == "release" {
						require.Equal(t, models.PGIMonthlyAuthorization{IDUser: 7}, gotProfile)
					} else {
						require.Equal(t, profile, gotProfile)
					}
					if op == "release" || op == "heartbeat" {
						require.True(t, gotToken == lockFixtureToken, "token bind mismatch")
					} else {
						require.Empty(t, gotToken)
					}
				},
			}
			server, err := NewServer(util.Config{TokenSymmetricKey: "test-key-for-preparation-lock-routes"}, store)
			require.NoError(t, err)
			repeat := 1
			if tc.operation == "release" {
				repeat = 2
			}
			for i := 0; i < repeat; i++ {
				req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)).WithContext(requestCtx)
				contentType := tc.contentType
				if contentType == "" {
					contentType = "application/json; charset=utf-8"
				}
				req.Header.Set("Content-Type", contentType)
				req.Header.Set(preparationIdentityHeader, "7:99:2")
				if !tc.noToken {
					raw, _, err := server.tokenMaker.CreateToken(7, "test", nil, token.Access, time.Minute)
					require.NoError(t, err)
					req.AddCookie(&http.Cookie{Name: "access_token", Value: raw})
				}
				rec := httptest.NewRecorder()
				server.router.ServeHTTP(rec, req)
				require.Equal(t, tc.status, rec.Code)
				require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
				if tc.response != "" {
					require.JSONEq(t, tc.response, rec.Body.String())
				}
				if tc.status == 204 {
					require.Empty(t, rec.Body.String())
				}
				if tc.status == 400 {
					require.JSONEq(t, `{"code":"invalid_request"}`, rec.Body.String())
				}
				if tc.status != 201 {
					require.NotContains(t, rec.Body.String(), lockFixtureToken)
				}
			}
			if tc.operation == "" {
				require.Zero(t, calls)
			} else {
				require.Equal(t, repeat, calls)
			}
			if tc.operation == "release" {
				require.Zero(t, lookups)
			}
			require.NotContains(t, logOutput.String(), lockFixtureToken)
			// Verify the logger remains active on an ordinary route.
			server.router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/unrelated-test-route?ordinary=value", nil))
			require.Contains(t, logOutput.String(), "/unrelated-test-route?ordinary=value")
		})
	}
}

func TestPiMMPreparationLockRepositoryErrors(t *testing.T) {
	for _, tc := range []struct {
		repoCode, responseCode repository.PreparationLockErrorCode
		temporary              bool
		status                 int
	}{
		{repository.PreparationInvalidInput, repository.PreparationInvalidInput, false, 400},
		{repository.PreparationForbidden, repository.PreparationForbidden, false, 403},
		{repository.PreparationLockOccupied, repository.PreparationLockOccupied, false, 409},
		{repository.PreparationLockInvalid, repository.PreparationLockInvalid, false, 409},
		{repository.PreparationAmbiguous, repository.PreparationAmbiguous, false, 409},
		{repository.PreparationLockBusy, repository.PreparationLockBusy, false, 409},
		{repository.PreparationUnavailable, repository.PreparationUnavailable, true, 503},
		{repository.PreparationCommitFailed, repository.PreparationCommitFailed, false, 500},
		{repository.PreparationCommitFailed, repository.PreparationCommitFailed, true, 503},
		{repository.PreparationInternal, repository.PreparationInternal, false, 500},
		{repository.PreparationCanceled, repository.PreparationInternal, false, 500},
		{repository.PreparationInvalidOutToken, repository.PreparationInternal, false, 500},
		{repository.PreparationProfileChanged, repository.PreparationInternal, false, 500},
		{"", repository.PreparationInternal, false, 500},
		{"panic", repository.PreparationInternal, false, 500},
	} {
		name := string(tc.repoCode)
		if tc.temporary {
			name += "_temporary"
		}
		t.Run(name, func(t *testing.T) {
			var logOutput bytes.Buffer
			previousAccess, previousError := gin.DefaultWriter, gin.DefaultErrorWriter
			gin.DefaultWriter, gin.DefaultErrorWriter = &logOutput, &logOutput
			t.Cleanup(func() { gin.DefaultWriter, gin.DefaultErrorWriter = previousAccess, previousError })
			calls := 0
			privateErr := errors.New("private Oracle error " + lockFixtureToken)
			if tc.repoCode != "" {
				privateErr = errors.Join(privateErr, &repository.PreparationLockError{Code: tc.repoCode, Temporary: tc.temporary})
			}
			store := preparationLockTestStore{
				pgiAuthorizationStore: pgiAuthorizationStore{
					authStore: authStore{refresh: func(id int64) (*models.AuthUser, error) {
						return &models.AuthUser{IDUser: id, Roles: []models.Role{{Code: "PGI"}}}, nil
					}},
					lookup: func(id int64) (*models.PGIMonthlyAuthorization, error) {
						return &models.PGIMonthlyAuthorization{IDUser: id, IDKor: 99, IDSKom: 2}, nil
					},
				},
				err: privateErr,
				call: func(_ context.Context, operation string, _ models.PreparationLockPeriod, _ models.PGIMonthlyAuthorization, _ string) {
					require.Equal(t, "acquire", operation)
					calls++
					if tc.repoCode == "panic" {
						panic(privateErr)
					}
				},
			}
			server, err := NewServer(util.Config{TokenSymmetricKey: "test-key-for-preparation-lock-errors"}, store)
			require.NoError(t, err)
			raw, _, err := server.tokenMaker.CreateToken(7, "test", nil, token.Access, time.Minute)
			require.NoError(t, err)
			rec := boundPreparationRequest(t, "POST", preparationLockPath, lockFixtureBody, server.router, &http.Cookie{Name: "access_token", Value: raw})
			require.Equal(t, 1, calls)
			require.Equal(t, tc.status, rec.Code)
			require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			require.JSONEq(t, `{"code":"`+string(tc.responseCode)+`"}`, rec.Body.String())
			require.NotContains(t, logOutput.String(), lockFixtureToken)
		})
	}
}

func TestPiMMPreparationLockProtectedURLs(t *testing.T) {
	const lock = preparationLockPath
	const heartbeat = lock + "/heartbeat"
	const query = "?lockToken=" + lockFixtureToken
	for _, tc := range []struct {
		name, method, path string
		status             int
		panicOnHeartbeat   bool
	}{
		{"single encoded separator", "PUT", lock + "%2Fheartbeat" + query, 400, false},
		{"double encoded separator", "PUT", lock + "%252Fheartbeat" + query, 400, false},
		{"triple encoded separator", "PUT", lock + "%25252Fheartbeat", 400, false},
		{"multiple encoded route characters", "PUT", "/mesecni/priprema/%25256cock/heart%2562eat", 400, false},
		{"encoded lock name", "PUT", "/mesecni/priprema/%6cock/heartbeat", 400, false},
		{"encoded separator before lock", "PUT", "/mesecni/priprema%2flock/heartbeat", 400, false},
		{"encoded backslash", "PUT", lock + "%5cheartbeat", 400, false},
		{"encoded suffix retains token", "PUT", heartbeat + "%252F" + lockFixtureToken, 400, false},
		{"encoded trailing slash", "PUT", heartbeat + "%2f" + query, 400, false},
		{"dot segments", "PUT", lock + "/extra/../heartbeat" + query, 400, false},
		{"invalid inner escape", "PUT", "/mesecni/priprema/%256cock%25ZZheartbeat" + query, 400, false},
		{"decode budget exhausted", "PUT", "/mesecni/priprema/%" + strings.Repeat("25", 10) + "6cock/heartbeat", 400, false},
		{"encoded size budget exhausted", "PUT", "/mesecni/priprema/%6cock/" + strings.Repeat("%41", 5600), 400, false},
		{"token query on missing route", "GET", "/missing-route" + query, 404, false},
		{"encoded token query on missing route", "GET", "/missing-route?bad=%ZZ&%256cock%54oken=" + lockFixtureToken, 404, false},
		{"token query on otherwise redirectable route", "GET", "/mesecni/priprema/komisije/" + query, 404, false},
		{"token query with unsupported method", "DELETE", heartbeat + query, 404, false},
		{"encoded query on canonical route", "PUT", heartbeat + "?lock%54oken=" + lockFixtureToken, 400, false},
		{"panic during authorized heartbeat", "PUT", heartbeat, 500, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logOutput bytes.Buffer
			previousAccess, previousError := gin.DefaultWriter, gin.DefaultErrorWriter
			gin.DefaultWriter, gin.DefaultErrorWriter = &logOutput, &logOutput
			t.Cleanup(func() { gin.DefaultWriter, gin.DefaultErrorWriter = previousAccess, previousError })

			calls := 0
			store := preparationLockTestStore{
				pgiAuthorizationStore: pgiAuthorizationStore{
					authStore: authStore{refresh: func(id int64) (*models.AuthUser, error) {
						return &models.AuthUser{IDUser: id, Roles: []models.Role{{Code: "PGI"}}}, nil
					}},
					lookup: func(id int64) (*models.PGIMonthlyAuthorization, error) {
						return &models.PGIMonthlyAuthorization{IDUser: id, IDKor: 99, IDSKom: 2}, nil
					},
				},
				call: func(_ context.Context, operation string, _ models.PreparationLockPeriod, _ models.PGIMonthlyAuthorization, value string) {
					calls++
					require.True(t, tc.panicOnHeartbeat && operation == "heartbeat", "unexpected repository call")
					panic("synthetic recovery payload " + value)
				},
			}
			server, err := NewServer(util.Config{TokenSymmetricKey: "test-key-for-protected-lock-urls"}, store)
			require.NoError(t, err)
			raw, _, err := server.tokenMaker.CreateToken(7, "test", nil, token.Access, time.Minute)
			require.NoError(t, err)
			rec := boundPreparationRequest(t, tc.method, tc.path, lockFixtureTokenBody, server.router, &http.Cookie{Name: "access_token", Value: raw})

			require.Equal(t, tc.status, rec.Code)
			require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			require.Empty(t, rec.Header().Get("Location"))
			require.NotContains(t, rec.Body.String(), lockFixtureToken)
			require.NotContains(t, logOutput.String(), lockFixtureToken)
			require.NotContains(t, logOutput.String(), "synthetic recovery payload")
			if tc.panicOnHeartbeat {
				require.Equal(t, 1, calls)
			} else {
				require.Zero(t, calls)
			}
		})
	}
}

func TestPiMMPreparationLockCORS(t *testing.T) {
	const lock = preparationLockPath
	const defaultOrigin = "http://localhost:5173"
	const configuredOrigin = "https://pgi.example.test"
	const otherOrigin = "https://operations.example.test"
	for _, tc := range []struct {
		name, method, path, origins, origin string
		status                              int
		lockRoute                           bool
	}{
		{"GET status", "GET", lock, "", defaultOrigin, 204, true},
		{"POST acquire", "POST", lock, "", defaultOrigin, 204, true},
		{"PUT heartbeat", "PUT", lock + "/heartbeat", configuredOrigin + ", " + otherOrigin, otherOrigin, 204, true},
		{"POST release", "POST", lock + "/release", configuredOrigin + ", " + otherOrigin, configuredOrigin, 204, true},
		{"reject unknown origin", "POST", lock, configuredOrigin, defaultOrigin, 403, true},
		{"monthly preparation read", "GET", "/mesecni/priprema/komisije", "", defaultOrigin, 204, false},
		{"DDN mutation", "POST", "/interruptionofdelivery", "", defaultOrigin, 204, false},
		{"public PDF", "GET", "/reports/pi-mm/pdf", "", defaultOrigin, 204, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A store without callbacks fails if preflight attempts authorization
			// or invokes any repository method.
			server, err := NewServer(util.Config{
				TokenSymmetricKey: "test-key-for-lock-cors-preflight",
				AllowedOrigins:    tc.origins,
			}, preparationLockTestStore{})
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodOptions, tc.path, nil)
			req.Header.Set("Origin", tc.origin)
			req.Header.Set("Access-Control-Request-Method", tc.method)
			req.Header.Set("Access-Control-Request-Headers", "authorization, content-type, "+preparationIdentityHeader)
			rec := httptest.NewRecorder()
			server.router.ServeHTTP(rec, req)

			require.Equal(t, tc.status, rec.Code)
			require.Empty(t, rec.Body.String())
			if tc.lockRoute {
				require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
			} else {
				require.Empty(t, rec.Header().Get("Cache-Control"))
			}
			if tc.status == http.StatusForbidden {
				require.Empty(t, rec.Header().Get("Access-Control-Allow-Origin"))
				return
			}
			require.Equal(t, tc.origin, rec.Header().Get("Access-Control-Allow-Origin"))
			require.Equal(t, "true", rec.Header().Get("Access-Control-Allow-Credentials"))
			require.Contains(t, strings.Split(rec.Header().Get("Access-Control-Allow-Methods"), ","), tc.method)
			headers := strings.ToLower(rec.Header().Get("Access-Control-Allow-Headers"))
			require.Contains(t, headers, "authorization")
			require.Contains(t, headers, "content-type")
			require.Contains(t, rec.Header().Values("Vary"), "Origin")
		})
	}
}
