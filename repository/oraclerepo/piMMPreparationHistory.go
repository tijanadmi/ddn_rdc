package oraclerepo

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

const preparationHistoryPageSize = 20
const preparationHistoryTime = "2006-01-02T15:04:05.000000Z"
const preparationHistoryTimeSQL = `'YYYY-MM-DD"T"HH24:MI:SS.FF6"Z"'`

var _ repository.PreparationHistoryReader = (*OracleDBRepo)(nil)

// Identifiers in this SQL are chosen only from fixed server-side fragments.
// The availability check shares the statement snapshot with the history read.
func preparationHistorySource(target models.PreparationHistoryTarget, projection string) (string, []any, error) {
	key := target.Key
	stamp, err := time.Parse(preparationSaveDateLayout, key.Datizv)
	if err != nil || stamp.Year() < 1 || stamp.Format(preparationSaveDateLayout) != key.Datizv ||
		(stamp.Year() == 9999 && stamp.Month() == 12) || key.Tipd < 1 || key.Tipd > 4 || !validPreparationSaveID(key.ID1, 19) ||
		(target.ItemID != "" && (key.Tipd == 4 || !validPreparationSaveID(target.ItemID, 19))) {
		return "", nil, repository.ErrInvalidPreparationHistory
	}
	args := []any{key.Datizv, key.Tipd, key.ID1}
	inputs := `TO_DATE(:1, 'YYYY-MM-DD"T"HH24:MI:SS') AS datizv, :2 AS tipd, TO_NUMBER(:3) AS id1`
	table, view := "PGI.PI_DDD_HIST", "PGI.PI_MM_PRIP_V"
	const groupMatch = "DATIZV = k.datizv AND "
	visible := "v." + groupMatch + "v.ID_S_TIPD = k.tipd AND v.ID1 = k.id1"
	history := "h." + groupMatch + "h.ID_S_TIPD = k.tipd AND h.ID1 = k.id1"
	if target.ItemID != "" {
		inputs += ", TO_NUMBER(:4) AS item_id"
		args = append(args, target.ItemID)
		table = "PGI.PI_DD_HIST"
		visible += " AND v.ID_PI_DD = k.item_id"
		history = "h.ID_PI_DD = k.item_id"
	}
	if key.Tipd == 4 {
		view = "PGI.PI_T4_MM_PRIP_V"
	}
	if key.Tipd == 3 {
		// Same last-day rule as the preparation list, without applying a function
		// to the indexed event key.
		lastDay := time.Date(stamp.Year(), stamp.Month()+1, 0, 0, 0, 0, 0, time.UTC)
		inputs += ", TO_DATE(:" + strconv.Itoa(len(args)+1) + ", 'YYYY-MM-DD') AS last_day"
		args = append(args, lastDay.Format(time.DateOnly))
		visible += " AND (v.VREZAV IS NOT NULL OR k.datizv >= k.last_day)"
	}
	return `WITH input_key AS (SELECT ` + inputs + ` FROM dual),
 visible_target AS (
  SELECT k.* FROM input_key k WHERE EXISTS (SELECT 1 FROM ` + view + ` v WHERE ` + visible + `)
 ),
 matching_history AS (
  SELECT ` + projection + ` FROM ` + table + ` h CROSS JOIN visible_target k WHERE ` + history + ` AND h.IZVOR = 'WEB'
 )`, args, nil
}

func historyLOBState(column string) string {
	return "CASE WHEN " + column + " IS NULL THEN 'null' WHEN DBMS_LOB.GETLENGTH(" + column + ") = 0 THEN 'empty' ELSE 'content' END"
}

type preparationHistoryField struct {
	code, label, commission string
}

var preparationHistoryFields = map[string]preparationHistoryField{
	"TEKST":         {"tekst", "Текст догађаја", ""},
	"OPIST4":        {"opisT4", "Опис Т4", ""},
	"OPIS":          {"opis", "Опис ставке", ""},
	"NAPOMENA_ZAM":  {"napomena", "Напомена", "2"},
	"NAPOMENA_VNO":  {"napomena", "Напомена", "3"},
	"NAPOMENA_DV":   {"napomena", "Напомена", "4"},
	"ID_S_VRPD_ZAM": {"vrstaDogadjaja", "Врста догађаја", "2"},
	"ID_S_VRPD_VNO": {"vrstaDogadjaja", "Врста догађаја", "3"},
	"ID_S_VRPD_DV":  {"vrstaDogadjaja", "Врста догађаја", "4"},
	"TRAJ_VNO":      {"trajanje", "Трајање", "3"},
	"TRAJ_DV":       {"trajanje", "Трајање", "4"},
}

