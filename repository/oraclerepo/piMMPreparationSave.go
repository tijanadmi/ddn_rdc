package oraclerepo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	goOra "github.com/sijms/go-ora/v2"
	"github.com/sijms/go-ora/v2/network"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

const preparationSaveGroupKeyTemplate = `DATIZV = TO_DATE(:%d, 'YYYY-MM-DD"T"HH24:MI:SS') AND ID_S_TIPD = :%d AND ID1 = TO_NUMBER(:%d)`
const preparationSaveGroupKeySQL = `DATIZV = TO_DATE(:1, 'YYYY-MM-DD"T"HH24:MI:SS') AND ID_S_TIPD = :2 AND ID1 = TO_NUMBER(:3)`
const preparationSaveItemKeySQL = `ID_PI_DD = TO_NUMBER(:1)`
const preparationT3SaveVisibility = ` AND (VREZAV IS NOT NULL OR DATIZV >= TO_DATE(:4, 'YYYY-MM-DD'))`

type preparationSaveRow struct {
	key     models.PreparationEventKey
	itemID  string
	changes []models.PreparationFieldChange
}

type preparationSaveColumnChange struct {
	column string
	change models.PreparationFieldChange
}

type preparationSaveUpdate struct {
	row     preparationSaveRow
	changes []preparationSaveColumnChange
}

func saveError(code repository.PreparationSaveErrorCode) *repository.PreparationSaveError {
	return &repository.PreparationSaveError{Code: code}
}

func classifyPreparationSaveError(ctx context.Context, err error) *repository.PreparationSaveError {
	var ora *network.OracleError
	if errors.As(err, &ora) && (ora.ErrCode == 60 || ora.ErrCode == 54) {
		return saveError(repository.PreparationSaveBusy)
	}
	var lock *repository.PreparationLockError
	if !errors.As(err, &lock) {
		lock = preparationLockError(ctx, err)
	}
	switch lock.Code {
	case repository.PreparationForbidden:
		return saveError(repository.PreparationSaveForbidden)
	case repository.PreparationAmbiguous:
		return saveError(repository.PreparationSaveAmbiguous)
	case repository.PreparationLockInvalid, repository.PreparationProfileChanged:
		return saveError(repository.PreparationSaveInvalidLock)
	case repository.PreparationLockBusy:
		return saveError(repository.PreparationSaveBusy)
	case repository.PreparationInvalidInput:
		return saveError(repository.PreparationSaveInvalidRequest)
	case repository.PreparationUnavailable:
		return &repository.PreparationSaveError{Code: repository.PreparationSaveUnavailable, Temporary: true}
	case repository.PreparationCanceled:
		return saveError(repository.PreparationSaveCanceled)
	default:
		return saveError(repository.PreparationSaveInternal)
	}
}

func preparationSaveProfile(ctx context.Context, tx *sql.Tx, idUser int64) (*models.PGIMonthlyAuthorization, error) {
	user, err := queryAuthUser(ctx, tx, authUserByID, idUser)
	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, repository.ErrInactiveUser) {
		return nil, saveError(repository.PreparationSaveInactiveUser)
	}
	if err != nil {
		return nil, classifyPreparationSaveError(ctx, err)
	}
	if user.IDUser != idUser {
		return nil, saveError(repository.PreparationSaveInternal)
	}
	if !slices.ContainsFunc(user.Roles, func(role models.Role) bool { return role.Code == "PGI" }) {
		return nil, saveError(repository.PreparationSaveForbidden)
	}
	profile, err := queryPGIMonthlyAuthorization(ctx, tx, idUser)
	switch {
	case errors.Is(err, repository.ErrNoPGIMonthlyProfile):
		return nil, saveError(repository.PreparationSaveForbidden)
	case errors.Is(err, repository.ErrAmbiguousPGIMonthlyProfile):
		return nil, saveError(repository.PreparationSaveAmbiguous)
	case err != nil:
		return nil, classifyPreparationSaveError(ctx, err)
	}
	return profile, nil
}

