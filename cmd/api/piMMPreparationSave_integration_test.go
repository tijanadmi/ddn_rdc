package api

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	goOra "github.com/sijms/go-ora/v2"
	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/internal/testsupport/preparationsave"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
	"github.com/tijanadmi/ddn_rdc/repository/oraclerepo"
	"github.com/tijanadmi/ddn_rdc/token"
	"github.com/tijanadmi/ddn_rdc/util"
)

type saveOracleHTTPChange struct {
	Field    models.PreparationSaveField `json:"polje"`
	Original *string                     `json:"original"`
	New      *string                     `json:"novo"`
}

type saveOracleHTTPItem struct {
	ID      string                 `json:"id_pi_dd"`
	Changes []saveOracleHTTPChange `json:"izmene"`
}

type saveOracleHTTPEvent struct {
	Key     models.PreparationEventKey `json:"kljuc"`
	Changes []saveOracleHTTPChange     `json:"izmene"`
	Items   []saveOracleHTTPItem       `json:"stavke"`
}

func TestPiMMPreparationSaveHTTPIntegration(t *testing.T) {
	cfg, err := preparationsave.ReadConfig(preparationsave.HTTP)
	if errors.Is(err, preparationsave.ErrOptInRequired) {
		t.Skip("requires explicit Oracle HTTP save opt-in")
	}
	require.NoError(t, err)
	config, err := util.LoadConfig("../..")
	require.True(t, err == nil, "cannot load Oracle test configuration")
	db, err := sql.Open(config.DBDriver, config.DBSource)
	require.True(t, err == nil, "cannot open Oracle test connection")
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(2)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	manifest, err := preparationsave.ReadManifest(ctx, db, cfg)
	require.NoError(t, err)
	repo := &oraclerepo.OracleDBRepo{DB: db}
	profiles, err := preparationsave.CheckProfiles(ctx, repo)
	require.NoError(t, err)
	server, err := NewServer(util.Config{TokenSymmetricKey: "isolated-preparation-save-http-oracle-test-key"}, repo)
	require.NoError(t, err)
	cookies := make(map[int64]*http.Cookie, len(profiles))
	actors := make(map[int64]preparationsave.Profile, len(profiles))
	for _, profile := range profiles {
		user, err := repo.GetAuthUserByID(ctx, profile.UserID)
		require.True(t, err == nil && user != nil, "cannot resolve HTTP test user")
		roles := make([]string, 0, len(user.Roles))
		for _, role := range user.Roles {
			roles = append(roles, role.Code)
		}
		raw, _, err := server.tokenMaker.CreateToken(user.IDUser, user.Username, roles, token.Access, 5*time.Minute)
		require.True(t, err == nil, "cannot issue test access token")
		cookies[user.IDUser] = &http.Cookie{Name: "access_token", Value: raw}
		actors[user.IDUser] = profile
	}
	t.Cleanup(func() {
		check, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var n int
		if err := db.QueryRowContext(check, `SELECT COUNT(*) FROM PGI.PI_MM_LOCK WHERE PERIOD = TO_DATE(:1,'YYYY-MM-DD')`, cfg.Period+"-01").Scan(&n); err != nil || n != 0 {
			t.Error("final Oracle lock verification failed")
		}
	})

	const zam, zamPeer, vn int64 = 1, 3, 2
	const periodJSON = `{"year":2099,"month":7}`
	const periodQuery = "?year=2099&month=7"
	const readPath = "/mesecni/priprema"
	tokens := map[int64]string{}
	send := func(t *testing.T, ctx context.Context, user int64, method, path string, body []byte) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewReader(body)).WithContext(ctx)
		req.Header.Set("Content-Type", "application/json")
		if cookie := cookies[user]; cookie != nil {
			actor := actors[user]
			req.Header.Set(preparationIdentityHeader, fmt.Sprintf("%d:%d:%d", user, actor.KorID, actor.CommissionID))
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		server.router.ServeHTTP(rec, req)
		// Register acquisition cleanup before asserting response headers.
		if !strings.HasPrefix(path, readPath+"?") && !(method == http.MethodPost && path == preparationLockPath) {
			require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
		}
		return rec
	}
	key := func(i int) models.PreparationEventKey {
		group := manifest.Groups[i]
		return models.PreparationEventKey{Datizv: group.DatIzv, Tipd: group.Point, ID1: group.ID1}
	}
	change := func(field models.PreparationSaveField, original, next *string) saveOracleHTTPChange {
		return saveOracleHTTPChange{field, original, next}
	}
	val := func(s string) *string { return &s }
	event := func(i int, changes ...saveOracleHTTPChange) saveOracleHTTPEvent {
		return saveOracleHTTPEvent{key(i), append([]saveOracleHTTPChange{}, changes...), []saveOracleHTTPItem{}}
	}
	batch := func(t *testing.T, point int, lock string, events ...saveOracleHTTPEvent) []byte {
		t.Helper()
		data, err := json.Marshal(struct {
			models.PreparationLockPeriod
			Point  int                   `json:"tipd"`
			Token  string                `json:"lockToken"`
			Events []saveOracleHTTPEvent `json:"dogadjaji"`
		}{models.PreparationLockPeriod{Year: 2099, Month: 7}, point, lock, append([]saveOracleHTTPEvent{}, events...)})
		require.NoError(t, err)
		return data
	}
	decode := func(t *testing.T, rec *httptest.ResponseRecorder, status int, out any) {
		t.Helper()
		require.Equal(t, status, rec.Code)
		for _, lock := range tokens {
			require.False(t, bytes.Contains(rec.Body.Bytes(), []byte(lock)), "response exposes lock token")
		}
		require.True(t, json.Unmarshal(rec.Body.Bytes(), out) == nil, "unexpected response JSON")
	}
	reject := func(t *testing.T, user int64, method, path string, body []byte, status int, code repository.PreparationSaveErrorCode) preparationSaveErrorResponse {
		t.Helper()
		var response preparationSaveErrorResponse
		decode(t, send(t, ctx, user, method, path, body), status, &response)
		require.Equal(t, code, response.Code)
		return response
	}
	get := func(t *testing.T, user int64, point int) preparationResponse {
		t.Helper()
		var result preparationResponse
		decode(t, send(t, ctx, user, http.MethodGet, readPath+periodQuery+fmt.Sprintf("&tipd=%d", point), nil), http.StatusOK, &result)
		require.Equal(t, actors[user].CommissionID, result.ActiveCommission.ID)
		require.Equal(t, point, result.Tipd)
		require.Equal(t, [...]int{0, 1, 1, 2, 1}[point], result.TotalGroups)
		require.Equal(t, [...]int{0, 2, 1, 2, 0}[point], result.TotalRows)
		require.Len(t, result.Events, result.TotalGroups)
		return result
	}
	save := func(t *testing.T, user int64, point int, events ...saveOracleHTTPEvent) models.PreparationSaveResult {
		t.Helper()
		var result models.PreparationSaveResult
		rec := send(t, ctx, user, http.MethodPost, preparationSavePath, batch(t, point, tokens[user], events...))
		if rec.Code != http.StatusOK {
			var failure struct {
				Code        repository.PreparationSaveErrorCode `json:"code"`
				OperationID *string                             `json:"idOperacije"`
			}
			if json.Unmarshal(rec.Body.Bytes(), &failure) == nil && failure.Code == repository.PreparationSaveCommitFailed &&
				failure.OperationID != nil && uuid.Validate(*failure.OperationID) == nil {
				t.Logf("UNCERTAIN_OPERATION|%s", *failure.OperationID)
			}
		}
		decode(t, rec, http.StatusOK, &result)
		if result.OperationID != nil {
			require.True(t, uuid.Validate(*result.OperationID) == nil, "invalid operation ID")
			t.Logf("OPERATION|%s", *result.OperationID)
		}
		return result
	}
	historyCount := func(t *testing.T) int {
		t.Helper()
		var total int
		err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM PGI.PI_DDD_HIST
   WHERE DATIZV >= TO_DATE(:1,'YYYY-MM-DD') AND DATIZV < TO_DATE(:2,'YYYY-MM-DD')`, cfg.Period+"-01", "2099-08-01").Scan(&total)
		require.True(t, err == nil, "cannot read group history count")
		for _, item := range manifest.Items {
			var count int
			err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM PGI.PI_DD_HIST WHERE ID_PI_DD=TO_NUMBER(:1)`, item.ID).Scan(&count)
			require.True(t, err == nil, "cannot read item history count")
			total += count
		}
		return total
	}

	if !t.Run("authentication_LOV_and_missing_lock", func(t *testing.T) {
		reject(t, 0, http.MethodPost, preparationSavePath, []byte("{}"), http.StatusUnauthorized, repository.PreparationSaveInactiveUser)
		reject(t, 0, http.MethodGet, preparationEventTypesPath+"?tipd=1", nil, http.StatusUnauthorized, repository.PreparationSaveInactiveUser)
		for point, want := range []string{"47", "29", "51"} {
			var result struct {
				Point int                           `json:"tipd"`
				Types []models.PreparationEventType `json:"vrste"`
			}
			decode(t, send(t, ctx, zam, http.MethodGet, fmt.Sprintf("%s?tipd=%d", preparationEventTypesPath, point+1), nil), http.StatusOK, &result)
			require.Equal(t, point+1, result.Point)
			require.Contains(t, eventTypeHTTPIDs(result.Types), want)
		}
		reject(t, zam, http.MethodGet, preparationEventTypesPath+"?tipd=4", nil, http.StatusBadRequest, repository.PreparationSaveInvalidRequest)
		reject(t, zam, http.MethodGet, preparationEventTypesPath+"?tipd=1&tipd=2", nil, http.StatusBadRequest, repository.PreparationSaveInvalidRequest)
		reject(t, zam, http.MethodPost, preparationSavePath, batch(t, 1, strings.Repeat("A", 32)), http.StatusConflict, repository.PreparationSaveInvalidLock)
		require.Zero(t, historyCount(t))
	}) {
		return
	}

	for _, user := range []int64{zam, vn} {
		rec := send(t, ctx, user, http.MethodPost, preparationLockPath, []byte(periodJSON))
		var lock models.PreparationLockAcquisition
		decodeErr := json.Unmarshal(rec.Body.Bytes(), &lock)
		if rec.Code == http.StatusCreated && decodeErr == nil && validHTTPPreparationLockToken(lock.LockToken) {
			t.Cleanup(func() {
				cleanup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()
				body, err := json.Marshal(struct {
					models.PreparationLockPeriod
					Token string `json:"lockToken"`
				}{models.PreparationLockPeriod{Year: 2099, Month: 7}, lock.LockToken})
				if err != nil {
					t.Error("could not encode release request")
					return
				}
				rec := send(t, cleanup, user, http.MethodPost, preparationLockPath+"/release", body)
				if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
					t.Error("fixture release failed")
				}
			})
		}
		require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
		decode(t, rec, http.StatusCreated, &lock)
		require.True(t, validHTTPPreparationLockToken(lock.LockToken), "acquire response did not contain a valid lock token")
		tokens[user] = lock.LockToken
		require.True(t, lock.Locked)
		require.Equal(t, models.PreparationLockPeriod{Year: 2099, Month: 7}, lock.Period)
	}

	before := get(t, zam, 1).Events[0]
	itemID := manifest.Items[0].ID
	beforeItem := findSaveOracleHTTPItem(t, before, itemID)
	require.Equal(t, key(0), before.Key)
	require.True(t, before.Tekst != nil && *before.Tekst == "", "T1 fixture must start with EMPTY_CLOB")
	require.True(t, before.CommissionChoices[1] != nil && *before.CommissionChoices[1] == " ", "T1 choice must start with one space")
	const choice, text, description, eventType, t4Description = models.PreparationSaveChoice, models.PreparationSaveText, models.PreparationSaveDescription, models.PreparationSaveEventType, models.PreparationSaveT4Description

	if !t.Run("validation_authorization_and_no_op", func(t *testing.T) {
		good := batch(t, 1, tokens[zam], event(0, change(choice, val(" "), val("1"))))
		missing := bytes.Replace(good, []byte(`"original":" ",`), nil, 1)
		require.False(t, bytes.Equal(good, missing), "invalid transport case was not constructed")
		reject(t, zam, http.MethodPost, preparationSavePath, missing, http.StatusBadRequest, repository.PreparationSaveInvalidRequest)
		reject(t, zam, http.MethodPost, preparationSavePath, batch(t, 1, strings.Repeat("A", 32)), http.StatusConflict, repository.PreparationSaveInvalidLock)
		reject(t, zamPeer, http.MethodPost, preparationSavePath, good, http.StatusConflict, repository.PreparationSaveInvalidLock)
		reject(t, vn, http.MethodPost, preparationSavePath, batch(t, 1, tokens[vn], event(0, change(text, val(""), val("x")))), http.StatusForbidden, repository.PreparationSaveFieldForbidden)
		invalid := event(0)
		invalid.Items = append(invalid.Items, saveOracleHTTPItem{itemID, []saveOracleHTTPChange{change(eventType, nil, val("29"))}})
		reject(t, zam, http.MethodPost, preparationSavePath, batch(t, 1, tokens[zam], invalid), http.StatusBadRequest, repository.PreparationSaveInvalidValue)
		reject(t, zam, http.MethodPost, preparationSavePath, batch(t, 3, tokens[zam], event(4, change(choice, nil, val("1")))), http.StatusConflict, repository.PreparationSaveInvalidTarget)
		var originalTime, afterTime sql.NullString
		datizm := `SELECT TO_CHAR(DATIZM,'YYYY-MM-DD HH24:MI:SS') FROM PGI.PI_DDD
   WHERE DATIZV=TO_DATE(:1,'YYYY-MM-DD"T"HH24:MI:SS') AND ID_S_TIPD=1 AND ID1=TO_NUMBER(:2)`
		err := db.QueryRowContext(ctx, datizm, before.Key.Datizv, before.Key.ID1).Scan(&originalTime)
		require.True(t, err == nil, "cannot check fixture DATIZM")
		require.Equal(t, models.PreparationSaveResult{}, save(t, zam, 1))
		require.Equal(t, models.PreparationSaveResult{}, save(t, zam, 1, event(0, change(choice, val(" "), val(" ")))))
		err = db.QueryRowContext(ctx, datizm, before.Key.Datizv, before.Key.ID1).Scan(&afterTime)
		require.True(t, err == nil, "cannot recheck fixture DATIZM")
		require.Equal(t, originalTime, afterTime)
		require.Equal(t, before, get(t, zam, 1).Events[0])
		require.Zero(t, historyCount(t))
	}) {
		return
	}

	if !t.Run("T1_commit_history_and_stale_batch", func(t *testing.T) {
		long := val("TEST_91_5_B4 HTTP " + strings.Repeat("Ћирилица č", 500))
		nextDescription := val("TEST_91_5_B4 HTTP opis")
		edited := event(0, change(choice, val(" "), val("1")), change(text, val(""), long))
		edited.Items = append(edited.Items, saveOracleHTTPItem{itemID, []saveOracleHTTPChange{change(description, beforeItem.Opis, nextDescription), change(eventType, nil, val("10"))}})
		result := save(t, zam, 1, edited)
		require.NotNil(t, result.OperationID)
		require.Equal(t, models.PreparationSaveResult{OperationID: result.OperationID, EventsChanged: 1, ItemsChanged: 1, FieldsChanged: 4}, result)
		checked := get(t, zam, 1).Events[0]
		hasItem := findSaveOracleHTTPItem(t, checked, itemID)
		require.True(t, checked.Tekst != nil && *checked.Tekst == *long, "T1 CLOB differs after save")
		require.Equal(t, val("1"), checked.CommissionChoices[1])
		require.Equal(t, nextDescription, hasItem.Opis)
		require.Equal(t, val("10"), hasItem.CommissionCorrections["2"].IDSVrpd)
		require.Equal(t, beforeItem.Original, hasItem.Original)
		audit := saveOracleHTTPAudit{ctx: ctx, db: db, actor: actors[zam], operation: *result.OperationID, key: edited.Key}
		audit.check(t, "", "KOM2", val(" "), val("1"))
		audit.check(t, "", "TEKST", val(""), long)
		audit.check(t, itemID, "OPIS", beforeItem.Opis, nextDescription)
		audit.check(t, itemID, "ID_S_VRPD_ZAM", nil, val("10"))
		require.Equal(t, 4, historyCount(t))

		stale := event(0, change(text, long, val("TEST_91_5_B4 must not persist")), change(choice, val(" "), val("1")))
		stale.Items = append(stale.Items, saveOracleHTTPItem{itemID, []saveOracleHTTPChange{change(description, nextDescription, val("TEST_91_5_B4 must not persist"))}})
		conflict := reject(t, zam, http.MethodPost, preparationSavePath, batch(t, 1, tokens[zam], stale), http.StatusConflict, repository.PreparationSaveOriginalConflict)
		require.Equal(t, []models.PreparationSaveConflict{{Key: edited.Key, Field: choice}}, conflict.Conflicts)
		actual := get(t, zam, 1).Events[0]
		require.True(t, actual.Tekst != nil && *actual.Tekst == *long, "conflict changed T1 CLOB")
		require.Equal(t, checked.CommissionChoices, actual.CommissionChoices)
		require.Equal(t, hasItem, findSaveOracleHTTPItem(t, actual, itemID))
		require.Equal(t, 4, historyCount(t))

		vnEdit := event(0, change(choice, val("0"), val("1")))
		vnSave := save(t, vn, 1, vnEdit)
		require.NotNil(t, vnSave.OperationID)
		require.Equal(t, models.PreparationSaveResult{OperationID: vnSave.OperationID, EventsChanged: 1, FieldsChanged: 1}, vnSave)
		saveOracleHTTPAudit{ctx, db, actors[vn], *vnSave.OperationID, vnEdit.Key}.check(t, "", "KOM3", val("0"), val("1"))
		choices := get(t, zam, 1).Events[0].CommissionChoices
		require.Equal(t, val("1"), choices[1])
		require.Equal(t, val("1"), choices[2])
		require.Equal(t, 5, historyCount(t))
		var state models.PreparationLockStatus
		decode(t, send(t, ctx, zam, http.MethodGet, preparationLockPath+periodQuery, nil), http.StatusOK, &state)
		require.True(t, state.Locked)
	}) {
		return
	}

	if !t.Run("T2_NULL_CLOB_and_T3_last_day", func(t *testing.T) {
		initial := get(t, zam, 2).Events[0]
		require.Nil(t, initial.Tekst)
		t2 := event(1, change(text, nil, val("TEST_91_5_B4 HTTP T2 Ћ")))
		t2Save := save(t, zam, 2, t2)
		require.NotNil(t, t2Save.OperationID)
		require.Equal(t, models.PreparationSaveResult{OperationID: t2Save.OperationID, EventsChanged: 1, FieldsChanged: 1}, t2Save)
		saveOracleHTTPAudit{ctx, db, actors[zam], *t2Save.OperationID, t2.Key}.check(t, "", "TEKST", nil, t2.Changes[0].New)
		require.Equal(t, t2.Changes[0].New, get(t, zam, 2).Events[0].Tekst)

		t3 := event(3, change(choice, nil, val("1")))
		t3Save := save(t, zam, 3, t3)
		require.NotNil(t, t3Save.OperationID)
		require.Equal(t, models.PreparationSaveResult{OperationID: t3Save.OperationID, EventsChanged: 1, FieldsChanged: 1}, t3Save)
		saveOracleHTTPAudit{ctx, db, actors[zam], *t3Save.OperationID, t3.Key}.check(t, "", "KOM2", nil, val("1"))
		found := false
		for _, current := range get(t, zam, 3).Events {
			if current.Key == t3.Key {
				require.Equal(t, val("1"), current.CommissionChoices[1])
				found = true
			}
		}
		require.True(t, found, "open T3 event on the last day was not returned")
		require.Equal(t, 7, historyCount(t))
	}) {
		return
	}

	t.Run("T4_commit_and_history", func(t *testing.T) {
		initial := get(t, zam, 4).Events[0]
		require.Empty(t, initial.Items)
		require.Equal(t, key(5), initial.Key)
		edited := event(5, change(t4Description, initial.Opist4, val("TEST_91_5_B4 HTTP T4")))
		result := save(t, zam, 4, edited)
		require.NotNil(t, result.OperationID)
		require.Equal(t, models.PreparationSaveResult{OperationID: result.OperationID, EventsChanged: 1, FieldsChanged: 1}, result)
		current := get(t, zam, 4).Events[0]
		require.Equal(t, edited.Changes[0].New, current.Opist4)
		require.Empty(t, current.Items)
		saveOracleHTTPAudit{ctx, db, actors[zam], *result.OperationID, edited.Key}.check(t, "", "OPIST4", initial.Opist4, edited.Changes[0].New)
		require.Equal(t, 8, historyCount(t))
	})
}

