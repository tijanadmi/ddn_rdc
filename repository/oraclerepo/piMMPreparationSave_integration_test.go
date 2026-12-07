package oraclerepo

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	goOra "github.com/sijms/go-ora/v2"
	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/internal/testsupport/preparationsave"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

func TestPiMMPreparationSaveIntegration(t *testing.T) {
	cfg, err := preparationsave.ReadConfig(preparationsave.Repository)
	if errors.Is(err, preparationsave.ErrOptInRequired) {
		t.Skip("requires explicit Oracle repository save opt-in")
	}
	require.NoError(t, err)
	repo, ok := testRepo.(*OracleDBRepo)
	require.True(t, ok, "Oracle repository was not initialized")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	manifest, err := preparationsave.ReadManifest(ctx, repo.DB, cfg)
	require.NoError(t, err)
	users, err := preparationsave.CheckProfiles(ctx, repo)
	require.NoError(t, err)
	fixture := saveOracleFixture{repo: repo, ctx: ctx, manifest: manifest, period: models.PreparationLockPeriod{Year: 2099, Month: 6}}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var count int
		err := repo.DB.QueryRowContext(cleanup, "SELECT COUNT(*) FROM PGI.PI_MM_LOCK WHERE PERIOD = DATE '2099-06-01'").Scan(&count)
		require.True(t, err == nil && count == 0, "fixture lock cleanup verification failed")
	})
	const zam, otherZAM, vn, dv int64 = 1, 3, 2, 4
	profiles := make(map[int64]preparationsave.Profile, len(users))
	for _, user := range users {
		profiles[user.UserID] = user
	}
	tokens := map[int64]string{}
	for _, userID := range []int64{zam, vn, dv} {
		profile, err := repo.GetPGIMonthlyAuthorization(ctx, userID)
		require.True(t, err == nil && profile != nil, "cannot resolve fixture profile")
		acquired, err := repo.AcquirePiMMPreparationLock(ctx, fixture.period, *profile)
		require.True(t, err == nil, "fixture lock acquisition failed")
		t.Cleanup(func() {
			cleanup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if err := repo.ReleasePiMMPreparationLock(cleanup, fixture.period, userID, acquired.LockToken); err != nil {
				t.Error("fixture lock release failed")
			}
		})
		require.True(t, validPreparationLockToken(acquired.LockToken), "invalid token format")
		tokens[userID] = acquired.LockToken
	}

	const choice, text, description, note, eventType, duration, t4Description = models.PreparationSaveChoice, models.PreparationSaveText,
		models.PreparationSaveDescription, models.PreparationSaveNote, models.PreparationSaveEventType, models.PreparationSaveDuration, models.PreparationSaveT4Description
	val := func(s string) *string { return &s }
	change := func(field models.PreparationSaveField, previous, next *string) models.PreparationFieldChange {
		return models.PreparationFieldChange{Field: field, Original: previous, New: next}
	}
	group := func(index int, changes ...models.PreparationFieldChange) models.PreparationEventChanges {
		key := manifest.Groups[index]
		return models.PreparationEventChanges{Key: models.PreparationEventKey{Datizv: key.DatIzv, Tipd: key.Point, ID1: key.ID1}, Changes: changes}
	}
	item := func(index int, changes ...models.PreparationFieldChange) models.PreparationItemChanges {
		return models.PreparationItemChanges{IDPiDD: manifest.Items[index].ID, Changes: changes}
	}
	batch := func(user int64, tipd int, events ...models.PreparationEventChanges) models.PreparationSaveBatch {
		return models.PreparationSaveBatch{Period: fixture.period, Tipd: tipd, LockToken: tokens[user], Events: events}
	}
	save := func(t *testing.T, user int64, request models.PreparationSaveBatch) models.PreparationSaveResult {
		t.Helper()
		result, err := repo.SavePiMMPreparation(ctx, user, request)
		logSaveOracleOperation(t, result, err)
		require.NoError(t, err)
		return result
	}
	reject := func(t *testing.T, user int64, request models.PreparationSaveBatch, code repository.PreparationSaveErrorCode) *repository.PreparationSaveError {
		t.Helper()
		result, err := repo.SavePiMMPreparation(ctx, user, request)
		logSaveOracleOperation(t, result, err)
		require.Equal(t, models.PreparationSaveResult{}, result)
		return requireSaveCode(t, err, code)
	}
	before := fixture.read(t, 1)
	t1 := group(0)
	require.Equal(t, t1.Key, before.Events[0].Key)
	for i, want := range []*string{nil, val(" "), val("0"), val("1"), nil, nil, nil, nil} {
		assertSaveOracleValue(t, want, before.Events[0].CommissionChoices[i])
	}
	assertSaveOracleValue(t, val(""), before.Events[0].Tekst)
	t2Before := fixture.read(t, 2)
	require.Nil(t, t2Before.Events[0].Tekst)
	t3Before := fixture.read(t, 3)
	require.NotNil(t, t3Before.Events[0].Tekst)
	require.Greater(t, len(*t3Before.Events[0].Tekst), 4000)
	fixture.read(t, 4)

	if !t.Run("lock_required_and_same_commission_isolated", func(t *testing.T) {
		request := batch(zam, 1)
		request.LockToken = ""
		reject(t, zam, request, repository.PreparationSaveInvalidLock)
		request = batch(zam, 1)
		// A second authorized ZAM user cannot save using the first user's token.
		reject(t, otherZAM, request, repository.PreparationSaveInvalidLock)
		profile, err := repo.GetPGIMonthlyAuthorization(ctx, otherZAM)
		require.True(t, err == nil && profile != nil)
		acquired, err := repo.AcquirePiMMPreparationLock(ctx, fixture.period, *profile)
		if err == nil {
			t.Cleanup(func() {
				cleanup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()
				if err := repo.ReleasePiMMPreparationLock(cleanup, fixture.period, otherZAM, acquired.LockToken); err != nil {
					t.Error("unexpected secondary lock release failed")
				}
			})
		}
		requireLockCode(t, err, repository.PreparationLockOccupied)
	}) {
		return
	}

	if !t.Run("T1_ZAM_history_and_CLOB", func(t *testing.T) {
		large := val("TEST_91_5_B4 " + strings.Repeat("Ćирилица č", 500))
		event := group(0, change(choice, val(" "), val("1")), change(text, val(""), large))
		event.Items = []models.PreparationItemChanges{
			item(0, change(description, fixture.item(t, before.Events[0], 0).Opis, val("TEST_91_5_B4 opis")), change(eventType, nil, val("10"))),
			item(1, change(eventType, val("10"), nil)),
		}
		result := save(t, zam, batch(zam, 1, event))
		fixture.checkHistory(t, profiles[zam], result, event)
		after := fixture.read(t, 1).Events[0]
		assertSaveOracleValue(t, large, after.Tekst)
		assertSaveOracleValue(t, val("1"), after.CommissionChoices[1])
		assertSaveOracleValue(t, val("TEST_91_5_B4 opis"), fixture.item(t, after, 0).Opis)
		assertSaveOracleValue(t, val("10"), fixture.item(t, after, 0).CommissionCorrections["2"].IDSVrpd)
		require.Nil(t, fixture.item(t, after, 1).CommissionCorrections["2"].IDSVrpd)
		require.Equal(t, fixture.item(t, before.Events[0], 0).Original, fixture.item(t, after, 0).Original)
		require.Equal(t, fixture.item(t, before.Events[0], 1).Original, fixture.item(t, after, 1).Original)
	}) {
		return
	}

	if !t.Run("T2_VN_and_T3_DV", func(t *testing.T) {
		t2 := group(1, change(choice, nil, val("0")))
		t2.Items = []models.PreparationItemChanges{item(2, change(eventType, val("2"), nil), change(duration, nil, val("01:59")), change(note, nil, val("TEST_91_5_B4 VN")))}
		fixture.checkHistory(t, profiles[vn], save(t, vn, batch(vn, 2, t2)), t2)
		result := fixture.read(t, 2).Events[0]
		require.Nil(t, result.Tekst)
		assertSaveOracleValue(t, val("0"), result.CommissionChoices[2])
		assertSaveOracleValue(t, val("01:59"), result.Items[0].CommissionCorrections["3"].Trajanje)
		require.Nil(t, result.Items[0].CommissionCorrections["3"].IDSVrpd)
		require.Equal(t, t2Before.Events[0].Items[0].Original, result.Items[0].Original)
		t2Text := group(1, change(text, nil, val("TEST_91_5_B4 T2 Ћ")))
		fixture.checkHistory(t, profiles[zam], save(t, zam, batch(zam, 2, t2Text)), t2Text)
		assertSaveOracleValue(t, t2Text.Changes[0].New, fixture.read(t, 2).Events[0].Tekst)
		reset := group(1, change(choice, val("0"), nil))
		fixture.checkHistory(t, profiles[vn], save(t, vn, batch(vn, 2, reset)), reset)
		require.Nil(t, fixture.read(t, 2).Events[0].CommissionChoices[2])

		t3 := group(2, change(choice, nil, val("1")))
		t3.Items = []models.PreparationItemChanges{item(3, change(eventType, val("24"), nil), change(duration, nil, val("02:23")))}
		last := group(3, change(choice, nil, val("0")))
		fixture.checkHistory(t, profiles[dv], save(t, dv, batch(dv, 3, t3, last)), t3, last)
		result3 := fixture.read(t, 3)
		for _, event := range result3.Events {
			switch event.Key.ID1 {
			case "93":
				assertSaveOracleValue(t, t3Before.Events[0].Tekst, event.Tekst)
				assertSaveOracleValue(t, val("02:23"), event.Items[0].CommissionCorrections["4"].Trajanje)
				require.Nil(t, event.Items[0].CommissionCorrections["4"].IDSVrpd)
				require.Equal(t, t3Before.Events[0].Items[0].Original, event.Items[0].Original)
			case "94":
				assertSaveOracleValue(t, val("0"), event.CommissionChoices[3])
			default:
				t.Fatal("unexpected T3 group")
			}
		}
	}) {
		return
	}

	if !t.Run("T4_and_no_op", func(t *testing.T) {
		header := fixture.read(t, 4).Events[0]
		// Check no-op against the fixture's old DATIZM so DATE precision
		// cannot hide an accidental timestamp update in the same second.
		initialCount := fixture.historyCount(t, header.Key)
		initialNoOp := group(5, change(t4Description, header.Opist4, header.Opist4))
		require.Equal(t, models.PreparationSaveResult{}, save(t, zam, batch(zam, 4, initialNoOp)))
		require.Equal(t, header.DatIzm, fixture.read(t, 4).Events[0].DatIzm)
		require.Equal(t, initialCount, fixture.historyCount(t, header.Key))
		event := group(5, change(t4Description, header.Opist4, val("TEST_91_5_B4 T4 novo")), change(text, header.Tekst, val("TEST_91_5_B4 T4 ćirilica Ћ")))
		fixture.checkHistory(t, profiles[zam], save(t, zam, batch(zam, 4, event)), event)
		updated := fixture.read(t, 4).Events[0]
		assertSaveOracleValue(t, event.Changes[0].New, updated.Opist4)
		assertSaveOracleValue(t, event.Changes[1].New, updated.Tekst)
		count := fixture.historyCount(t, event.Key)
		noOp := group(5, change(t4Description, updated.Opist4, updated.Opist4))
		require.Equal(t, models.PreparationSaveResult{}, save(t, zam, batch(zam, 4, noOp)))
		require.Equal(t, models.PreparationSaveResult{}, save(t, zam, batch(zam, 4)))
		require.Equal(t, count, fixture.historyCount(t, event.Key))
		after := fixture.read(t, 4).Events[0]
		require.NotEqual(t, header.DatIzm, updated.DatIzm)
		require.Equal(t, updated.DatIzm, after.DatIzm)
		require.Equal(t, updated.DatPri, after.DatPri)

		t1After := fixture.read(t, 1).Events[0]
		currentItem := fixture.item(t, t1After, 0)
		itemNoOp := group(0)
		itemNoOp.Items = []models.PreparationItemChanges{item(0, change(description, currentItem.Opis, currentItem.Opis))}
		itemHistory := fixture.historyCount(t, t1After.Key)
		require.Equal(t, models.PreparationSaveResult{}, save(t, zam, batch(zam, 1, itemNoOp)))
		require.Equal(t, itemHistory, fixture.historyCount(t, t1After.Key))
		require.Equal(t, currentItem.DatIzm, fixture.item(t, fixture.read(t, 1).Events[0], 0).DatIzm)
	}) {
		return
	}

	if !t.Run("validation_permissions_and_visibility", func(t *testing.T) {
		for _, test := range []struct {
			name  string
			user  int64
			tipd  int
			event models.PreparationEventChanges
			code  repository.PreparationSaveErrorCode
		}{
			{"VN_cannot_edit_text", vn, 1, group(0, change(text, nil, val("x"))), repository.PreparationSaveFieldForbidden},
			{"T4_VN_cannot_edit_description", vn, 4, group(5, change(t4Description, nil, val("x"))), repository.PreparationSaveFieldForbidden},
			{"T4_support_row_not_editable", zam, 4, models.PreparationEventChanges{Key: group(5).Key, Items: []models.PreparationItemChanges{item(6, change(note, nil, val("x")))}}, repository.PreparationSaveInvalidRequest},
			{"T3_early_open_hidden", dv, 3, group(4, change(choice, nil, val("1"))), repository.PreparationSaveInvalidTarget},
			{"item_from_another_group", zam, 1, models.PreparationEventChanges{Key: t1.Key, Items: []models.PreparationItemChanges{item(2, change(note, nil, val("x")))}}, repository.PreparationSaveInvalidTarget},
		} {
			t.Run(test.name, func(t *testing.T) { reject(t, test.user, batch(test.user, test.tipd, test.event), test.code) })
		}
		header := fixture.read(t, 1).Events[0]
		for _, test := range []struct {
			name           string
			user           int64
			field          models.PreparationSaveField
			original, next *string
			code           repository.PreparationSaveErrorCode
		}{
			{"wrong_point_type", zam, eventType, val("10"), val("29"), repository.PreparationSaveInvalidValue},
			{"missing_type", zam, eventType, val("10"), val("9999999999999999999"), repository.PreparationSaveInvalidValue},
			{"invalid_duration", vn, duration, nil, val("01:60"), repository.PreparationSaveInvalidValue},
			{"oversized_note_bytes", zam, note, nil, val(strings.Repeat("ć", 1501)), repository.PreparationSaveInvalidValue},
			{"ZAM_cannot_edit_duration", zam, duration, nil, val("01:00"), repository.PreparationSaveFieldForbidden},
			{"DV_cannot_edit_original_description", dv, description, fixture.item(t, header, 0).Opis, val("x"), repository.PreparationSaveFieldForbidden},
		} {
			t.Run(test.name, func(t *testing.T) {
				event := group(0)
				event.Items = []models.PreparationItemChanges{item(0, change(test.field, test.original, test.next))}
				reject(t, test.user, batch(test.user, 1, event), test.code)
			})
		}
		require.True(t, reflect.DeepEqual(header, fixture.read(t, 1).Events[0]), "fixture changed after rejected or rolled-back save")
	}) {
		return
	}

	if !t.Run("parallel_commissions_and_lock_retained", func(t *testing.T) {
		active := fixture.read(t, 1).Events[0]
		events := []models.PreparationEventChanges{
			group(0, change(choice, active.CommissionChoices[2], val("1"))),
			group(0, change(choice, active.CommissionChoices[3], val("0"))),
		}
		type outcome struct {
			index  int
			result models.PreparationSaveResult
			err    error
		}
		done := make(chan outcome, 2)
		start := make(chan struct{})
		users := []int64{vn, dv}
		for i, user := range users {
			go func() {
				<-start
				result, err := repo.SavePiMMPreparation(ctx, user, batch(user, 1, events[i]))
				done <- outcome{i, result, err}
			}()
		}
		close(start)
		results := []outcome{<-done, <-done}
		for _, result := range results {
			logSaveOracleOperation(t, result.result, result.err)
		}
		for _, result := range results {
			require.NoError(t, result.err)
			fixture.checkHistory(t, profiles[users[result.index]], result.result, events[result.index])
		}
		after := fixture.read(t, 1).Events[0]
		assertSaveOracleValue(t, val("1"), after.CommissionChoices[2])
		assertSaveOracleValue(t, val("0"), after.CommissionChoices[3])
		assertSaveOracleValue(t, active.CommissionChoices[1], after.CommissionChoices[1])
		for _, user := range users {
			profile, err := repo.GetPGIMonthlyAuthorization(ctx, user)
			require.True(t, err == nil && profile != nil)
			_, err = repo.HeartbeatPiMMPreparationLock(ctx, fixture.period, *profile, tokens[user])
			require.NoError(t, err)
		}
	}) {
		return
	}

	if !t.Run("Forms_change_produces_conflict_for_whole_batch", func(t *testing.T) {
		start := fixture.read(t, 1).Events[0]
		conn, err := repo.DB.Conn(ctx)
		require.True(t, err == nil, "could not pin Forms session")
		defer conn.Close()
		require.NoError(t, preparationsave.VerifyTED(ctx, conn, cfg.Target))
		stmt := "UPDATE PGI.PI_DDD SET KOM2 = :1 WHERE " +
			"DATIZV = TO_DATE(:2, 'YYYY-MM-DD\"T\"HH24:MI:SS') AND ID_S_TIPD = :3 AND ID1 = TO_NUMBER(:4)" +
			" AND DATPRI = TO_DATE(:5, 'YYYYMMDDHH24MISS') AND KOM2 = :6"
		tx, err := conn.BeginTx(ctx, nil)
		require.True(t, err == nil, "could not start Forms transaction")
		defer tx.Rollback()
		affected, err := tx.ExecContext(ctx, stmt, "0", t1.Key.Datizv, t1.Key.Tipd, t1.Key.ID1, cfg.RunID, "1")
		require.True(t, err == nil, "Forms simulation update failed")
		n, err := affected.RowsAffected()
		require.True(t, err == nil && n == 1, "Forms update did not affect exactly one row")
		// Keep the committed Forms connection reserved until the save call
		// has returned so the repository must use a different connection.
		t.Cleanup(func() {
			cleanup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			separate, err := repo.DB.Conn(cleanup)
			if err != nil {
				t.Error("could not verify Forms cleanup connection")
				return
			}
			defer separate.Close()
			if preparationsave.VerifyTED(cleanup, separate, cfg.Target) != nil {
				t.Error("Forms cleanup refused")
				return
			}
			restore, err := separate.BeginTx(cleanup, nil)
			if err != nil {
				t.Error("could not start Forms cleanup transaction")
				return
			}
			defer restore.Rollback()
			result, err := restore.ExecContext(cleanup, stmt, "1", t1.Key.Datizv, t1.Key.Tipd, t1.Key.ID1, cfg.RunID, "0")
			if err != nil {
				t.Error("Forms cleanup update failed")
				return
			}
			count, err := result.RowsAffected()
			if err != nil || count != 1 {
				t.Error("Forms cleanup did not match exactly one owned row")
				return
			}
			if restore.Commit() != nil {
				t.Error("Forms cleanup commit failed")
			}
		})
		require.True(t, tx.Commit() == nil, "Forms simulation commit failed")
		count := fixture.historyCount(t, t1.Key)
		event := group(0, change(text, start.Tekst, val("TEST_91_5_B4 stale batch")), change(choice, val("1"), val("0")))
		event.Items = []models.PreparationItemChanges{item(0, change(note, nil, val("TEST_91_5_B4 stale note")))}
		conflict := reject(t, zam, batch(zam, 1, event), repository.PreparationSaveOriginalConflict)
		require.Equal(t, &models.PreparationSaveConflict{Key: t1.Key, Field: choice}, conflict.Conflict)
		after := fixture.read(t, 1).Events[0]
		start.CommissionChoices[1] = val("0")
		require.True(t, reflect.DeepEqual(start, after), "conflicting batch changed fixture data")
		require.Equal(t, count, fixture.historyCount(t, t1.Key))
	}) {
		return
	}

	t.Run("rollback_after_real_DML", func(t *testing.T) {
		header := fixture.read(t, 1).Events[0]
		event := group(0, change(choice, header.CommissionChoices[1], nil))
		event.Items = []models.PreparationItemChanges{item(0, change(note, nil, val("TEST_91_5_B4 rollback")))}
		count := fixture.historyCount(t, t1.Key)
		conn, err := repo.DB.Conn(ctx)
		require.True(t, err == nil, "could not pin rollback session")
		defer conn.Close()
		require.NoError(t, preparationsave.VerifyTED(ctx, conn, cfg.Target))
		tx, err := conn.BeginTx(ctx, nil)
		require.True(t, err == nil, "could not start rollback transaction")
		defer tx.Rollback()
		result, err := savePiMMPreparation(ctx, tx, zam, batch(zam, 1, event))
		require.NoError(t, err)
		// Observe the business values and audit rows inside the transaction before
		// intentionally rolling back the real UPDATE and INSERT statements.
		fixture.checkHistoryOn(t, tx, profiles[zam], result, event)
		matches, err := preparationSaveOriginalMatches(ctx, tx, preparationSaveRow{key: t1.Key}, "KOM2", change(choice, nil, nil))
		require.True(t, err == nil && matches, "group UPDATE was not visible inside transaction")
		matches, err = preparationSaveOriginalMatches(ctx, tx, preparationSaveRow{key: t1.Key, itemID: event.Items[0].IDPiDD}, "NAPOMENA_ZAM", change(note, event.Items[0].Changes[0].New, nil))
		require.True(t, err == nil && matches, "item UPDATE was not visible inside transaction")
		require.NoError(t, tx.Rollback())
		require.True(t, reflect.DeepEqual(header, fixture.read(t, 1).Events[0]), "fixture changed after rejected or rolled-back save")
		require.Equal(t, count, fixture.historyCount(t, t1.Key))
		fixture.requireHistoryTotal(t, repo.DB, *result.OperationID, 0)
	})
}