func (m *OracleDBRepo) SavePiMMPreparation(ctx context.Context, idUser int64, batch models.PreparationSaveBatch) (models.PreparationSaveResult, error) {
	var empty models.PreparationSaveResult
	if idUser <= 0 {
		return empty, saveError(repository.PreparationSaveInactiveUser)
	}
	if err := validatePreparationSaveBatch(batch); err != nil {
		return empty, err
	}
	tx, err := m.DB.BeginTx(ctx, nil)
	if err != nil {
		return empty, classifyPreparationSaveError(ctx, err)
	}
	defer tx.Rollback()

	result, err := savePiMMPreparation(ctx, tx, idUser, batch)
	if err != nil {
		return empty, err
	}
	if err = tx.Commit(); err != nil {
		return empty, &repository.PreparationSaveError{
			Code:        repository.PreparationSaveCommitFailed,
			OperationID: result.OperationID,
			Temporary:   classifyPreparationSaveError(ctx, err).Temporary,
		}
	}
	return result, nil
}

func savePiMMPreparation(ctx context.Context, tx *sql.Tx, idUser int64, batch models.PreparationSaveBatch) (models.PreparationSaveResult, error) {
	var result models.PreparationSaveResult
	profile, err := preparationSaveProfile(ctx, tx, idUser)
	if err != nil {
		return result, err
	}
	if expected, bound := repository.ExpectedPreparationIdentity(ctx); bound && !expected.Matches(*profile) {
		return result, repository.ErrPreparationIdentityMismatch
	}
	if err := checkPiMMPreparationLock(ctx, tx, batch.Period, idUser, batch.LockToken); err != nil {
		return result, classifyPreparationSaveError(ctx, err)
	}
	// CHECK_LOCK resolves current rights itself. Verify the held lock still
	// corresponds to the profile whose column permissions this save uses.
	date, _ := preparationLockDate(batch.Period)
	if _, err := confirmPreparationLock(ctx, tx, batch.Period, date, *profile, batch.LockToken); err != nil {
		var lock *repository.PreparationLockError
		if errors.As(err, &lock) && lock.Code == repository.PreparationProfileChanged {
			return result, saveError(repository.PreparationSaveInvalidLock)
		}
		return result, classifyPreparationSaveError(ctx, err)
	}

	rows, err := lockPreparationSaveRows(ctx, tx, batch)
	if err != nil {
		return result, err
	}
	updates := make([]preparationSaveUpdate, 0, len(rows))
	for _, row := range rows {
		update, err := validatePreparationSaveRow(ctx, tx, row, profile.SifraKom)
		if err != nil {
			return result, err
		}
		if len(update.changes) != 0 {
			updates = append(updates, update)
		}
	}
	if len(updates) == 0 {
		return result, nil
	}

	operation, err := uuid.NewRandom()
	if err != nil {
		return result, saveError(repository.PreparationSaveInternal)
	}
	operationID := operation.String()
	for _, update := range updates {
		if err := writePreparationSaveRow(ctx, tx, update, *profile, operationID); err != nil {
			return models.PreparationSaveResult{}, err
		}
		if update.row.itemID == "" {
			result.EventsChanged++
		} else {
			result.ItemsChanged++
		}
		result.FieldsChanged += len(update.changes)
	}
	result.OperationID = &operationID
	return result, nil
}

func preparationSaveGroupArgs(key models.PreparationEventKey) []any {
	return []any{key.Datizv, key.Tipd, key.ID1}
}

func preparationSaveTargetError(ctx context.Context, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return saveError(repository.PreparationSaveInvalidTarget)
	}
	return classifyPreparationSaveError(ctx, err)
}

