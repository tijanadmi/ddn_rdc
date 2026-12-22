package oraclerepo

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"

	goOra "github.com/sijms/go-ora/v2"
	"github.com/sijms/go-ora/v2/network"
	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

func saveString(s string) *string { return &s }

func TestPreparationSavePermissions(t *testing.T) {
	group := []models.PreparationSaveField{models.PreparationSaveChoice, models.PreparationSaveText, models.PreparationSaveT4Description}
	detail := []models.PreparationSaveField{models.PreparationSaveDescription, models.PreparationSaveNote, models.PreparationSaveEventType, models.PreparationSaveDuration}
	expectedItems := map[string][]string{
		"2": {"OPIS", "NAPOMENA_ZAM", "ID_S_VRPD_ZAM", ""},
		"3": {"", "NAPOMENA_VNO", "ID_S_VRPD_VNO", "TRAJ_VNO"},
		"4": {"", "NAPOMENA_DV", "ID_S_VRPD_DV", "TRAJ_DV"},
	}
	for _, commission := range []string{"1", "2", "3", "4", "5", "6", "7", "8", "invalid"} {
		for point := 1; point <= 4; point++ {
			for i, field := range group {
				want := ""
				switch {
				case i == 0 && commission != "invalid":
					want = "KOM" + commission
				case i == 1 && commission == "2":
					want = "TEKST"
				case i == 2 && commission == "2" && point == 4:
					want = "OPIST4"
				}
				require.Equal(t, want, preparationSaveColumn(field, commission, point, false))
				require.Empty(t, preparationSaveColumn(field, commission, point, true))
			}
			for i, field := range detail {
				want := ""
				if point != 4 && expectedItems[commission] != nil {
					want = expectedItems[commission][i]
				}
				require.Equal(t, want, preparationSaveColumn(field, commission, point, true))
				require.Empty(t, preparationSaveColumn(field, commission, point, false))
			}
		}
	}
}

func TestPreparationSaveValues(t *testing.T) {
	text := models.PreparationSaveText
	note := models.PreparationSaveNote
	choice := models.PreparationSaveChoice
	duration := models.PreparationSaveDuration
	for _, tc := range []struct {
		field models.PreparationSaveField
		value *string
		point int
		valid bool
	}{
		{text, nil, 1, false}, {text, saveString(""), 1, false}, {text, saveString(" \t\u2003"), 1, false},
		{text, saveString(strings.Repeat("\u0416", 3500)), 1, true},
		{note, saveString(string([]byte{0xff})), 1, false}, {note, saveString(strings.Repeat("\u0416", 1500)), 1, true},
		{note, saveString(strings.Repeat("\u0416", 1501)), 1, false}, {note, saveString(""), 1, false},
		{models.PreparationSaveT4Description, saveString(strings.Repeat("x", 255)), 4, true},
		{models.PreparationSaveT4Description, saveString(strings.Repeat("x", 256)), 4, false},
		{choice, nil, 1, true}, {choice, saveString(" "), 1, false}, {choice, saveString("0"), 1, true}, {choice, saveString("1"), 1, true},
		{duration, saveString("99999:59"), 2, true}, {duration, saveString("999999:59"), 2, false},
		{duration, saveString("99999:60"), 2, false}, {duration, saveString("2:1"), 2, false},
		{duration, saveString("1085:23"), 3, true}, {duration, saveString("1085:24"), 3, false},
		{duration, nil, 3, true}, {models.PreparationSaveEventType, saveString("5e3"), 1, false},
	} {
		require.Equal(t, tc.valid, validPreparationSaveValue(tc.field, tc.value, tc.point))
	}
	require.False(t, changedPreparationSaveValue(models.PreparationFieldChange{Original: saveString(" "), New: saveString(" ")}))
	require.True(t, changedPreparationSaveValue(models.PreparationFieldChange{Original: saveString(" ")}))
	require.True(t, changedPreparationSaveValue(models.PreparationFieldChange{Original: saveString("")}))
	for _, id := range []string{"9999999999999999999", "-9999999999999999999", "0", "1"} {
		require.True(t, validPreparationSaveID(id, 19))
	}
	for _, id := range []string{"10000000000000000000", "-0", "01", "+2", "1.0", "", " 9"} {
		require.False(t, validPreparationSaveID(id, 19))
	}
	require.Negative(t, comparePreparationSaveID("9223372036854775808", "9999999999999999999"))
	require.Negative(t, comparePreparationSaveID("-9999999999999999999", "-2"))
	require.Negative(t, comparePreparationSaveID("9", "10"))
}

