package oraclerepo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	goOra "github.com/sijms/go-ora/v2"
	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/util"
)

const lockDiagnosticCountQuery = `SELECT COUNT(*) FROM PGI.PI_MM_LOCK
	WHERE PERIOD = TO_DATE(:1, 'YYYY-MM-DD') AND ID_S_KOM = :2`

type lockDiagnosticSession struct {
	instance, sid, serial int64
}

type lockDiagnosticQueryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readLockDiagnosticSession(ctx context.Context, conn lockDiagnosticQueryer) (lockDiagnosticSession, error) {
	var session lockDiagnosticSession
	err := conn.QueryRowContext(ctx, `SELECT TO_NUMBER(SYS_CONTEXT('USERENV','INSTANCE')), SID, SERIAL#
		FROM V$SESSION WHERE SID = TO_NUMBER(SYS_CONTEXT('USERENV','SID'))`).
		Scan(&session.instance, &session.sid, &session.serial)
	return session, err
}

type lockDiagnosticPhases struct {
	beginStart, beginEnd, execStart, execEnd, rollbackStart, rollbackEnd time.Time
	code, rollback                                                       string
	token, execFailed, deadlineExpired                                   bool
}

// Probe the acquire failure path with the same context, PL/SQL and OUT bind as
// the repository. The SID check adds a round trip to the probe. The probe always
// rolls back, even if ACQUIRE_LOCK unexpectedly succeeds; it never confirms or commits.
func runLockDiagnosticAcquire(ctx context.Context, db *sql.DB, expected lockDiagnosticSession, date string, id int64) (result lockDiagnosticPhases) {
	result.beginStart = time.Now()
	tx, err := db.BeginTx(ctx, nil)
	result.beginEnd = time.Now()
	if err != nil {
		result.code = "begin_" + string(preparationLockError(ctx, err).Code)
		return
	}
	defer func() {
		result.rollbackStart = time.Now()
		err := tx.Rollback()
		result.rollbackEnd = time.Now()
		switch {
		case err == nil:
			result.rollback = "ok"
		case errors.Is(err, sql.ErrTxDone):
			result.rollback = "sql.ErrTxDone"
		default:
			result.rollback = string(preparationLockError(ctx, err).Code)
		}
	}()

	actual, err := readLockDiagnosticSession(ctx, tx)
	if err != nil || actual != expected {
		result.code = "waiting_session_unverified"
		return
	}
	var token string
	result.execStart = time.Now()
	_, err = tx.ExecContext(ctx, acquirePreparationLock, date, id,
		goOra.Out{Dest: &token, Size: preparationLockTokenBufferSize})
	result.execEnd = time.Now()
	result.token = token != ""
	result.execFailed = err != nil
	result.deadlineExpired = errors.Is(ctx.Err(), context.DeadlineExceeded)
	result.code = "ok"
	if err != nil {
		result.code = string(preparationLockError(ctx, err).Code)
	}
	return
}

type lockDiagnosticObservation struct {
	waitedForBlocker bool
	err              error
}

func observeLockDiagnostics(ctx context.Context, t *testing.T, conn *sql.Conn, a, b lockDiagnosticSession, start time.Time) lockDiagnosticObservation {
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	var result lockDiagnosticObservation
	for {
		seenA, seenB, blocked, err := sampleLockDiagnosticSessions(ctx, t, conn, a, b, start)
		if err != nil {
			if ctx.Err() == nil {
				result.err = errors.New("V$SESSION observation failed")
			}
			return result
		}
		result.waitedForBlocker = result.waitedForBlocker || blocked
		if !seenA || !seenB {
			t.Logf("sample elapsed=%s present_A=%t present_B=%t", time.Since(start), seenA, seenB)
		}
		select {
		case <-ctx.Done():
			return result
		case <-ticker.C:
		}
	}
}