func historyField(column string) preparationHistoryField {
	if len(column) == 4 && strings.HasPrefix(column, "KOM") && column[3] >= '1' && column[3] <= '8' {
		return preparationHistoryField{"izborKomisije", "Избор комисије", column[3:]}
	}
	if value, ok := preparationHistoryFields[column]; ok {
		return value
	}
	return preparationHistoryField{"nepoznato", "Непознато поље", ""}
}

func (m *OracleDBRepo) ListPreparationHistory(ctx context.Context, target models.PreparationHistoryTarget, after *models.PreparationHistoryCursor) (models.PreparationHistoryPage, error) {
	var empty models.PreparationHistoryPage
	projection := "h.ID, h.ID_OPERACIJE, h.DATIZM, h.NAZIV_POLJA, h.ID_USER, h.ID_S_KOM, " +
		historyLOBState("h.STARA_VREDNOST") + " AS old_state, DBMS_LOB.GETLENGTH(h.STARA_VREDNOST) AS old_length, " +
		historyLOBState("h.NOVA_VREDNOST") + " AS new_state, DBMS_LOB.GETLENGTH(h.NOVA_VREDNOST) AS new_length"
	source, args, err := preparationHistorySource(target, projection)
	if err != nil {
		return empty, err
	}
	boundary := ""
	if after != nil {
		stamp, err := time.Parse(preparationHistoryTime, after.Time)
		if err != nil || stamp.Year() < 1 || stamp.Format(preparationHistoryTime) != after.Time ||
			after.OperationID == "" || len(after.OperationID) > 64 || !utf8.ValidString(after.OperationID) {
			return empty, repository.ErrInvalidPreparationHistory
		}
		// One occurrence per placeholder keeps binding positional for go-ora.
		source += `, page_boundary AS (SELECT TO_TIMESTAMP(:` + strconv.Itoa(len(args)+1) + `, ` + preparationHistoryTimeSQL + `) AS stamp,
      NLSSORT(:` + strconv.Itoa(len(args)+2) + `, 'NLS_SORT=BINARY') AS op_key FROM dual)`
		args = append(args, after.Time, after.OperationID)
		boundary = ` CROSS JOIN page_boundary b WHERE o.stamp < b.stamp OR (o.stamp = b.stamp AND o.op_key < b.op_key)`
	}
	query := source + `, operations AS (
  SELECT ID_OPERACIJE, MAX(SYS_EXTRACT_UTC(DATIZM)) AS stamp,
         NLSSORT(ID_OPERACIJE, 'NLS_SORT=BINARY') AS op_key
  FROM matching_history GROUP BY ID_OPERACIJE
 ), page_candidates AS (
  SELECT o.*, ROW_NUMBER() OVER (ORDER BY o.stamp DESC, o.op_key DESC) AS page_rank
  FROM operations o` + boundary + `
 ), page_operations AS (
  SELECT * FROM page_candidates WHERE page_rank <= 21
 )
 SELECT p.page_rank, p.ID_OPERACIJE, TO_CHAR(p.stamp, ` + preparationHistoryTimeSQL + `),
        TO_CHAR(h.ID, 'TM9'), h.NAZIV_POLJA,
        COALESCE(TRIM(u.FULL_NAME), u.USERNAME), s.SIFRA, s.NAZIV,
        h.old_state, h.old_length, h.new_state, h.new_length
 FROM visible_target k
 LEFT JOIN page_operations p ON 1 = 1
 LEFT JOIN matching_history h ON h.ID_OPERACIJE = p.ID_OPERACIJE AND p.page_rank <= 20
 LEFT JOIN TED.TIS_USERS u ON u.ID = h.ID_USER
 LEFT JOIN PGI.S_KOM s ON s.ID = h.ID_S_KOM
 ORDER BY p.page_rank, h.ID`
	rows, err := m.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return empty, err
	}
	defer rows.Close()
	return scanPreparationHistoryPage(rows)
}

func scanPreparationHistoryPage(rows *sql.Rows) (models.PreparationHistoryPage, error) {
	page := models.PreparationHistoryPage{Operations: []models.PreparationHistoryOperation{}}
	visible := false
	for rows.Next() {
		visible = true
		var rank *int
		var operationID, stamp, historyID, column *string
		var op models.PreparationHistoryOperation
		var change models.PreparationHistoryChange
		var oldState, newState *string
		if err := rows.Scan(&rank, &operationID, &stamp, &historyID, &column, &op.User, &op.Commission.Code, &op.Commission.Name,
			&oldState, &change.Before.Length, &newState, &change.After.Length); err != nil {
			return models.PreparationHistoryPage{}, err
		}
		if rank == nil {
			continue
		}
		if *rank > preparationHistoryPageSize {
			if len(page.Operations) != preparationHistoryPageSize {
				return models.PreparationHistoryPage{}, repository.ErrInvalidPreparationHistoryData
			}
			last := page.Operations[len(page.Operations)-1]
			page.Next = &models.PreparationHistoryCursor{Time: last.Time, OperationID: last.ID}
			continue
		}
		if operationID == nil || stamp == nil || historyID == nil || column == nil || oldState == nil || newState == nil {
			return models.PreparationHistoryPage{}, repository.ErrInvalidPreparationHistoryData
		}
		if len(page.Operations) == 0 || page.Operations[len(page.Operations)-1].ID != *operationID {
			op.ID, op.Time, op.Source = *operationID, *stamp, "WEB"
			page.Operations = append(page.Operations, op)
		}
		change.Before.State, change.After.State = *oldState, *newState
		field := historyField(*column)
		change.ID, change.Field, change.Label = *historyID, field.code, field.label
		if field.commission != "" {
			change.FieldCommission = &field.commission
		}
		current := &page.Operations[len(page.Operations)-1]
		current.Changes = append(current.Changes, change)
	}
	if err := rows.Err(); err != nil {
		return models.PreparationHistoryPage{}, err
	}
	if !visible {
		return models.PreparationHistoryPage{}, repository.ErrPreparationHistoryNotFound
	}
	return page, nil
}

