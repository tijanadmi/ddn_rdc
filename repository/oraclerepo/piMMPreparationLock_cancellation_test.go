package oraclerepo

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"

	goOra "github.com/sijms/go-ora/v2"
	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
	"github.com/tijanadmi/ddn_rdc/util"
)

func TestPiMMPreparationLockContextCancellationIntegration(t *testing.T) {
	if os.Getenv("TIS_ORACLE_TEST") != "1" || os.Getenv("TIS_ORACLE_TEST_LOCK") != "1" ||
		os.Getenv("TIS_ORACLE_TEST_LOCK_CANCELLATION") != "1" {
		t.Skip("requires explicit Oracle, lock and cancellation integration opt-in")
	}

	const (
		fixtureMonth     = "2099-03"
		callTimeout      = time.Second
		targetReturnTime = 4 * time.Second
		maxReturnTime    = 10 * time.Second
		watchdogTimeout  = 12 * time.Second
	)
	require.True(t, os.Getenv("TIS_ORACLE_TEST_LOCK_PERIOD") == fixtureMonth, "set the dedicated cancellation period to 2099-03")
	period := models.PreparationLockPeriod{Year: 2099, Month: 3}
	date, err := preparationLockDate(period)
	require.NoError(t, err)
	id, err := strconv.ParseInt(os.Getenv("TIS_ORACLE_TEST_USER_ID"), 10, 64)
	require.True(t, err == nil && id > 0, "set a valid TIS_ORACLE_TEST_USER_ID")

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	blockerRepo, ok := testRepo.(*OracleDBRepo)
	require.True(t, ok)
	target := os.Getenv("TIS_ORACLE_TEST_LOCK_TARGET")
	require.NoError(t, verifyPreparationLockTestTarget(ctx, blockerRepo.DB, target))

	config, err := util.LoadConfig("../..")
	require.True(t, err == nil, "cannot load Oracle test configuration")
	waitingDB, err := sql.Open(config.DBDriver, config.DBSource)
	require.True(t, err == nil, "cannot initialize independent Oracle pool")
	defer waitingDB.Close()
	waitingDB.SetMaxOpenConns(1)
	waitingDB.SetMaxIdleConns(1)
	require.NoError(t, verifyPreparationLockTestTarget(ctx, waitingDB, target))
	waitingRepo := &OracleDBRepo{DB: waitingDB}

	profile, err := blockerRepo.GetPGIMonthlyAuthorization(ctx, id)
	require.True(t, err == nil && profile != nil, "test user needs an authorized profile")

	const countQuery = `SELECT COUNT(*) FROM PGI.PI_MM_LOCK WHERE PERIOD = TO_DATE(:1, 'YYYY-MM-DD') AND ID_S_KOM = :2`
	assertNoRecord := func(message string) {
		t.Helper()
		var count int
		err := waitingDB.QueryRowContext(ctx, countQuery, date, profile.IDSKom).Scan(&count)
		require.True(t, err == nil, "Oracle lock count query failed")
		require.Zero(t, count, message)
	}
	assertNoRecord("use a dedicated period without a lock record, including expired rows")

	blocker, err := blockerRepo.DB.BeginTx(ctx, nil)
	require.True(t, err == nil, "could not start the blocker transaction")
	defer blocker.Rollback()
	const sessionQuery = `SELECT SYS_CONTEXT('USERENV','INSTANCE'), SYS_CONTEXT('USERENV','SID') FROM DUAL`
	var blockerInstance, blockerSID, waitingInstance, waitingSID string
	err = blocker.QueryRowContext(ctx, sessionQuery).Scan(&blockerInstance, &blockerSID)
	require.True(t, err == nil && blockerSID != "", "could not identify the blocker session")
	err = waitingDB.QueryRowContext(ctx, sessionQuery).Scan(&waitingInstance, &waitingSID)
	require.True(t, err == nil && waitingSID != "", "could not identify the waiting session")
	require.True(t, blockerInstance != waitingInstance || blockerSID != waitingSID, "the Oracle sessions must be independent")

	var blockerToken string
	_, err = blocker.ExecContext(ctx, acquirePreparationLock, date, id,
		goOra.Out{Dest: &blockerToken, Size: preparationLockTokenBufferSize})
	require.True(t, err == nil, "blocker ACQUIRE_LOCK failed")
	require.True(t, validPreparationLockToken(blockerToken), "invalid blocker OUT token")
	var uncommitted int
	err = blocker.QueryRowContext(ctx, countQuery, date, profile.IDSKom).Scan(&uncommitted)
	require.True(t, err == nil && uncommitted == 1, "the blocking transaction must hold the inserted row")

	type outcome struct {
		acquisition     models.PreparationLockAcquisition
		err             error
		deadlineExpired bool
		elapsed         time.Duration
	}
	// The dedicated pool is warm with no other borrowers during the timed call.
	poolBefore := waitingDB.Stats()
	require.Equal(t, 1, poolBefore.Idle, "the waiting Oracle connection must be warm")
	result := make(chan outcome, 1)
	callCtx, cancelCall := context.WithTimeout(ctx, callTimeout)
	defer cancelCall()
	started := time.Now()
	watchdog := time.NewTimer(watchdogTimeout)
	defer watchdog.Stop()
	go func() {
		acquisition, acquireErr := waitingRepo.AcquirePiMMPreparationLock(callCtx, period, *profile)
		result <- outcome{acquisition, acquireErr, errors.Is(callCtx.Err(), context.DeadlineExceeded), time.Since(started)}
	}()

	var got outcome
	watchdogFired := false
	select {
	case got = <-result:
	case <-watchdog.C:
		watchdogFired = true
		cancelCall()
		t.Error("repository did not return before the watchdog released the Oracle blocker")
	}

	rollbackErr := blocker.Rollback()
	if watchdogFired {
		// Drain the worker after removing the blocker. The go test process timeout
		// is the last resort if the driver also hangs after the rollback.
		got = <-result
	}
	poolAfter := waitingDB.Stats()
	poolWaits := poolAfter.WaitCount - poolBefore.WaitCount
	poolWaitTime := poolAfter.WaitDuration - poolBefore.WaitDuration
	var lockErr *repository.PreparationLockError
	code := "unclassified"
	if errors.As(got.err, &lockErr) {
		code = string(lockErr.Code)
	}
	t.Logf("repository elapsed=%s context_deadline_exceeded=%t code=%s pool_waits=%d pool_wait_time=%s",
		got.elapsed, got.deadlineExpired, code, poolWaits, poolWaitTime)

	// Keep timing failures nonfatal so cleanup and recovery still run.
	if got.elapsed > targetReturnTime {
		t.Logf("WARNING: repository elapsed=%s exceeded target=%s", got.elapsed, targetReturnTime)
	}
	if got.elapsed > maxReturnTime {
		t.Errorf("repository elapsed=%s exceeded integration test limit=%s", got.elapsed, maxReturnTime)
	}

	// Clean up a token even if a regression returned one unexpectedly.
	cleanupToken := func(token string) {
		t.Helper()
		if token == "" {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), preparationLockTimeout)
		defer cancel()
		if waitingRepo.ReleasePiMMPreparationLock(cleanupCtx, period, id, token) != nil {
			t.Error("test lock cleanup failed")
		}
	}
	cleanupToken(got.acquisition.LockToken)
	require.True(t, rollbackErr == nil, "blocker rollback failed")
	assertNoRecord("a lock record remained after blocker rollback")
	require.True(t, got.err != nil, "competing acquire unexpectedly succeeded")
	require.True(t, got.acquisition.LockToken == "", "competing acquire returned a token")
	require.True(t, got.deadlineExpired, "competing acquire returned before its context expired")
	require.Zero(t, poolWaits, "competing acquire waited for a pool slot")
	require.Equal(t, string(repository.PreparationUnavailable), code)
	require.True(t, lockErr.Temporary, "deadline error should be temporary")

	recovered, err := waitingRepo.AcquirePiMMPreparationLock(ctx, period, *profile)
	require.True(t, err == nil, "regular acquire after cancellation failed")
	defer cleanupToken(recovered.LockToken)
	require.True(t, validPreparationLockToken(recovered.LockToken), "regular acquire returned an invalid token")
	err = waitingRepo.ReleasePiMMPreparationLock(ctx, period, id, recovered.LockToken)
	require.True(t, err == nil, "regular release after cancellation failed")
	assertNoRecord("a lock record remained after regular release")
}