func sampleLockDiagnosticSessions(ctx context.Context, t *testing.T, conn *sql.Conn, a, b lockDiagnosticSession, start time.Time) (seenA, seenB, blocked bool, err error) {
	rows, err := conn.QueryContext(ctx, `SELECT SID, STATUS, EVENT, WAIT_CLASS, STATE, SECONDS_IN_WAIT,
		BLOCKING_SESSION_STATUS, BLOCKING_INSTANCE, BLOCKING_SESSION, FINAL_BLOCKING_INSTANCE,
		FINAL_BLOCKING_SESSION, SQL_ID
		FROM V$SESSION WHERE (SID = :1 AND SERIAL# = :2) OR (SID = :3 AND SERIAL# = :4)`,
		a.sid, a.serial, b.sid, b.serial)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var sid int64
		var status, event, class, state, blockingStatus, sqlID sql.NullString
		var seconds, instance, blocker, finalInstance, finalBlocker sql.NullInt64
		err = rows.Scan(&sid, &status, &event, &class, &state, &seconds,
			&blockingStatus, &instance, &blocker, &finalInstance, &finalBlocker, &sqlID)
		if err != nil {
			return
		}
		label := "A"
		if sid == a.sid {
			seenA = true
		} else {
			label = "B"
			seenB = true
		}
		direct := lockDiagnosticBlockerLabel(instance, blocker, a, b)
		final := lockDiagnosticBlockerLabel(finalInstance, finalBlocker, a, b)
		if label == "B" && state.String == "WAITING" && blockingStatus.String == "VALID" && direct == "A" {
			blocked = true
		}
		t.Logf("sample elapsed=%s session=%s status=%q event=%q wait_class=%q state=%q seconds_in_wait=%v blocking_status=%q blocker=%s final_blocker=%s sql_id=%q",
			time.Since(start), label, status.String, event.String, class.String, state.String, seconds,
			blockingStatus.String, direct, final, sqlID.String)
	}
	err = rows.Err()
	return
}

func lockDiagnosticBlockerLabel(instance, sid sql.NullInt64, a, b lockDiagnosticSession) string {
	switch {
	case !instance.Valid || !sid.Valid:
		return "-"
	case instance.Int64 == a.instance && sid.Int64 == a.sid:
		return "A"
	case instance.Int64 == b.instance && sid.Int64 == b.sid:
		return "B"
	default:
		return "other"
	}
}