func preparationSaveTestBatch() models.PreparationSaveBatch {
	return models.PreparationSaveBatch{
		Period: models.PreparationLockPeriod{Year: 2020, Month: 2}, Tipd: 3, LockToken: fixtureLockToken,
		Events: []models.PreparationEventChanges{{
			Key:   models.PreparationEventKey{Datizv: "2020-02-29T12:35:56", Tipd: 3, ID1: "7"},
			Items: []models.PreparationItemChanges{{IDPiDD: "9999999999999999999"}},
		}},
	}
}

func TestPreparationSaveBatchValidation(t *testing.T) {
	require.NoError(t, validatePreparationSaveBatch(preparationSaveTestBatch()))
	for _, edit := range []func(*models.PreparationSaveBatch){
		func(b *models.PreparationSaveBatch) { b.Events = append(b.Events, b.Events[0]) },
		func(b *models.PreparationSaveBatch) {
			b.Events[0].Items = append(b.Events[0].Items, b.Events[0].Items[0])
		},
		func(b *models.PreparationSaveBatch) {
			b.Events[0].Changes = []models.PreparationFieldChange{{Field: models.PreparationSaveText}, {Field: models.PreparationSaveText}}
		},
		func(b *models.PreparationSaveBatch) { b.Events[0].Key.Datizv = "2020-02-29T12:35:56.01" },
		func(b *models.PreparationSaveBatch) { b.Events[0].Key.Datizv = "2020-03-01T00:00:00" },
		func(b *models.PreparationSaveBatch) { b.Tipd = 4; b.Events[0].Key.Tipd = 4 },
	} {
		batch := preparationSaveTestBatch()
		edit(&batch)
		requireSaveCode(t, validatePreparationSaveBatch(batch), repository.PreparationSaveInvalidRequest)
	}
	batch := preparationSaveTestBatch()
	predicate, args := preparationSaveVisibility(batch, batch.Events[0].Key)
	require.Contains(t, predicate, "VREZAV IS NOT NULL")
	require.Equal(t, "2020-02-29", args[3])
}

func requireSaveCode(t *testing.T, err error, want repository.PreparationSaveErrorCode) *repository.PreparationSaveError {
	t.Helper()
	var save *repository.PreparationSaveError
	require.ErrorAs(t, err, &save)
	require.Equal(t, want, save.Code)
	require.Equal(t, string(want), err.Error())
	return save
}

type saveTestDriver struct{ preparationLockDriver }

func (d *saveTestDriver) Connect(context.Context) (driver.Conn, error) { return d, nil }
func (d *saveTestDriver) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	_, err := d.preparationLockDriver.ExecContext(ctx, query, args)
	return driver.RowsAffected(1), err
}