type saveOracleFixture struct {
	repo     *OracleDBRepo
	ctx      context.Context
	manifest *preparationsave.Manifest
	period   models.PreparationLockPeriod
}

func (f saveOracleFixture) read(t *testing.T, point int) models.PreparationResult {
	t.Helper()
	result, err := f.repo.GetPiMMPreparation(f.ctx, f.period.Year, f.period.Month, point)
	require.NoError(t, err)
	require.Equal(t, [...]int{0, 1, 1, 2, 1}[point], result.TotalGroups)
	require.Len(t, result.Events, result.TotalGroups)
	require.Equal(t, [...]int{0, 2, 1, 2, 0}[point], result.TotalRows)
	return result
}

func (f saveOracleFixture) item(t *testing.T, event models.PreparationEvent, index int) models.PreparationItem {
	t.Helper()
	for _, item := range event.Items {
		if item.IDPiDD == f.manifest.Items[index].ID {
			return item
		}
	}
	t.Fatal("physical item from manifest was not returned")
	return models.PreparationItem{}
}

func assertSaveOracleValue(t *testing.T, want, got *string) {
	t.Helper()
	require.True(t, (want == nil && got == nil) || (want != nil && got != nil && *want == *got), "Oracle value differs from expected")
}

func logSaveOracleOperation(t *testing.T, result models.PreparationSaveResult, err error) {
	t.Helper()
	if result.OperationID != nil {
		t.Logf("OPERATION|%s", *result.OperationID)
	}
	var failure *repository.PreparationSaveError
	if errors.As(err, &failure) && failure.OperationID != nil {
		t.Logf("UNCERTAIN_OPERATION|%s", *failure.OperationID)
	}
}

