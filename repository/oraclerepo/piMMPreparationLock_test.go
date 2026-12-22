package oraclerepo

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	goOra "github.com/sijms/go-ora/v2"
	"github.com/sijms/go-ora/v2/network"
	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/internal/testsupport/preparationsave"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

const fixtureLockToken = "0123456789ABCDEF0123456789ABCDEF"

type preparationLockDriver struct {
	authQuery
	exec      func(string, []driver.NamedValue) error
	calls     []string
	commitErr error
}

func (d *preparationLockDriver) Connect(context.Context) (driver.Conn, error) { return d, nil }
func (d *preparationLockDriver) Begin() (driver.Tx, error) {
	d.calls = append(d.calls, "begin")
	return d, nil
}
func (d *preparationLockDriver) Commit() error {
	d.calls = append(d.calls, "commit")
	return d.commitErr
}
func (d *preparationLockDriver) Rollback() error {
	d.calls = append(d.calls, "rollback")
	return nil
}
func (d *preparationLockDriver) CheckNamedValue(*driver.NamedValue) error { return nil }
func (d *preparationLockDriver) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	d.calls = append(d.calls, "exec")
	return nil, d.exec(query, args)
}
func (d *preparationLockDriver) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	d.calls = append(d.calls, "query")
	return d.authQuery.QueryContext(ctx, query, args)
}

func lockTestRepo(t *testing.T, d *preparationLockDriver) *OracleDBRepo {
	t.Helper()
	db := sql.OpenDB(d)
	t.Cleanup(func() { _ = db.Close() })
	return &OracleDBRepo{DB: db}
}

func lockTestRows(values ...[]driver.Value) driver.Rows {
	return &authRows{columns: []string{"owner_name", "seconds"}, values: values}
}

func requireLockCode(t *testing.T, err error, code repository.PreparationLockErrorCode) {
	t.Helper()
	var lockErr *repository.PreparationLockError
	require.ErrorAs(t, err, &lockErr)
	require.Equal(t, code, lockErr.Code)
	require.Equal(t, string(code), err.Error())
}

func TestPreparationLockStatus(t *testing.T) {
	for _, tc := range []struct {
		name, owner string
		seconds     int
		active      bool
	}{
		{name: "free"},
		{name: "expired"},
		{name: "full name", owner: "Test User", seconds: 299, active: true},
		{name: "username fallback", owner: "test.user", seconds: 0, active: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			period := models.PreparationLockPeriod{Year: 2099, Month: 1}
			profile := models.PGIMonthlyAuthorization{IDSKom: 2}
			d := &preparationLockDriver{authQuery: func(query string, args []driver.NamedValue) (driver.Rows, error) {
				require.NotContains(t, query, "LOCK_TOKEN")
				require.NotContains(t, query, "FOR UPDATE")
				require.Contains(t, query, "COALESCE(TRIM(u.FULL_NAME), u.USERNAME)")
				require.Contains(t, query, "u.ID = l.ID_USER")
				require.Contains(t, query, "l.DAT_EXPIRE > SYSTIMESTAMP")
				require.Contains(t, query, "l.DAT_EXPIRE - SYSTIMESTAMP")
				require.Contains(t, query, "GREATEST(0, FLOOR(")
				require.Len(t, args, 2)
				require.Equal(t, "2099-01-01", args[0].Value)
				require.Equal(t, profile.IDSKom, args[1].Value)
				if tc.active {
					return lockTestRows([]driver.Value{tc.owner, int64(tc.seconds)}), nil
				}
				return lockTestRows(), nil
			}}
			got, err := lockTestRepo(t, d).GetPiMMPreparationLock(context.Background(), period, profile)
			require.NoError(t, err)
			require.Equal(t, period, got.Period)
			require.Equal(t, tc.active, got.Locked)
			if tc.active {
				require.Equal(t, &models.PreparationLockOwner{FullName: tc.owner}, got.Owner)
				require.Equal(t, &tc.seconds, got.ExpiresInSeconds)
			} else {
				require.Nil(t, got.Owner)
				require.Nil(t, got.ExpiresInSeconds)
			}
			payload, err := json.Marshal(got)
			require.NoError(t, err)
			require.NotContains(t, string(payload), "lockToken")
			require.Equal(t, []string{"query"}, d.calls)
		})
	}
}