func lockPreparationSaveRows(ctx context.Context, tx *sql.Tx, batch models.PreparationSaveBatch) ([]preparationSaveRow, error) {
	events := slices.Clone(batch.Events)
	slices.SortFunc(events, func(a, b models.PreparationEventChanges) int {
		if order := strings.Compare(a.Key.Datizv, b.Key.Datizv); order != 0 {
			return order
		}
		return comparePreparationSaveID(a.Key.ID1, b.Key.ID1)
	})
	rows := make([]preparationSaveRow, 0, len(events))
	items := make([]preparationSaveRow, 0)
	// Lock base headers first. The view is used only to identify members, never
	// as the locking or update target.
	for _, event := range events {
		var found int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM PGI.PI_DDD WHERE `+preparationSaveGroupKeySQL+
			` FOR UPDATE OF DATIZM WAIT 5`, preparationSaveGroupArgs(event.Key)...).Scan(&found)
		if err != nil {
			return nil, preparationSaveTargetError(ctx, err)
		}
		rows = append(rows, preparationSaveRow{key: event.Key, changes: event.Changes})
		for _, item := range event.Items {
			items = append(items, preparationSaveRow{key: event.Key, itemID: item.IDPiDD, changes: item.Changes})
		}
	}
	for _, event := range events {
		if batch.Tipd == 4 {
			var found int
			err := tx.QueryRowContext(ctx, `SELECT 1 FROM PGI.PI_T4_MM_PRIP_V WHERE `+preparationSaveGroupKeySQL+
				` FETCH FIRST 1 ROW ONLY`, preparationSaveGroupArgs(event.Key)...).Scan(&found)
			if err != nil {
				return nil, preparationSaveTargetError(ctx, err)
			}
		} else if len(event.Items) == 0 {
			// A header-only edit still needs one qualifying detail. Lock its witness
			// in the same global ID order and recheck it after locking.
			predicate, args := preparationSaveVisibility(batch, event.Key)
			var witness sql.NullString
			err := tx.QueryRowContext(ctx, `SELECT TO_CHAR(MIN(ID_PI_DD),'TM9') FROM PGI.PI_MM_PRIP_V WHERE `+
				predicate, args...).Scan(&witness)
			if err != nil {
				return nil, preparationSaveTargetError(ctx, err)
			}
			if !witness.Valid || !validPreparationSaveID(witness.String, 19) {
				return nil, saveError(repository.PreparationSaveInvalidTarget)
			}
			items = append(items, preparationSaveRow{key: event.Key, itemID: witness.String})
		}
	}
	slices.SortFunc(items, func(a, b preparationSaveRow) int { return comparePreparationSaveID(a.itemID, b.itemID) })
	for _, item := range items {
		var found int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM PGI.PI_DD WHERE `+preparationSaveItemKeySQL+
			` FOR UPDATE OF DATIZM WAIT 5`, item.itemID).Scan(&found)
		if err != nil {
			return nil, preparationSaveTargetError(ctx, err)
		}
		predicate, args := preparationSaveVisibility(batch, item.key)
		predicate += fmt.Sprintf(" AND ID_PI_DD = TO_NUMBER(:%d)", len(args)+1)
		args = append(args, item.itemID)
		err = tx.QueryRowContext(ctx, `SELECT 1 FROM PGI.PI_MM_PRIP_V WHERE `+predicate+
			` FETCH FIRST 1 ROW ONLY`, args...).Scan(&found)
		if err != nil {
			return nil, preparationSaveTargetError(ctx, err)
		}
	}
	return append(rows, items...), nil
}

func preparationSaveVisibility(batch models.PreparationSaveBatch, key models.PreparationEventKey) (string, []any) {
	args := preparationSaveGroupArgs(key)
	// The validated full key already lies in the requested monthly interval.
	if batch.Tipd == 3 {
		lastDay := time.Date(batch.Period.Year, time.Month(batch.Period.Month)+1, 0, 0, 0, 0, 0, time.UTC)
		return preparationSaveGroupKeySQL + preparationT3SaveVisibility, append(args, lastDay.Format(time.DateOnly))
	}
	return preparationSaveGroupKeySQL, args
}

func (row preparationSaveRow) target(offset int) (table, where string, args []any) {
	if row.itemID == "" {
		return "PGI.PI_DDD", fmt.Sprintf(preparationSaveGroupKeyTemplate, offset+1, offset+2, offset+3), preparationSaveGroupArgs(row.key)
	}
	return "PGI.PI_DD", fmt.Sprintf("ID_PI_DD = TO_NUMBER(:%d)", offset+1), []any{row.itemID}
}

