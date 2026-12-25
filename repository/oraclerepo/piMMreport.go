package oraclerepo

import (
	"context"
	"fmt"
	"strings"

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
    COALESCE(to_char(PI_DDD.ID1), '') ID1,
    PI_DDD.TEKST,
    to_char(PI_DD.VREPOC,'dd.mm.yyyy HH24:MI') AS VREPOC,
    to_char(PI_DD.VREZAV,'dd.mm.yyyy HH24:MI') AS VREZAV,
    PI_TRAJANJE.VREME_DHM(PI_DD.VREZAV, PI_DD.VREPOC, PI_DDD.DATIZV) AS TRAJ,
    CAST(NULL AS VARCHAR2(8)) AS TRAJ_CORRECTION,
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
	ted.TD_NAZIVI.TD_DAJ_SIF('S_RAZLOG','NAZIV','ID',PI_DD.ID_S_RAZLOG,'Q') RAZLOG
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
ORDER BY TIPD, PI_DDD.DATIZV, PI_DDD.ID1, PI_DD.VREPOC
`

	// The query fragments are selected only from the fixed commission codes.
	// Keep the existing all-commission report and T4 semantics unchanged.
	correction := ""
	duration := ""
	switch arg.Kom {
	case "2":
		correction = "ID_S_VRPD_ZAM"
	case "3":
		correction, duration = "ID_S_VRPD_VNO", "TRAJ_VNO"
	case "4":
		correction, duration = "ID_S_VRPD_DV", "TRAJ_DV"
	}
	if correction != "" {
		query = strings.Replace(query, "PI_DD.ID_S_VRPD,'Q') AS VRSTA_DOG",
			"CASE WHEN PI_DDD.ID_S_TIPD IN (1,2,3) THEN NVL(PI_DD."+correction+",PI_DD.ID_S_VRPD) ELSE PI_DD.ID_S_VRPD END,'Q') AS VRSTA_DOG", 1)
	}
	if duration != "" {
		query = strings.Replace(query, "PI_TRAJANJE.VREME_DHM(PI_DD.VREZAV, PI_DD.VREPOC, PI_DDD.DATIZV) AS TRAJ",
			"CASE WHEN PI_DDD.ID_S_TIPD IN (1,2,3) THEN PI_DD.TRAJ ELSE PI_TRAJANJE.VREME_DHM(PI_DD.VREZAV, PI_DD.VREPOC, PI_DDD.DATIZV) END AS TRAJ", 1)
		query = strings.Replace(query, "CAST(NULL AS VARCHAR2(8)) AS TRAJ_CORRECTION",
			"CASE WHEN PI_DDD.ID_S_TIPD IN (1,2,3) THEN PI_DD."+duration+" END AS TRAJ_CORRECTION", 1)
	}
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
			tipd    string
			naztipd string
			datizv  string
			id1     int
			tekst   string
			row     models.DetailRow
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
			&row.TrajCorrection,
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
		)
		if err != nil {
			return nil, err
		}

		if row.TrajCorrection != "" {
			if arg.Kom == "3" {
				row.TrajCommission = "VN"
			}
			if arg.Kom == "4" {
				row.TrajCommission = "DV"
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
		if currentEvent == nil || currentEvent.ID1 != id1 {
			currentDay.Events = append(currentDay.Events, models.EventGroup{
				ID1:   id1,
				Tekst: tekst,
			})
			currentEvent = &currentDay.Events[len(currentDay.Events)-1]
		}

		currentEvent.Rows = append(currentEvent.Rows, row)
	}
	report.StartDate = arg.StartDate
	report.EndDate = arg.EndDate
	return &report, nil
}