func TestPreparationLockAcquire(t *testing.T) {
	for _, tc := range []struct {
		name, token                 string
		execErr, readErr, commitErr error
		mismatch                    bool
		code                        repository.PreparationLockErrorCode
		calls                       []string
	}{
		{name: "success", token: fixtureLockToken, calls: []string{"begin", "exec", "query", "commit"}},
		{name: "empty output", code: repository.PreparationInvalidOutToken, calls: []string{"begin", "exec", "rollback"}},
		{name: "invalid output", token: strings.Repeat("G", 32), code: repository.PreparationInvalidOutToken, calls: []string{"begin", "exec", "rollback"}},
		{name: "occupied including same user", execErr: &network.OracleError{ErrCode: 20052}, code: repository.PreparationLockOccupied, calls: []string{"begin", "exec", "rollback"}},
		{name: "read failure", token: fixtureLockToken, readErr: errors.New("private"), code: repository.PreparationInternal, calls: []string{"begin", "exec", "query", "rollback"}},
		{name: "profile changed", token: fixtureLockToken, mismatch: true, code: repository.PreparationProfileChanged, calls: []string{"begin", "exec", "query", "rollback"}},
		{name: "commit failure", token: fixtureLockToken, commitErr: errors.New("private"), code: repository.PreparationCommitFailed, calls: []string{"begin", "exec", "query", "commit"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			profile := models.PGIMonthlyAuthorization{IDUser: 42, IDKor: 311, IDSKom: 2}
			d := &preparationLockDriver{
				commitErr: tc.commitErr,
				exec: func(query string, args []driver.NamedValue) error {
					require.Equal(t, acquirePreparationLock, query)
					require.Len(t, args, 3)
					require.Equal(t, "2099-01-01", args[0].Value)
					require.Equal(t, profile.IDUser, args[1].Value)
					out, ok := args[2].Value.(goOra.Out)
					require.True(t, ok)
					require.Equal(t, 64, out.Size)
					require.False(t, out.In)
					*(out.Dest.(*string)) = tc.token
					return tc.execErr
				},
				authQuery: func(query string, args []driver.NamedValue) (driver.Rows, error) {
					require.Equal(t, preparationLockConfirmationQuery, query)
					require.Len(t, args, 5)
					require.Equal(t, profile.IDSKom, args[1].Value)
					require.Equal(t, profile.IDUser, args[2].Value)
					require.Equal(t, profile.IDKor, args[3].Value)
					require.True(t, args[4].Value == fixtureLockToken, "unexpected token bind")
					if tc.readErr != nil {
						return nil, tc.readErr
					}
					if tc.mismatch {
						return lockTestRows(), nil
					}
					return lockTestRows([]driver.Value{"Test User", int64(299)}), nil
				},
			}
			got, err := lockTestRepo(t, d).AcquirePiMMPreparationLock(context.Background(), models.PreparationLockPeriod{Year: 2099, Month: 1}, profile)
			require.Equal(t, tc.calls, d.calls)
			if tc.code != "" {
				requireLockCode(t, err, tc.code)
				require.Equal(t, models.PreparationLockAcquisition{}, got)
			} else {
				require.NoError(t, err)
				require.True(t, got.LockToken == fixtureLockToken, "unexpected token")
				require.True(t, got.Locked)
			}
		})
	}
}

func TestPreparationLockHeartbeatReleaseAndCheck(t *testing.T) {
	ctx := context.Background()
	period := models.PreparationLockPeriod{Year: 2099, Month: 1}
	profile := models.PGIMonthlyAuthorization{IDUser: 42, IDKor: 311, IDSKom: 2}
	var procedures []string
	d := &preparationLockDriver{
		exec: func(query string, args []driver.NamedValue) error {
			procedures = append(procedures, query)
			require.Len(t, args, 3)
			require.Equal(t, "2099-01-01", args[0].Value)
			require.Equal(t, profile.IDUser, args[1].Value)
			require.True(t, args[2].Value == fixtureLockToken, "unexpected token bind")
			return nil
		},
		authQuery: func(query string, args []driver.NamedValue) (driver.Rows, error) {
			require.Equal(t, preparationLockConfirmationQuery, query)
			require.Len(t, args, 5)
			require.Equal(t, profile.IDKor, args[3].Value)
			return lockTestRows([]driver.Value{"Test User", int64(299)}), nil
		},
	}
	repo := lockTestRepo(t, d)
	state, err := repo.HeartbeatPiMMPreparationLock(ctx, period, profile, fixtureLockToken)
	require.NoError(t, err)
	require.True(t, state.Locked)
	require.Equal(t, []string{"begin", "exec", "query", "commit"}, d.calls)
	d.calls = nil
	for i := 0; i < 2; i++ {
		require.NoError(t, repo.ReleasePiMMPreparationLock(ctx, period, profile.IDUser, fixtureLockToken))
	}
	require.Equal(t, []string{"begin", "exec", "commit", "begin", "exec", "commit"}, d.calls)
	d.calls = nil
	tx, err := repo.DB.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	require.NoError(t, checkPiMMPreparationLock(ctx, tx, period, profile.IDUser, fixtureLockToken))
	require.Equal(t, []string{"begin", "exec"}, d.calls)
	require.NoError(t, tx.Rollback())
	require.Equal(t, []string{"begin", "exec", "rollback"}, d.calls)
	require.Equal(t, []string{heartbeatPreparationLock, releasePreparationLock, releasePreparationLock, checkPreparationLock}, procedures)
}

