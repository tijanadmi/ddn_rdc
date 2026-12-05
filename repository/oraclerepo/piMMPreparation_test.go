package oraclerepo

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

func TestGetPiMMPreparation(t *testing.T) {
	longText := strings.Repeat("Љубљана 🌿", 900)
	detail := func(day, id string, id2 driver.Value) []driver.Value {
		return []driver.Value{
			day, int64(2), "7", longText, "1", "0", nil, " ", "1", "0", nil, " ",
			id, "9223372036854775809", id2, "Опис", "2020-03-01T00:00:01", "2020-03-02T01:02:03", "01:00",
			int64(6), nil, nil, nil, nil, nil,
			nil, nil, nil, "10.5", nil, nil, nil, nil,
			int64(2), "Original", nil, nil, nil, nil, nil,
			"123.45", nil, "Grupa razloga", "Razlog",
			nil, nil, nil, "Напомена", int64(3), "Korekcija", "02:00",
			nil, nil, nil, nil,
			"9999999999999999997", "9999999999999999996", "9999999999999999995", "A", "R", "1", "PGI01", "2020-03-01T04:05:06", "2020-03-02T07:08:09",
			"11", "12", "Trafo 12", "220/110", "13", "14", "15", "16", "17", "VR", "18", "19", "20", "21", "22", "23", "24", "25",
			"G", "2020-03-03T10:11:12", "2020-03-04T13:14:15",
		}
	}
	first := detail("2020-03-01T12:34:56", "9999999999999999999", int64(0))
	second := detail("2020-03-01T12:34:56", "9999999999999999998", nil)
	third := detail("2020-03-02T00:00:00", "9999999999999999997", nil)
	conflict := detail("2020-03-01T12:34:56", "9999999999999999996", nil)
	conflict[7] = nil
	textConflict := append([]driver.Value(nil), second...)
	textConflict[3] = "Други текст"
	statusConflict := append([]driver.Value(nil), second...)
	statusConflict[82] = nil
	dateCreatedConflict := append([]driver.Value(nil), second...)
	dateCreatedConflict[83] = "2020-03-03T10:11:13"
	dateChangedConflict := append([]driver.Value(nil), second...)
	dateChangedConflict[84] = nil
	badScan := detail("2020-03-01T00:00:00", "9999999999999999995", nil)
	badScan[12] = nil
	t3 := detail("2020-03-01T00:00:00", "9999999999999999994", nil)
	t3[1], t3[18] = int64(3), "1085:13"
	clear(t3[55:])
	t4 := []driver.Value{"2020-03-01T00:00:00", int64(4), "7", "Текст", nil, nil, nil, nil, nil, nil, nil, nil, "MRC", "Опис T4", "T", "2020-03-05T16:17:18", "2020-03-06T19:20:21"}
	injected := errors.New("injected database error")

	for _, tc := range []struct {
		name    string
		point   int
		values  [][]driver.Value
		query   error
		iter    error
		wantErr string
	}{
		{name: "T2 grouping", point: 2, values: [][]driver.Value{first, second, third}},
		{name: "T3 duration", point: 3, values: [][]driver.Value{t3}},
		{name: "T4 event", point: 4, values: [][]driver.Value{t4}},
		{name: "empty", point: 1},
		{name: "duplicate item", point: 2, values: [][]driver.Value{first, first}, wantErr: "duplicate monthly preparation item"},
		{name: "inconsistent group", point: 2, values: [][]driver.Value{first, conflict}, wantErr: "inconsistent monthly preparation group"},
		{name: "inconsistent group CLOB", point: 2, values: [][]driver.Value{first, textConflict}, wantErr: "inconsistent monthly preparation group"},
		{name: "inconsistent group status", point: 2, values: [][]driver.Value{first, statusConflict}, wantErr: "inconsistent monthly preparation group"},
		{name: "inconsistent group creation date", point: 2, values: [][]driver.Value{first, dateCreatedConflict}, wantErr: "inconsistent monthly preparation group"},
		{name: "inconsistent group modification date", point: 2, values: [][]driver.Value{first, dateChangedConflict}, wantErr: "inconsistent monthly preparation group"},
		{name: "duplicate T4 group", point: 4, values: [][]driver.Value{t4, t4}, wantErr: "duplicate T4 event"},
		{name: "query failure", point: 1, query: injected, wantErr: "query monthly preparation"},
		{name: "scan failure", point: 2, values: [][]driver.Value{badScan}, wantErr: "scan monthly preparation"},
		{name: "iteration failure", point: 2, values: [][]driver.Value{first}, iter: injected, wantErr: "iterate monthly preparation"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
				expectedArgs := []driver.NamedValue{
					{Ordinal: 1, Value: "2020-03-01"}, {Ordinal: 2, Value: "2020-04-01"},
					{Ordinal: 3, Value: int64(tc.point)},
				}
				if tc.point == 3 {
					expectedArgs = append(expectedArgs, driver.NamedValue{Ordinal: 4, Value: "2020-03-31"})
				}
				require.Equal(t, expectedArgs, args)
				columnCount := len(first)
				if tc.point == 3 {
					require.Equal(t, piMMPreparationT3Query, query)
				} else if tc.point == 4 {
					require.Equal(t, piMMPreparationT4Query, query)
					columnCount = len(t4)
				} else {
					require.Equal(t, piMMPreparationQuery, query)
				}
				if tc.query != nil {
					return nil, tc.query
				}
				rows := &authRows{columns: make([]string, columnCount), values: tc.values}
				if tc.iter != nil {
					return pgiFailingRows{rows, tc.iter}, nil
				}
				return rows, nil
			}))
			t.Cleanup(func() { _ = db.Close() })
			got, err := (&OracleDBRepo{DB: db}).GetPiMMPreparation(context.Background(), 2020, 3, tc.point)
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				require.Nil(t, got.Events)
				require.Zero(t, got.TotalRows)
				require.Zero(t, got.TotalGroups)
				return
			}
			require.NoError(t, err)
			switch tc.name {
			case "empty":
				require.NotNil(t, got.Events)
				require.Empty(t, got.Events)
				require.Zero(t, got.TotalGroups)
				require.Zero(t, got.TotalRows)
			case "T2 grouping":
				require.Equal(t, 2, got.TotalGroups)
				require.Equal(t, 3, got.TotalRows)
				group, next := got.Events[0], got.Events[1]
				require.Equal(t, group.Key.ID1, next.Key.ID1)
				require.Equal(t, 1, group.RBR)
				require.Equal(t, 2, next.RBR)
				require.Len(t, group.Items, 2)
				for index, expected := range []any{"1", "0", nil, " ", "1", "0", nil, " "} {
					if expected == nil {
						require.Nil(t, group.CommissionChoices[index])
					} else {
						require.Equal(t, expected, *group.CommissionChoices[index])
					}
				}
				require.Equal(t, longText, *group.Tekst)
				require.Equal(t, "2020-03-01T12:34:56", group.Key.Datizv)
				require.Equal(t, "G", *group.Status)
				require.Equal(t, "2020-03-03T10:11:12", *group.DatPri)
				require.Equal(t, "2020-03-04T13:14:15", *group.DatIzm)
				require.Equal(t, "0", *group.Items[0].ID2)
				require.Nil(t, group.Items[1].ID2)
				require.Equal(t, 2, group.Items[1].RedniBrojStavke)
				require.Equal(t, 1, next.Items[0].RedniBrojStavke)
				item := group.Items[0]
				require.Equal(t, "2020-03-01T00:00:01", *item.Original.Vrepoc)
				require.Equal(t, "2020-03-02T01:02:03", *item.Original.Vrezav)
				require.Equal(t, "9999999999999999997", *item.IDSeq)
				require.Equal(t, "9999999999999999996", *item.IDDogSmene)
				require.Equal(t, "9999999999999999995", *item.IDStavke)
				require.Equal(t, "A", *item.Status)
				require.Equal(t, "R", *item.TxRx)
				require.Equal(t, "1", *item.Prenet)
				require.Equal(t, "PGI01", *item.PGIKor)
				require.Equal(t, "2020-03-01T04:05:06", *item.DatPri)
				require.Equal(t, "2020-03-02T07:08:09", *item.DatIzm)
				require.Equal(t, "11", *item.Original.IDTipOb)
				require.Equal(t, "12", *item.Original.TrafoID)
				require.Equal(t, "Trafo 12", *item.Original.TrafoNaz)
				require.Equal(t, "220/110", *item.Original.PrenOdn)
				require.Equal(t, "13", *item.Original.ID2TipOb)
				require.Equal(t, "14", *item.Original.ObID2)
				require.Equal(t, "15", *item.Original.IDSNap)
				require.Equal(t, "16", *item.Original.P2TrafID)
				require.Equal(t, "17", *item.Original.Funkc)
				require.Equal(t, "VR", *item.Original.SkrVrpd)
				require.Equal(t, "18", *item.Original.IDSVremUsl)
				require.Equal(t, "19", *item.Original.ID1SGruZr)
				require.Equal(t, "20", *item.Original.ID1SUzrok)
				require.Equal(t, "21", *item.Original.ID2SGruZr)
				require.Equal(t, "22", *item.Original.ID2SUzrok)
				require.Equal(t, "23", *item.Original.IDSVrOpr)
				require.Equal(t, "24", *item.Original.IDSGrRaz)
				require.Equal(t, "25", *item.Original.IDSRazlog)
				require.Equal(t, "9999999999999999999", item.IDPiDD)
				require.Equal(t, "9223372036854775809", *item.IDPiPI)
				require.Equal(t, "Razlog", *item.Original.Razlog)
				require.Equal(t, "10.5", *item.Original.Napon)
				require.Equal(t, "123.45", *item.Original.Snaga)
				require.Equal(t, "Original", *item.Original.NazVrpd)
				require.Equal(t, "Korekcija", *item.CommissionCorrections["3"].NazVrpd)
			case "T3 duration":
				group := got.Events[0]
				item := group.Items[0]
				require.Equal(t, "1085:13", *item.Original.Trajanje)
				require.Nil(t, group.Status)
				require.Nil(t, group.DatPri)
				require.Nil(t, group.DatIzm)
				require.Nil(t, item.IDSeq)
				require.Nil(t, item.IDDogSmene)
				require.Nil(t, item.IDStavke)
				require.Nil(t, item.Status)
				require.Nil(t, item.TxRx)
				require.Nil(t, item.Prenet)
				require.Nil(t, item.PGIKor)
				require.Nil(t, item.DatPri)
				require.Nil(t, item.DatIzm)
				require.Nil(t, item.Original.IDTipOb)
				require.Nil(t, item.Original.TrafoID)
				require.Nil(t, item.Original.TrafoNaz)
				require.Nil(t, item.Original.PrenOdn)
				require.Nil(t, item.Original.ID2TipOb)
				require.Nil(t, item.Original.ObID2)
				require.Nil(t, item.Original.IDSNap)
				require.Nil(t, item.Original.P2TrafID)
				require.Nil(t, item.Original.Funkc)
				require.Nil(t, item.Original.SkrVrpd)
				require.Nil(t, item.Original.IDSVremUsl)
				require.Nil(t, item.Original.ID1SGruZr)
				require.Nil(t, item.Original.ID1SUzrok)
				require.Nil(t, item.Original.ID2SGruZr)
				require.Nil(t, item.Original.ID2SUzrok)
				require.Nil(t, item.Original.IDSVrOpr)
				require.Nil(t, item.Original.IDSGrRaz)
				require.Nil(t, item.Original.IDSRazlog)
			case "T4 event":
				require.Equal(t, 1, got.TotalGroups)
				require.Zero(t, got.TotalRows)
				require.NotNil(t, got.Events[0].Items)
				require.Empty(t, got.Events[0].Items)
				require.Equal(t, "MRC", *got.Events[0].MRC)
				require.Equal(t, "Опис T4", *got.Events[0].Opist4)
				group := got.Events[0]
				require.Equal(t, "T", *group.Status)
				require.Equal(t, "2020-03-05T16:17:18", *group.DatPri)
				require.Equal(t, "2020-03-06T19:20:21", *group.DatIzm)
			}
		})
	}
}