func validatePreparationSaveRow(ctx context.Context, tx *sql.Tx, row preparationSaveRow, commission string) (preparationSaveUpdate, error) {
	update := preparationSaveUpdate{row: row}
	for _, change := range row.changes {
		column := preparationSaveColumn(change.Field, commission, row.key.Tipd, row.itemID != "")
		if column == "" {
			return update, saveError(repository.PreparationSaveFieldForbidden)
		}
		if !changedPreparationSaveValue(change) {
			continue
		}
		if change.Original != nil && !utf8.ValidString(*change.Original) {
			return update, saveError(repository.PreparationSaveInvalidValue)
		}
		matches, err := preparationSaveOriginalMatches(ctx, tx, row, column, change)
		if err != nil {
			return update, preparationSaveTargetError(ctx, err)
		}
		if !matches {
			conflict := &models.PreparationSaveConflict{Key: row.key, Field: change.Field}
			if row.itemID != "" {
				conflict.IDPiDD = &row.itemID
			}
			return update, &repository.PreparationSaveError{Code: repository.PreparationSaveOriginalConflict, Conflict: conflict}
		}
		if !validPreparationSaveValue(change.Field, change.New, row.key.Tipd) {
			return update, saveError(repository.PreparationSaveInvalidValue)
		}
		if change.Field == models.PreparationSaveEventType && change.New != nil {
			var found int
			err := tx.QueryRowContext(ctx, `SELECT 1 FROM PGI.S_VRPD WHERE ID = TO_NUMBER(:1)
    AND ID_S_TIPD = :2 AND UPPER(STATUS) = 'A'`, *change.New, row.key.Tipd).Scan(&found)
			if errors.Is(err, sql.ErrNoRows) {
				return update, saveError(repository.PreparationSaveInvalidValue)
			}
			if err != nil {
				return update, classifyPreparationSaveError(ctx, err)
			}
		}
		update.changes = append(update.changes, preparationSaveColumnChange{column, change})
	}
	return update, nil
}

func preparationSaveOriginalMatches(ctx context.Context, tx *sql.Tx, row preparationSaveRow, column string, change models.PreparationFieldChange) (bool, error) {
	table, where, args := row.target(0)
	if change.Field == models.PreparationSaveText {
		predicate := column + " IS NULL"
		if change.Original != nil {
			if *change.Original == "" {
				predicate = column + " IS NOT NULL AND DBMS_LOB.GETLENGTH(" + column + ") = 0"
			} else {
				_, where, _ = row.target(1)
				predicate = "DBMS_LOB.COMPARE(" + column + ", :1) = 0"
				args = append([]any{goOra.Clob{String: *change.Original, Valid: true}}, args...)
			}
		}
		var matches int
		err := tx.QueryRowContext(ctx, "SELECT CASE WHEN "+predicate+" THEN 1 ELSE 0 END FROM "+table+" WHERE "+where, args...).Scan(&matches)
		return matches == 1, err
	}
	expression := column
	if change.Field == models.PreparationSaveEventType {
		expression = "TO_CHAR(" + column + ", 'TM9')"
	}
	var current sql.NullString
	err := tx.QueryRowContext(ctx, "SELECT "+expression+" FROM "+table+" WHERE "+where, args...).Scan(&current)
	matches := !current.Valid && change.Original == nil ||
		current.Valid && change.Original != nil && current.String == *change.Original
	return matches, err
}

func writePreparationSaveRow(ctx context.Context, tx *sql.Tx, update preparationSaveUpdate, profile models.PGIMonthlyAuthorization, operationID string) error {
	table, where, key := update.row.target(len(update.changes))
	sets := make([]string, 0, len(update.changes)+1)
	args := make([]any, 0, len(key)+len(update.changes))
	for i, field := range update.changes {
		bind := fmt.Sprintf(":%d", i+1)
		var value any
		if field.change.New != nil {
			value = *field.change.New
			if field.change.Field == models.PreparationSaveText {
				value = goOra.Clob{String: *field.change.New, Valid: true}
			}
		}
		if field.change.Field == models.PreparationSaveEventType {
			bind = "TO_NUMBER(" + bind + ")"
		}
		sets = append(sets, field.column+" = "+bind)
		args = append(args, value)
	}
	sets = append(sets, "DATIZM = SYSDATE")
	args = append(args, key...)
	execResult, err := tx.ExecContext(ctx, "UPDATE "+table+" SET "+strings.Join(sets, ", ")+" WHERE "+where, args...)
	if err != nil {
		return classifyPreparationSaveError(ctx, err)
	}
	affected, err := execResult.RowsAffected()
	if err != nil || affected != 1 {
		return saveError(repository.PreparationSaveInternal)
	}
	for _, field := range update.changes {
		if err := insertPreparationSaveHistory(ctx, tx, update.row, profile, operationID, field); err != nil {
			return err
		}
	}
	return nil
}