func (f saveOracleFixture) historyCount(t *testing.T, key models.PreparationEventKey) int {
	t.Helper()
	var count int
	require.True(t, f.repo.DB.QueryRowContext(f.ctx, "SELECT COUNT(*) FROM PGI.PI_DDD_HIST WHERE "+preparationSaveGroupKeySQL,
		preparationSaveGroupArgs(key)...).Scan(&count) == nil, "cannot count fixture group history")
	for _, item := range f.manifest.Items {
		if item.Group.DatIzv != key.Datizv || item.Group.Point != key.Tipd || item.Group.ID1 != key.ID1 {
			continue
		}
		var n int
		require.True(t, f.repo.DB.QueryRowContext(f.ctx, "SELECT COUNT(*) FROM PGI.PI_DD_HIST WHERE ID_PI_DD = TO_NUMBER(:1)", item.ID).Scan(&n) == nil, "cannot count fixture item history")
		count += n
	}
	return count
}

func (f saveOracleFixture) requireHistoryTotal(t *testing.T, db preparationsave.Queryer, operation string, want int) {
	t.Helper()
	var count int
	err := db.QueryRowContext(f.ctx, `SELECT
   (SELECT COUNT(*) FROM PGI.PI_DDD_HIST WHERE ID_OPERACIJE = :1) +
   (SELECT COUNT(*) FROM PGI.PI_DD_HIST WHERE ID_OPERACIJE = :2)
   FROM DUAL`, operation, operation).Scan(&count)
	require.True(t, err == nil, "cannot query operation history")
	require.Equal(t, want, count)
}

