package oraclerepo

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
)

type preparationCLOBScenario struct {
	name, filter string
	findContent  func(string) bool
}

type preparationCLOBFixture struct {
	key   models.PreparationEventKey
	items int
}

func TestGetPiMMPreparationCLOBIntegration(t *testing.T) {
	if os.Getenv("TIS_ORACLE_TEST") != "1" || os.Getenv("TIS_ORACLE_TEST_PREP_CLOB") != "1" {
		t.Skip("requires explicit Oracle and read-only CLOB integration opt-in")
	}
	repo, ok := testRepo.(*OracleDBRepo)
	require.True(t, ok && repo != nil, "Oracle test repository is unavailable")
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	require.NoError(t, verifyPreparationLockTestTarget(ctx, repo.DB, os.Getenv("TIS_ORACLE_TEST_LOCK_TARGET")))

	scenarios := []preparationCLOBScenario{
		{name: "NULL", filter: "g.TEKST IS NULL"},
		{name: "EMPTY_CLOB", filter: "g.TEKST IS NOT NULL AND DBMS_LOB.GETLENGTH(g.TEKST) = 0"},
		{name: "CONTENT", filter: "DBMS_LOB.GETLENGTH(g.TEKST) > 0"},
		{name: "Unicode", filter: "DBMS_LOB.GETLENGTH(g.TEKST) > 0", findContent: func(text string) bool {
			return strings.IndexFunc(text, func(r rune) bool { return r > 127 }) >= 0
		}},
		// AL32UTF8 uses at most four bytes per character. A candidate with
		// <= 1000 character units cannot satisfy the byte threshold.
		{name: "over_4000_bytes", filter: "DBMS_LOB.GETLENGTH(g.TEKST) > 1000", findContent: func(text string) bool {
			return len(text) > 4000
		}},
		{name: "group_with_multiple_items", filter: "v.item_count > 1"},
	}
	type preparationMonth struct{ year, month, point int }
	months := make(map[preparationMonth]models.PreparationResult)
	verified := 0
	for point := 1; point <= 4; point++ {
		t.Run(fmt.Sprintf("T%d", point), func(t *testing.T) {
			for _, scenario := range scenarios {
				t.Run(scenario.name, func(t *testing.T) {
					if point == 4 && scenario.name == "group_with_multiple_items" {
						t.Skip("T4 has no detail items in the preparation view")
					}
					fixture, found, err := findPreparationCLOBFixture(ctx, repo.DB, point, scenario)
					require.True(t, err == nil, "read-only Oracle fixture search failed")
					if !found {
						t.Skip("scenario unconfirmed: fixture search did not find a suitable existing event")
					}
					date, err := time.Parse(preparationSaveDateLayout, fixture.key.Datizv)
					require.True(t, err == nil, "invalid Oracle fixture date")
					month := preparationMonth{date.Year(), int(date.Month()), point}
					result, ready := months[month]
					if !ready {
						result, err = repo.GetPiMMPreparation(ctx, month.year, month.month, month.point)
						require.True(t, err == nil, "GET repository could not read fixture month")
						months[month] = result
					}
					var event *models.PreparationEvent
					for i := range result.Events {
						if result.Events[i].Key == fixture.key {
							require.True(t, event == nil, "duplicate group in the GET repository result")
							event = &result.Events[i]
						}
					}
					require.NotNil(t, event, "fixture absent from the GET repository result")
					require.Equal(t, fixture.items, len(event.Items), "physical item count for the group")
					verifyPreparationCLOBFixture(t, ctx, repo.DB, *event, scenario)
					verified++
				})
			}
		})
	}
	require.Positive(t, verified, "no Oracle CLOB scenario was confirmed")
}

// Discover visible keys through the appropriate view, then examine the base
// CLOB. For T3 the final-day expression uses Gregorian month boundaries.
func findPreparationCLOBFixture(ctx context.Context, db *sql.DB, point int, scenario preparationCLOBScenario) (preparationCLOBFixture, bool, error) {
	visible := `SELECT DATIZV, ID1, COUNT(DISTINCT ID_PI_DD) AS item_count
		FROM PGI.PI_MM_PRIP_V WHERE ID_S_TIPD = :1`
	if point == 3 {
		visible += ` AND (VREZAV IS NOT NULL OR DATIZV >= TRUNC(TRUNC(DATIZV, 'MM') + 32, 'MM') - 1)`
	}
	visible += " GROUP BY DATIZV, ID1"
	if point == 4 {
		visible = `SELECT DATIZV, ID1, 0 AS item_count
			FROM PGI.PI_T4_MM_PRIP_V WHERE ID_S_TIPD = :1`
	}
	projection := `SELECT TO_CHAR(g.DATIZV, 'YYYY-MM-DD"T"HH24:MI:SS'), TO_CHAR(g.ID1, 'TM9'), v.item_count`
	if scenario.findContent != nil {
		projection += ", g.TEKST"
	}
	query := "WITH visible AS (" + visible + ") " + projection + `
		FROM visible v JOIN PGI.PI_DDD g ON g.DATIZV = v.DATIZV AND g.ID1 = v.ID1
		WHERE g.ID_S_TIPD = :2 AND ` + scenario.filter
	if scenario.name == "over_4000_bytes" {
		query += " ORDER BY DBMS_LOB.GETLENGTH(g.TEKST) DESC, g.DATIZV DESC, g.ID1"
	} else {
		query += " ORDER BY g.DATIZV DESC, g.ID1"
	}
	if scenario.findContent == nil {
		query += " FETCH FIRST 1 ROW ONLY"
	}
	rows, err := db.QueryContext(ctx, query, point, point)
	if err != nil {
		return preparationCLOBFixture{}, false, err
	}
	defer rows.Close()
	for rows.Next() {
		fixture := preparationCLOBFixture{key: models.PreparationEventKey{Tipd: point}}
		dest := []any{&fixture.key.Datizv, &fixture.key.ID1, &fixture.items}
		var candidate sql.NullString
		if scenario.findContent != nil {
			dest = append(dest, &candidate)
		}
		if err := rows.Scan(dest...); err != nil {
			return preparationCLOBFixture{}, false, err
		}
		if scenario.findContent == nil {
			return fixture, true, nil
		}
		if !candidate.Valid || candidate.String == "" || !utf8.ValidString(candidate.String) {
			return preparationCLOBFixture{}, false, errors.New("positive-length Oracle CLOB fixture was not readable")
		}
		if scenario.findContent(candidate.String) {
			return fixture, true, nil
		}
	}
	return preparationCLOBFixture{}, false, rows.Err()
}

