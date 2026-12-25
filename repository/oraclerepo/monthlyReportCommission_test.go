package oraclerepo

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
)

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
				require.Contains(t, query, "KOM8")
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
				if tc.kind != "" {
					require.Contains(t, query, "NVL(PI_DD."+tc.kind+",PI_DD.ID_S_VRPD)")
				}
				if tc.duration != "" {
					require.Contains(t, query, "THEN PI_DD."+tc.duration+" END AS TRAJ_CORRECTION")
					require.Contains(t, query, "THEN PI_DD.TRAJ ELSE")
				} else {
					require.Contains(t, query, "CAST(NULL AS VARCHAR2(8)) AS TRAJ_CORRECTION")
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