func TestPiMMPreparationLockCancellationDiagnosticsIntegration(t *testing.T) {
	if os.Getenv("TIS_ORACLE_TEST") != "1" || os.Getenv("TIS_ORACLE_TEST_LOCK") != "1" ||
		os.Getenv("TIS_ORACLE_TEST_LOCK_DIAGNOSTICS") != "1" {
		t.Skip("requires explicit Oracle, lock and diagnostics integration opt-in")
	}
	require.True(t, os.Getenv("TIS_ORACLE_TEST_LOCK_PERIOD") == "2099-04", "set the dedicated diagnostics period to 2099-04")
	period := models.PreparationLockPeriod{Year: 2099, Month: 4}
	date, err := preparationLockDate(period)
	require.NoError(t, err)
	id, err := strconv.ParseInt(os.Getenv("TIS_ORACLE_TEST_USER_ID"), 10, 64)
	require.True(t, err == nil && id > 0, "set a valid TIS_ORACLE_TEST_USER_ID")
	config, err := util.LoadConfig("../..")
	require.True(t, err == nil, "cannot load Oracle test configuration")

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	target := os.Getenv("TIS_ORACLE_TEST_LOCK_TARGET")
	openPool := func() *sql.DB {
		t.Helper()
		db, err := sql.Open(config.DBDriver, config.DBSource)
		require.True(t, err == nil, "cannot initialize Oracle diagnostics pool")
		t.Cleanup(func() { _ = db.Close() })
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
		require.NoError(t, verifyPreparationLockTestTarget(ctx, db, target))
		return db
	}
	aDB, bDB, cDB := openPool(), openPool(), openPool()
	observer, err := cDB.Conn(ctx)
	require.True(t, err == nil, "cannot reserve Oracle observer connection")
	defer observer.Close()
	c, err := readLockDiagnosticSession(ctx, observer)
	require.True(t, err == nil, "could not identify observer SID and SERIAL#")
	repo := &OracleDBRepo{DB: bDB}
	profile, err := repo.GetPGIMonthlyAuthorization(ctx, id)
	require.True(t, err == nil && profile != nil, "test user needs an authorized profile")

	noRows := func(t *testing.T) {
		t.Helper()
		var count int
		err := observer.QueryRowContext(ctx, lockDiagnosticCountQuery, date, profile.IDSKom).Scan(&count)
		require.True(t, err == nil, "could not check lock fixture")
		require.Zero(t, count, "lock fixture must have no rows, including expired rows")
	}
	noRows(t)
	for _, timeout := range []time.Duration{time.Second, 2 * time.Second, 3 * time.Second} {
		t.Run(fmt.Sprintf("deadline_%s", timeout), func(t *testing.T) {
			noRows(t)
			runLockDiagnosticScenario(t, ctx, aDB, bDB, observer, c, date, *profile, timeout)
			noRows(t)
		})
		noRows(t)
	}

	acquired, err := repo.AcquirePiMMPreparationLock(ctx, period, *profile)
	require.True(t, err == nil, "regular repository acquire failed after diagnostics")
	token := acquired.LockToken
	defer func() {
		if token != "" {
			cleanupCtx, stop := context.WithTimeout(context.Background(), preparationLockTimeout)
			defer stop()
			if repo.ReleasePiMMPreparationLock(cleanupCtx, period, id, token) != nil {
				t.Error("final lock cleanup failed")
			}
		}
	}()
	require.True(t, validPreparationLockToken(token), "regular repository acquire produced invalid token")
	err = repo.ReleasePiMMPreparationLock(ctx, period, id, token)
	require.True(t, err == nil, "regular repository release failed after diagnostics")
	token = ""
	noRows(t)
}