func eventTypeHTTPIDs(rows []models.PreparationEventType) []string {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids
}

func findSaveOracleHTTPItem(t *testing.T, event preparationEventResponse, id string) preparationItemResponse {
	t.Helper()
	for _, item := range event.Items {
		if item.IDPiDD == id {
			return item
		}
	}
	t.Fatal("HTTP read did not return the expected physical item")
	return preparationItemResponse{}
}

type saveOracleHTTPAudit struct {
	ctx       context.Context
	db        *sql.DB
	actor     preparationsave.Profile
	operation string
	key       models.PreparationEventKey
}

func (a saveOracleHTTPAudit) check(t *testing.T, itemID, column string, original, next *string) {
	t.Helper()
	args := []any{a.operation, a.actor.UserID, a.actor.KorID, a.actor.CommissionID, column}
	table, predicate := "PI_DDD_HIST", `DATIZV=TO_DATE(:6,'YYYY-MM-DD"T"HH24:MI:SS') AND ID_S_TIPD=:7 AND ID1=TO_NUMBER(:8)`
	if itemID == "" {
		args = append(args, a.key.Datizv, a.key.Tipd, a.key.ID1)
	} else {
		table, predicate = "PI_DD_HIST", "ID_PI_DD=TO_NUMBER(:6)"
		args = append(args, itemID)
	}
	query := `SELECT COUNT(*) FROM PGI.` + table + ` WHERE ID_OPERACIJE=:1 AND ID_USER=:2 AND ID_KOR=:3
  AND ID_S_KOM=:4 AND NAZIV_POLJA=:5 AND IZVOR='WEB' AND TIP_AKCIJE='U' AND DATIZM IS NOT NULL AND ` + predicate
	for _, value := range []struct {
		column string
		text   *string
	}{{"STARA_VREDNOST", original}, {"NOVA_VREDNOST", next}} {
		switch {
		case value.text == nil:
			query += " AND " + value.column + " IS NULL"
		case *value.text == "":
			query += " AND " + value.column + " IS NOT NULL AND DBMS_LOB.GETLENGTH(" + value.column + ")=0"
		default:
			args = append(args, goOra.Clob{String: *value.text, Valid: true})
			query += fmt.Sprintf(" AND DBMS_LOB.COMPARE(%s,:%d)=0", value.column, len(args))
		}
	}
	var count int
	err := a.db.QueryRowContext(a.ctx, query, args...).Scan(&count)
	require.True(t, err == nil, "Oracle audit read failed")
	require.Equal(t, 1, count, "unexpected Oracle audit record for %s", column)
}
