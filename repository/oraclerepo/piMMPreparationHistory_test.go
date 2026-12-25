package oraclerepo

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

func historyTestTarget(point int, item string) models.PreparationHistoryTarget {
	return models.PreparationHistoryTarget{Key: models.PreparationEventKey{Datizv: "2020-02-29T12:34:56", Tipd: point, ID1: "9999999999999999998"}, ItemID: item}
}

func TestPreparationHistoryVisibility(t *testing.T) {
	for _, tc := range []struct {
		point             int
		item, view, table string
	}{
		{1, "", "PGI.PI_MM_PRIP_V", "PGI.PI_DDD_HIST"},
		{2, "9999999999999999999", "PGI.PI_MM_PRIP_V", "PGI.PI_DD_HIST"},
		{3, "9999999999999999999", "PGI.PI_MM_PRIP_V", "PGI.PI_DD_HIST"},
		{4, "", "PGI.PI_T4_MM_PRIP_V", "PGI.PI_DDD_HIST"},
	} {
		t.Run(fmt.Sprint(tc.point), func(t *testing.T) {
			ctx := context.Background()
			db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
				require.Contains(t, query, "FROM "+tc.view+" v")
				require.Contains(t, query, "FROM "+tc.table+" h")
				require.Contains(t, query, "v.DATIZV = k.datizv AND v.ID_S_TIPD = k.tipd AND v.ID1 = k.id1")
				require.Contains(t, query, "h.IZVOR = 'WEB'")
				require.NotContains(t, query, "FOR UPDATE")
				require.NotContains(t, query, "PI_MM_LOCK")
				require.Equal(t, "2020-02-29T12:34:56", args[0].Value)
				require.Equal(t, "9999999999999999998", args[2].Value)
				if tc.item != "" {
					require.Contains(t, query, "v.ID_PI_DD = k.item_id")
					require.Equal(t, tc.item, args[3].Value)
				}
				if tc.point == 3 {
					require.Contains(t, query, "v.VREZAV IS NOT NULL OR k.datizv >= k.last_day")
					require.Equal(t, "2020-02-29", args[len(args)-1].Value)
				}
				return &authRows{columns: make([]string, 12), values: [][]driver.Value{make([]driver.Value, 12)}}, nil
			}))
			defer db.Close()
			page, err := (&OracleDBRepo{DB: db}).ListPreparationHistory(ctx, historyTestTarget(tc.point, tc.item), nil)
			require.NoError(t, err)
			require.NotNil(t, page.Operations)
			require.Empty(t, page.Operations)
			require.Nil(t, page.Next)
		})
	}
}

func TestPreparationHistoryUnavailableAndInvalid(t *testing.T) {
	db := sql.OpenDB(authQuery(func(_ string, _ []driver.NamedValue) (driver.Rows, error) {
		return &authRows{columns: make([]string, 12)}, nil
	}))
	defer db.Close()
	repo := &OracleDBRepo{DB: db}
	ctx := context.Background()
	_, err := repo.ListPreparationHistory(ctx, historyTestTarget(1, ""), nil)
	require.ErrorIs(t, err, repository.ErrPreparationHistoryNotFound)
	_, err = repo.GetPreparationHistoryValues(ctx, historyTestTarget(1, ""), "305")
	require.ErrorIs(t, err, repository.ErrPreparationHistoryNotFound)
	invalid := []models.PreparationHistoryTarget{historyTestTarget(4, "1"), historyTestTarget(0, ""), historyTestTarget(2, "x")}
	badDate := historyTestTarget(2, "")
	badDate.Key.Datizv = "2020-02-30T01:01:01"
	invalid = append(invalid, badDate)
	for _, target := range invalid {
		_, err = repo.ListPreparationHistory(ctx, target, nil)
		require.ErrorIs(t, err, repository.ErrInvalidPreparationHistory)
	}
	_, err = repo.ListPreparationHistory(ctx, historyTestTarget(1, ""), &models.PreparationHistoryCursor{Time: "2020-01-01T09:00:00Z", OperationID: "x"})
	require.ErrorIs(t, err, repository.ErrInvalidPreparationHistory)
}

