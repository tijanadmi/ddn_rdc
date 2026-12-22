package api

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository/oraclerepo"
	"github.com/tijanadmi/ddn_rdc/token"
	"github.com/tijanadmi/ddn_rdc/util"
)

func TestPiMMPreparationLockHTTPIntegration(t *testing.T) {
	if os.Getenv("TIS_ORACLE_TEST") != "1" || os.Getenv("TIS_ORACLE_TEST_LOCK") != "1" ||
		os.Getenv("TIS_ORACLE_TEST_LOCK_HTTP") != "1" {
		t.Skip("requires explicit Oracle, lock and HTTP integration opt-in")
	}

	const (
		testHost    = "emsdb19ctest"
		testMonth   = "2099-05"
		testDate    = testMonth + "-01"
		periodQuery = "?year=2099&month=5"
		periodBody  = `{"year":2099,"month":5}`
	)
	require.True(t, strings.EqualFold(os.Getenv("TIS_ORACLE_TEST_LOCK_TARGET"), testHost), "test target must be EMSDB19CTEST")
	require.True(t, os.Getenv("TIS_ORACLE_TEST_LOCK_PERIOD") == testMonth, "use the dedicated period 2099-05")
	require.True(t, strings.EqualFold(os.Getenv("TIS_ORACLE_TEST_USERNAME"), "tijana.dmitrovic"), "set the expected primary Oracle test username")

	config, err := util.LoadConfig("../..")
	require.True(t, err == nil, "cannot load Oracle test configuration")
	db, err := sql.Open(config.DBDriver, config.DBSource)
	require.True(t, err == nil, "cannot open Oracle test connection")
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	verifyLockHTTPTestOracle(t, ctx, db, testHost)
	repo := &oraclerepo.OracleDBRepo{DB: db}
	server, err := NewServer(util.Config{TokenSymmetricKey: "isolated-preparation-lock-http-test-key"}, repo)
	require.True(t, err == nil, "cannot initialize HTTP test server")

	type fixture struct {
		id                             int64
		username                       string
		businessID, commissionID       int
		commissionCode, commissionName string
	}
	zam := fixture{1, "tijana.dmitrovic", 311, 2, "2", "ZAM"}
	zamPeer := fixture{3, "vladimir.krnajski", 288, 2, "2", "ZAM"}
	vn := fixture{2, "slavenko.davidovic", 92, 3, "3", "VN"}
	cookies := make(map[int64]*http.Cookie, 3)
	owners := make(map[int64]string, 3)
	for _, f := range []fixture{zam, zamPeer, vn} {
		user, err := repo.GetAuthUserByID(ctx, f.id)
		require.True(t, err == nil && user != nil && user.IDUser == f.id &&
			strings.EqualFold(user.Username, f.username), "unexpected active central test user")
		var roles []string
		for _, role := range user.Roles {
			roles = append(roles, role.Code)
		}
		require.Contains(t, roles, "PGI", "test user must have the PGI role")
		profile, err := repo.GetPGIMonthlyAuthorization(ctx, f.id)
		require.True(t, err == nil && profile != nil && profile.IDUser == f.id &&
			profile.IDKor == f.businessID && profile.IDSKom == f.commissionID &&
			profile.SifraKom == f.commissionCode && profile.NazivKom == f.commissionName, "unexpected PGI monthly profile")
		var owner string
		err = db.QueryRowContext(ctx, `SELECT COALESCE(TRIM(FULL_NAME), USERNAME)
			FROM TED.TIS_USERS WHERE ID = :1`, f.id).Scan(&owner)
		require.True(t, err == nil && owner != "", "cannot resolve expected public lock owner")
		owners[f.id] = owner
		raw, _, err := server.tokenMaker.CreateToken(f.id, user.Username, roles, token.Access, 5*time.Minute)
		require.True(t, err == nil, "cannot issue test access token")
		cookies[f.id] = &http.Cookie{Name: "access_token", Value: raw}
	}

	const countSQL = `SELECT COUNT(*) FROM PGI.PI_MM_LOCK WHERE PERIOD = TO_DATE(:1, 'YYYY-MM-DD')`
	countLocks := func(ctx context.Context) (int, error) {
		var count int
		err := db.QueryRowContext(ctx, countSQL, testDate).Scan(&count)
		return count, err
	}
	count, err := countLocks(ctx)
	require.True(t, err == nil, "cannot check Oracle lock fixture")
	require.Zero(t, count, "dedicated month already contains a lock row")
	// Registered before any acquire. Runs after the per-lock cleanup callbacks.
	t.Cleanup(func() {
		checkCtx, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		count, err := countLocks(checkCtx)
		if err != nil || count != 0 {
			t.Error("final Oracle check could not confirm an empty lock fixture")
		}
	})

	request := func(ctx context.Context, user fixture, method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(preparationIdentityHeader, fmt.Sprintf("%d:%d:%d", user.id, user.businessID, user.commissionID))
		req.AddCookie(cookies[user.id])
		rec := httptest.NewRecorder()
		server.router.ServeHTTP(rec, req)
		return rec
	}

	type heldLock struct {
		user     fixture
		token    string
		released bool
	}
	release := func(ctx context.Context, lock *heldLock) bool {
		body, err := json.Marshal(struct {
			models.PreparationLockPeriod
			Token string `json:"lockToken"`
		}{models.PreparationLockPeriod{Year: 2099, Month: 5}, lock.token})
		if err != nil {
			return false
		}
		rec := request(ctx, lock.user, http.MethodPost, preparationLockPath+"/release", string(body))
		lock.released = rec.Code == http.StatusNoContent
		return lock.released && rec.Body.Len() == 0 && rec.Header().Get("Cache-Control") == "no-store"
	}
	requireStatus := func(rec *httptest.ResponseRecorder, wantCode int) {
		t.Helper()
		require.Equal(t, wantCode, rec.Code)
		require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	}
	checkView := func(got models.PreparationLockStatus, ownerID int64) {
		t.Helper()
		require.Equal(t, models.PreparationLockPeriod{Year: 2099, Month: 5}, got.Period)
		require.Equal(t, ownerID != 0, got.Locked)
		if ownerID == 0 {
			require.Nil(t, got.Owner)
			require.Nil(t, got.ExpiresInSeconds)
			return
		}
		require.NotNil(t, got.Owner)
		require.True(t, got.Owner.FullName == owners[ownerID], "unexpected lock owner")
		require.NotNil(t, got.ExpiresInSeconds)
		require.Positive(t, *got.ExpiresInSeconds)
	}
	publicResponse := func(rec *httptest.ResponseRecorder, locks ...*heldLock) map[string]json.RawMessage {
		t.Helper()
		var fields map[string]json.RawMessage
		require.True(t, json.Unmarshal(rec.Body.Bytes(), &fields) == nil, "invalid public JSON response")
		_, hasToken := fields["lockToken"]
		require.False(t, hasToken, "public response includes a lock token field")
		for _, lock := range locks {
			require.False(t, strings.Contains(rec.Body.String(), lock.token), "public response leaks a lock token")
		}
		return fields
	}
	get := func(viewer fixture, ownerID int64, locks ...*heldLock) {
		t.Helper()
		rec := request(ctx, viewer, http.MethodGet, preparationLockPath+periodQuery, "")
		requireStatus(rec, http.StatusOK)
		fields := publicResponse(rec, locks...)
		require.Len(t, fields, 4)
		var status models.PreparationLockStatus
		require.True(t, json.Unmarshal(rec.Body.Bytes(), &status) == nil, "invalid lock status")
		checkView(status, ownerID)
	}
	attemptAcquire := func(user fixture) (*httptest.ResponseRecorder, *heldLock, models.PreparationLockStatus, error) {
		t.Helper()
		rec := request(ctx, user, http.MethodPost, preparationLockPath, periodBody)
		var result models.PreparationLockAcquisition
		decodeErr := json.Unmarshal(rec.Body.Bytes(), &result)
		lock := &heldLock{user: user, token: result.LockToken}
		if rec.Code == http.StatusCreated && lock.token != "" {
			t.Cleanup(func() {
				if lock.released {
					return
				}
				cleanupCtx, stop := context.WithTimeout(context.Background(), 12*time.Second)
				defer stop()
				if !release(cleanupCtx, lock) {
					t.Error("test lock cleanup via HTTP release failed")
				}
			})
		}
		return rec, lock, result.PreparationLockStatus, decodeErr
	}
	acquire := func(user fixture) *heldLock {
		t.Helper()
		rec, lock, view, decodeErr := attemptAcquire(user)
		requireStatus(rec, http.StatusCreated)
		require.True(t, decodeErr == nil, "invalid acquire response")
		_, err := hex.DecodeString(lock.token)
		require.True(t, len(lock.token) == 32 && err == nil, "acquire returned an invalid token")
		checkView(view, user.id)
		return lock
	}

	type lockTimes struct{ acquired, heartbeat, expires time.Time }
	readLock := func(lock *heldLock) lockTimes {
		t.Helper()
		var times lockTimes
		// Match the exact token on the server without reading it into test output.
		err := db.QueryRowContext(ctx, `SELECT DAT_LOCK, DAT_HEARTBEAT, DAT_EXPIRE
			FROM PGI.PI_MM_LOCK WHERE PERIOD = TO_DATE(:1, 'YYYY-MM-DD')
			AND ID_USER = :2 AND ID_KOR = :3 AND ID_S_KOM = :4
			AND LOCK_TOKEN = :5 AND DAT_EXPIRE > SYSTIMESTAMP`,
			testDate, lock.user.id, lock.user.businessID, lock.user.commissionID, lock.token).
			Scan(&times.acquired, &times.heartbeat, &times.expires)
		require.True(t, err == nil, "expected active lock with matching owner, profile, commission and token")
		return times
	}
	checkUnchanged := func(before lockTimes, lock *heldLock) {
		t.Helper()
		after := readLock(lock)
		require.True(t, before.acquired.Equal(after.acquired) && before.heartbeat.Equal(after.heartbeat) &&
			before.expires.Equal(after.expires), "original lock timestamps changed")
	}

	t.Log("D.6: different users in ZAM")
	zamLock := acquire(zam)
	original := readLock(zamLock)
	get(zamPeer, zam.id, zamLock)
	conflict, _, _, _ := attemptAcquire(zamPeer)
	requireStatus(conflict, http.StatusConflict)
	fields := publicResponse(conflict, zamLock)
	require.True(t, string(fields["code"]) == `"lock_occupied"`, "unexpected acquire conflict code")
	checkUnchanged(original, zamLock)

	t.Log("D.7: simultaneous locks for ZAM and VN")
	get(vn, 0, zamLock)
	vnLock := acquire(vn)
	require.False(t, zamLock.token == vnLock.token, "commissions received the same token")
	count, err = countLocks(ctx)
	require.True(t, err == nil, "cannot count concurrent locks")
	require.Equal(t, 2, count)
	checkUnchanged(original, zamLock)
	readLock(vnLock)
	get(zam, zam.id, zamLock, vnLock)
	get(vn, vn.id, zamLock, vnLock)
	require.True(t, release(ctx, vnLock), "VN release did not return 204, empty body and no-store")
	get(vn, 0, vnLock, zamLock)
	get(zam, zam.id, zamLock, vnLock)
	checkUnchanged(original, zamLock)
	require.True(t, release(ctx, zamLock), "ZAM release did not return 204, empty body and no-store")
	get(zam, 0, zamLock, vnLock)

	t.Log("D.11: final SQL check for all rows in the dedicated month")
	count, err = countLocks(ctx)
	require.True(t, err == nil, "cannot verify final Oracle fixture")
	require.Zero(t, count, "test month contains residual lock rows")
}