func verifyPreparationCLOBFixture(t *testing.T, ctx context.Context, db *sql.DB, event models.PreparationEvent, scenario preparationCLOBScenario) {
	t.Helper()
	args := preparationSaveGroupArgs(event.Key)
	var isNull int
	var length sql.NullInt64
	// This reads the base row independently of the repository's TEKST_STATE alias.
	err := db.QueryRowContext(ctx, `SELECT CASE WHEN TEKST IS NULL THEN 1 ELSE 0 END, DBMS_LOB.GETLENGTH(TEKST)
		FROM PGI.PI_DDD WHERE `+preparationSaveGroupKeySQL, args...).Scan(&isNull, &length)
	require.True(t, err == nil, "cannot read Oracle CLOB state")
	if scenario.name == "NULL" {
		require.Equal(t, 1, isNull)
	}
	if scenario.name == "EMPTY_CLOB" {
		require.Zero(t, isNull)
		require.True(t, length.Valid && length.Int64 == 0, "fixture is not EMPTY_CLOB")
	}
	if scenario.name == "CONTENT" || scenario.findContent != nil {
		require.True(t, isNull == 0 && length.Valid && length.Int64 > 0, "fixture has no CLOB content")
	}

	wire, err := json.Marshal(event)
	require.True(t, err == nil, "cannot serialize repository event")
	var fields map[string]json.RawMessage
	require.True(t, json.Unmarshal(wire, &fields) == nil, "cannot decode repository event JSON")
	var wireText *string
	require.True(t, json.Unmarshal(fields["tekst"], &wireText) == nil, "cannot decode JSON tekst field")
	switch {
	case isNull == 1:
		require.False(t, length.Valid, "Oracle reported a length for NULL")
		require.True(t, event.Tekst == nil && wireText == nil, "Oracle NULL must remain nil and JSON null")
	case length.Valid && length.Int64 == 0:
		require.True(t, event.Tekst != nil && *event.Tekst == "" && wireText != nil && *wireText == "",
			"Oracle EMPTY_CLOB must become an empty Go and JSON string")
	default:
		require.True(t, isNull == 0 && length.Valid && length.Int64 > 0, "unexpected Oracle CLOB state")
		require.True(t, event.Tekst != nil && *event.Tekst != "" && utf8.ValidString(*event.Tekst), "GET did not return valid CLOB content")
		require.True(t, wireText != nil && *wireText == *event.Tekst, "JSON changed CLOB content")
		if scenario.findContent != nil {
			require.True(t, scenario.findContent(*event.Tekst), "GET content does not satisfy the fixture criterion")
		}
		comparePreparationCLOBContent(t, ctx, db, event.Key, *event.Tekst, length.Int64)
	}
}

func comparePreparationCLOBContent(t *testing.T, ctx context.Context, db *sql.DB, key models.PreparationEventKey, text string, length int64) {
	t.Helper()
	// Bind UTF-8 chunks as VARCHAR2, convert them in SQL and compare with
	// the original CLOB at successive Oracle offsets. The final length check
	// rejects truncated prefixes. No driver-side temporary LOB writes are needed.
	const maxBindBytes = 3000
	const query = `WITH expected AS (SELECT TO_CLOB(:1) AS chunk FROM DUAL)
		SELECT CASE WHEN DBMS_LOB.COMPARE(g.TEKST, e.chunk, DBMS_LOB.GETLENGTH(e.chunk), :2, 1) = 0
		            THEN 1 ELSE 0 END, DBMS_LOB.GETLENGTH(e.chunk)
		FROM PGI.PI_DDD g CROSS JOIN expected e
		WHERE g.DATIZV = TO_DATE(:3, 'YYYY-MM-DD"T"HH24:MI:SS')
		  AND g.ID_S_TIPD = :4 AND g.ID1 = TO_NUMBER(:5)`
	var offset int64 = 1
	for len(text) > 0 {
		end := min(len(text), maxBindBytes)
		for end < len(text) && !utf8.RuneStart(text[end]) {
			end--
		}
		var matches int
		var units int64
		err := db.QueryRowContext(ctx, query, text[:end], offset, key.Datizv, key.Tipd, key.ID1).
			Scan(&matches, &units)
		require.True(t, err == nil && matches == 1 && units > 0, "Oracle CLOB content comparison failed")
		offset += units
		text = text[end:]
	}
	require.Equal(t, length, offset-1, "the GET content must cover the full Oracle CLOB")
}