func (m *OracleDBRepo) GetPreparationHistoryValues(ctx context.Context, target models.PreparationHistoryTarget, historyID string) (models.PreparationHistoryValues, error) {
	var result models.PreparationHistoryValues
	if !validPreparationSaveID(historyID, 38) {
		return result, repository.ErrInvalidPreparationHistory
	}
	source, args, err := preparationHistorySource(target, "h.ID, h.NAZIV_POLJA, h.STARA_VREDNOST, h.NOVA_VREDNOST")
	if err != nil {
		return result, err
	}
	query := source + `
 SELECT h.NAZIV_POLJA, h.STARA_VREDNOST, ` + historyLOBState("h.STARA_VREDNOST") + `, h.NOVA_VREDNOST, ` + historyLOBState("h.NOVA_VREDNOST") + `
 FROM matching_history h WHERE h.ID = TO_NUMBER(:` + strconv.Itoa(len(args)+1) + `)`
	var before, after *string
	var column, beforeState, afterState string
	err = m.DB.QueryRowContext(ctx, query, append(args, historyID)...).Scan(&column, &before, &beforeState, &after, &afterState)
	if errors.Is(err, sql.ErrNoRows) {
		return result, repository.ErrPreparationHistoryNotFound
	}
	if err != nil {
		return result, err
	}
	result.Before, err = decodeHistoryLOB(before, beforeState)
	if err != nil {
		return models.PreparationHistoryValues{}, err
	}
	result.After, err = decodeHistoryLOB(after, afterState)
	if err != nil {
		return models.PreparationHistoryValues{}, err
	}
	if column == "ID_S_VRPD_ZAM" || column == "ID_S_VRPD_DV" || column == "ID_S_VRPD_VNO" {
		// Resolve both historical IDs in one read, including inactive codes.
		// A duplicate or missing lookup is ambiguous and leaves the raw ID visible.
		lookupID := func(value models.PreparationHistoryValue) *string {
			if value.Value != nil && validPreparationSaveID(*value.Value, 38) {
				return value.Value
			}
			return nil
		}
		oldID, newID := lookupID(result.Before), lookupID(result.After)
		if oldID != nil || newID != nil {
			const lookup = `WITH ids AS (SELECT TO_NUMBER(:1) old_id, TO_NUMBER(:2) new_id, :3 tipd FROM dual) SELECT
                CASE WHEN COUNT(CASE WHEN ID = ids.old_id THEN 1 END) = 1
                     THEN MAX(CASE WHEN ID = ids.old_id THEN NAZIV END) END,
                CASE WHEN COUNT(CASE WHEN ID = ids.new_id THEN 1 END) = 1
                     THEN MAX(CASE WHEN ID = ids.new_id THEN NAZIV END) END
                FROM PGI.S_VRPD CROSS JOIN ids WHERE ID_S_TIPD = ids.tipd AND ID IN (ids.old_id, ids.new_id)`
			if err := m.DB.QueryRowContext(ctx, lookup, oldID, newID, target.Key.Tipd).Scan(&result.Before.Name, &result.After.Name); err != nil {
				return models.PreparationHistoryValues{}, err
			}
		}
	}
	result.ID = historyID
	return result, nil
}

func decodeHistoryLOB(value *string, state string) (models.PreparationHistoryValue, error) {
	switch {
	case state == "null" && value == nil:
		return models.PreparationHistoryValue{State: state}, nil
	case state == "empty" && (value == nil || *value == ""):
		empty := ""
		return models.PreparationHistoryValue{State: state, Value: &empty}, nil
	case state == "content" && value != nil && *value != "" && utf8.ValidString(*value):
		return models.PreparationHistoryValue{State: state, Value: value}, nil
	default:
		return models.PreparationHistoryValue{}, repository.ErrInvalidPreparationHistoryData
	}
}