// Keep the same fail-closed checks as the repository integration tests. Their
// helper is test-only in a different Go package.
func verifyLockHTTPTestOracle(t *testing.T, ctx context.Context, db *sql.DB, host string) {
	t.Helper()
	var actual [6]string
	err := db.QueryRowContext(ctx, `SELECT
		SYS_CONTEXT('USERENV','DB_NAME'),
		SYS_CONTEXT('USERENV','DB_UNIQUE_NAME'),
		SYS_CONTEXT('USERENV','CON_NAME'),
		SYS_CONTEXT('USERENV','SERVICE_NAME'),
		SYS_CONTEXT('USERENV','SERVER_HOST'),
		SYS_CONTEXT('USERENV','SESSION_USER')
		FROM DUAL`).Scan(&actual[0], &actual[1], &actual[2], &actual[3], &actual[4], &actual[5])
	require.True(t, err == nil, "Oracle safety preflight failed")
	expected := [6]string{"EMSDB", "emscdb", "EMSDB", "emsdb.ems.local", host, "TED"}
	names := [6]string{"DB_NAME", "DB_UNIQUE_NAME", "CON_NAME", "SERVICE_NAME", "SERVER_HOST", "SESSION_USER"}
	for i, value := range expected {
		require.True(t, strings.EqualFold(actual[i], value), "unexpected Oracle %s; refusing mutation", names[i])
	}
}
