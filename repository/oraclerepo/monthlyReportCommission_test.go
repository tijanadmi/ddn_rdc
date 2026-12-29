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
)

func requireAllCommissionUnion(t *testing.T, query, prefix string) {
	t.Helper()
	flags := make([]string, 8)
	for i := range flags {
		flags[i] = fmt.Sprintf("%sKOM%d='1'", prefix, i+1)
	}
	normalized := strings.Join(strings.Fields(query), " ")
	require.Contains(t, normalized, "= '0' AND ( "+strings.Join(flags, " OR ")+" ))")
	require.NotContains(t, strings.ToUpper(normalized), "UNION ALL")
	require.NotContains(t, strings.ToUpper(normalized), "CROSS JOIN")
}

func TestMonthlyReportCommissionSelection(t *testing.T) {
	for _, code := range []string{"", "0", "1", "2", "3", "4", "5", "6", "7", "8"} {
		t.Run(code, func(t *testing.T) {
			want := code
			if want == "" {
				want = "0"
			}
			calls := 0
			db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
				calls++
				requireAllCommissionUnion(t, query, "")
				start := 4
				if calls > 2 {
					start = 2
				}
				for _, arg := range args[start : start+3] {
					require.Equal(t, want, arg.Value)
				}
				return &authRows{}, nil
			}))
			defer db.Close()
			repo := &OracleDBRepo{DB: db}
			_, _, err := repo.GetPiMMByParams(context.Background(), models.ListPiMMParams{Kom: code})
			require.NoError(t, err)
			_, _, err = repo.GetPiMMByParamsByPage(context.Background(), models.ListPiMMParamsByPage{Kom: code})
			require.NoError(t, err)
			_, _, err = repo.GetPiMMT4ByParams(context.Background(), models.ListPiMMT4Params{Kom: code})
			require.NoError(t, err)
			_, _, err = repo.GetPiMMT4ByParamsByPage(context.Background(), models.ListPiMMT4ParamsByPage{Kom: code})
			require.NoError(t, err)
			require.Equal(t, 4, calls)
		})
	}
}

func TestMonthlyReportPDFCommissionProjection(t *testing.T) {
	for _, tc := range []struct{ code, kind, duration string }{
		{"0", "", ""}, {"2", "ID_S_VRPD_ZAM", ""}, {"3", "ID_S_VRPD_VNO", "TRAJ_VNO"}, {"4", "ID_S_VRPD_DV", "TRAJ_DV"},
	} {
		t.Run(tc.code, func(t *testing.T) {
			db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
				requireAllCommissionUnion(t, query, "PI_DDD.")
				require.Contains(t, query, "PI_DD.TRAJ AS TRAJ_RAW")
				require.Contains(t, query, "PI_DD.ID_PI_DD")
				if tc.kind != "" {
					require.Contains(t, query, "PI_DD."+tc.kind)
				}
				if tc.duration != "" {
					require.Contains(t, query, "PI_DD."+tc.duration)
				}
				require.Equal(t, tc.code, args[3].Value)
				return &authRows{}, nil
			}))
			defer db.Close()
			report, err := (&OracleDBRepo{DB: db}).GetPiMMReportByParams(context.Background(), models.ListPiMMByParam{Kom: tc.code})
			require.NoError(t, err)
			require.NotNil(t, report)
		})
	}
}

func TestMonthlyReportExtendedProjection(t *testing.T) {
	for _, paged := range []bool{false, true} {
		name := "all"
		if paged {
			name = "page"
		}
		t.Run(name, func(t *testing.T) {
			values := make([]driver.Value, 101)
			columns := make([]string, len(values))
			values[0] = int64(7)
			values[2] = "3"
			values[8] = "1:02:00"
			values[21] = "12"
			values[22] = "Original"
			values[88] = "DV"
			copy(values[89:], []driver.Value{
				"9999999999999999999", " 1:02", "21", "ZAM",
				"22", "DV", "23", nil, "24:00", nil,
				"2099-07-15T08:12:03", int64(6),
			})
			db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
				require.Regexp(t, `(?s)FUP,\s*TO_CHAR\(ID_PI_DD,'TM9'\),\s*TRAJ_RAW,\s*TO_CHAR\(ID_S_VRPD_ZAM,'TM9'\),\s*NAZVRPD_ZAM,\s*TO_CHAR\(ID_S_VRPD_DV,'TM9'\),\s*NAZVRPD_DV,\s*TO_CHAR\(ID_S_VRPD_VNO,'TM9'\),\s*NAZVRPD_VNO,\s*TRAJ_DV,\s*TRAJ_VNO,\s*TO_CHAR\(DATIZV,'YYYY-MM-DD"T"HH24:MI:SS'\),\s*COUNT\(\*\)`, query)
				require.Contains(t, query, "order by DATIZV,TIPD,id1,id2,vrepoc,ID_PI_DD")
				return &authRows{columns: columns, values: [][]driver.Value{values}}, nil
			}))
			defer db.Close()
			repo := &OracleDBRepo{DB: db}
			var got []*models.PiMM
			var count int
			var err error
			if paged {
				got, count, err = repo.GetPiMMByParamsByPage(context.Background(), models.ListPiMMParamsByPage{Kom: "4"})
			} else {
				got, count, err = repo.GetPiMMByParams(context.Background(), models.ListPiMMParams{Kom: "4"})
			}
			require.NoError(t, err)
			require.Len(t, got, 1)
			require.Equal(t, 6, count)
			row := got[0]
			require.Equal(t, 7, row.Id)
			require.Equal(t, "DV", row.Fup)
			require.Equal(t, "Original", row.Nazvrpd)
			require.Equal(t, "1:02:00", row.Traj)
			require.Equal(t, "9999999999999999999", row.IDPiDD)
			require.Equal(t, "2099-07-15T08:12:03", row.DatizvFull)
			require.Equal(t, " 1:02", *row.TrajRaw)
			require.Equal(t, "21", *row.IDSVrpdZAM)
			require.Equal(t, "ZAM", *row.NazvrpdZAM)
			require.Equal(t, "22", *row.IDSVrpdDV)
			require.Equal(t, "DV", *row.NazvrpdDV)
			require.Equal(t, "23", *row.IDSVrpdVNO)
			require.Nil(t, row.NazvrpdVNO)
			require.Equal(t, "24:00", *row.TrajDV)
			require.Nil(t, row.TrajVNO)
		})
	}
}

