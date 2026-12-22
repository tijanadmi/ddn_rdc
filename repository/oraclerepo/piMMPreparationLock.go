package oraclerepo

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"time"

	goOra "github.com/sijms/go-ora/v2"
	"github.com/sijms/go-ora/v2/network"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

const preparationLockTimeout = 10 * time.Second
const preparationLockTokenBufferSize = 64

const preparationLockStateQuery = `
SELECT owner_name,
       GREATEST(0, FLOOR(EXTRACT(DAY FROM remaining) * 86400
                      + EXTRACT(HOUR FROM remaining) * 3600
                      + EXTRACT(MINUTE FROM remaining) * 60
                      + EXTRACT(SECOND FROM remaining)))
FROM (
    SELECT COALESCE(TRIM(u.FULL_NAME), u.USERNAME) AS owner_name,
           l.DAT_EXPIRE - SYSTIMESTAMP AS remaining
    FROM PGI.PI_MM_LOCK l
    LEFT JOIN TED.TIS_USERS u ON u.ID = l.ID_USER
    WHERE l.PERIOD = TO_DATE(:1, 'YYYY-MM-DD')
      AND l.ID_S_KOM = :2
      AND l.DAT_EXPIRE > SYSTIMESTAMP`

const preparationLockStatusQuery = preparationLockStateQuery + ")"
const preparationLockConfirmationQuery = preparationLockStateQuery + `
      AND l.ID_USER = :3
      AND l.ID_KOR = :4
      AND l.LOCK_TOKEN = :5)`

const acquirePreparationLock = `BEGIN PGI.PI_MM_LOCK_PR.ACQUIRE_LOCK(TO_DATE(:1, 'YYYY-MM-DD'), :2, :3); END;`
const heartbeatPreparationLock = `BEGIN PGI.PI_MM_LOCK_PR.HEARTBEAT(TO_DATE(:1, 'YYYY-MM-DD'), :2, :3); END;`
const checkPreparationLock = `BEGIN PGI.PI_MM_LOCK_PR.CHECK_LOCK(TO_DATE(:1, 'YYYY-MM-DD'), :2, :3); END;`
const releasePreparationLock = `BEGIN PGI.PI_MM_LOCK_PR.RELEASE_LOCK(TO_DATE(:1, 'YYYY-MM-DD'), :2, :3); END;`

func preparationLockDate(period models.PreparationLockPeriod) (string, error) {
	if period.Year < 1 || period.Year > 9999 || period.Month < 1 || period.Month > 12 ||
		(period.Year == 9999 && period.Month == 12) {
		return "", &repository.PreparationLockError{Code: repository.PreparationInvalidInput}
	}
	return fmt.Sprintf("%04d-%02d-01", period.Year, period.Month), nil
}

func validPreparationLockToken(token string) bool {
	if len(token) != 32 {
		return false
	}
	var decoded [16]byte
	_, err := hex.Decode(decoded[:], []byte(token))
	return err == nil
}

func preparationLockError(ctx context.Context, err error) *repository.PreparationLockError {
	var oracle *network.OracleError
	if errors.As(err, &oracle) {
		code, known := map[int]repository.PreparationLockErrorCode{
			20051: repository.PreparationForbidden,
			20052: repository.PreparationLockOccupied,
			20053: repository.PreparationLockInvalid,
			20054: repository.PreparationAmbiguous,
			20055: repository.PreparationInvalidInput,
			30006: repository.PreparationLockBusy,
		}[oracle.ErrCode]
		if known {
			return &repository.PreparationLockError{Code: code}
		}
		switch oracle.ErrCode {
		case 1033, 1034, 1089, 1090, 3113, 3114, 3135, 12170, 12535, 12541:
			return &repository.PreparationLockError{Code: repository.PreparationUnavailable, Temporary: true}
		}
	}
	var networkError *net.OpError
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded), errors.Is(err, context.DeadlineExceeded),
		errors.Is(err, driver.ErrBadConn), errors.As(err, &networkError):
		return &repository.PreparationLockError{Code: repository.PreparationUnavailable, Temporary: true}
	case errors.Is(ctx.Err(), context.Canceled), errors.Is(err, context.Canceled):
		return &repository.PreparationLockError{Code: repository.PreparationCanceled}
	default:
		return &repository.PreparationLockError{Code: repository.PreparationInternal}
	}
}

func scanPreparationLockStatus(row *sql.Row, period models.PreparationLockPeriod) (models.PreparationLockStatus, error) {
	var owner sql.NullString
	var seconds int
	if err := row.Scan(&owner, &seconds); err != nil {
		return models.PreparationLockStatus{}, err
	}
	status := models.PreparationLockStatus{Period: period, Locked: true, ExpiresInSeconds: &seconds}
	if owner.Valid {
		status.Owner = &models.PreparationLockOwner{FullName: owner.String}
	}
	return status, nil
}

