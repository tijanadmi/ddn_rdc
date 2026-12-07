package oraclerepo

import (
	"context"
	"database/sql"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/tijanadmi/ddn_rdc/models"
)

const piMMPreparationTextState = `CASE
       WHEN v.TEKST IS NULL THEN 'NULL'
       WHEN DBMS_LOB.GETLENGTH(v.TEKST) = 0 THEN 'EMPTY'
       ELSE 'CONTENT'
       END AS TEKST_STATE`

const piMMPreparationSelect = `
SELECT TO_CHAR(v.DATIZV, 'YYYY-MM-DD"T"HH24:MI:SS'), v.ID_S_TIPD, TO_CHAR(v.ID1, 'TM9'),
       v.TEKST, v.KOM1, v.KOM2, v.KOM3, v.KOM4, v.KOM5, v.KOM6, v.KOM7, v.KOM8,
       TO_CHAR(v.ID_PI_DD, 'TM9'), TO_CHAR(v.ID_PI_PI, 'TM9'), TO_CHAR(v.ID2, 'TM9'), v.OPIS,
       TO_CHAR(v.VREPOC, 'YYYY-MM-DD"T"HH24:MI:SS'),
       TO_CHAR(v.VREZAV, 'YYYY-MM-DD"T"HH24:MI:SS'), v.TRAJ,
       TO_CHAR(v.ID_S_MRC, 'TM9'), TO_CHAR(v.OB_ID, 'TM9'), v.OB_SIF, v.NAZOB, v.OB_SIF_NAZ, v.TIPOB,
       v.POLJE, v.IME_PO, v.POLJE_TRAFO, TO_CHAR(v.NAPON, 'TM9', 'NLS_NUMERIC_CHARACTERS=''.,'''), v.FUP, v.POC_PP, v.ZAV_PP, v.TRAJ1,
       TO_CHAR(v.ID_S_VRPD, 'TM9'), v.NAZVRPD, v.VREM_USL, v.GRUZR1, v.UZROK1, v.GRUZR2, v.UZROK2,
       TO_CHAR(v.SNAGA, 'TM9', 'NLS_NUMERIC_CHARACTERS=''.,'''), v.VROPR, v.GRRAZ, v.RAZLOG,
       v.NAPOMENA_ZAM, TO_CHAR(v.ID_S_VRPD_ZAM, 'TM9'), v.NAZVRPD_ZAM,
       v.NAPOMENA_VNO, TO_CHAR(v.ID_S_VRPD_VNO, 'TM9'), v.NAZVRPD_VNO, v.TRAJ_VNO,
       v.NAPOMENA_DV, TO_CHAR(v.ID_S_VRPD_DV, 'TM9'), v.NAZVRPD_DV, v.TRAJ_DV,
       TO_CHAR(v.ID_SEQ, 'TM9'), TO_CHAR(v.ID_DOG_SMENE, 'TM9'), TO_CHAR(v.ID_STAVKE, 'TM9'),
       v.STATUS, v.TX_RX, v.PRENET,
       v.PGI_KOR, TO_CHAR(v.DATPRI, 'YYYY-MM-DD"T"HH24:MI:SS'), TO_CHAR(v.DATIZM, 'YYYY-MM-DD"T"HH24:MI:SS'),
       TO_CHAR(v.ID_TIPOB, 'TM9'), TO_CHAR(v.TRAFO_ID, 'TM9'), v.TRAFO_NAZ,
       v.PREN_ODN, TO_CHAR(v.ID2_TIPOB, 'TM9'), TO_CHAR(v.OB_ID2, 'TM9'),
       TO_CHAR(v.ID_S_NAP, 'TM9'), TO_CHAR(v.P2_TRAF_ID, 'TM9'), TO_CHAR(v.FUNKC, 'TM9'),
       v.SKR_VRPD, TO_CHAR(v.ID_S_VREM_USL, 'TM9'), TO_CHAR(v.ID1_S_GRUZR, 'TM9'),
       TO_CHAR(v.ID1_S_UZROK, 'TM9'), TO_CHAR(v.ID2_S_GRUZR, 'TM9'), TO_CHAR(v.ID2_S_UZROK, 'TM9'),
       TO_CHAR(v.ID_S_VROPR, 'TM9'), TO_CHAR(v.ID_S_GRRAZ, 'TM9'), TO_CHAR(v.ID_S_RAZLOG, 'TM9'),
       v.STATUS_GRUPE, TO_CHAR(v.DATPRI_GRUPE, 'YYYY-MM-DD"T"HH24:MI:SS'), TO_CHAR(v.DATIZM_GRUPE, 'YYYY-MM-DD"T"HH24:MI:SS'), ` + piMMPreparationTextState + `
FROM PGI.PI_MM_PRIP_V v
WHERE v.DATIZV >= TO_DATE(:1, 'YYYY-MM-DD')
  AND v.DATIZV < TO_DATE(:2, 'YYYY-MM-DD')
  AND v.ID_S_TIPD = :3`