func TestPiMMPreparationProjection(t *testing.T) {
	for _, tc := range []struct {
		name  string
		query string
		count int
		tail  []string
	}{
		{"T1–T3", piMMPreparationQuery, 85, []string{"ID_SEQ", "ID_DOG_SMENE", "ID_STAVKE", "STATUS", "TX_RX", "PRENET", "PGI_KOR", "DATPRI", "DATIZM", "ID_TIPOB", "TRAFO_ID", "TRAFO_NAZ", "PREN_ODN", "ID2_TIPOB", "OB_ID2", "ID_S_NAP", "P2_TRAF_ID", "FUNKC", "SKR_VRPD", "ID_S_VREM_USL", "ID1_S_GRUZR", "ID1_S_UZROK", "ID2_S_GRUZR", "ID2_S_UZROK", "ID_S_VROPR", "ID_S_GRRAZ", "ID_S_RAZLOG", "STATUS_GRUPE", "DATPRI_GRUPE", "DATIZM_GRUPE"}},
		{"T4", piMMPreparationT4Query, 17, []string{"STATUS", "DATPRI", "DATIZM"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			projection, _, found := strings.Cut(tc.query, "FROM PGI.")
			require.True(t, found)
			columns := regexp.MustCompile(`v\.([A-Z0-9_]+)`).FindAllStringSubmatch(projection, -1)
			require.Len(t, columns, tc.count)
			names := make([]string, 0, len(columns))
			seen := make(map[string]bool)
			for _, column := range columns {
				name := column[1]
				require.False(t, seen[name], "duplicate projected column %s", name)
				seen[name] = true
				names = append(names, name)
			}
			require.Equal(t, tc.tail, names[len(names)-len(tc.tail):])
		})
	}
}

