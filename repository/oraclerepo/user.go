package oraclerepo

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

const authUserByUsername = `
SELECT id, ad_username, full_name, status
FROM ted.tis_users
WHERE ad_username = :1
FETCH FIRST 2 ROWS ONLY`

const authUserByID = `
SELECT id, ad_username, full_name, status
FROM ted.tis_users
WHERE id = :1`

// readUnique distinguishes an absent row, multiple rows, and query/scan errors.
func readUnique(ctx context.Context, db authorizationQueryer, query string, value any, scan func(*sql.Rows) error) error {
	rows, err := db.QueryContext(ctx, query, value)
	if err != nil {
		return err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}
		return sql.ErrNoRows
	}
	if err := scan(rows); err != nil {
		return err
	}
	if rows.Next() {
		return repository.ErrAmbiguousUser
	}
	return rows.Err()
}

func (m *OracleDBRepo) getAuthUser(ctx context.Context, query string, value any) (*models.AuthUser, error) {
	return queryAuthUser(ctx, m.DB, query, value)
}

func queryAuthUser(ctx context.Context, db authorizationQueryer, query string, value any) (*models.AuthUser, error) {
	var user models.AuthUser
	var status string
	err := readUnique(ctx, db, query, value, func(rows *sql.Rows) error {
		return ScanSafe(rows, &user.IDUser, &user.Username, &user.FullName, &status)
	})
	if err != nil {
		return nil, err
	}
	if status != "A" || strings.TrimSpace(user.Username) == "" {
		return nil, repository.ErrInactiveUser
	}
	user.FullName = strings.TrimSpace(user.FullName)
	rows, err := db.QueryContext(ctx, `
SELECT ru.id_role, r.code, r.name
FROM ted.tis_role_user ru
JOIN ted.tis_roles r ON r.id = ru.id_role
WHERE ru.id_user = :1`, user.IDUser)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var role models.Role
		if err := ScanSafe(rows, &role.ID, &role.Code, &role.Name); err != nil {
			return nil, err
		}
		user.Roles = append(user.Roles, role)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &user, nil
}

func (m *OracleDBRepo) GetAuthUserByID(ctx context.Context, idUser int64) (*models.AuthUser, error) {
	return m.getAuthUser(ctx, authUserByID, idUser)
}

func (m *OracleDBRepo) GetActiveTISSifre(ctx context.Context, idUser int64) ([]string, error) {
	rows, err := m.DB.QueryContext(ctx, `
SELECT tis_sifra FROM ted.tis_user_sifre
WHERE id_user = :1 AND status = 'A' AND TRIM(tis_sifra) IS NOT NULL
ORDER BY tis_sifra`, idUser)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	codes := []string{}
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		codes = append(codes, code)
	}
	return codes, rows.Err()
}

const ddnProfile = `
SELECT k.tip_priv_prip, k.id_s_mrc FROM ddn_kor k
JOIN ted.tis_user_sifre s ON s.tis_sifra = UPPER(TRIM(k.sifra_dd))
WHERE s.id_user = :1 AND s.status = 'A'
FETCH FIRST 2 ROWS ONLY`

const tdnProfile = `
SELECT k.tip_priv_prip, k.id_p0_traf FROM tdn_kor k
JOIN ted.tis_user_sifre s ON s.tis_sifra = UPPER(TRIM(k.sifra_dd))
WHERE s.id_user = :1 AND s.status = 'A'
FETCH FIRST 2 ROWS ONLY`

const pgiProfile = `
SELECT k.tip_priv_prip, k.tip_izv_p, k.tip_izv_d, k.tip_izv_m,
       k.id_s_kom, k.tip_akc, k.id_s_mrc, k.t1, k.t2, k.t3, k.t4, k.t5,
       k.t6, k.t7, k.t8, k.t9, k.t10
FROM pgi_kor k
JOIN ted.tis_user_sifre s ON s.tis_sifra = UPPER(TRIM(k.sifra_pi))
WHERE s.id_user = :1 AND s.status = 'A'
FETCH FIRST 2 ROWS ONLY`

func readProfile[T any](ctx context.Context, db *sql.DB, query string, idUser int64, scan func(*sql.Rows, *T) error) (*T, error) {
	var profile T
	err := readUnique(ctx, db, query, idUser, func(rows *sql.Rows) error {
		return scan(rows, &profile)
	})
	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, repository.ErrAmbiguousUser) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (m *OracleDBRepo) getUserOptimized(ctx context.Context, authUser *models.AuthUser) (*models.User, error) {
	codes, err := m.GetActiveTISSifre(ctx, authUser.IDUser)
	if err != nil {
		return nil, err
	}
	user := &models.User{AuthUser: *authUser, TISSifre: codes}
	if len(codes) == 0 {
		return user, nil
	}

	modules := make(map[string]bool)
	for _, role := range authUser.Roles {
		modules[role.Code] = true
	}
	if modules["DDN"] {
		user.DDN, err = readProfile(ctx, m.DB, ddnProfile, user.IDUser, func(rows *sql.Rows, p *models.DDNData) error {
			var mrc sql.NullInt64
			err := ScanSafe(rows, &p.TipPrivPrip, &mrc)
			p.IdSMrc = int(mrc.Int64)
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	if modules["TDN"] {
		user.TDN, err = readProfile(ctx, m.DB, tdnProfile, user.IDUser, func(rows *sql.Rows, p *models.TDNData) error {
			var traf sql.NullInt64
			err := ScanSafe(rows, &p.TipPrivPrip, &traf)
			p.IdP0Traf = int(traf.Int64)
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	if modules["PGI"] {
		user.PGI, err = readProfile(ctx, m.DB, pgiProfile, user.IDUser, func(rows *sql.Rows, p *models.PGIData) error {
			var kom, mrc sql.NullInt64
			err := ScanSafe(rows, &p.TipPrivPrip, &p.TipIzvP, &p.TipIzvD, &p.TipIzvM,
				&kom, &p.TipAkc, &mrc, &p.T1, &p.T2, &p.T3, &p.T4, &p.T5,
				&p.T6, &p.T7, &p.T8, &p.T9, &p.T10)
			p.IdSKom, p.IdSMrc = int(kom.Int64), int(mrc.Int64)
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	return user, nil
}

func (m *OracleDBRepo) GetUserByID(ctx context.Context, idUser int64) (*models.User, error) {
	authUser, err := m.GetAuthUserByID(ctx, idUser)
	if err != nil {
		return nil, err
	}
	return m.getUserOptimized(ctx, authUser)
}

func (m *OracleDBRepo) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	authUser, err := m.getAuthUser(ctx, authUserByUsername, username)
	if err != nil {
		return nil, err
	}
	return m.getUserOptimized(ctx, authUser)
}