const piMMPreparationOrder = `
ORDER BY v.DATIZV, v.ID_S_TIPD, v.ID1, v.ID2, v.VREPOC, v.ID_PI_DD`

const piMMPreparationQuery = piMMPreparationSelect + piMMPreparationOrder

// Forms includes open T3 items only on the final report day of the month.
const piMMPreparationT3Query = piMMPreparationSelect + `
  AND (v.VREZAV IS NOT NULL OR v.DATIZV >= TO_DATE(:4, 'YYYY-MM-DD'))` + piMMPreparationOrder

const piMMPreparationT4Query = `
SELECT TO_CHAR(v.DATIZV, 'YYYY-MM-DD"T"HH24:MI:SS'), v.ID_S_TIPD, TO_CHAR(v.ID1, 'TM9'),
       v.TEKST, v.KOM1, v.KOM2, v.KOM3, v.KOM4, v.KOM5, v.KOM6, v.KOM7, v.KOM8,
       v.MRC, v.OPIST4,
       v.STATUS, TO_CHAR(v.DATPRI, 'YYYY-MM-DD"T"HH24:MI:SS'), TO_CHAR(v.DATIZM, 'YYYY-MM-DD"T"HH24:MI:SS'), ` + piMMPreparationTextState + `
FROM PGI.PI_T4_MM_PRIP_V v
WHERE v.DATIZV >= TO_DATE(:1, 'YYYY-MM-DD')
  AND v.DATIZV < TO_DATE(:2, 'YYYY-MM-DD')
  AND v.ID_S_TIPD = :3
ORDER BY v.DATIZV, v.ID_S_TIPD, v.ID1`

func (m *OracleDBRepo) GetPiMMPreparation(ctx context.Context, year, month, tipd int) (models.PreparationResult, error) {
	if year < 1 || year > 9999 || month < 1 || month > 12 || tipd < 1 || tipd > 4 {
		return models.PreparationResult{}, fmt.Errorf("invalid monthly preparation period or report point")
	}
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	if end.Year() > 9999 {
		return models.PreparationResult{}, fmt.Errorf("monthly preparation end date exceeds Oracle DATE range")
	}

	query := piMMPreparationQuery
	args := []any{start.Format(time.DateOnly), end.Format(time.DateOnly), tipd}
	switch tipd {
	case 3:
		query = piMMPreparationT3Query
		args = append(args, end.AddDate(0, 0, -1).Format(time.DateOnly))
	case 4:
		query = piMMPreparationT4Query
	}
	rows, err := m.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return models.PreparationResult{}, fmt.Errorf("query monthly preparation: %w", err)
	}
	defer rows.Close()

	result := models.PreparationResult{Events: make([]models.PreparationEvent, 0)}
	eventIndexes := make(map[models.PreparationEventKey]int)
	itemIDs := make(map[string]struct{})
	for rows.Next() {
		event, item, err := scanPreparationRow(rows, tipd == 4)
		if err != nil {
			return models.PreparationResult{}, fmt.Errorf("scan monthly preparation: %w", err)
		}
		index, exists := eventIndexes[event.Key]
		if exists {
			if tipd == 4 {
				return models.PreparationResult{}, fmt.Errorf("duplicate T4 event %v", event.Key)
			}
			if !samePreparationGroup(result.Events[index], event) {
				return models.PreparationResult{}, fmt.Errorf("inconsistent monthly preparation group %v", event.Key)
			}
		} else {
			index = len(result.Events)
			eventIndexes[event.Key] = index
			event.RBR = index + 1
			event.Items = make([]models.PreparationItem, 0)
			result.Events = append(result.Events, event)
		}
		if tipd == 4 {
			continue
		}
		if _, exists := itemIDs[item.IDPiDD]; exists {
			return models.PreparationResult{}, fmt.Errorf("duplicate monthly preparation item %s", item.IDPiDD)
		}
		itemIDs[item.IDPiDD] = struct{}{}
		items := &result.Events[index].Items
		item.RedniBrojStavke = len(*items) + 1
		*items = append(*items, item)
		result.TotalRows++
	}
	if err := rows.Err(); err != nil {
		return models.PreparationResult{}, fmt.Errorf("iterate monthly preparation: %w", err)
	}
	result.TotalGroups = len(result.Events)
	return result, nil
}