func TestGetPiMMPreparationPeriod(t *testing.T) {
	repo := &OracleDBRepo{}
	for _, input := range [][3]int{{0, 1, 1}, {10000, 1, 1}, {2020, 0, 1}, {2020, 13, 1}, {2020, 1, 0}, {2020, 1, 5}, {9999, 12, 1}} {
		_, err := repo.GetPiMMPreparation(context.Background(), input[0], input[1], input[2])
		require.Error(t, err, "input %v", input)
	}

	db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
		require.Equal(t, piMMPreparationT4Query, query)
		require.Equal(t, []driver.NamedValue{
			{Ordinal: 1, Value: "2020-12-01"}, {Ordinal: 2, Value: "2021-01-01"},
			{Ordinal: 3, Value: int64(4)},
		}, args)
		return &authRows{columns: make([]string, 17)}, nil
	}))
	t.Cleanup(func() { _ = db.Close() })
	_, err := (&OracleDBRepo{DB: db}).GetPiMMPreparation(context.Background(), 2020, 12, 4)
	require.NoError(t, err)
}

func TestGetPiMMPreparationT3Filter(t *testing.T) {
	for _, period := range []struct {
		name                string
		year, month         int
		start, end, lastDay string
	}{
		{"leap February", 2020, 2, "2020-02-01", "2020-03-01", "2020-02-29"},
		{"non-leap February", 2019, 2, "2019-02-01", "2019-03-01", "2019-02-28"},
		{"December", 2020, 12, "2020-12-01", "2021-01-01", "2020-12-31"},
	} {
		t.Run(period.name, func(t *testing.T) {
			db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
				require.Contains(t, query, `WHERE v.DATIZV >= TO_DATE(:1, 'YYYY-MM-DD')
  AND v.DATIZV < TO_DATE(:2, 'YYYY-MM-DD')
  AND v.ID_S_TIPD = :3
  AND (v.VREZAV IS NOT NULL OR v.DATIZV >= TO_DATE(:4, 'YYYY-MM-DD'))
ORDER BY v.DATIZV, v.ID_S_TIPD, v.ID1, v.ID2, v.VREPOC, v.ID_PI_DD`)
				require.Equal(t, []driver.NamedValue{
					{Ordinal: 1, Value: period.start}, {Ordinal: 2, Value: period.end},
					{Ordinal: 3, Value: int64(3)}, {Ordinal: 4, Value: period.lastDay},
				}, args)

				// Mock the rows Oracle should return for the checked predicate.
				// The closed item is from the first day, the open one from the last.
				closed := make([]driver.Value, 85)
				closed[0], closed[1], closed[2], closed[12], closed[17] =
					period.start+"T00:00:00", int64(3), "1", "101", period.lastDay+"T06:00:00"
				open := make([]driver.Value, 85)
				open[0], open[1], open[2], open[12] = period.lastDay+"T23:59:59", int64(3), "2", "102"
				return &authRows{columns: make([]string, 85), values: [][]driver.Value{closed, open}}, nil
			}))
			t.Cleanup(func() { _ = db.Close() })
			got, err := (&OracleDBRepo{DB: db}).GetPiMMPreparation(context.Background(), period.year, period.month, 3)
			require.NoError(t, err)
			require.Equal(t, 2, got.TotalGroups)
			require.Equal(t, 2, got.TotalRows)
			require.NotNil(t, got.Events[0].Items[0].Original.Vrezav)
			require.Nil(t, got.Events[1].Items[0].Original.Vrezav)
			require.Equal(t, period.lastDay+"T23:59:59", got.Events[1].Key.Datizv)
		})
	}
}