func TestPreparationLockErrors(t *testing.T) {
	for code, want := range map[int]repository.PreparationLockErrorCode{
		20051: repository.PreparationForbidden, 20052: repository.PreparationLockOccupied,
		20053: repository.PreparationLockInvalid, 20054: repository.PreparationAmbiguous,
		20055: repository.PreparationInvalidInput, 30006: repository.PreparationLockBusy,
		1: repository.PreparationInternal,
	} {
		err := fmt.Errorf("private bind %s: %w", fixtureLockToken, &network.OracleError{ErrCode: code})
		requireLockCode(t, preparationLockError(context.Background(), err), want)
	}
	unavailable := preparationLockError(context.Background(), driver.ErrBadConn)
	requireLockCode(t, unavailable, repository.PreparationUnavailable)
	require.True(t, unavailable.Temporary)
}

func verifyPreparationLockTestTarget(ctx context.Context, db *sql.DB, target string) error {
	return preparationsave.VerifyTED(ctx, db, target)
}

func TestPreparationLockTestTarget(t *testing.T) {
	fields := []string{"DB_NAME", "DB_UNIQUE_NAME", "CON_NAME", "SERVICE_NAME", "SERVER_HOST", "SESSION_USER"}
	valid := []driver.Value{"emsdb", "EMSCDB", "EMSDB", "EMSDB.EMS.LOCAL", "emsdb19ctest", "ted"}
	for _, field := range append([]string{"valid"}, fields...) {
		t.Run(field, func(t *testing.T) {
			values := append([]driver.Value(nil), valid...)
			for i, name := range fields {
				if name == field {
					values[i] = "unexpected"
				}
			}
			db := sql.OpenDB(authQuery(func(query string, _ []driver.NamedValue) (driver.Rows, error) {
				for _, name := range fields {
					require.Contains(t, query, "SYS_CONTEXT('USERENV','"+name+"')")
				}
				return &authRows{columns: fields, values: [][]driver.Value{values}}, nil
			}))
			defer db.Close()
			err := verifyPreparationLockTestTarget(context.Background(), db, "EMSDB19CTEST")
			if field == "valid" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, "Oracle "+field+";")
			}
		})
	}

	t.Run("invalid configured target", func(t *testing.T) {
		require.ErrorContains(t, verifyPreparationLockTestTarget(context.Background(), nil, "other-host"), "TIS_ORACLE_TEST_LOCK_TARGET")
	})
	t.Run("query failure", func(t *testing.T) {
		db := sql.OpenDB(authQuery(func(string, []driver.NamedValue) (driver.Rows, error) {
			return nil, errors.New("query failed")
		}))
		defer db.Close()
		require.EqualError(t, verifyPreparationLockTestTarget(context.Background(), db, "emsdb19ctest"), "Oracle safety preflight failed")
	})
}

