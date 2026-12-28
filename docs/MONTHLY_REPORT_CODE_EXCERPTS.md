# Izdvojeni kod — mesečni izveštaj po komisijama

Backend HEAD: 961703d25d34b6b2443350e425a7b9f6c05c2d24
Frontend HEAD: 73cdd53cb8ef5c58ff5e9ddf87d12a3f0fc0070f

Izvodi iz aktuelnih feature/pgi-monthly-report-commission grana. Kod je preuzet doslovno iz radnih stabala, sa originalnim brojevima linija. Dokument je namenjen analizi, bez izmena izvornog koda.

## 1. GetPiMMByParams

**repository/oraclerepo/failure.go (12–274)**

```go
func monthlyReportCommission(code string) string {
    if len(code) == 1 && code[0] >= '1' && code[0] <= '8' {
        return code
    }
    return "0"
}

func (m *OracleDBRepo) GetPiMMByParams(ctx context.Context, arg models.ListPiMMParams) ([]*models.PiMM, int, error) {

    fupParam := "%"
    if strings.ToUpper(arg.Fup) != "ALL" {
        fupParam = strings.ToUpper(arg.Fup)
    }

    query := `select ROWNUM AS id,
                CASE
                  WHEN kom1 = 1 OR kom2 = 1 OR kom3 = 1 OR kom4 = 1 OR
                       kom5 = 1 OR kom6 = 1 OR kom7 = 1 OR kom8 = 1 THEN '1'
                  WHEN kom1 = 0 OR kom2 = 0 OR kom3 = 0 OR kom4 = 0 OR
                       kom5 = 0 OR kom6 = 0 OR kom7 = 0 OR kom8 = 0 THEN '0'
                  ELSE ''
                END AS stav,
                    TIPD,
                    to_char(DATIZV,'dd.mm.yyyy'),
                    COALESCE(to_char(ID1), ''),
                    COALESCE(to_char(ID2), ''),
                       VREPOC_EXCEL,
                       VREZAV_EXCEL,
                       TRAJ_EXCEL,
                       OB_ID,
                    TIPOB,
                       OB_SIF,
                       NAZOB,
                    COALESCE(POLJE_TRAFO, '') as POLJE_TRAFO,
                    COALESCE(to_char(id_s_nap), '') as id_s_nap,
                    COALESCE(to_char(TRAFO_ID), '') as TRAFO_ID,
                    COALESCE(to_char(P2_TRAF_ID), '') as P2_TRAF_ID,
                    COALESCE(NAPON, '') as NAPON,
                    COALESCE(POLJE, '') as POLJE,
                       COALESCE(IME_PO, '') as IME_PO,
                       COALESCE(to_char(FUNKC), '') as FUNKC,
                    COALESCE(to_char(VRPD), ''),
                       NAZVRPD,
                       GRUZR1 ||'/'||
                       UZROK1,
                    GRRAZ ||'/'||
                       RAZLOG,
                    COALESCE(VREM_USL, ''),
                      TEKST_EXCEL,
                    COALESCE(to_char(SNAGA), ''),
                    COALESCE(TO_CHAR(ID_Z_DSDF_GL1), '') AS ID_Z_DSDF_GL1,
                    COALESCE(Z_DSDF_GL1, '') AS Z_DSDF_GL1,
                    COALESCE(TO_CHAR(ID_Z_KVAR_GL1), '') AS ID_Z_KVAR_GL1,
                    COALESCE(Z_KVAR_GL1, '') AS Z_KVAR_GL1,
                    COALESCE(TO_CHAR(ID_Z_RAPU_GL1), '') AS ID_Z_RAPU_GL1,
                    COALESCE(Z_RAPU_GL1, '') AS Z_RAPU_GL1,
                    COALESCE(TO_CHAR(ID_Z_PRST_GL1), '') AS ID_Z_PRST_GL1,
                    COALESCE(Z_PRST_GL1, '') AS Z_PRST_GL1,
                    COALESCE(TO_CHAR(ID_Z_ZMSP_GL1), '') AS ID_Z_ZMSP_GL1,
                    COALESCE(Z_ZMSP_GL1, '') AS Z_ZMSP_GL1,
                    COALESCE(TO_CHAR(ID_Z_UZMS_GL1), '') AS ID_Z_UZMS_GL1,
                    COALESCE(Z_UZMS_GL1, '') AS Z_UZMS_GL1,
                    COALESCE(TO_CHAR(Z_LOKK_GL1), '') AS Z_LOKK_GL1,
                    COALESCE(TO_CHAR(ID_Z_DSDF_GL2), '') AS ID_Z_DSDF_GL2,
                    COALESCE(Z_DSDF_GL2, '') AS Z_DSDF_GL2,
                    COALESCE(TO_CHAR(ID_Z_KVAR_GL2), '') AS ID_Z_KVAR_GL2,
                    COALESCE(Z_KVAR_GL2, '') AS Z_KVAR_GL2,
                    COALESCE(TO_CHAR(ID_Z_RAPU_GL2), '') AS ID_Z_RAPU_GL2,
                    COALESCE(Z_RAPU_GL2, '') AS Z_RAPU_GL2,
                    COALESCE(TO_CHAR(ID_Z_PRST_GL2), '') AS ID_Z_PRST_GL2,
                    COALESCE(Z_PRST_GL2, '') AS Z_PRST_GL2,
                    COALESCE(TO_CHAR(ID_Z_ZMSP_GL2), '') AS ID_Z_ZMSP_GL2,
                    COALESCE(Z_ZMSP_GL2, '') AS Z_ZMSP_GL2,
                    COALESCE(TO_CHAR(ID_Z_UZMS_GL2), '') AS ID_Z_UZMS_GL2,
                    COALESCE(Z_UZMS_GL2, '') AS Z_UZMS_GL2,
                    COALESCE(TO_CHAR(Z_LOKK_GL2), '') AS Z_LOKK_GL2,
                    COALESCE(TO_CHAR(ID_Z_DIS_REZ), '') AS ID_Z_DIS_REZ,
                    COALESCE(Z_DIS_REZ, '') AS Z_DIS_REZ,
                    COALESCE(TO_CHAR(ID_Z_KVAR_REZ), '') AS ID_Z_KVAR_REZ,
                    COALESCE(Z_KVAR_REZ, '') AS Z_KVAR_REZ,
                    COALESCE(TO_CHAR(ID_Z_PRST_REZ), '') AS ID_Z_PRST_REZ,
                    COALESCE(Z_PRST_REZ, '') AS Z_PRST_REZ,
                    COALESCE(TO_CHAR(ID_Z_ZMSP_REZ), '') AS ID_Z_ZMSP_REZ,
                    COALESCE(Z_ZMSP_REZ, '') AS Z_ZMSP_REZ,
                    COALESCE(TO_CHAR(ID_Z_PREK_VN), '') AS ID_Z_PREK_VN,
                    COALESCE(Z_PREK_VN, '') AS Z_PREK_VN,
                    COALESCE(TO_CHAR(ID_Z_PREK_NN), '') AS ID_Z_PREK_NN,
                    COALESCE(Z_PREK_NN, '') AS Z_PREK_NN,
                    COALESCE(TO_CHAR(ID_Z_NEL1), '') AS ID_Z_NEL1,
                    COALESCE(Z_NEL1, '') AS Z_NEL1,
                    COALESCE(TO_CHAR(ID_Z_NEL2), '') AS ID_Z_NEL2,
                    COALESCE(Z_NEL2, '') AS Z_NEL2,
                    COALESCE(TO_CHAR(ID_Z_NEL3), '') AS ID_Z_NEL3,
                    COALESCE(Z_NEL3, '') AS Z_NEL3,
                    COALESCE(TO_CHAR(ID_Z_SABZ_SAB), '') AS ID_Z_SABZ_SAB,
                    COALESCE(Z_SABZ_SAB, '') AS Z_SABZ_SAB,
                    COALESCE(TO_CHAR(ID_Z_OTPR_SAB), '') AS ID_Z_OTPR_SAB,
                    COALESCE(Z_OTPR_SAB, '') AS Z_OTPR_SAB,
                    COALESCE(TO_CHAR(ID_Z_JPS_VN), '') AS ID_Z_JPS_VN,
                    COALESCE(Z_JPS_VN, '') AS Z_JPS_VN,
                    COALESCE(TO_CHAR(ID_Z_JPS_NN), '') AS ID_Z_JPS_NN,
                    COALESCE(Z_JPS_NN, '') AS Z_JPS_NN,
                    COALESCE(TO_CHAR(ID_Z_TELE_POC_GL1), '') AS ID_Z_TELE_POC_GL1,
                    COALESCE(Z_TELE_POC_GL1, '') AS Z_TELE_POC_GL1,
                    COALESCE(TO_CHAR(ID_Z_TELE_KRAJ_GL1), '') AS ID_Z_TELE_KRAJ_GL1,
                    COALESCE(Z_TELE_KRAJ_GL1, '') AS Z_TELE_KRAJ_GL1,
                    COALESCE(TO_CHAR(ID_Z_TELE_POC_GL2), '') AS ID_Z_TELE_POC_GL2,
                    COALESCE(Z_TELE_POC_GL2, '') AS Z_TELE_POC_GL2,
                    COALESCE(TO_CHAR(ID_Z_TELE_KRAJ_GL2), '') AS ID_Z_TELE_KRAJ_GL2,
                    COALESCE(Z_TELE_KRAJ_GL2, '') AS Z_TELE_KRAJ_GL2,
                    FUP,
                    COUNT(*) OVER () AS TOTAL_COUNT
                    from pgi.pi_mm_v
                    where DATIZV >= TO_DATE(:1,'dd.mm.yyyy') AND DATIZV < TO_DATE(:2,'dd.mm.yyyy') + 1
                       AND TIPD LIKE UPPER(:3)
                    AND FUP LIKE UPPER(:4)
                    AND (
                            (:5 = '0' AND (
                                KOM1='1' OR KOM2='1' OR KOM3='1' OR KOM4='1' OR
                                KOM5='1' OR KOM6='1' OR KOM7='1' OR KOM8='1'
                            ))
                            OR (:6 <> '0' AND
                                DECODE(:7,
                                    '1', KOM1,
                                    '2', KOM2,
                                    '3', KOM3,
                                    '4', KOM4,
                                    '5', KOM5,
                                    '6', KOM6,
                                    '7', KOM7,
                                    '8', KOM8
                                ) = '1'
                            )
                          )
                       order by DATIZV,id1,id2`

    // fmt.Println(arg.Ind, arg.Mrc, arg.StartDate, arg.EndDate, arg.Offset,arg.Limit)
    rows, err := m.DB.QueryContext(ctx, query, arg.StartDate, arg.EndDate, arg.Tipd, fupParam, monthlyReportCommission(arg.Kom), monthlyReportCommission(arg.Kom), monthlyReportCommission(arg.Kom))

    //fmt.Println(arg.StartDate, arg.EndDate, arg.Tipd)
    if err != nil {
        fmt.Println("Pogresan upit ili nema rezultata upita")
        log.Println("SQL ERROR:", err)
        return nil, 0, err
    }
    defer rows.Close()

    var ues []*models.PiMM
    var totalCount int

    for rows.Next() {
        var ue models.PiMM
        var count int
        err := ScanSafe(rows,
            &ue.Id,
            &ue.Stav,
            &ue.Tipd,
            &ue.Datizv,
            &ue.Id1,
            &ue.Id2,
            &ue.Vrepoc,
            &ue.Vrezav,
            &ue.Traj,
            &ue.ObId,
            &ue.TipOb,
            &ue.ObSif,
            &ue.NazOb,
            &ue.PoljeTrafo,
            &ue.IdSNap,
            &ue.TrafoId,
            &ue.P2TrafId,
            &ue.Napon,
            &ue.Polje,
            &ue.ImePo,
            &ue.Funkc,
            &ue.Vrpd,
            &ue.Nazvrpd,
            &ue.Uzrok,
            &ue.Razlog,
            &ue.VrmUsl,
            &ue.Tekst,
            &ue.Snaga,
            /*&ue.NazSop,
            &ue.SopNaziv,
            &ue.IdSSop,
            &ue.IdSop,*/
            &ue.IdZDsdfGl1,
            &ue.ZDsdfGl1,
            &ue.IdZKvarGl1,
            &ue.ZKvarGl1,
            &ue.IdZRapuGl1,
            &ue.ZRapuGl1,
            &ue.IdZPrstGl1,
            &ue.ZPrstGl1,
            &ue.IdZZmspGl1,
            &ue.ZZmspGl1,
            &ue.IdZUzmsGl1,
            &ue.ZUzmsGl1,
            &ue.ZLokkGl1,

            &ue.IdZDsdfGl2,
            &ue.ZDsdfGl2,
            &ue.IdZKvarGl2,
            &ue.ZKvarGl2,
            &ue.IdZRapuGl2,
            &ue.ZRapuGl2,
            &ue.IdZPrstGl2,
            &ue.ZPrstGl2,
            &ue.IdZZmspGl2,
            &ue.ZZmspGl2,
            &ue.IdZUzmsGl2,
            &ue.ZUzmsGl2,
            &ue.ZLokkGl2,

            &ue.IdZDisRez,
            &ue.ZDisRez,
            &ue.IdZKvarRez,
            &ue.ZKvarRez,
            &ue.IdZPrstRez,
            &ue.ZPrstRez,
            &ue.IdZZmspRez,
            &ue.ZZmspRez,
            &ue.IdZPrekVn,
            &ue.ZPrekVn,
            &ue.IdZPrekNn,
            &ue.ZPrekNn,
            &ue.IdZNel1,
            &ue.ZNel1,
            &ue.IdZNel2,
            &ue.ZNel2,
            &ue.IdZNel3,
            &ue.ZNel3,
            &ue.IdZSabzSab,
            &ue.ZSabzSab,
            &ue.IdZOtprSab,
            &ue.ZOtprSab,
            &ue.IdZJpsVn,
            &ue.ZJpsVn,
            &ue.IdZJpsNn,
            &ue.ZJpsNn,
            &ue.IdZTelePocGl1,
            &ue.ZTelePocGl1,
            &ue.IdZTeleKrajGl1,
            &ue.ZTeleKrajGl1,
            &ue.IdZTelePocGl2,
            &ue.ZTelePocGl2,
            &ue.IdZTeleKrajGl2,
            &ue.ZTeleKrajGl2,
            &ue.Fup,
            &count,
        )

        if err != nil {
            return nil, 0, err
        }

        ues = append(ues, &ue)
        totalCount = count
    }

    //fmt.Println(totalCount)
    return ues, totalCount, nil
}
```