func TestGetPiMMPreparationIntegration(t *testing.T) {
	if testRepo == nil {
		t.Skip("requires TIS_ORACLE_TEST=1 with a verified test-only Oracle configuration")
	}
	readInt := func(name string) int {
		value, err := strconv.Atoi(os.Getenv(name))
		require.NoError(t, err, name)
		return value
	}
	period, err := time.Parse("2006-01", os.Getenv("TIS_ORACLE_TEST_PREP_MONTH"))
	require.NoError(t, err)
	point := readInt("TIS_ORACLE_TEST_PREP_POINT")
	groups := readInt("TIS_ORACLE_TEST_PREP_GROUPS")
	rows := readInt("TIS_ORACLE_TEST_PREP_ROWS")
	started := time.Now()
	result, err := testRepo.GetPiMMPreparation(context.Background(), period.Year(), int(period.Month()), point)
	readDuration := time.Since(started)
	require.NoError(t, err)
	require.Equal(t, groups, result.TotalGroups)
	require.Equal(t, rows, result.TotalRows)

	fragment := os.Getenv("TIS_ORACLE_TEST_PREP_TEXT_FRAGMENT")
	totalLength, maxLength := 0, 0
	found := fragment == ""
	for _, event := range result.Events {
		if event.Tekst == nil {
			continue
		}
		text := *event.Tekst
		require.True(t, utf8.ValidString(text), "invalid UTF-8 in event text")
		length := utf8.RuneCountInString(text)
		totalLength += length
		maxLength = max(maxLength, length)
		found = found || strings.Contains(text, fragment)
	}

	started = time.Now()
	encoded, err := json.Marshal(result)
	jsonDuration := time.Since(started)
	require.NoError(t, err)
	t.Logf("GetPiMMPreparation=%s groups=%d rows=%d totalTextChars=%d maxTextChars=%d jsonMarshal=%s jsonBytes=%d",
		readDuration, result.TotalGroups, result.TotalRows, totalLength, maxLength, jsonDuration, len(encoded))

	if os.Getenv("TIS_ORACLE_TEST_PREP_TOTAL_TEXT") != "" {
		require.Equal(t, readInt("TIS_ORACLE_TEST_PREP_TOTAL_TEXT"), totalLength)
	}
	if os.Getenv("TIS_ORACLE_TEST_PREP_MAX_TEXT") != "" {
		require.Equal(t, readInt("TIS_ORACLE_TEST_PREP_MAX_TEXT"), maxLength)
	}
	require.True(t, found, "expected text fragment was not read from Oracle")
}
