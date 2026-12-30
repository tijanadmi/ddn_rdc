package oraclerepo

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

func checkMonthlySource(t *testing.T, q string) {
	for _, fragment := range []string{"PGI.PI_MM_V", "PGI.PI_T4_MM_V", "PGI.PI_MM_PRIP_V", "PGI.PI_T4_MM_PRIP_V", "v.VREZAV IS NOT NULL OR v.DATIZV>=p.d2-1", "r.KOM8='1'", "r.ID1=v.ID1", "h.IZVOR='WEB'"} {
		require.Contains(t, q, fragment)
	}
	require.NotContains(t, q, "FOR UPDATE")
}

func TestMonthlyHistoryWholeEvents(t *testing.T) {
	calls := 0
	const date = "2024-02-29T12:31:02"
	const item = "9007199254740993"
	db := sql.OpenDB(authQuery(func(q string, args []driver.NamedValue) (driver.Rows, error) {
		calls++
		checkMonthlySource(t, q)
		require.Contains(t, q, "FROM eligible e")
		require.Contains(t, q, "e.id1>b.k")
		require.Contains(t, q, "rn<=20")
		require.Contains(t, q, "r.ID_PI_DD=i.item_id AND r.DATIZV=i.datizv")
		require.Contains(t, q, "t4.ID_S_TIPD=e.tipd AND t4.ID1=e.id1")
		require.NotContains(t, q, "u.USERNAME")
		require.Contains(t, q, "r.TEKST_EXCEL,t4.TEKST")
		require.Contains(t, q, "TO_CHAR(i.ID2,'TM9')")
		require.Equal(t, 2, strings.Count(q, reportCommissions))
		for n := 1; n <= 8; n++ {
			code := strconv.Itoa(n)
			require.Contains(t, reportCommissions, "v.KOM"+code+"='1' THEN '"+code+"'")
		}
		require.Contains(t, q, "PARTITION BY rn,op_id")
		require.Equal(t, 2, strings.Count(q, reportItemMatch))
		require.Equal(t, 2, strings.Count(q, reportGroupMatch))
		require.Len(t, args, 7)
		require.Equal(t, "2024-03-01", args[1].Value)
		rows := &authRows{columns: make([]string, 51)}
		for i := 1; i <= 21; i++ {
			row := func() []driver.Value {
				v := make([]driver.Value, 51)
				v[0], v[1], v[2], v[3], v[4], v[5] = 21, 2, i, date, 4, strconv.Itoa(i)
				if i <= 2 {
					v[4] = 3
					v[32] = "248"
				} else {
					v[32] = "12"
					v[7], v[48], v[50] = -1, "T4 text", strconv.Itoa(i)
				}
				rows.values = append(rows.values, v)
				return v
			}
			if i > 2 {
				row()
				continue
			}
			v := row()
			if i == 1 {
				v[33] = "9007199254740993123"
			}
			v[34], v[36], v[37], v[40], v[49] = "08:15", "30", "30", "DV", item
			v[47] = "group text"
			v[7], v[8], v[12], v[13], v[14] = 0, item, "base", "5", "corrected"
			for _, id := range []driver.Value{nil, item} {
				v = row()
				v[7], v[8], v[19], v[20], v[21], v[25] = 1, id, "31", "shared", "2025-01-01T00:00:00.000000Z", "KOM2"
				v[26], v[27], v[28] = 1, " ", 257
			}
		}
		return rows, nil
	}))
	defer db.Close()
	f := models.MonthlyHistoryFilter{Year: 2024, Month: 2, Commission: 2}
	p, err := (&OracleDBRepo{DB: db}).ListMonthlyHistoryReport(context.Background(), f, &models.MonthlyHistoryKey{Datizv: date, Tipd: 3, ID1: "0"})
	require.NoError(t, err)
	require.Equal(t, 1, calls)
	require.Len(t, p.Events, 20)
	require.Equal(t, 21, p.Total)
	require.Equal(t, "T4 text", *p.Events[2].Header.Description)
	require.Equal(t, "group text", *p.Events[0].Header.Description)
	require.Equal(t, "DV", *p.Events[0].Items[0].Row.ObjectCode)
	require.Equal(t, "30", *p.Events[0].Items[0].Row.EffectiveDuration)
	require.Equal(t, "corrected", *p.Events[0].Items[0].Row.TypeName)
	require.Equal(t, []string{"2", "4", "8"}, p.Events[0].Header.SelectedCommissions)
	require.Equal(t, []string{"1", "2"}, p.Events[2].Header.SelectedCommissions)
	require.Equal(t, "9007199254740993123", *p.Events[0].Items[0].ID2)
	require.Nil(t, p.Events[1].Items[0].ID2)
	raw, err := json.Marshal(p)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"id2":null`)
	require.Contains(t, string(raw), `"id2":"9007199254740993123"`)
	require.Contains(t, string(raw), `"izabraneKomisije":["2","4","8"]`)
	require.Equal(t, 2, p.WithHistory)
	require.Equal(t, p.Events[19].Key, *p.Next)
	require.Empty(t, p.Events[2].Operations)
	require.NotNil(t, p.Events[2].Items)
	for _, e := range p.Events[:2] {
		require.Equal(t, "corrected", *e.Items[0].Kind)
		require.Len(t, e.Operations, 1)
		c := e.Operations[0].Changes
		require.Len(t, c, 2)
		require.Equal(t, "dogadjaj", c[0].Scope)
		require.Equal(t, item, *c[1].ItemID)
		require.Equal(t, " ", *c[0].Before.Value)
		require.False(t, c[0].After.Loaded)
	}
}

func TestMonthlyHistoryDetailVisibility(t *testing.T) {
	f := models.MonthlyHistoryFilter{Year: 2024, Month: 2, Tipd: 3}
	d := models.MonthlyHistoryDetail{Key: models.MonthlyHistoryKey{Datizv: "2024-02-29T12:00:00", Tipd: 3, ID1: "1"}, ID: "31", ItemID: "7"}
	visible := false
	long := strings.Repeat("љ", 6000)
	db := sql.OpenDB(authQuery(func(q string, args []driver.NamedValue) (driver.Rows, error) {
		checkMonthlySource(t, q)
		require.Contains(t, q, "h.ID=e.hist_id")
		if d.ItemID != "" {
			require.Contains(t, q, reportItemMatch)
			require.Contains(t, q, reportKeyMatch)
			require.Equal(t, "7", args[8].Value)
		} else {
			require.Contains(t, q, reportGroupMatch)
			require.Len(t, args, 8)
		}
		rows := &authRows{columns: make([]string, 6)}
		if visible {
			rows.values = [][]driver.Value{{nil, "empty", long, "content", nil, nil}}
		}
		return rows, nil
	}))
	defer db.Close()
	repo := &OracleDBRepo{DB: db}
	for _, id := range []string{"7", ""} {
		d.ItemID = id
		visible = true
		v, err := repo.GetMonthlyHistoryReportValues(context.Background(), f, d)
		require.NoError(t, err)
		require.Equal(t, "", *v.Before.Value)
		require.Equal(t, long, *v.After.Value)
		visible = false
		_, err = repo.GetMonthlyHistoryReportValues(context.Background(), f, d)
		require.ErrorIs(t, err, repository.ErrPreparationHistoryNotFound)
	}
}

func TestMonthlyHistoryNoPartialPage(t *testing.T) {
	db := sql.OpenDB(authQuery(func(string, []driver.NamedValue) (driver.Rows, error) {
		v := make([]driver.Value, 51)
		v[0], v[1], v[2], v[3], v[4], v[5] = 1, 1, 1, "2024-02-01T00:00:00", 4, "1"
		v[7], v[19], v[20], v[21], v[25], v[26] = 1, "1", "op", "time", "TEKST", 16
		return &authRows{columns: make([]string, 51), values: [][]driver.Value{v}}, nil
	}))
	defer db.Close()
	p, err := (&OracleDBRepo{DB: db}).ListMonthlyHistoryReport(context.Background(), models.MonthlyHistoryFilter{Year: 2024, Month: 2}, nil)
	require.ErrorIs(t, err, repository.ErrInvalidPreparationHistoryData)
	require.Empty(t, p.Events)
}