## 2. GetPiMMReportByParams

**repository/oraclerepo/piMMreport.go (12–204)**

```go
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
```

## 3. Brojevi na dashboard karticama

Backend broj je COUNT(*) OVER() nad filtriranim redovima. Frontend preuzima API total, konvertuje ga u count i prosleđuje u Stats i MMActivity. T1 koristi nepaginirani izvor, T2–T4 paginirane upite sa ukupnim brojem.

**apps/pogonski-izvestaj/src/features/dashboard/DashboardLayout.jsx (32–69)**

```jsx
function DashboardLayout() {
  // const { reservations, isLoading: isLoading1 } = useRecentBookings();
  const {
    dogadjaji,
    isLoading: isLoading2,
    month,
    year,
    count: count1,
  } = useT1ForMonth();
  const { isLoading: isLoading3, count: count2 } = useT2ForMonth();
  const { isLoading: isLoading4, count: count3 } = useT3ForMonth();
  const { isLoading: isLoading5, count: count4 } = useT4ForMonth();
  // const { rooms, isLoading: isLoading3 } = useRooms();
  // console.log("Dogadjaji u DashboardLayout:", dogadjaji);
  // if (isLoading1 || isLoading2 || isLoading3) return <Spinner />;
  if (isLoading2 || isLoading3 || isLoading4 || isLoading5) return <Spinner />;
  // if (isLoading1 || isLoading2) return <Spinner />;

  // console.log(confirmedStays);
  return (
    <StyledDashboardLayout>
      <Stats t1={count1} t2={count2} t3={count3} t4={count4} />
      {/* <TodayActivity /> */}
      <MMActivity
        t1={count1}
        t2={count2}
        t3={count3}
        t4={count4}
        year={year}
        month={month}
      />
      <IspadiPoVrstiDogChart dogadjaji={dogadjaji} />
      <IspadiPoDanimaChart dogadjaji={dogadjaji} year={year} month={month} />
    </StyledDashboardLayout>
  );
}

export default DashboardLayout;
```

