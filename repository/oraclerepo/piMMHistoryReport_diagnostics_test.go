package oraclerepo

import (
	"context"
	"database/sql"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/internal/testsupport/preparationsave"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/util"
)

// Independent SELECTs share prerequisites. Their elapsed times are not additive.
// Keep the endpoint SQL intact and fail if its CTE boundaries change.
type historyProbe struct{ name, query string }

func historyProbes(t *testing.T) []historyProbe {
	t.Helper()
	full := reportPageSQL("")
	cut := func(s, delimiter string) (string, string) {
		a, b, found := strings.Cut(s, delimiter)
		require.True(t, found, "missing history SQL boundary %q", delimiter)
		return a, b
	}
	totals, ranked := cut(full, ", ranked AS (")
	page, items := cut(ranked, ", page_items AS (")
	page = reportSource + ", ranked AS (" + page
	items, changes := cut(items, ", changes(")
	items = page + ", page_items AS (" + items
	_, changes = cut(changes, ") AS (")
	group, individual := cut(changes, " UNION ALL")
	individual, _ = cut(individual, "), type_names AS (")
	_, projection := cut(full, " r.VREPOC_EXCEL,")
	projection, _ = cut(projection, ",t4.TEKST")
	_, join := cut(full, "LEFT JOIN PGI.PI_MM_V r ON ")
	join, _ = cut(join, "LEFT JOIN PGI.PI_T4_MM_V")
	projection = strings.ReplaceAll(projection, "CASE WHEN a.kind=0 THEN ", "")
	projection = strings.ReplaceAll(projection, " END, ", ", ")
	projection = strings.ReplaceAll(projection, " END,", ",")
	return []historyProbe{
		{"totals", totals + " SELECT n,n_hist FROM totals"},
		{"page_keys", page + " SELECT * FROM page_events"},
		{"page_items", items + " SELECT * FROM page_items"},
		{"projection", items + " SELECT r.VREPOC_EXCEL," + projection + " FROM page_items i LEFT JOIN PGI.PI_MM_V r ON " + join},
		{"group_history", page + group},
		{"item_history", items + individual},
	}
}

// Main suspect: the last outer join has a correlated key but no direct
// period/point predicate on the report view. Compare only in this fixed T1 case.
func boundedHistorySQL(t *testing.T) string {
	const join = "LEFT JOIN PGI.PI_MM_V r ON r.ID_PI_DD=i.item_id"
	full := reportPageSQL("")
	require.Equal(t, 1, strings.Count(full, join))
	return strings.Replace(full, join, join+` AND r.TIPD='1'
 AND r.DATIZV>=DATE '2099-07-01' AND r.DATIZV<DATE '2099-08-01'`, 1)
}

func TestMonthlyHistoryProbeShape(t *testing.T) {
	probes := historyProbes(t)
	require.Len(t, probes, 6)
	for _, probe := range probes {
		require.True(t, strings.HasPrefix(probe.query, reportSource))
		require.Equal(t, 4, strings.Count(probe.query, ":"))
		require.NotContains(t, probe.query, "a.kind")
		require.NotContains(t, probe.query, "FOR UPDATE")
	}
	require.Contains(t, probes[3].query, "r.TEKST_EXCEL")
	require.Contains(t, probes[4].query, reportGroupMatch)
	require.Contains(t, probes[5].query, reportItemMatch)
	require.Contains(t, boundedHistorySQL(t), "r.TIPD='1'")
}

func TestMonthlyHistoryTimingOracle(t *testing.T) {
	if os.Getenv("TIS_ORACLE_TEST") != "1" || os.Getenv("TIS_HISTORY_DIAGNOSTICS_TARGET") != "EMSDB19CTEST" {
		t.Skip("read-only EMSDB19CTEST diagnostics require explicit opt-in")
	}
	cfg, err := util.LoadConfig("../..")
	require.True(t, err == nil, "Oracle test configuration unavailable")
	db, err := sql.Open(cfg.DBDriver, cfg.DBSource)
	require.True(t, err == nil, "cannot initialize test pool")
	defer db.Close()
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	require.True(t, err == nil, "cannot open test connection")
	defer conn.Close()
	require.NoError(t, preparationsave.VerifyTED(ctx, conn, os.Getenv("TIS_HISTORY_DIAGNOSTICS_TARGET")))
	f := models.MonthlyHistoryFilter{Year: 2099, Month: 7, Tipd: 1, Commission: 0}
	args := reportArgs(f)
	read := func(name, query string) models.MonthlyHistoryPage {
		start := time.Now()
		rows, err := conn.QueryContext(ctx, query, args...)
		require.True(t, err == nil, "%s query failed (%T)", name, err)
		defer rows.Close()
		queried := time.Since(start)
		page, err := scanReport(rows, f, nil)
		require.True(t, err == nil, "%s scan failed (%T)", name, err)
		t.Logf("%s query=%s total=%s events=%d", name, queried, time.Since(start), len(page.Events))
		return page
	}
	original := read("original", reportPageSQL(""))
	require.NotEmpty(t, len(original.Events), "empty test fixture")
	t.Logf("fixture first event item count=%d", len(original.Events[0].Items))
	for _, probe := range historyProbes(t) {
		start := time.Now()
		rows, err := conn.QueryContext(ctx, probe.query, args...)
		require.True(t, err == nil, "%s query failed (%T)", probe.name, err)
		queried := time.Since(start)
		cols, err := rows.Columns()
		require.NoError(t, err)
		values := make([]any, len(cols))
		for i := range values {
			values[i] = new(any)
		}
		count := 0
		for rows.Next() {
			err = rows.Scan(values...)
			require.True(t, err == nil, "%s scan failed (%T)", probe.name, err)
			count++
		}
		require.True(t, rows.Err() == nil, "%s fetch failed", probe.name)
		require.NoError(t, rows.Close())
		t.Logf("%s query=%s total=%s rows=%d", probe.name, queried, time.Since(start), count)
	}
	bounded := read("bounded", boundedHistorySQL(t))
	warm := read("original_warm", reportPageSQL(""))
	require.True(t, reflect.DeepEqual(original, warm), "fixture changed or results unstable")
	require.True(t, reflect.DeepEqual(original, bounded), "bounded query changed response")
	if os.Getenv("TIS_HISTORY_PLAN") == "1" {
		for _, p := range []historyProbe{{"original", reportPageSQL("")}, {"bounded", boundedHistorySQL(t)}} {
			hinted := strings.Replace(p.query, "SELECT t.n,t.n_hist", "SELECT /*+ gather_plan_statistics */ t.n,t.n_hist", 1)
			read(p.name+"_stats", hinted)
			// Same pinned session, only plan rows. No SQL text, predicates or bind values.
			plan, err := conn.QueryContext(ctx, `SELECT plan_table_output FROM TABLE(DBMS_XPLAN.DISPLAY_CURSOR(NULL,NULL,'ALLSTATS LAST -PREDICATE -PROJECTION')) WHERE plan_table_output LIKE '|%'`)
			if err != nil {
				t.Log("plan unavailable with current privileges")
				continue
			}
			n := 0
			for plan.Next() {
				var line string
				require.NoError(t, plan.Scan(&line))
				t.Log(line)
				n++
			}
			require.NoError(t, plan.Err())
			require.NoError(t, plan.Close())
			if n == 0 {
				t.Log("no plan rows available")
			}
		}
	}
}