func runLockDiagnosticScenario(t *testing.T, ctx context.Context, aDB, bDB *sql.DB, observer *sql.Conn, c lockDiagnosticSession, date string, profile models.PGIMonthlyAuthorization, timeout time.Duration) {
	t.Helper()
	blocker, err := aDB.BeginTx(ctx, nil)
	require.True(t, err == nil, "cannot start blocker transaction")
	defer blocker.Rollback()
	a, err := readLockDiagnosticSession(ctx, blocker)
	require.True(t, err == nil, "could not identify blocker SID and SERIAL#")
	b, err := readLockDiagnosticSession(ctx, bDB)
	require.True(t, err == nil, "could not identify waiting SID and SERIAL#")
	require.True(t, a.instance == c.instance && b.instance == c.instance &&
		a.sid != b.sid && a.sid != c.sid && b.sid != c.sid, "V$SESSION requires three distinct sessions on the same instance")
	var token string
	_, err = blocker.ExecContext(ctx, acquirePreparationLock, date, profile.IDUser,
		goOra.Out{Dest: &token, Size: preparationLockTokenBufferSize})
	require.True(t, err == nil && validPreparationLockToken(token), "blocker acquire failed")
	var count int
	err = blocker.QueryRowContext(ctx, lockDiagnosticCountQuery, date, profile.IDSKom).Scan(&count)
	require.True(t, err == nil && count == 1, "blocker must hold an uncommitted fixture row")

	poolBefore := bDB.Stats()
	require.Equal(t, 1, poolBefore.Idle, "waiting pool must have a warm connection")
	start := time.Now()
	observeCtx, stopObserver := context.WithCancel(ctx)
	observed := make(chan lockDiagnosticObservation, 1)
	go func() { observed <- observeLockDiagnostics(observeCtx, t, observer, a, b, start) }()

	callCtx, stopCall := context.WithTimeout(ctx, timeout)
	deadline, _ := callCtx.Deadline()
	contextDone := make(chan time.Time, 1)
	go func() {
		<-callCtx.Done()
		contextDone <- time.Now()
	}()
	type completion struct {
		phases lockDiagnosticPhases
		at     time.Time
	}
	done := make(chan completion, 1)
	go func() {
		done <- completion{runLockDiagnosticAcquire(callCtx, bDB, b, date, profile.IDUser), time.Now()}
	}()

	watchdog := time.NewTimer(12 * time.Second)
	defer watchdog.Stop()
	var completed completion
	watchdogFired := false
	var blockerErr error
	select {
	case completed = <-done:
	case <-watchdog.C:
		watchdogFired = true
		stopCall()
		t.Error("diagnostic acquire exceeded watchdog; releasing Oracle blocker")
		blockerErr = blocker.Rollback()
		completed = <-done
	}
	callErr := callCtx.Err()
	stopCall()
	contextDoneAt := <-contextDone
	poolAfter := bDB.Stats()

	// Acquiring a connection marks pool availability. This can include creating
	// a replacement, so it gives an upper bound on automatic cleanup completion.
	recoveryCtx, stopRecovery := context.WithTimeout(ctx, 8*time.Second)
	recoveryStart := time.Now()
	conn, poolErr := bDB.Conn(recoveryCtx)
	poolReady := time.Now()
	var recovered lockDiagnosticSession
	var queryErr error
	var queryDone time.Time
	if poolErr == nil {
		recovered, queryErr = readLockDiagnosticSession(recoveryCtx, conn)
		queryDone = time.Now()
		_ = conn.Close()
	}
	stopRecovery()
	if !watchdogFired {
		blockerErr = blocker.Rollback()
	}
	stopObserver()
	observation := <-observed

	offset := func(at time.Time) string {
		if at.IsZero() {
			return "-"
		}
		return at.Sub(start).String()
	}
	phases := completed.phases
	t.Logf("phases timeout=%s begin_start=%s begin_end=%s exec_start=%s context_deadline=%s context_done_observed=%s exec_end=%s rollback_start=%s rollback_end=%s probe_total=%s after_deadline=%s code=%s rollback=%s deadline_exceeded=%t",
		timeout, offset(phases.beginStart), offset(phases.beginEnd), offset(phases.execStart), offset(deadline), offset(contextDoneAt),
		offset(phases.execEnd), offset(phases.rollbackStart), offset(phases.rollbackEnd), offset(completed.at), completed.at.Sub(deadline),
		phases.code, phases.rollback, phases.deadlineExpired)
	t.Logf("recovery pool_waits=%d pool_wait_time=%s pool_acquire=%s pool_available=%t pool_available_at=%s first_query_ok=%t first_query_done=%s same_physical_session=%t observed_blocker=%t",
		poolAfter.WaitCount-poolBefore.WaitCount, poolAfter.WaitDuration-poolBefore.WaitDuration,
		poolReady.Sub(recoveryStart), poolErr == nil, offset(poolReady), poolErr == nil && queryErr == nil,
		offset(queryDone), poolErr == nil && queryErr == nil && recovered == b, observation.waitedForBlocker)
	require.True(t, blockerErr == nil, "blocker rollback failed")
	require.NoError(t, observation.err)
	require.True(t, observation.waitedForBlocker, "V$SESSION did not confirm B waiting on A")
	require.True(t, phases.execFailed && phases.deadlineExpired && errors.Is(callErr, context.DeadlineExceeded), "ACQUIRE_LOCK did not return an error after its context expired")
	require.False(t, phases.token, "competing acquire produced an OUT token")
	require.True(t, phases.rollback == "ok" || phases.rollback == "sql.ErrTxDone", "explicit rollback did not complete safely")
	require.True(t, poolErr == nil && queryErr == nil, "waiting pool did not recover")
}