**apps/pogonski-izvestaj/src/features/dashboard/Stats.jsx (19–69)**

```jsx
function Stats({ t1, t2, t3, t4 }) {
  // 1.
  const numT1 = t1;

  // 2.
  const numT2 = t2;

  // 3.
  const numT3 = t3;

  // 4.
  const numT4 = t4;

  return (
    <>
      <Stat
        title="Испади/кварови"
        color="blue"
        icon={<MdFlashOn />}
        value={numT1}
      />
      <Stat
        title="Искључења/укључења"
        color="green"
        icon={<MdPowerSettingsNew />}
        value={numT2}
      />
      <Stat
        title="Дужи кварови"
        color="indigo"
        icon={<MdReportProblem />}
        value={numT3}
      />
      <Stat
        title="Проблематика пог.мреже"
        color="yellow"
        icon={<MdSyncProblem />}
        value={numT4}
      />
    </>
  );
}

Stats.propTypes = {
  t1: PropTypes.array.isRequired,
  t2: PropTypes.array.isRequired,
  t3: PropTypes.array.isRequired,
  t4: PropTypes.array.isRequired,
};

export default Stats;
```

**apps/pogonski-izvestaj/src/features/dashboard/MMActivity.jsx (46–86)**

```jsx
function MMActivity({ t1, t2, t3, t4, year, month }) {
  const hasActivity = t1 !== 0 || t2 !== 0 || t3 !== 0 || t4 !== 0;
  // console.log(t1, t2, t3, t4);
  return (
    <StyledToday>
      <Row type="horizontal">
        <Heading as="h2">Месечни извештај по тачкама:</Heading>
      </Row>

      {hasActivity ? (
        <TodayList>
          {t1 !== 0 && (
            <MMItem naziv={"t1"} tacka={t1} year={year} month={month} />
          )}
          {t2 !== 0 && (
            <MMItem naziv={"t2"} tacka={t2} year={year} month={month} />
          )}
          {t3 !== 0 && (
            <MMItem naziv={"t3"} tacka={t3} year={year} month={month} />
          )}
          {t4 !== 0 && (
            <MMItem naziv={"t4"} tacka={t4} year={year} month={month} />
          )}
        </TodayList>
      ) : (
        <NoActivity>Нема догађаја...</NoActivity>
      )}
    </StyledToday>
  );
}

MMActivity.propTypes = {
  t1: PropTypes.number.isRequired,
  t2: PropTypes.number.isRequired,
  t3: PropTypes.number.isRequired,
  t4: PropTypes.number.isRequired,
  year: PropTypes.number.isRequired,
  month: PropTypes.number.isRequired,
};

export default MMActivity;
```