func scanPreparationRow(rows *sql.Rows, t4 bool) (models.PreparationEvent, models.PreparationItem, error) {
	var event models.PreparationEvent
	var item models.PreparationItem
	var textState string
	choices := &event.CommissionChoices
	dest := []any{&event.Key.Datizv, &event.Key.Tipd, &event.Key.ID1, &event.Tekst,
		&choices[0], &choices[1], &choices[2], &choices[3], &choices[4], &choices[5], &choices[6], &choices[7]}
	if t4 {
		if err := rows.Scan(append(dest, &event.MRC, &event.Opist4, &event.Status, &event.DatPri, &event.DatIzm, &textState)...); err != nil {
			return event, item, err
		}
		err := applyPreparationTextState(&event, textState)
		return event, item, err
	}

	original := &item.Original
	var zam, vno, dv models.PreparationCorrection
	err := rows.Scan(append(dest,
		&item.IDPiDD, &item.IDPiPI, &item.ID2, &item.Opis,
		&original.Vrepoc, &original.Vrezav, &original.Trajanje,
		&original.IDSMrc, &original.ObID, &original.ObSif, &original.NazOb, &original.ObSifNaz, &original.TipOb,
		&original.Polje, &original.ImePo, &original.PoljeTrafo, &original.Napon, &original.FUP,
		&original.PocPP, &original.ZavPP, &original.Traj1,
		&original.IDSVrpd, &original.NazVrpd, &original.VremUsl, &original.GruZr1, &original.Uzrok1,
		&original.GruZr2, &original.Uzrok2, &original.Snaga, &original.VrOpr, &original.GrRaz, &original.Razlog,
		&zam.Napomena, &zam.IDSVrpd, &zam.NazVrpd,
		&vno.Napomena, &vno.IDSVrpd, &vno.NazVrpd, &vno.Trajanje,
		&dv.Napomena, &dv.IDSVrpd, &dv.NazVrpd, &dv.Trajanje,
		&item.IDSeq, &item.IDDogSmene, &item.IDStavke, &item.Status,
		&item.TxRx, &item.Prenet, &item.PGIKor, &item.DatPri,
		&item.DatIzm,
		&original.IDTipOb, &original.TrafoID, &original.TrafoNaz, &original.PrenOdn,
		&original.ID2TipOb, &original.ObID2, &original.IDSNap, &original.P2TrafID,
		&original.Funkc, &original.SkrVrpd, &original.IDSVremUsl, &original.ID1SGruZr,
		&original.ID1SUzrok, &original.ID2SGruZr, &original.ID2SUzrok, &original.IDSVrOpr,
		&original.IDSGrRaz, &original.IDSRazlog,
		&event.Status, &event.DatPri, &event.DatIzm, &textState)...)
	if err != nil {
		return event, item, err
	}
	item.CommissionCorrections = map[string]models.PreparationCorrection{"2": zam, "3": vno, "4": dv}
	return event, item, applyPreparationTextState(&event, textState)
}

// A zero-length locator can be decoded as nil by the driver. The companion
// expression distinguishes that case from a database NULL.
func applyPreparationTextState(event *models.PreparationEvent, state string) error {
	switch state {
	case "NULL":
		if event.Tekst == nil {
			return nil
		}
	case "EMPTY":
		if event.Tekst == nil || *event.Tekst == "" {
			empty := ""
			event.Tekst = &empty
			return nil
		}
	case "CONTENT":
		if event.Tekst != nil && *event.Tekst != "" && utf8.ValidString(*event.Tekst) {
			return nil
		}
	default:
		return fmt.Errorf("unknown monthly preparation TEKST state")
	}
	return fmt.Errorf("inconsistent monthly preparation TEKST state")
}

func samePreparationGroup(a, b models.PreparationEvent) bool {
	if !samePreparationValue(a.Tekst, b.Tekst) ||
		!samePreparationValue(a.Status, b.Status) ||
		!samePreparationValue(a.DatPri, b.DatPri) ||
		!samePreparationValue(a.DatIzm, b.DatIzm) {
		return false
	}
	for index, choice := range a.CommissionChoices {
		if !samePreparationValue(choice, b.CommissionChoices[index]) {
			return false
		}
	}
	return true
}

func samePreparationValue(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