func appendPreparationHistoryLOB(args []any, value *string) ([]any, string) {
	switch {
	case value == nil:
		return args, "NULL"
	case *value == "":
		return args, "EMPTY_CLOB()"
	default:
		return append(args, goOra.Clob{String: *value, Valid: true}), fmt.Sprintf(":%d", len(args)+1)
	}
}

func insertPreparationSaveHistory(ctx context.Context, tx *sql.Tx, row preparationSaveRow, profile models.PGIMonthlyAuthorization, operationID string, field preparationSaveColumnChange) error {
	table, columns, values := "PGI.PI_DD_HIST", "ID_PI_DD", "TO_NUMBER(:1)"
	args := []any{row.itemID}
	if row.itemID == "" {
		table, columns, values = "PGI.PI_DDD_HIST", "DATIZV, ID_S_TIPD, ID1",
			`TO_DATE(:1, 'YYYY-MM-DD"T"HH24:MI:SS'), :2, TO_NUMBER(:3)`
		args = preparationSaveGroupArgs(row.key)
	}
	next := len(args) + 1
	values += fmt.Sprintf(", :%d, :%d, :%d, :%d", next, next+1, next+2, next+3)
	args = append(args, profile.IDUser, profile.IDKor, profile.IDSKom, field.column)
	args, old := appendPreparationHistoryLOB(args, field.change.Original)
	args, newValue := appendPreparationHistoryLOB(args, field.change.New)
	values += fmt.Sprintf(", %s, %s, 'U', SYSTIMESTAMP, 'WEB', :%d", old, newValue, len(args)+1)
	args = append(args, operationID)
	result, err := tx.ExecContext(ctx, "INSERT INTO "+table+" ("+columns+
		", ID_USER, ID_KOR, ID_S_KOM, NAZIV_POLJA, STARA_VREDNOST, NOVA_VREDNOST, TIP_AKCIJE, DATIZM, IZVOR, ID_OPERACIJE) VALUES ("+values+")", args...)
	if err != nil {
		return classifyPreparationSaveError(ctx, err)
	}
	affected, err := result.RowsAffected()
	if err != nil || affected != 1 {
		return saveError(repository.PreparationSaveInternal)
	}
	return nil
}

func (m *OracleDBRepo) ListPiMMPreparationEventTypes(ctx context.Context, tipd int) ([]models.PreparationEventType, error) {
	if tipd < 1 || tipd > 3 {
		return nil, saveError(repository.PreparationSaveInvalidRequest)
	}
	rows, err := m.DB.QueryContext(ctx, `SELECT TO_CHAR(ID,'TM9'), SIFRA, NAZIV FROM PGI.S_VRPD
  WHERE ID_S_TIPD = :1 AND UPPER(STATUS) = 'A' ORDER BY SORTR, ID`, tipd)
	if err != nil {
		return nil, classifyPreparationSaveError(ctx, err)
	}
	defer rows.Close()
	result := make([]models.PreparationEventType, 0)
	for rows.Next() {
		var value models.PreparationEventType
		if err := ScanSafe(rows, &value.ID, &value.Sifra, &value.Naziv); err != nil {
			return nil, classifyPreparationSaveError(ctx, err)
		}
		result = append(result, value)
	}
	if err := rows.Err(); err != nil {
		return nil, classifyPreparationSaveError(ctx, err)
	}
	return result, nil
}
