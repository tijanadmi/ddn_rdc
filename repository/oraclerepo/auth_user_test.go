package oraclerepo

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tijanadmi/ddn_rdc/repository"
)

type authQuery func(string, []driver.NamedValue) (driver.Rows, error)

func (q authQuery) Connect(context.Context) (driver.Conn, error) { return q, nil }
func (q authQuery) Driver() driver.Driver                        { return nil }
func (q authQuery) Close() error                                 { return nil }
func (q authQuery) Prepare(string) (driver.Stmt, error)          { return nil, errors.New("unexpected prepare") }
func (q authQuery) Begin() (driver.Tx, error)                    { return nil, errors.New("unexpected transaction") }
func (q authQuery) QueryContext(_ context.Context, text string, args []driver.NamedValue) (driver.Rows, error) {
	return q(text, args)
}

type authRows struct {
	columns []string
	values  [][]driver.Value
}

func (r *authRows) Columns() []string { return r.columns }
func (r *authRows) Close() error      { return nil }
func (r *authRows) Next(dest []driver.Value) error {
	if len(r.values) == 0 {
		return io.EOF
	}
	copy(dest, r.values[0])
	r.values = r.values[1:]
	return nil
}

func TestCentralUserResolution(t *testing.T) {
	active := []driver.Value{int64(42), "ad.user", nil, "A"}
	inactive := []driver.Value{int64(43), "ad.user", nil, "P"}
	for _, tc := range []struct {
		name string
		rows [][]driver.Value
		want error
	}{
		{"active", [][]driver.Value{active}, nil},
		{"missing", nil, sql.ErrNoRows},
		{"inactive", [][]driver.Value{inactive}, repository.ErrInactiveUser},
		{"null status", [][]driver.Value{{int64(42), "ad.user", nil, nil}}, repository.ErrInactiveUser},
		{"active and inactive", [][]driver.Value{inactive, active}, repository.ErrAmbiguousUser},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
				if query == authUserByUsername {
					require.Equal(t, "ad.user", args[0].Value)
					return &authRows{[]string{"id", "name", "full_name", "status"}, tc.rows}, nil
				}
				require.NoError(t, tc.want)
				require.Contains(t, query, "ted.tis_role_user")
				require.Equal(t, int64(42), args[0].Value)
				return &authRows{columns: []string{"id_role", "code", "name"}}, nil
			}))
			t.Cleanup(func() { _ = db.Close() })
			user, err := (&OracleDBRepo{DB: db}).getAuthUser(context.Background(), authUserByUsername, "ad.user")
			require.ErrorIs(t, err, tc.want)
			if tc.want == nil {
				require.Equal(t, int64(42), user.IDUser)
				require.Empty(t, user.Roles)
			}
		})
	}
}

func TestBusinessProfileUsesActiveMappings(t *testing.T) {
	for _, tc := range []struct {
		name        string
		codes       [][]driver.Value
		profiles    [][]driver.Value
		wantProfile bool
	}{
		{"without mappings", nil, nil, false},
		{"one mapping", [][]driver.Value{{"FIRST"}}, [][]driver.Value{{"MRC", nil}}, true},
		{"multiple mappings, one profile", [][]driver.Value{{"FIRST"}, {"SECOND"}}, [][]driver.Value{{"MRC", int64(2)}}, true},
		{"multiple matching rows", [][]driver.Value{{"FIRST"}, {"SECOND"}}, [][]driver.Value{{"MRC", int64(2)}, {"GLE", int64(3)}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := sql.OpenDB(authQuery(func(query string, args []driver.NamedValue) (driver.Rows, error) {
				require.Equal(t, int64(42), args[0].Value)
				switch {
				case query == authUserByID:
					return &authRows{[]string{"id", "name", "full_name", "status"}, [][]driver.Value{{int64(42), "ad.user", nil, "A"}}}, nil
				case query == ddnProfile:
					require.NotEmpty(t, tc.codes)
					require.Contains(t, query, "s.status = 'A'")
					require.Contains(t, query, "UPPER(TRIM(k.sifra_dd))")
					return &authRows{[]string{"tip", "mrc"}, tc.profiles}, nil
				}
				if strings.Contains(query, "ted.tis_user_sifre") {
					require.Contains(t, query, "status = 'A'")
					return &authRows{[]string{"tis_sifra"}, tc.codes}, nil
				}
				require.Contains(t, query, "ted.tis_role_user")
				return &authRows{[]string{"id_role", "code", "name"}, [][]driver.Value{{int64(1), "DDN", nil}}}, nil
			}))
			t.Cleanup(func() { _ = db.Close() })
			user, err := (&OracleDBRepo{DB: db}).GetUserByID(context.Background(), 42)
			require.NoError(t, err)
			require.NotNil(t, user.TISSifre)
			require.Len(t, user.TISSifre, len(tc.codes))
			require.Len(t, user.Roles, 1)
			require.Equal(t, tc.wantProfile, user.DDN != nil)
		})
	}
}
