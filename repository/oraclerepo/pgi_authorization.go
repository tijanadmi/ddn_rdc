package oraclerepo

import (
	"context"
	"database/sql"

	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

// Keep candidate selection aligned with PGI.PI_MM_LOCK_PR.GET_KOMISIJA.
// Two rows are sufficient to detect ambiguity, including within one commission.
const pgiMonthlyAuthorizationQuery = `
SELECT k.id, us.tis_sifra, k.id_s_kom, s.sifra, s.naziv
FROM ted.tis_users u
JOIN ted.tis_user_sifre us ON us.id_user = u.id
JOIN pgi.pgi_kor k ON UPPER(TRIM(k.sifra_pi)) = us.tis_sifra
JOIN pgi.s_kom s ON s.id = k.id_s_kom
WHERE u.id = :1
  AND u.status = 'A'
  AND us.status = 'A'
  AND k.tip_priv_prip = 'TEH'
  AND k.tip_izv_m = '1'
  AND s.status = 'A'
  AND s.sifra IN ('1','2','3','4','5','6','7','8')
  AND EXISTS (
    SELECT 1
    FROM ted.tis_role_user ru
    JOIN ted.tis_roles r ON r.id = ru.id_role
    WHERE ru.id_user = u.id AND r.code = 'PGI'
  )
FETCH FIRST 2 ROWS ONLY`

func (m *OracleDBRepo) GetPGIMonthlyAuthorization(ctx context.Context, idUser int64) (*models.PGIMonthlyAuthorization, error) {
	return queryPGIMonthlyAuthorization(ctx, m.DB, idUser)
}

type authorizationQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func queryPGIMonthlyAuthorization(ctx context.Context, db authorizationQueryer, idUser int64) (*models.PGIMonthlyAuthorization, error) {
	rows, err := db.QueryContext(ctx, pgiMonthlyAuthorizationQuery, idUser)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var profile *models.PGIMonthlyAuthorization
	for rows.Next() {
		candidate := models.PGIMonthlyAuthorization{IDUser: idUser}
		if err := ScanSafe(rows, &candidate.IDKor, &candidate.TISSifra, &candidate.IDSKom,
			&candidate.SifraKom, &candidate.NazivKom); err != nil {
			return nil, err
		}
		if profile != nil {
			return nil, repository.ErrAmbiguousPGIMonthlyProfile
		}
		profile = &candidate
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, repository.ErrNoPGIMonthlyProfile
	}
	return profile, nil
}