func TestMonthlyReportPDFFullGroupKey(t *testing.T) {
	makeRow := func(stamp, id string) []driver.Value {
		return []driver.Value{"3", "T3", "15.07.2099", "9999999999999999999", "text",
			nil, nil, "1:02:00", "1:02", "object", nil, nil, nil, "Original", nil, nil, nil, nil, nil,
			stamp, id, "12", nil, nil, "22", "DV", nil, nil, "24:00", nil}
	}
	db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
		return &authRows{columns: make([]string, 30), values: [][]driver.Value{
			makeRow("2099-07-15T08:12:03", "9999999999999999997"),
			makeRow("2099-07-15T08:12:03", "9999999999999999998"),
			makeRow("2099-07-15T09:12:03", "9999999999999999999"),
		}}, nil
	}))
	defer db.Close()
	report, err := (&OracleDBRepo{DB: db}).GetPiMMReportByParams(context.Background(), models.ListPiMMByParam{Kom: "4"})
	require.NoError(t, err)
	events := report.TipdGroups[0].Days[0].Events
	require.Len(t, events, 2)
	require.Len(t, events[0].Rows, 2)
	require.Equal(t, "9999999999999999999", events[0].ID1)
	require.Equal(t, "DV", events[0].Rows[0].VrstaDogadjaja)
	require.Equal(t, "24:00", events[0].Rows[0].Traj)
}

func TestMonthlyReportPDFEffectiveDuration(t *testing.T) {
	for _, tc := range []struct {
		point, commission string
		raw, dv, vn       driver.Value
		want              string
	}{
		{"1", "4", "02:30", "24:00", nil, "24:00"},
		{"1", "3", "02:30", nil, "00:00", "00:00"},
		{"2", "3", "29:57", nil, "120:15", "120:15"},
		{"2", "4", "29:57", "00:00", nil, "00:00"},
		{"3", "4", "35:12", "1:02", nil, "1:02"},
		{"3", "3", "35:12", nil, "00:00", "00:00"},
		{"2", "4", "29:57", nil, "00:00", "29:57"},
		{"3", "3", nil, nil, nil, ""},
		{"2", "2", "29:57", "00:00", "00:00", "1:02:00"},
		{"1", "0", "02:30", "00:00", "00:00", "1:02:00"},
		{"2", "0", "29:57", "00:00", "00:00", "1:02:00"},
		{"3", "0", "35:12", "00:00", "00:00", "1:02:00"},
		{"4", "4", "02:30", "00:00", nil, "1:02:00"},
	} {
		t.Run(tc.point+"/"+tc.commission+"/"+tc.want, func(t *testing.T) {
			row := []driver.Value{tc.point, "point", "05.07.2099", "91", "text", nil, nil, "1:02:00", tc.raw, "object", nil, nil, nil, "Original", nil, nil, nil, nil, nil,
				"2099-07-05T08:12:01", "1113001", "12", "21", "ZAM", "22", "DV", "23", "VN", tc.dv, tc.vn}
			db := sql.OpenDB(authQuery(func(string, []driver.NamedValue) (driver.Rows, error) {
				return &authRows{columns: make([]string, 30), values: [][]driver.Value{row}}, nil
			}))
			defer db.Close()
			report, err := (&OracleDBRepo{DB: db}).GetPiMMReportByParams(context.Background(), models.ListPiMMByParam{Kom: tc.commission})
			require.NoError(t, err)
			require.Equal(t, tc.want, report.TipdGroups[0].Days[0].Events[0].Rows[0].Traj)
			if tc.commission == "0" {
				require.Equal(t, "Original", report.TipdGroups[0].Days[0].Events[0].Rows[0].VrstaDogadjaja)
			}
		})
	}
}