func (f saveOracleFixture) checkHistory(t *testing.T, profile preparationsave.Profile, result models.PreparationSaveResult, events ...models.PreparationEventChanges) {
	t.Helper()
	f.checkHistoryOn(t, f.repo.DB, profile, result, events...)
}

func (f saveOracleFixture) checkHistoryOn(t *testing.T, db preparationsave.Queryer, profile preparationsave.Profile, result models.PreparationSaveResult, events ...models.PreparationEventChanges) {
	t.Helper()
	require.NotNil(t, result.OperationID)
	operation := *result.OperationID
	require.True(t, uuid.Validate(operation) == nil, "invalid operation ID")
	eventCount, itemCount, fieldCount := 0, 0, 0
	for _, event := range events {
		if len(event.Changes) > 0 {
			eventCount++
		}
		for _, change := range event.Changes {
			f.checkHistoryField(t, db, profile, operation, event.Key, "", change)
			fieldCount++
		}
		for _, item := range event.Items {
			if len(item.Changes) > 0 {
				itemCount++
			}
			for _, change := range item.Changes {
				f.checkHistoryField(t, db, profile, operation, event.Key, item.IDPiDD, change)
				fieldCount++
			}
		}
	}
	require.Equal(t, eventCount, result.EventsChanged)
	require.Equal(t, itemCount, result.ItemsChanged)
	require.Equal(t, fieldCount, result.FieldsChanged)
	f.requireHistoryTotal(t, db, operation, fieldCount)
}

