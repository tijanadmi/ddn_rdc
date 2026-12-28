package oraclerepo

import (
	"context"
	"fmt"

	"github.com/tijanadmi/ddn_rdc/models"
)

/****  pomocna funkcija ***/
func sameDay(a, b string) bool {
	return a == b
}

/*** Funkcija koja izvlaci podatke za mesecni izvestaj PI MM po grupama***/
func (m *OracleDBRepo) GetPiMMReportByParams(ctx context.Context, arg models.ListPiMMByParam) (*models.Report, error) {

	query := `
SELECT
    PI_DDD.ID_S_TIPD        AS TIPD,
    ted.td_nazivi.td_daj_sif('S_TIPD','NAZIV','ID',PI_DDD.ID_S_TIPD,'Q') AS NAZTIPD,
    to_char(PI_DDD.DATIZV,'dd.mm.yyyy') AS DATIZV,
    TO_CHAR(PI_DDD.ID1,'TM9') ID1,
    PI_DDD.TEKST,
    to_char(PI_DD.VREPOC,'dd.mm.yyyy HH24:MI') AS VREPOC,
    to_char(PI_DD.VREZAV,'dd.mm.yyyy HH24:MI') AS VREZAV,
    PI_TRAJANJE.VREME_DHM(PI_DD.VREZAV, PI_DD.VREPOC, PI_DDD.DATIZV) AS TRAJ,
    PI_DD.TRAJ AS TRAJ_RAW,
    UPPER(
        CASE
            WHEN V_S_OB.TIPOB IN (8,9,4,10)
                THEN V_S_OB.OB_SIF || ' ' || V_S_OB.NAZOB
            ELSE V_S_OB.OPIS
        END
    ) AS OBJEKAT, 
    COALESCE(ted.TD_NAZIVI.TD_DAJ_SIF('V_S_POLJE_SVA_AP','POLJE','P2_TRAF_ID',PI_DD.P2_TRAF_ID,'Q'), '') POLJE, 
    COALESCE(ted.TD_NAZIVI.TD_DAJ_SIF('V_S_POLJE_SVA_AP','IME_PO','P2_TRAF_ID',PI_DD.P2_TRAF_ID,'Q'), '') IME_PO, 
    COALESCE(to_char(PI_DD.SNAGA), '') SNAGA,
    ted.td_nazivi.td_daj_sif('S_VRPD','NAZIV','ID',PI_DD.ID_S_VRPD,'Q') AS VRSTA_DOG,
    ted.TD_NAZIVI.TD_DAJ_SIF('S_GRUZR','NAZIV','ID',PI_DD.ID1_S_GRUZR,'Q') AS GRUZR,
    ted.TD_NAZIVI.TD_DAJ_SIF('S_UZROK','NAZIV','ID',PI_DD.ID1_S_UZROK,'Q') AS UZROK,
	ted.td_nazivi.tab_col_val('s_vrem_usl','naziv',pi_dd.id_s_vrem_usl,'Q') vrem_usl,
	ted.TD_NAZIVI.TD_DAJ_SIF('S_GRRAZ','NAZIV','ID',PI_DD.ID_S_GRRAZ,'Q') GRRAZ, 
	ted.TD_NAZIVI.TD_DAJ_SIF('S_RAZLOG','NAZIV','ID',PI_DD.ID_S_RAZLOG,'Q') RAZLOG,
    TO_CHAR(PI_DDD.DATIZV,'YYYY-MM-DD"T"HH24:MI:SS'),
    TO_CHAR(PI_DD.ID_PI_DD,'TM9'),
    TO_CHAR(PI_DD.ID_S_VRPD,'TM9'),
    TO_CHAR(PI_DD.ID_S_VRPD_ZAM,'TM9'),
    CASE WHEN PI_DD.ID_S_VRPD_ZAM IS NOT NULL THEN ted.td_nazivi.td_daj_sif('S_VRPD','NAZIV','ID',PI_DD.ID_S_VRPD_ZAM,'Q') END,
    TO_CHAR(PI_DD.ID_S_VRPD_DV,'TM9'),
    CASE WHEN PI_DD.ID_S_VRPD_DV IS NOT NULL THEN ted.td_nazivi.td_daj_sif('S_VRPD','NAZIV','ID',PI_DD.ID_S_VRPD_DV,'Q') END,
    TO_CHAR(PI_DD.ID_S_VRPD_VNO,'TM9'),
    CASE WHEN PI_DD.ID_S_VRPD_VNO IS NOT NULL THEN ted.td_nazivi.td_daj_sif('S_VRPD','NAZIV','ID',PI_DD.ID_S_VRPD_VNO,'Q') END,
    PI_DD.TRAJ_DV,
    PI_DD.TRAJ_VNO
FROM PI_DDD
JOIN PI_DD
  ON PI_DDD.DATIZV = PI_DD.DATIZV
 AND PI_DDD.ID_S_TIPD = PI_DD.ID_S_TIPD
 AND PI_DDD.ID1 = PI_DD.ID1
LEFT JOIN V_S_OB
  ON PI_DD.OB_ID = V_S_OB.OB_ID
 AND PI_DD.ID_TIPOB = V_S_OB.TIPOB
WHERE PI_DDD.DATIZV >= TO_DATE(:1,'dd.mm.yyyy') AND PI_DDD.DATIZV < TO_DATE(:2,'dd.mm.yyyy') + 1
  AND PI_DDD.ID_S_TIPD LIKE :3
  AND (
        (:4 = '0' AND (
            PI_DDD.KOM1='1' OR PI_DDD.KOM2='1' OR PI_DDD.KOM3='1' OR PI_DDD.KOM4='1' OR
            PI_DDD.KOM5='1' OR PI_DDD.KOM6='1' OR PI_DDD.KOM7='1' OR PI_DDD.KOM8='1'
        ))
        OR (:5 <> '0' AND
            DECODE(:6,
                '1', PI_DDD.KOM1,
                '2', PI_DDD.KOM2,
                '3', PI_DDD.KOM3,
                '4', PI_DDD.KOM4,
                '5', PI_DDD.KOM5,
                '6', PI_DDD.KOM6,
                '7', PI_DDD.KOM7,
                '8', PI_DDD.KOM8
            ) = '1'
        )
  )
ORDER BY TIPD, PI_DDD.DATIZV, PI_DDD.ID1, PI_DD.VREPOC, PI_DD.ID_PI_DD
`

	tipdParam := "%"
	if arg.Tipd != 0 {
		tipdParam = fmt.Sprintf("%d", arg.Tipd)
	}

	rows, err := m.DB.QueryContext(
		ctx,
		query,
		arg.StartDate,
		arg.EndDate,
		tipdParam,
		arg.Kom,
		arg.Kom,
		arg.Kom,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var report models.Report

	var currentTipd *models.TipdGroup
	var currentDay *models.DayGroup
	var currentEvent *models.EventGroup

	for rows.Next() {

		var (
			tipd       string
			naztipd    string
			datizv     string
			id1        string
			datizvFull string
			values     models.PiMM
			tekst      string
			row        models.DetailRow
		)

		err := ScanSafe(rows,
			&tipd,
			&naztipd,
			&datizv,
			&id1,
			&tekst,
			&row.Vrepoc,
			&row.Vrezav,
			&row.Traj,
			&values.TrajRaw,
			&row.Objekat,
			&row.Polje,
			&row.ImePolja,
			&row.Snaga,
			&row.VrstaDogadjaja,
			&row.GrupaUzroka,
			&row.Uzrok,
			&row.VremUsl,
			&row.GrRazlog,
			&row.Razlog,
			&datizvFull,
			&row.IDPiDD,
			&values.Vrpd,
			&values.IDSVrpdZAM,
			&values.NazvrpdZAM,
			&values.IDSVrpdDV,
			&values.NazvrpdDV,
			&values.IDSVrpdVNO,
			&values.NazvrpdVNO,
			&values.TrajDV,
			&values.TrajVNO,
		)
		if err != nil {
			return nil, err
		}

		if tipd == "1" || tipd == "2" || tipd == "3" {
			values.Nazvrpd = row.VrstaDogadjaja
			values.ResolveMonthlyReportValues(arg.Kom)
			if values.EffectiveNazvrpd != nil {
				row.VrstaDogadjaja = *values.EffectiveNazvrpd
			} else if values.EffectiveVrpd != nil {
				row.VrstaDogadjaja = *values.EffectiveVrpd
			}
			if arg.Kom == "3" || arg.Kom == "4" {
				row.Traj = ""
				if values.TrajRaw != nil {
					row.Traj = *values.TrajRaw
				}
				if values.TrajCorrection != nil {
					row.TrajCorrection = *values.TrajCorrection
					if arg.Kom == "3" {
						row.TrajCommission = "VN"
					} else {
						row.TrajCommission = "DV"
					}
				}
			}
		}

		// TIPD GROUP
		if currentTipd == nil || currentTipd.Tipd != tipd {
			report.TipdGroups = append(report.TipdGroups, models.TipdGroup{
				Tipd:  tipd,
				Naziv: naztipd,
			})
			currentTipd = &report.TipdGroups[len(report.TipdGroups)-1]
			currentDay = nil
			currentEvent = nil
		}

		// DAY GROUP
		if currentDay == nil || !sameDay(currentDay.Date, datizv) {
			currentTipd.Days = append(currentTipd.Days, models.DayGroup{
				Date: datizv,
			})
			currentDay = &currentTipd.Days[len(currentTipd.Days)-1]
			currentEvent = nil
		}

		// EVENT GROUP (ID1)
		if currentEvent == nil || currentEvent.ID1 != id1 || currentEvent.DatizvFull != datizvFull {
			currentDay.Events = append(currentDay.Events, models.EventGroup{
				ID1:        id1,
				DatizvFull: datizvFull,
				Tekst:      tekst,
			})
			currentEvent = &currentDay.Events[len(currentDay.Events)-1]
		}

		currentEvent.Rows = append(currentEvent.Rows, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	report.StartDate = arg.StartDate
	report.EndDate = arg.EndDate
	return &report, nil
}