func TestPiMMPreparationLockIntegration(t *testing.T) {
	if os.Getenv("TIS_ORACLE_TEST") != "1" || os.Getenv("TIS_ORACLE_TEST_LOCK") != "1" {
		t.Skip("requires explicit Oracle and lock integration opt-in")
	}

	periodTime, err := time.Parse("2006-01", os.Getenv("TIS_ORACLE_TEST_LOCK_PERIOD"))
	require.NoError(t, err, "set a dedicated test month (YYYY-MM)")
	period := models.PreparationLockPeriod{Year: periodTime.Year(), Month: int(periodTime.Month())}
	date, err := preparationLockDate(period)
	require.NoError(t, err)
	id, err := strconv.ParseInt(os.Getenv("TIS_ORACLE_TEST_USER_ID"), 10, 64)
	require.NoError(t, err)
	require.Positive(t, id)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	repo, ok := testRepo.(*OracleDBRepo)
	require.True(t, ok)

	require.NoError(t, verifyPreparationLockTestTarget(ctx, repo.DB, os.Getenv("TIS_ORACLE_TEST_LOCK_TARGET")))
	profile, err := repo.GetPGIMonthlyAuthorization(ctx, id)
	require.True(t, err == nil && profile != nil, "test user needs an authorized profile")
	var existing int
	require.True(t, repo.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM PGI.PI_MM_LOCK WHERE PERIOD = TO_DATE(:1, 'YYYY-MM-DD') AND ID_S_KOM = :2`, date, profile.IDSKom).Scan(&existing) == nil, "lock fixture preflight failed")
	require.Zero(t, existing, "use a dedicated month without an existing lock record")
	state, err := repo.GetPiMMPreparationLock(ctx, period, *profile)
	require.NoError(t, err)
	require.False(t, state.Locked)
	acquired, err := repo.AcquirePiMMPreparationLock(ctx, period, *profile)
	require.NoError(t, err)
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), preparationLockTimeout)
		defer cancel()
		if err := repo.ReleasePiMMPreparationLock(cleanup, period, id, acquired.LockToken); err != nil {
			t.Error("cleanup release failed")
		}
	})
	require.True(t, validPreparationLockToken(acquired.LockToken), "unexpected token format")
	require.True(t, acquired.Locked)
	require.NotNil(t, acquired.ExpiresInSeconds)
	require.Positive(t, *acquired.ExpiresInSeconds)
	require.LessOrEqual(t, *acquired.ExpiresInSeconds, 300)
	require.NotNil(t, acquired.Owner)
	state, err = repo.GetPiMMPreparationLock(ctx, period, *profile)
	require.NoError(t, err)
	require.True(t, state.Locked)
	_, err = repo.AcquirePiMMPreparationLock(ctx, period, *profile)
	requireLockCode(t, err, repository.PreparationLockOccupied)
	state, err = repo.HeartbeatPiMMPreparationLock(ctx, period, *profile, acquired.LockToken)
	require.NoError(t, err)
	require.True(t, state.Locked)
	require.NoError(t, repo.ReleasePiMMPreparationLock(ctx, period, id, acquired.LockToken))
	require.NoError(t, repo.ReleasePiMMPreparationLock(ctx, period, id, acquired.LockToken))
	state, err = repo.GetPiMMPreparationLock(ctx, period, *profile)
	require.NoError(t, err)
	require.False(t, state.Locked)
}

func TestBoundPreparationLockRejectsProfileChangeBeforeMutation(t *testing.T) {
	profile := models.PGIMonthlyAuthorization{IDUser: 7, IDKor: 311, IDSKom: 2}
	ctx := repository.WithPreparationIdentity(context.Background(), repository.PreparationIdentity{IDUser: 7, IDKor: 311, IDSKom: 2})
	period := models.PreparationLockPeriod{Year: 2099, Month: 1}
	for _, operation := range []string{"acquire", "heartbeat"} {
		t.Run(operation, func(t *testing.T) {
			db := &preparationLockDriver{
				authQuery: func(query string, _ []driver.NamedValue) (driver.Rows, error) {
					require.Equal(t, pgiMonthlyAuthorizationQuery, query)
					return &authRows{columns: make([]string, 5), values: [][]driver.Value{{int64(999), "TIS", int64(2), "2", "ZAM"}}}, nil
				},
				exec: func(string, []driver.NamedValue) error {
					t.Fatal("lock procedure must not execute for a changed profile")
					return nil
				},
			}
			repo := lockTestRepo(t, db)
			var err error
			if operation == "acquire" {
				_, err = repo.AcquirePiMMPreparationLock(ctx, period, profile)
			} else {
				_, err = repo.HeartbeatPiMMPreparationLock(ctx, period, profile, fixtureLockToken)
			}
			require.ErrorIs(t, err, repository.ErrPreparationIdentityMismatch)
			require.Equal(t, []string{"begin", "query", "rollback"}, db.calls)
		})
	}
}