**apps/pogonski-izvestaj/src/features/dashboard/useT1ForMonth.js (1–45)**

```js
import { useQuery } from "@tanstack/react-query";
// import { subDays } from "date-fns";
import { useSearchParams } from "react-router-dom";
import { monthlyReportCommission } from "../../services/monthlyReportCommission";
import { getT1ForMonth } from "../../services/apiMM";

export function useT1ForMonth() {
  const [searchParams] = useSearchParams();
  const commission = monthlyReportCommission(searchParams.get("komisija"));

  let month = Number(searchParams.get("month")) || 0;
  let year = Number(searchParams.get("year")) || 0;

  if (month === 0 || year === 0) {
    const today = new Date();

    if (month === 0) {
      month = today.getMonth() === 0 ? 12 : today.getMonth();
    }

    if (year === 0) {
      year =
        today.getMonth() === 0 ? today.getFullYear() - 1 : today.getFullYear();
    }
  }
  // const queryDate = subDays(new Date(), numDays).toISOString();

  const {
    isLoading,
    data: { data: dogadjaji, count } = { data: [], count: 0 },
  } = useQuery({
    queryFn: () => getT1ForMonth(month, year, commission),
    queryKey: ["monthlyReport", "useT1ForMonth", commission, month, year],
  });

  //   console.log("reservations", reservations);
  // console.log("stays", stays);

  // const confirmedStays = stays?.filter(
  //   (stay) => stay.status === "checked-in" || stay.status === "checked-out"
  // );
  // console.log("confirmedStays", confirmedStays);

  return { isLoading, dogadjaji, year, month, count };
}
```

**apps/pogonski-izvestaj/src/features/dashboard/useT2ForMonth.js (1–40)**

```js
import { useQuery } from "@tanstack/react-query";
import { useSearchParams } from "react-router-dom";
import { monthlyReportCommission } from "../../services/monthlyReportCommission";
import { getT2ForMonthForPagination } from "../../services/apiMM";

export function useT2ForMonth() {
  const [searchParams] = useSearchParams();
  const commission = monthlyReportCommission(searchParams.get("komisija"));

  let month = Number(searchParams.get("month")) || 0;
  let year = Number(searchParams.get("year")) || 0;

  if (month === 0 || year === 0) {
    const today = new Date();

    if (month === 0) {
      month = today.getMonth() === 0 ? 12 : today.getMonth();
    }

    if (year === 0) {
      year =
        today.getMonth() === 0 ? today.getFullYear() - 1 : today.getFullYear();
    }
  }

  // PAGINATION
  const page = !searchParams.get("page") ? 1 : Number(searchParams.get("page"));

  // const queryDate = subDays(new Date(), numDays).toISOString();

  const {
    isLoading,
    data: { data: dogadjaji2, count } = { data: [], count: 0 },
  } = useQuery({
    queryFn: () => getT2ForMonthForPagination(month, year, page, undefined, commission),
    queryKey: ["monthlyReport", "useT2ForMonth", commission, month, year, page],
  });

  return { isLoading, dogadjaji2, year, month, count };
}
```

**apps/pogonski-izvestaj/src/features/dashboard/useT3ForMonth.js (1–40)**

```js
import { useQuery } from "@tanstack/react-query";
import { useSearchParams } from "react-router-dom";
import { monthlyReportCommission } from "../../services/monthlyReportCommission";
import { getT3ForMonthForPagination } from "../../services/apiMM";

export function useT3ForMonth() {
  const [searchParams] = useSearchParams();
  const commission = monthlyReportCommission(searchParams.get("komisija"));

  let month = Number(searchParams.get("month")) || 0;
  let year = Number(searchParams.get("year")) || 0;

  if (month === 0 || year === 0) {
    const today = new Date();

    if (month === 0) {
      month = today.getMonth() === 0 ? 12 : today.getMonth();
    }

    if (year === 0) {
      year =
        today.getMonth() === 0 ? today.getFullYear() - 1 : today.getFullYear();
    }
  }

  // PAGINATION
  const page = !searchParams.get("page") ? 1 : Number(searchParams.get("page"));

  // const queryDate = subDays(new Date(), numDays).toISOString();

  const {
    isLoading,
    data: { data: dogadjaji3, count } = { data: [], count: 0 },
  } = useQuery({
    queryFn: () => getT3ForMonthForPagination(month, year, page, undefined, commission),
    queryKey: ["monthlyReport", "useT3ForMonth", commission, month, year, page],
  });

  return { isLoading, dogadjaji3, year, month, count };
}
```

**apps/pogonski-izvestaj/src/features/dashboard/useT4ForMonth.js (1–40)**

```js
import { useQuery } from "@tanstack/react-query";
import { useSearchParams } from "react-router-dom";
import { monthlyReportCommission } from "../../services/monthlyReportCommission";
import { getT4ForMonthForPagination } from "../../services/apiMM";

export function useT4ForMonth() {
  const [searchParams] = useSearchParams();
  const commission = monthlyReportCommission(searchParams.get("komisija"));

  let month = Number(searchParams.get("month")) || 0;
  let year = Number(searchParams.get("year")) || 0;

  if (month === 0 || year === 0) {
    const today = new Date();

    if (month === 0) {
      month = today.getMonth() === 0 ? 12 : today.getMonth();
    }

    if (year === 0) {
      year =
        today.getMonth() === 0 ? today.getFullYear() - 1 : today.getFullYear();
    }
  }

  // PAGINATION
  const page = !searchParams.get("page") ? 1 : Number(searchParams.get("page"));

  // const queryDate = subDays(new Date(), numDays).toISOString();

  const {
    isLoading,
    data: { data: dogadjaji4, count } = { data: [], count: 0 },
  } = useQuery({
    queryFn: () => getT4ForMonthForPagination(month, year, page, commission),
    queryKey: ["monthlyReport", "useT4ForMonth", commission, month, year, page],
  });

  return { isLoading, dogadjaji4, year, month, count };
}
```