func (m *OracleDBRepo) GetPiMMPreparationLock(ctx context.Context, period models.PreparationLockPeriod, profile models.PGIMonthlyAuthorization) (models.PreparationLockStatus, error) {
	date, err := preparationLockDate(period)
	if err != nil {
		return models.PreparationLockStatus{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, preparationLockTimeout)
	defer cancel()
	status, err := scanPreparationLockStatus(m.DB.QueryRowContext(ctx, preparationLockStatusQuery, date, profile.IDSKom), period)
	if errors.Is(err, sql.ErrNoRows) {
		return models.PreparationLockStatus{Period: period}, nil
	}
	if err != nil {
		return models.PreparationLockStatus{}, preparationLockError(ctx, err)
	}
	return status, nil
}

func confirmPreparationLock(ctx context.Context, tx *sql.Tx, period models.PreparationLockPeriod, date string, profile models.PGIMonthlyAuthorization, token string) (models.PreparationLockStatus, error) {
	row := tx.QueryRowContext(ctx, preparationLockConfirmationQuery, date, profile.IDSKom, profile.IDUser, profile.IDKor, token)
	status, err := scanPreparationLockStatus(row, period)
	if errors.Is(err, sql.ErrNoRows) {
		return models.PreparationLockStatus{}, &repository.PreparationLockError{Code: repository.PreparationProfileChanged}
	}
	if err != nil {
		return models.PreparationLockStatus{}, preparationLockError(ctx, err)
	}
	return status, nil
}

func (m *OracleDBRepo) withPreparationLockTx(ctx context.Context, operation func(context.Context, *sql.Tx) error) error {
	ctx, cancel := context.WithTimeout(ctx, preparationLockTimeout)
	defer cancel()
	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return preparationLockError(ctx, err)
	}
	defer tx.Rollback()
	if err := operation(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return &repository.PreparationLockError{Code: repository.PreparationCommitFailed, Temporary: preparationLockError(ctx, err).Temporary}
	}
	return nil
}

func verifyPreparationLockIdentity(ctx context.Context, tx *sql.Tx, profile models.PGIMonthlyAuthorization) error {
	expected, bound := repository.ExpectedPreparationIdentity(ctx)
	if !bound {
		return nil
	}
	if !expected.Matches(profile) {
		return repository.ErrPreparationIdentityMismatch
	}
	current, err := queryPGIMonthlyAuthorization(ctx, tx, profile.IDUser)
	if errors.Is(err, repository.ErrNoPGIMonthlyProfile) || errors.Is(err, repository.ErrAmbiguousPGIMonthlyProfile) {
		return repository.ErrPreparationIdentityMismatch
	}
	if err != nil {
		return preparationLockError(ctx, err)
	}
	if !expected.Matches(*current) {
		return repository.ErrPreparationIdentityMismatch
	}
	return nil
}

func (m *OracleDBRepo) AcquirePiMMPreparationLock(ctx context.Context, period models.PreparationLockPeriod, profile models.PGIMonthlyAuthorization) (models.PreparationLockAcquisition, error) {
	date, err := preparationLockDate(period)
	if err != nil {
		return models.PreparationLockAcquisition{}, err
	}
	var result models.PreparationLockAcquisition
	err = m.withPreparationLockTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		if err := verifyPreparationLockIdentity(ctx, tx, profile); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, acquirePreparationLock, date, profile.IDUser,
			goOra.Out{Dest: &result.LockToken, Size: preparationLockTokenBufferSize})
		if err != nil {
			return preparationLockError(ctx, err)
		}
		if !validPreparationLockToken(result.LockToken) {
			return &repository.PreparationLockError{Code: repository.PreparationInvalidOutToken}
		}
		result.PreparationLockStatus, err = confirmPreparationLock(ctx, tx, period, date, profile, result.LockToken)
		return err
	})
	if err != nil {
		return models.PreparationLockAcquisition{}, err
	}
	return result, nil
}

func (m *OracleDBRepo) HeartbeatPiMMPreparationLock(ctx context.Context, period models.PreparationLockPeriod, profile models.PGIMonthlyAuthorization, token string) (models.PreparationLockStatus, error) {
	date, err := preparationLockDate(period)
	if err != nil {
		return models.PreparationLockStatus{}, err
	}
	var status models.PreparationLockStatus
	err = m.withPreparationLockTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		if err := verifyPreparationLockIdentity(ctx, tx, profile); err != nil {
			return err
		}
		if err := executePreparationLock(ctx, tx, heartbeatPreparationLock, date, profile.IDUser, token); err != nil {
			return err
		}
		var err error
		status, err = confirmPreparationLock(ctx, tx, period, date, profile, token)
		return err
	})
	if err != nil {
		return models.PreparationLockStatus{}, err
	}
	return status, nil
}

func (m *OracleDBRepo) ReleasePiMMPreparationLock(ctx context.Context, period models.PreparationLockPeriod, idUser int64, token string) error {
	date, err := preparationLockDate(period)
	if err != nil {
		return err
	}
	return m.withPreparationLockTx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		return executePreparationLock(ctx, tx, releasePreparationLock, date, idUser, token)
	})
}

func checkPiMMPreparationLock(ctx context.Context, tx *sql.Tx, period models.PreparationLockPeriod, idUser int64, token string) error {
	date, err := preparationLockDate(period)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, preparationLockTimeout)
	defer cancel()
	return executePreparationLock(ctx, tx, checkPreparationLock, date, idUser, token)
}

func executePreparationLock(ctx context.Context, tx *sql.Tx, procedure, date string, idUser int64, token string) error {
	if !validPreparationLockToken(token) {
		return &repository.PreparationLockError{Code: repository.PreparationLockInvalid}
	}
	if _, err := tx.ExecContext(ctx, procedure, date, idUser, token); err != nil {
		return preparationLockError(ctx, err)
	}
	return nil
}