func (f saveOracleFixture) checkHistoryField(t *testing.T, db preparationsave.Queryer, profile preparationsave.Profile,
	operation string, key models.PreparationEventKey, itemID string, change models.PreparationFieldChange) {
	t.Helper()
	// Use Oracle LOB predicates so NULL, EMPTY_CLOB and complete Unicode values
	// are verified independently of the driver's locator decoding.
	column := preparationSaveColumn(change.Field, map[int]string{2: "2", 3: "3", 4: "4"}[profile.CommissionID], key.Tipd, itemID != "")
	table, where, args := "PI_DDD_HIST", preparationSaveGroupKeySQL, preparationSaveGroupArgs(key)
	if itemID != "" {
		table, where, args = "PI_DD_HIST", preparationSaveItemKeySQL, []any{itemID}
	}
	args = append(args, operation, profile.UserID, profile.KorID, profile.CommissionID, column)
	query := "SELECT COUNT(*) FROM PGI." + table + " WHERE " + where +
		" AND ID_OPERACIJE = :" + strconv.Itoa(len(args)-4) + " AND ID_USER = :" + strconv.Itoa(len(args)-3) +
		" AND ID_KOR = :" + strconv.Itoa(len(args)-2) + " AND ID_S_KOM = :" + strconv.Itoa(len(args)-1) + " AND NAZIV_POLJA = :" + strconv.Itoa(len(args)) +
		" AND TIP_AKCIJE = 'U' AND IZVOR = 'WEB' AND DATIZM IS NOT NULL"
	for _, value := range []struct {
		column string
		value  *string
	}{{"STARA_VREDNOST", change.Original}, {"NOVA_VREDNOST", change.New}} {
		switch {
		case value.value == nil:
			query += " AND " + value.column + " IS NULL"
		case *value.value == "":
			query += " AND " + value.column + " IS NOT NULL AND DBMS_LOB.GETLENGTH(" + value.column + ") = 0"
		default:
			args = append(args, goOra.Clob{String: *value.value, Valid: true})
			query += " AND DBMS_LOB.COMPARE(" + value.column + ", :" + strconv.Itoa(len(args)) + ") = 0"
		}
	}
	var count int
	err := db.QueryRowContext(f.ctx, query, args...).Scan(&count)
	require.True(t, err == nil, "cannot query Oracle audit field")
	require.Equal(t, 1, count, "unexpected audit record for %s", column)
}