**apps/pogonski-izvestaj/src/services/apiMM.js (10–64)**

```js
export async function getT1ForMonth(month, year, commission = "0") {
  //   const token = getAuthToken();

  const { firstDay, lastDay } = getMonthStartEnd(month, year);

  // console.log(firstDay, lastDay);
  try {
    const url = `${API_URL}/mesecni?start_date=${firstDay}&end_date=${lastDay}&tipd=1&fup=all&komisija=${monthlyReportCommission(commission)}`;
    /*const res = await fetch(url, {
      method: "GET",
      headers: {
        "Content-Type": "application/json",
        // Authorization: "Bearer " + token,
      },
      credentials: "include",
    });*/
    const res = await apiFetch(url, {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
          },
        });

    if (!res.ok) {
      throw new Error("Failed getting all reservations after date");
    }

    // Parsirajte JSON odgovor
    const jsonResponse = await res.json();

    // Ako je odgovor prazan objekat {}, vrati prazan niz []
    if (!jsonResponse || Object.keys(jsonResponse).length === 0) {
      return {
        data: [],
        count: 0,
      };
    }

    // Proverite da li postoji polje "prekidik" i "total"
    const dogadjaji = jsonResponse.dogadjaji || []; // Ako nema rezervacija, postavi praznu listu
    const total = jsonResponse.total ? parseInt(jsonResponse.total, 10) : 0;

    // console.log(dogadjaji, total);
    // Vratite rezultat kao objekat
    return {
      data: dogadjaji,
      count: total, // Osiguranje da je broj
    };
  } catch (error) {
    // console.log("catch")
    console.error("Error fetching ispade i kvarove:", error.message);
    throw error;
  }
}

```

**apps/pogonski-izvestaj/src/services/apiMM.js (192–252)**

```js
export async function getT2ForMonthForPagination(month, year, page, filter, commission = "0") {
  if (!filter) {
    filter = "all";
  }

  if (!page) {
    page = 1; // Podrazumevana stranica
  }

  const { firstDay, lastDay } = getMonthStartEnd(month, year);

  // console.log(firstDay, lastDay);
  try {
    const url = `${API_URL}/mesecnip?start_date=${firstDay}&end_date=${lastDay}&tipd=2&page_size=${PAGE_SIZE}&page_id=${page}&fup=${filter}&komisija=${monthlyReportCommission(commission)}`;
    // console.log(url);
    /*const res = await fetch(url, {
      method: "GET",
      headers: {
        "Content-Type": "application/json",
        // Authorization: "Bearer " + token,
      },
      credentials: "include",
    });*/
    const res = await apiFetch(url, {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
          },
        });

    if (!res.ok) {
      throw new Error("Failed getting all reservations after date");
    }

    // Parsirajte JSON odgovor
    const jsonResponse = await res.json();

    // Ako je odgovor prazan objekat {}, vrati prazan niz []
    if (!jsonResponse || Object.keys(jsonResponse).length === 0) {
      return {
        data: [],
        count: 0,
      };
    }

    // Proverite da li postoji polje "prekidik" i "total"
    const dogadjaji = jsonResponse.dogadjaji || []; // Ako nema rezervacija, postavi praznu listu
    const total = jsonResponse.total ? parseInt(jsonResponse.total, 10) : 0;

    // Vratite rezultat kao objekat
    return {
      data: dogadjaji,
      count: total, // Osiguranje da je broj
    };
  } catch (error) {
    // console.log("catch")
    console.error("Error fetching ispade i kvarove:", error.message);
    throw error;
  }
}

```

**apps/pogonski-izvestaj/src/services/apiMM.js (316–376)**

```js
export async function getT3ForMonthForPagination(month, year, page, filter, commission = "0") {
  if (!filter) {
    filter = "all";
  }

  if (!page) {
    page = 1; // Podrazumevana stranica
  }

  const { firstDay, lastDay } = getMonthStartEnd(month, year);

  // console.log(firstDay, lastDay);
  try {
    const url = `${API_URL}/mesecnip?start_date=${firstDay}&end_date=${lastDay}&tipd=3&page_size=${PAGE_SIZE}&page_id=${page}&fup=${filter}&komisija=${monthlyReportCommission(commission)}`;
    // console.log(url);
    /*const res = await fetch(url, {
      method: "GET",
      headers: {
        "Content-Type": "application/json",
        // Authorization: "Bearer " + token,
      },
      credentials: "include",
    });*/
    const res = await apiFetch(url, {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
          },
        });

    if (!res.ok) {
      throw new Error("Failed getting all reservations after date");
    }

    // Parsirajte JSON odgovor
    const jsonResponse = await res.json();

    // Ako je odgovor prazan objekat {}, vrati prazan niz []
    if (!jsonResponse || Object.keys(jsonResponse).length === 0) {
      return {
        data: [],
        count: 0,
      };
    }

    // Proverite da li postoji polje "prekidik" i "total"
    const dogadjaji = jsonResponse.dogadjaji || []; // Ako nema rezervacija, postavi praznu listu
    const total = jsonResponse.total ? parseInt(jsonResponse.total, 10) : 0;

    // Vratite rezultat kao objekat
    return {
      data: dogadjaji,
      count: total, // Osiguranje da je broj
    };
  } catch (error) {
    // console.log("catch")
    console.error("Error fetching ispade i kvarove:", error.message);
    throw error;
  }
}

```

**apps/pogonski-izvestaj/src/services/apiMM.js (440–495)**

```js
export async function getT4ForMonthForPagination(month, year, page, commission = "0") {
  if (!page) {
    page = 1; // Podrazumevana stranica
  }

  const { firstDay, lastDay } = getMonthStartEnd(month, year);

  // console.log(firstDay, lastDay);
  try {
    const url = `${API_URL}/mesecnit4p?start_date=${firstDay}&end_date=${lastDay}&tipd=3&page_size=${PAGE_SIZE}&page_id=${page}&komisija=${monthlyReportCommission(commission)}`;
    /*const res = await fetch(url, {
      method: "GET",
      headers: {
        "Content-Type": "application/json",
        // Authorization: "Bearer " + token,
      },
      credentials: "include",
    });*/
    const res = await apiFetch(url, {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
          },
        });

    if (!res.ok) {
      throw new Error("Failed getting all duze ispade/kvarove");
    }

    // Parsirajte JSON odgovor
    const jsonResponse = await res.json();

    // Ako je odgovor prazan objekat {}, vrati prazan niz []
    if (!jsonResponse || Object.keys(jsonResponse).length === 0) {
      return {
        data: [],
        count: 0,
      };
    }

    // Proverite da li postoji polje "prekidik" i "total"
    const dogadjaji = jsonResponse.dogadjaji || []; // Ako nema rezervacija, postavi praznu listu
    const total = jsonResponse.total ? parseInt(jsonResponse.total, 10) : 0;

    // Vratite rezultat kao objekat
    return {
      data: dogadjaji,
      count: total, // Osiguranje da je broj
    };
  } catch (error) {
    // console.log("catch")
    console.error("Error fetching duze ispade/kvarove:", error.message);
    throw error;
  }
}

```