func TestPreparationSaveTransaction(t *testing.T) {
	for _, tc := range []struct {
		name                                                                                              string
		code                                                                                              repository.PreparationSaveErrorCode
		noOp, historyFailure, commitFailure, busy, denied, noProfile, invalidLock, inactive, inactiveType bool
		current                                                                                           string
		identityMismatch                                                                                  bool
	}{
		{name: "save", current: " "},
		{name: "identity mismatch before lock check and DML", identityMismatch: true},
		{name: "no op", noOp: true},
		{name: "conflict even when current equals new", code: repository.PreparationSaveOriginalConflict, current: "1"},
		{name: "history rollback", code: repository.PreparationSaveInternal, current: " ", historyFailure: true},
		{name: "unknown commit", code: repository.PreparationSaveCommitFailed, current: " ", commitFailure: true},
		{name: "busy row", code: repository.PreparationSaveBusy, busy: true},
		{name: "no PGI role", code: repository.PreparationSaveForbidden, denied: true},
		{name: "no profile", code: repository.PreparationSaveForbidden, noProfile: true},
		{name: "inactive account", code: repository.PreparationSaveInactiveUser, inactive: true},
		{name: "invalid lock", code: repository.PreparationSaveInvalidLock, invalidLock: true},
		{name: "inactive event type", code: repository.PreparationSaveInvalidValue, current: " ", inactiveType: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			batch := preparationSaveTestBatch()
			batch.Events[0].Changes = []models.PreparationFieldChange{
				{Field: models.PreparationSaveChoice, Original: saveString(" "), New: saveString("1")},
				{Field: models.PreparationSaveText, Original: saveString(""), New: saveString(strings.Repeat("\u0416", 2100))},
			}
			if tc.noOp {
				batch.Events[0].Changes = []models.PreparationFieldChange{{Field: models.PreparationSaveChoice, Original: saveString(" "), New: saveString(" ")}}
			}
			if !tc.noOp {
				batch.Events[0].Items[0].Changes = []models.PreparationFieldChange{{Field: models.PreparationSaveEventType, New: saveString("51")}}
			}
			if tc.inactiveType {
				batch.Events[0].Changes = nil
			}
			mock := &saveTestDriver{}
			var statements []string
			var operationID string
			var checks int
			mock.authQuery = func(query string, args []driver.NamedValue) (driver.Rows, error) {
				values := func(row ...driver.Value) (driver.Rows, error) {
					return &authRows{columns: make([]string, len(row)), values: [][]driver.Value{row}}, nil
				}
				switch {
				case query == authUserByID:
					if tc.inactive {
						return values(int64(7), "test", nil, "N")
					}
					return values(int64(7), "test", nil, "A")
				case strings.Contains(query, "SELECT ru.id_role"):
					if tc.denied {
						return values(int64(3), "DDN", "other")
					}
					return values(int64(3), "PGI", "role")
				case query == pgiMonthlyAuthorizationQuery:
					if tc.noProfile {
						return &authRows{columns: make([]string, 5)}, nil
					}
					return values(int64(311), "TIS", int64(2), "2", "ZAM")
				case query == preparationLockConfirmationQuery:
					require.Equal(t, 1, checks)
					return lockTestRows([]driver.Value{"Test User", int64(250)}), nil
				case strings.Contains(query, "SELECT 1 FROM PGI.PI_DDD"):
					require.Contains(t, query, "FOR UPDATE OF DATIZM WAIT 5")
					require.Equal(t, "2020-02-29T12:35:56", args[0].Value)
					if tc.busy {
						return nil, &network.OracleError{ErrCode: 30006}
					}
					return values(int64(1))
				case strings.Contains(query, "SELECT 1 FROM PGI.PI_DD WHERE"):
					require.Equal(t, "9999999999999999999", args[0].Value)
					return values(int64(1))
				case strings.Contains(query, "SELECT 1 FROM PGI.PI_MM_PRIP_V"):
					require.Contains(t, query, "VREZAV IS NOT NULL")
					require.Equal(t, "2020-02-29", args[3].Value)
					require.Equal(t, "9999999999999999999", args[4].Value)
					return values(int64(1))
				case strings.Contains(query, "SELECT KOM2"):
					return values(tc.current)
				case strings.Contains(query, "TEKST IS NOT NULL AND DBMS_LOB.GETLENGTH(TEKST) = 0"):
					return values(int64(1))
				case strings.Contains(query, "SELECT TO_CHAR(ID_S_VRPD_ZAM"):
					return values(nil)
				case strings.Contains(query, "SELECT 1 FROM PGI.S_VRPD"):
					if tc.inactiveType {
						return &authRows{columns: []string{"1"}}, nil
					}
					return values(int64(1))
				default:
					t.Fatalf("unexpected save query shape")
					return nil, errors.New("unexpected query")
				}
			}
			mock.exec = func(query string, args []driver.NamedValue) error {
				switch {
				case query == checkPreparationLock:
					checks++
					if tc.invalidLock {
						return &network.OracleError{ErrCode: 20053}
					}
				case strings.HasPrefix(query, "UPDATE PGI.PI_DDD"):
					statements = append(statements, "update header")
					require.Contains(t, query, "KOM2 = :1, TEKST = :2, DATIZM = SYSDATE")
					require.Equal(t, "1", args[0].Value)
					require.IsType(t, goOra.Clob{}, args[1].Value)
				case strings.HasPrefix(query, "UPDATE PGI.PI_DD "):
					statements = append(statements, "update detail")
					require.Contains(t, query, "ID_S_VRPD_ZAM = TO_NUMBER(:1)")
					require.Equal(t, "9999999999999999999", args[1].Value)
				case strings.HasPrefix(query, "INSERT INTO PGI.PI_DDD_HIST"),
					strings.HasPrefix(query, "INSERT INTO PGI.PI_DD_HIST"):
					statements = append(statements, "history")
					require.Contains(t, query, "'U', SYSTIMESTAMP, 'WEB'")
					id := args[len(args)-1].Value.(string)
					if operationID == "" {
						operationID = id
					}
					require.Equal(t, operationID, id)
					if strings.Contains(query, "PI_DDD_HIST") && args[6].Value == "TEKST" {
						require.Contains(t, query, "EMPTY_CLOB()")
					}
					if tc.historyFailure {
						return errors.New("private driver error")
					}
				default:
					t.Fatal("unexpected save statement")
				}
				return nil
			}
			if tc.commitFailure {
				mock.commitErr = errors.New("private commit error")
			}
			db := sql.OpenDB(mock)
			defer db.Close()
			repo := &OracleDBRepo{DB: db}
			expected := repository.PreparationIdentity{IDUser: 7, IDKor: 311, IDSKom: 2}
			if tc.identityMismatch {
				expected.IDKor = 999
			}
			ctx := repository.WithPreparationIdentity(context.Background(), expected)
			result, err := repo.SavePiMMPreparation(ctx, 7, batch)
			if tc.identityMismatch {
				require.ErrorIs(t, err, repository.ErrPreparationIdentityMismatch)
				require.Equal(t, models.PreparationSaveResult{}, result)
				require.Zero(t, checks)
				require.Empty(t, statements)
				require.Equal(t, "rollback", mock.calls[len(mock.calls)-1])
				return
			}
			if tc.code == "" {
				require.NoError(t, err)
				require.Equal(t, "commit", mock.calls[len(mock.calls)-1])
				if tc.noOp {
					require.Empty(t, statements)
					require.Equal(t, models.PreparationSaveResult{}, result)
				} else {
					require.Equal(t, []string{"update header", "history", "history", "update detail", "history"}, statements)
					require.Equal(t, models.PreparationSaveResult{OperationID: &operationID, EventsChanged: 1, ItemsChanged: 1, FieldsChanged: 3}, result)
				}
			} else {
				failure := requireSaveCode(t, err, tc.code)
				require.Equal(t, models.PreparationSaveResult{}, result)
				if tc.commitFailure {
					require.Equal(t, &operationID, failure.OperationID)
					require.Equal(t, "commit", mock.calls[len(mock.calls)-1])
				} else {
					require.Equal(t, "rollback", mock.calls[len(mock.calls)-1])
					if tc.historyFailure {
						require.Equal(t, []string{"update header", "history"}, statements)
					} else {
						require.Empty(t, statements)
					}
				}
				if tc.code == repository.PreparationSaveOriginalConflict {
					require.Equal(t, &models.PreparationSaveConflict{Key: batch.Events[0].Key, Field: models.PreparationSaveChoice}, failure.Conflict)
				}
			}
		})
	}
}