func TestPreparationHistoryPagesWholeOperations(t *testing.T) {
	stamp := "2026-12-23T14:54:15.123456Z"
	db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
		require.Contains(t, query, "MAX(SYS_EXTRACT_UTC(DATIZM))")
		require.Contains(t, query, "o.stamp DESC, o.op_key DESC")
		require.Contains(t, query, "o.op_key < b.op_key")
		require.Contains(t, query, "LEFT JOIN TED.TIS_USERS")
		require.Contains(t, query, "LEFT JOIN PGI.S_KOM")
		require.NotContains(t, query, "s.STATUS")
		require.Equal(t, stamp, args[3].Value)
		require.Equal(t, "op-00", args[4].Value)
		var values [][]driver.Value
		for i := 1; i <= 20; i++ {
			id := fmt.Sprintf("op-%02d", i)
			values = append(values, []driver.Value{int64(i), id, stamp, "9999999999999999999", "KOM3", nil, "3", "VN", "null", nil, "content", int64(1)})
			if i == 20 {
				values = append(values, []driver.Value{int64(i), id, stamp, "10000000000000000000", "TEKST", "Test", nil, nil, "empty", int64(0), "content", int64(12000)})
			}
		}
		values = append(values, []driver.Value{int64(21), "op-21", stamp, nil, nil, nil, nil, nil, nil, nil, nil, nil})
		return &authRows{columns: make([]string, 12), values: values}, nil
	}))
	defer db.Close()
	page, err := (&OracleDBRepo{DB: db}).ListPreparationHistory(context.Background(), historyTestTarget(1, ""), &models.PreparationHistoryCursor{Time: stamp, OperationID: "op-00"})
	require.NoError(t, err)
	require.Len(t, page.Operations, 20)
	require.Nil(t, page.Operations[0].User)
	require.Equal(t, "Избор комисије", page.Operations[0].Changes[0].Label)
	require.Equal(t, "3", *page.Operations[0].Changes[0].FieldCommission)
	require.Len(t, page.Operations[19].Changes, 2)
	require.Equal(t, "10000000000000000000", page.Operations[19].Changes[1].ID)
	require.Equal(t, &models.PreparationHistoryCursor{Time: stamp, OperationID: "op-20"}, page.Next)
}

func TestPreparationHistoryReadsFullValues(t *testing.T) {
	text := strings.Repeat("Љ😀\n", 5000)
	db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
		require.NotContains(t, query, "DBMS_LOB.SUBSTR")
		require.Contains(t, query, "FROM matching_history h WHERE h.ID = TO_NUMBER(:5)")
		require.Equal(t, "9999999999999999999", args[3].Value)
		require.Equal(t, "9999999999999999999999", args[4].Value)
		return &authRows{columns: make([]string, 5), values: [][]driver.Value{{"TEKST", nil, "empty", text, "content"}}}, nil
	}))
	defer db.Close()
	got, err := (&OracleDBRepo{DB: db}).GetPreparationHistoryValues(context.Background(), historyTestTarget(2, "9999999999999999999"), "9999999999999999999999")
	require.NoError(t, err)
	require.Equal(t, "", *got.Before.Value)
	require.Equal(t, text, *got.After.Value)
	null, err := decodeHistoryLOB(nil, "null")
	require.NoError(t, err)
	require.Nil(t, null.Value)
	space := " "
	literal, err := decodeHistoryLOB(&space, "content")
	require.NoError(t, err)
	require.Equal(t, " ", *literal.Value)
	for _, state := range []string{"content", "unknown"} {
		_, err := decodeHistoryLOB(nil, state)
		require.ErrorIs(t, err, repository.ErrInvalidPreparationHistoryData)
	}
}

func TestPreparationHistoryEventTypeLabels(t *testing.T) {
	for _, column := range []string{"ID_S_VRPD_ZAM", "ID_S_VRPD_DV", "ID_S_VRPD_VNO"} {
		t.Run(column, func(t *testing.T) {
			calls := 0
			db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
				calls++
				if calls == 1 {
					return &authRows{columns: make([]string, 5), values: [][]driver.Value{{column, "12", "content", "13", "content"}}}, nil
				}
				require.Contains(t, query, "ID_S_TIPD = ids.tipd")
				require.NotContains(t, query, "STATUS")
				require.Equal(t, "12", args[0].Value)
				require.Equal(t, "13", args[1].Value)
				return &authRows{columns: make([]string, 2), values: [][]driver.Value{{"Плански рад", nil}}}, nil
			}))
			defer db.Close()
			got, err := (&OracleDBRepo{DB: db}).GetPreparationHistoryValues(context.Background(), historyTestTarget(2, "1"), "2")
			require.NoError(t, err)
			require.Equal(t, 2, calls)
			require.Equal(t, "12", *got.Before.Value)
			require.Equal(t, "Плански рад", *got.Before.Name)
			require.Equal(t, "13", *got.After.Value)
			require.Nil(t, got.After.Name)
		})
	}
}

func TestPreparationHistoryEventTypePreservesNullAndSpace(t *testing.T) {
	calls := 0
	db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
		calls++
		require.NotContains(t, query, "PGI.S_VRPD")
		return &authRows{columns: make([]string, 5), values: [][]driver.Value{{"ID_S_VRPD_DV", nil, "null", " ", "content"}}}, nil
	}))
	defer db.Close()
	got, err := (&OracleDBRepo{DB: db}).GetPreparationHistoryValues(context.Background(), historyTestTarget(2, "1"), "2")
	require.NoError(t, err)
	require.Equal(t, 1, calls)
	require.Nil(t, got.Before.Value)
	require.Equal(t, " ", *got.After.Value)
	require.Nil(t, got.After.Name)
}