## 4. Priprema podataka za grafikone

Grafikoni koriste T1 niz iz DashboardLayout. Po danima se broje redovi, a po vrsti se grupišu prema fiksnim VRPD šiframa.

**apps/pogonski-izvestaj/src/features/dashboard/IspadiPoDanimaChart.jsx (27–108)**

```jsx
function IspadiPoDanimaChart({ dogadjaji, year, month }) {
  const { isDarkMode } = useDarkMode();

  const allDates = eachDayOfInterval({
    start: new Date(year, month - 1, 1),
    end: new Date(year, month, 0),
  });
  // console.log(allDates);

  const data = allDates.map((date) => {
    return {
      label: format(date, "dd.MM"),
      brDog: dogadjaji.filter((dogadjaj) =>
        isSameDay(date, parse(dogadjaj.datizv, "dd.MM.yyyy", new Date()))
      ).length, // Umesto reduce()
      // .filter((dogadjaji) => isSameDay(date, new Date(dogadjaji.datizv)))
      // .reduce((acc, _) => acc + 1, 0),
    };
  });

  const colors = isDarkMode
    ? {
        brDog: { stroke: "#4f46e5", fill: "#4f46e5" },
        text: "#e5e7eb",
        background: "#18212f",
      }
    : {
        brDog: { stroke: "#4f46e5", fill: "#c7d2fe" },
        text: "#374151",
        background: "#fff",
      };

  return (
    <StyledSalesChart>
      <Heading as="h2">
        Испади/Кварови у периоду {format(allDates.at(0), "dd.MM.yyyy")} &mdash;{" "}
        {format(allDates.at(-1), "dd.MM.yyyy")}{" "}
      </Heading>

      <ResponsiveContainer height={300} width="100%">
        <AreaChart data={data}>
          <XAxis
            dataKey="label"
            tick={{ fill: colors.text }}
            tickLine={{ stroke: colors.text }}
          />
          <YAxis
            tick={{ fill: colors.text }}
            tickLine={{ stroke: colors.text }}
          />
          {/* <YAxis
            unit="$"
            tick={{ fill: colors.text }}
            tickLine={{ stroke: colors.text }}
          /> */}
          <CartesianGrid strokeDasharray="4" />
          <Tooltip contentStyle={{ backgroundColor: colors.background }} />
          <Area
            dataKey="brDog"
            type="monotone"
            stroke={colors.brDog.stroke}
            fill={colors.brDog.fill}
            strokeWidth={2}
            name="Број испада/кварова"
          />
        </AreaChart>
      </ResponsiveContainer>
    </StyledSalesChart>
  );
}

IspadiPoDanimaChart.propTypes = {
  dogadjaji: PropTypes.arrayOf(
    PropTypes.shape({
      datizv: PropTypes.string.isRequired,
    })
  ).isRequired,
  year: PropTypes.number.isRequired,
  month: PropTypes.number.isRequired,
};

export default IspadiPoDanimaChart;
```

**apps/pogonski-izvestaj/src/features/dashboard/IspadiPoVrstiDogChart.jsx (71–282)**