func TestPreparationSaveCLOBOriginalAndHistory(t *testing.T) {
	row := preparationSaveRow{key: preparationSaveTestBatch().Events[0].Key}
	full := strings.Repeat("\u0416\u017e", 1600)
	for _, tc := range []struct {
		name      string
		value     *string
		predicate string
		history   string
	}{
		{"null", nil, "TEKST IS NULL", "NULL"},
		{"empty", saveString(""), "TEKST IS NOT NULL AND DBMS_LOB.GETLENGTH(TEKST) = 0", "EMPTY_CLOB()"},
		{"full", &full, "DBMS_LOB.COMPARE(TEKST, :1) = 0", ":1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := &preparationLockDriver{authQuery: func(query string, args []driver.NamedValue) (driver.Rows, error) {
				require.Contains(t, query, tc.predicate)
				if tc.name == "full" {
					require.Contains(t, query, "TO_DATE(:2")
					require.Equal(t, goOra.Clob{String: full, Valid: true}, args[0].Value)
					args = args[1:]
				}
				require.Len(t, args, 3)
				require.Equal(t, row.key.Datizv, args[0].Value)
				return &authRows{columns: []string{"match"}, values: [][]driver.Value{{int64(1)}}}, nil
			}}
			repo := lockTestRepo(t, d)
			tx, err := repo.DB.BeginTx(context.Background(), nil)
			require.NoError(t, err)
			defer tx.Rollback()
			matches, err := preparationSaveOriginalMatches(context.Background(), tx, row, "TEKST",
				models.PreparationFieldChange{Field: models.PreparationSaveText, Original: tc.value})
			require.NoError(t, err)
			require.True(t, matches)
			binds, expression := appendPreparationHistoryLOB(nil, tc.value)
			require.Equal(t, tc.history, expression)
			if tc.name == "full" {
				require.Equal(t, []any{goOra.Clob{String: full, Valid: true}}, binds)
			} else {
				require.Empty(t, binds)
			}
		})
	}
}

