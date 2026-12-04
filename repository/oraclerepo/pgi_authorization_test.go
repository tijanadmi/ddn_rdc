package oraclerepo

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

type pgiFailingRows struct {
	*authRows
	err error
}

func (r pgiFailingRows) Next(dest []driver.Value) error {
	if len(r.values) == 0 {
		return r.err
	}
	return r.authRows.Next(dest)
}

func TestGetPGIMonthlyAuthorization(t *testing.T) {
	match := []driver.Value{int64(21), "MONTHLY", int64(42), "2", "ZAM"}
	another := []driver.Value{int64(22), "OTHER", int64(42), "2", "ZAM"}
	broken := []driver.Value{nil, "MONTHLY", int64(42), "2", "ZAM"}
	queryErr := errors.New("query failed")
	iterErr := errors.New("row fetch failed")

	// The stub supplies Oracle's result set. Filter assertions check the SQL
	// contract, while actual predicate evaluation belongs to Oracle integration.
	for _, tc := range []struct {
		name      string
		values    [][]driver.Value
		predicate string
		queryErr  error
		iterErr   error
		wantErr   error
	}{
		{name: "single profile", values: [][]driver.Value{match}},
		{name: "multiple active mappings one monthly profile", values: [][]driver.Value{match}, predicate: "UPPER(TRIM(k.sifra_pi)) = us.tis_sifra"},
		{name: "no profile", wantErr: repository.ErrNoPGIMonthlyProfile},
		{name: "multiple profiles for the same commission", values: [][]driver.Value{match, another}, wantErr: repository.ErrAmbiguousPGIMonthlyProfile},
		{name: "inactive mapping", predicate: "us.status = 'A'", wantErr: repository.ErrNoPGIMonthlyProfile},
		{name: "no monthly right", predicate: "k.tip_izv_m = '1'", wantErr: repository.ErrNoPGIMonthlyProfile},
		{name: "no TEH right", predicate: "k.tip_priv_prip = 'TEH'", wantErr: repository.ErrNoPGIMonthlyProfile},
		{name: "inactive commission", predicate: "s.status = 'A'", wantErr: repository.ErrNoPGIMonthlyProfile},
		{name: "unsupported commission code", predicate: "s.sifra IN ('1','2','3','4','5','6','7','8')", wantErr: repository.ErrNoPGIMonthlyProfile},
		{name: "central account no longer active", predicate: "u.status = 'A'", wantErr: repository.ErrNoPGIMonthlyProfile},
		{name: "PGI role no longer assigned", predicate: "ru.id_user = u.id AND r.code = 'PGI'", wantErr: repository.ErrNoPGIMonthlyProfile},
		{name: "query error", queryErr: queryErr, wantErr: queryErr},
		{name: "scan error", values: [][]driver.Value{broken}},
		{name: "iterator error after a candidate", values: [][]driver.Value{match}, iterErr: iterErr, wantErr: iterErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
				require.Equal(t, []driver.NamedValue{{Ordinal: 1, Value: int64(7)}}, args)
				require.Contains(t, query, "u.id = :1")
				require.Contains(t, query, "JOIN pgi.s_kom s ON s.id = k.id_s_kom")
				require.Contains(t, query, "FETCH FIRST 2 ROWS ONLY")
				require.NotContains(t, query, "k.status")
				require.NotContains(t, query, "id_s_mrc")
				require.NotContains(t, query, "tip_akc")
				require.NotRegexp(t, "k\\.t[0-9]", query)
				if tc.predicate != "" {
					require.Contains(t, query, tc.predicate)
				}
				if tc.queryErr != nil {
					return nil, tc.queryErr
				}
				rows := &authRows{columns: []string{"id", "tis_sifra", "id_s_kom", "sifra", "naziv"}, values: tc.values}
				if tc.iterErr != nil {
					return pgiFailingRows{rows, tc.iterErr}, nil
				}
				return rows, nil
			}))
			t.Cleanup(func() { _ = db.Close() })
			got, err := (&OracleDBRepo{DB: db}).GetPGIMonthlyAuthorization(context.Background(), 7)
			switch {
			case tc.wantErr != nil:
				require.ErrorIs(t, err, tc.wantErr)
				require.Nil(t, got)
			case tc.name == "scan error":
				require.ErrorContains(t, err, "Scan error")
				require.Nil(t, got)
			default:
				require.NoError(t, err)
				require.Equal(t, &models.PGIMonthlyAuthorization{
					IDUser: 7, IDKor: 21, TISSifra: "MONTHLY", IDSKom: 42, SifraKom: "2", NazivKom: "ZAM",
				}, got)
			}
		})
	}
}