```jsx
const startDataLight = [
  {
    duration: "APU Uspešno",
    value: 0,
    color: "#84cc16",
  },
  {
    duration: "Prol. kvar",
    value: 0,
    color: "#f97316",
  },
  {
    duration: "Uzas .kvar",
    value: 0,
    color: "#eab308",
  },
  {
    duration: "Ispad",
    value: 0,
    color: "#ef4444",
  },
  {
    duration: "Isp. pod  rukom",
    value: 0,
    color: "#22c55e",
  },
  {
    duration: "APU Neuspešno",
    value: 0,
    color: "#14b8a6",
  },
  {
    duration: "Smetnja",
    value: 0,
    color: "#0ea5e9",
  },
  {
    duration: "Potencijalni kvar",
    value: 0,
    color: "#06b6d4",
  },
  {
    duration: "Konzum u mraku",
    value: 0,
    color: "#3b82f6",
  },
  {
    duration: "Traj. kvar",
    value: 0,
    color: "#a855f7",
  },
  {
    duration: "Ostalo",
    value: 0,
    color: "#06b6d4",
  },
  {
    duration: "Prekid isporuke",
    value: 0,
    color: "#facc15",
  },
];

const startDataDark = [
  {
    duration: "APU Uspešno",
    value: 0,
    color: "#4d7c0f",
  },
  {
    duration: "Prol. kvar",
    value: 0,
    color: "#c2410c",
  },
  {
    duration: "Uzas .kvar",
    value: 0,
    color: "#a16207",
  },
  {
    duration: "Ispad",
    value: 0,
    color: "#b91c1c",
  },
  {
    duration: "Isp. pod  rukom",
    value: 0,
    color: "#15803d",
  },
  {
    duration: "APU Neuspešno",
    value: 0,
    color: "#0f766e",
  },
  {
    duration: "Smetnja",
    value: 0,
    color: "#0369a1",
  },
  {
    duration: "Potencijalni kvar",
    value: 0,
    color: "#0e7490",
  },
  {
    duration: "Konzum u mraku",
    value: 0,
    color: "#1d4ed8",
  },
  {
    duration: "Traj. kvar",
    value: 0,
    color: "#7e22ce",
  },
  {
    duration: "Ostalo",
    value: 0,
    color: "#0e7490",
  },
  {
    duration: "Prekid isporuke",
    value: 0,
    color: "#ca8a04",
  },
];

function prepareData(startData, dogadjaji) {
  // A bit ugly code, but sometimes this is what it takes when working with real data 😅

  function incArrayValue(arr, field) {
    return arr.map((obj) =>
      obj.duration === field ? { ...obj, value: obj.value + 1 } : obj
    );
  }

  const data = dogadjaji
    .reduce((arr, cur) => {
      const num = cur.vrpd;
      if (num === "1") return incArrayValue(arr, "APU Uspešno");
      if (num === "3") return incArrayValue(arr, "Prol. kvar");
      if (num === "4") return incArrayValue(arr, "Uzas .kvar");
      if (num === "47") return incArrayValue(arr, "Ispad");
      if (num === "48") return incArrayValue(arr, "Isp. pod  rukom");
      if (num === "49") return incArrayValue(arr, "APU Neuspešno");
      if (num === "50") return incArrayValue(arr, "Smetnja");
      if (num === "79") return incArrayValue(arr, "Potencijalni kvar");
      if (num === "84") return incArrayValue(arr, "Konzum u mraku");
      if (num === "10") return incArrayValue(arr, "Traj. kvar");
      if (num === "9") return incArrayValue(arr, "Ostalo");
      if (num === "87") return incArrayValue(arr, "Prekid isporuke");
      return arr;
    }, startData)
    .filter((obj) => obj.value > 0);

  return data;
}

function IspadiPoVrstiDogChart({ dogadjaji }) {
  const { isDarkMode } = useDarkMode();
  const startData = isDarkMode ? startDataDark : startDataLight;
  const data = prepareData(startData, dogadjaji);

  // console.log("Dogadjaji: ", dogadjaji);
  // console.log("Data:", data);

  return (
    <ChartBox>
      <Heading as="h2">Испади/кварови по врсти догађаја</Heading>
      <ChartContent>
        <ResponsiveContainer width="100%" height={240}>
          <PieChart>
            <Pie
              data={data}
              nameKey="duration"
              dataKey="value"
              innerRadius={70}
              outerRadius={100}
              cx="50%"
              cy="50%"
              paddingAngle={3}
            >
              {data.map((entry) => (
                <Cell
                  fill={entry.color}
                  stroke={entry.color}
                  key={entry.duration}
                />
              ))}
            </Pie>
            <Tooltip />
          </PieChart>
        </ResponsiveContainer>
        <LegendList aria-label="Легенда дијаграма">
          {data.map((entry) => (
            <LegendItem key={entry.duration} $color={entry.color}>
              <span>{entry.duration}</span>
            </LegendItem>
          ))}
        </LegendList>
      </ChartContent>
    </ChartBox>
  );
}

IspadiPoVrstiDogChart.propTypes = {
  dogadjaji: PropTypes.arrayOf(
    PropTypes.shape({
      datizv: PropTypes.string.isRequired,
    })
  ).isRequired,
};
export default IspadiPoVrstiDogChart;
```

## 5. PDF redni broj i trajanje

rowIdx počinje sa 1 za svaku tačku i uvećava se za svaku fizičku stavku. Isto važi za događaj koji prelazi na više strana. formatTrajanje obrađuje prvo trajanje; drawCorrectedDuration ispisuje komisijsku korekciju u drugom nivou ćelije.

**pdf/PiMMReport.go (68–71)**

```go
func (l TableLayoutT1) DrawRow(pdf *gofpdf.Fpdf, r models.DetailRow, idx int) {
    tableRow(pdf, r, idx)
}

```

**pdf/PiMMReport.go (104–143)**

```go
func (l TableLayoutT2) DrawRow(pdf *gofpdf.Fpdf, r models.DetailRow, idx int) {
    pdf.SetFont("DejaVu", "", 7)

    objekat := fitText(pdf, r.Objekat, 70)
    vrsta := fitText(pdf, r.VrstaDogadjaja, 30)
    polje := fitText(pdf, r.Polje+" "+r.ImePolja, 70)
    razlog := fitText(pdf, r.Razlog, 54)

    // RED 1
    pdf.CellFormat(6, tableCellHeight, fmt.Sprint(idx), "", 0, "C", false, 0, "")
    pdf.CellFormat(24, tableCellHeight, r.Vrepoc, "", 0, "", false, 0, "")
    pdf.CellFormat(14, tableCellHeight, r.Traj, "", 0, "C", false, 0, "")
    pdf.CellFormat(70, tableCellHeight, objekat, "", 0, "", false, 0, "")
    pdf.CellFormat(30, tableCellHeight, vrsta, "", 0, "", false, 0, "")
    pdf.CellFormat(54, tableCellHeight, razlog, "", 1, "", false, 0, "")

    // RED 2
    pdf.CellFormat(6, tableCellHeight, "", "", 0, "", false, 0, "")
    pdf.CellFormat(24, tableCellHeight, r.Vrezav, "", 0, "", false, 0, "")
    drawCorrectedDuration(pdf, r)
    pdf.CellFormat(70, tableCellHeight, polje, "", 0, "", false, 0, "")
    pdf.CellFormat(30, tableCellHeight, "", "", 0, "", false, 0, "")
    pdf.CellFormat(54, tableCellHeight, "", "", 1, "", false, 0, "")

    resetX(pdf)
}

/*********** Factory: bira layout po Tipd-u  ***********/
func getTableLayout(tipd string) TableLayout {
    switch tipd {
    case "1":
        return TableLayoutT1{TrajLabel: "hh:mm"}
    case "3":
        return TableLayoutT1{TrajLabel: "dddd:hh"}
    case "2":
        return TableLayoutT2{}
    default:
        return TableLayoutT1{TrajLabel: "hh:mm"}
    }
}
```

**pdf/PiMMReport.go (206–278)**