func TestPreparationSaveEventTypeLOV(t *testing.T) {
	db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
		require.Contains(t, query, "UPPER(STATUS) = 'A' ORDER BY SORTR, ID")
		require.Len(t, args, 1)
		require.Equal(t, int64(3), args[0].Value)
		return &authRows{columns: []string{"ID", "SIFRA", "NAZIV"}, values: [][]driver.Value{{"9999999999999999999", "X", "Type"}}}, nil
	}))
	defer db.Close()
	repo := &OracleDBRepo{DB: db}
	result, err := repo.ListPiMMPreparationEventTypes(context.Background(), 3)
	require.NoError(t, err)
	require.Equal(t, []models.PreparationEventType{{ID: "9999999999999999999", Sifra: "X", Naziv: "Type"}}, result)
	_, err = repo.ListPiMMPreparationEventTypes(context.Background(), 4)
	requireSaveCode(t, err, repository.PreparationSaveInvalidRequest)
}

func TestPreparationSaveDurationLimits(t *testing.T) {
	for _, tc := range []struct {
		point   int
		valid   []string
		invalid []string
	}{
		{1, []string{"00:00", "01:30", "23:59", "24:00"}, []string{"1:30", "024:00", "00001:30", "01:3", "24:01", "25:59", "10:60"}},
		{2, []string{"24:01", "29:57", "99:59", "120:15", "99999:59"}, []string{"10:60", "100000:00"}},
		{3, []string{"00:23", "35:12", "99999:23"}, []string{"00:24", "123456:12"}},
	} {
		require.True(t, validPreparationSaveValue(models.PreparationSaveDuration, nil, tc.point), "T%d: NULL", tc.point)
		for _, value := range tc.valid {
			require.True(t, validPreparationSaveValue(models.PreparationSaveDuration, &value, tc.point), "T%d: %s", tc.point, value)
		}
		for _, value := range tc.invalid {
			require.False(t, validPreparationSaveValue(models.PreparationSaveDuration, &value, tc.point), "T%d: %s", tc.point, value)
		}
	}
}