```go
func (r TipdRendererTable) Render(pdf *gofpdf.Fpdf, tipd models.TipdGroup) {
    tableHeaderPrintedOnPage := false
    currentPage := pdf.PageNo()
    rowIdx := 1

    for _, day := range tipd.Days {
        for _, event := range day.Events {
            pdf.SetFont("DejaVu", "", 7)

            if pdf.PageNo() != currentPage {
                tableHeaderPrintedOnPage = false
                currentPage = pdf.PageNo()
            }

            eventHeight := measureTableEventHeight(pdf, r.Layout, event)
            requiredHeight := eventHeight
            if !tableHeaderPrintedOnPage {
                requiredHeight += tableHeaderHeight
            }

            if !hasVerticalSpace(pdf, requiredHeight) {
                if eventHeight <= freshTablePageEventCapacity(pdf) {
                    startTipdTablePage(pdf, r.Layout, tipd)
                    tableHeaderPrintedOnPage = true
                    currentPage = pdf.PageNo()
                } else {
                    if tableHeaderPrintedOnPage ||
                        !hasVerticalSpace(pdf, tableHeaderHeight+r.Layout.RowHeight()) {
                        startTipdTablePage(pdf, r.Layout, tipd)
                    } else {
                        r.Layout.DrawHeader(pdf)
                        pdf.SetFont("DejaVu", "", 7)
                    }
                    tableHeaderPrintedOnPage = true
                    currentPage = pdf.PageNo()

                    renderOversizedTableEvent(pdf, r.Layout, tipd, event, &rowIdx)
                    currentPage = pdf.PageNo()
                    continue
                }
            }

            if !tableHeaderPrintedOnPage {
                r.Layout.DrawHeader(pdf)
                tableHeaderPrintedOnPage = true
            }

            for _, row := range event.Rows {
                row.Traj = formatTrajanje(row.Traj, tipd.Tipd)
                r.Layout.DrawRow(pdf, row, rowIdx)
                rowIdx++
            }

            drawTableEventText(pdf, r.Layout, event.Tekst)
        }
    }
}

/*********** Factory: bira render po tackama ***********/
func getTipdRenderer(tipd string) TipdRenderer {
    switch tipd {
    case "4":
        return TipdRendererT4{}
    case "1", "2", "3":
        return TipdRendererTable{
            Layout: getTableLayout(tipd),
        }
    default:
        return TipdRendererTable{
            Layout: getTableLayout(tipd),
        }
    }
}
```

**pdf/PiMMReport.go (438–473)**

```go
func renderOversizedTableEvent(
    pdf *gofpdf.Fpdf,
    layout TableLayout,
    tipd models.TipdGroup,
    event models.EventGroup,
    rowIdx *int,
) {
    for _, row := range event.Rows {
        if !hasVerticalSpace(pdf, layout.RowHeight()) {
            startTipdTablePage(pdf, layout, tipd)
        }

        row.Traj = formatTrajanje(row.Traj, tipd.Tipd)
        layout.DrawRow(pdf, row, *rowIdx)
        (*rowIdx)++
    }

    pdf.Ln(eventTextTopGap)
    lines := splitText(pdf, event.Tekst, layout.TableWidth())
    for _, line := range lines {
        if !hasVerticalSpace(pdf, eventTextLineHeight) {
            startTipdTablePage(pdf, layout, tipd)
        }
        pdf.CellFormat(
            0, eventTextLineHeight, strings.TrimRight(line, "\r"),
            "", 1, "", false, 0, "",
        )
    }

    if event.Tekst != "" {
        drawTableBottom(pdf, layout.TableWidth())
        if hasVerticalSpace(pdf, eventTextBottomGap) {
            pdf.Ln(eventTextBottomGap)
        }
    }
}
```

**pdf/PiMMReport.go (555–587)**

```go
func tableRow(pdf *gofpdf.Fpdf, r models.DetailRow, idx int) {
    pdf.SetFont("DejaVu", "", 7)
    // pdf.SetTextColor(0, 0, 180)

    objekat := fitText(pdf, r.Objekat, 62)
    vrsta := fitText(pdf, r.VrstaDogadjaja, 30)
    uzrok := fitText(pdf, r.Uzrok, 52)
    vremUsl := fitText(pdf, r.VremUsl, 52)
    polje := fitText(pdf, r.Polje+" "+r.ImePolja, 62)

    // RED 1
    pdf.CellFormat(6, tableCellHeight, fmt.Sprint(idx), "", 0, "C", false, 0, "")
    pdf.CellFormat(24, tableCellHeight, r.Vrepoc, "", 0, "", false, 0, "")
    pdf.CellFormat(14, tableCellHeight, r.Traj, "", 0, "C", false, 0, "")
    pdf.CellFormat(60, tableCellHeight, objekat, "", 0, "", false, 0, "")
    pdf.CellFormat(12, tableCellHeight, r.Snaga, "", 0, "C", false, 0, "")
    pdf.CellFormat(30, tableCellHeight, vrsta, "", 0, "", false, 0, "")
    pdf.CellFormat(52, tableCellHeight, uzrok, "", 1, "", false, 0, "")

    // RED 2
    pdf.CellFormat(6, tableCellHeight, "", "", 0, "", false, 0, "")
    pdf.CellFormat(24, tableCellHeight, r.Vrezav, "", 0, "", false, 0, "")
    drawCorrectedDuration(pdf, r)
    pdf.CellFormat(60, tableCellHeight, polje, "", 0, "", false, 0, "")
    pdf.CellFormat(12, tableCellHeight, "", "", 0, "", false, 0, "")
    pdf.CellFormat(30, tableCellHeight, "", "", 0, "", false, 0, "")
    pdf.CellFormat(52, tableCellHeight, vremUsl, "", 1, "", false, 0, "")

    // pdf.SetTextColor(0, 0, 0)

    resetX(pdf)

}
```

**pdf/PiMMReport.go (624–637)**

```go
func drawCorrectedDuration(pdf *gofpdf.Fpdf, row models.DetailRow) {
    label := ""
    if row.TrajCorrection != "" {
        label = row.TrajCommission + ": " + row.TrajCorrection
    }
    // Preserve row geometry and the full correction, including 00:00.
    size := 7.0
    for pdf.GetStringWidth(label) > 12 && size > 4 {
        size -= 0.25
        pdf.SetFontSize(size)
    }
    pdf.CellFormat(14, tableCellHeight, label, "", 0, "C", false, 0, "")
    pdf.SetFontSize(7)
}
```

**pdf/pdf_halper.go (29–58)**

```go
func formatTrajanje(traj string, tipd string) string {
    parts := strings.Split(traj, ":")

    switch tipd {

    case "1":
        // dd:hh:mm → hh:mm
        if len(parts) == 3 {
            return parts[1] + ":" + parts[2]
        }
        return traj

    case "3":
        // dd:hh:mm → dddd:mm
        if len(parts) == 3 {
            return parts[0] + ":" + parts[2]
        }
        return traj

    case "2":
        // dd:hh:mm → hh:mm
        if len(parts) == 3 {
            return parts[1] + ":" + parts[2]
        }
        return traj

    default:
        return traj
    }
}
```
