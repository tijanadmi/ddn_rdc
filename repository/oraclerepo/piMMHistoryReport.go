package oraclerepo

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/tijanadmi/ddn_rdc/internal/historytiming"
	"github.com/tijanadmi/ddn_rdc/models"
	"github.com/tijanadmi/ddn_rdc/repository"
)

const reportSelected = `
 AND ((p.kom=0 AND (r.KOM1='1' OR r.KOM2='1' OR r.KOM3='1' OR r.KOM4='1'
                  OR r.KOM5='1' OR r.KOM6='1' OR r.KOM7='1' OR r.KOM8='1'))
 OR DECODE(p.kom,1,r.KOM1,2,r.KOM2,3,r.KOM3,4,r.KOM4,5,r.KOM5,6,r.KOM6,7,r.KOM7,8,r.KOM8)='1')`

// The filter selects events. Project every current flag separately, including
// commissions other than the filter and events without WEB history.
const reportCommissions = `
 MAX(CASE WHEN v.KOM1='1' THEN '1' END) || MAX(CASE WHEN v.KOM2='1' THEN '2' END) ||
 MAX(CASE WHEN v.KOM3='1' THEN '3' END) || MAX(CASE WHEN v.KOM4='1' THEN '4' END) ||
 MAX(CASE WHEN v.KOM5='1' THEN '5' END) || MAX(CASE WHEN v.KOM6='1' THEN '6' END) ||
 MAX(CASE WHEN v.KOM7='1' THEN '7' END) || MAX(CASE WHEN v.KOM8='1' THEN '8' END)`

// The daily report fixes membership before monthly preparation. Only current,
// individually visible items can contribute history, including to the counts.
const reportSource = `WITH p AS (
 SELECT TO_DATE(:1,'YYYY-MM-DD') d1, TO_DATE(:2,'YYYY-MM-DD') d2, :3 kom, :4 point_filter FROM dual
), items AS (
 SELECT DISTINCT v.DATIZV,v.ID_S_TIPD tipd,v.ID1,v.ID_PI_DD item_id,v.ID2,
        v.KOM1,v.KOM2,v.KOM3,v.KOM4,v.KOM5,v.KOM6,v.KOM7,v.KOM8,
        v.OB_SIF_NAZ obj,v.VREPOC,v.VREZAV
 FROM PGI.PI_MM_PRIP_V v CROSS JOIN p
 WHERE v.DATIZV>=p.d1 AND v.DATIZV<p.d2 AND v.ID_S_TIPD IN (1,2,3)
 AND p.point_filter IN (0,v.ID_S_TIPD)
 AND (v.ID_S_TIPD<>3 OR v.VREZAV IS NOT NULL OR v.DATIZV>=p.d2-1)
 AND EXISTS (SELECT 1 FROM PGI.PI_MM_V r WHERE r.DATIZV=v.DATIZV
 AND r.TIPD=TO_CHAR(v.ID_S_TIPD,'FM9') AND r.ID1=v.ID1` + reportSelected + `)
), eligible AS (
 SELECT v.datizv,v.tipd,v.id1,NULL mrc,` + reportCommissions + ` selected_codes
 FROM items v GROUP BY v.datizv,v.tipd,v.id1
 UNION ALL
 SELECT v.DATIZV,v.ID_S_TIPD,v.ID1,MAX(v.MRC),` + reportCommissions + `
 FROM PGI.PI_T4_MM_PRIP_V v CROSS JOIN p
 WHERE v.DATIZV>=p.d1 AND v.DATIZV<p.d2 AND v.ID_S_TIPD=4 AND p.point_filter IN (0,4)
 AND EXISTS (SELECT 1 FROM PGI.PI_T4_MM_V r WHERE r.DATIZV=v.DATIZV
 AND r.ID_S_TIPD=v.ID_S_TIPD AND r.ID1=v.ID1` + reportSelected + `)
 GROUP BY v.DATIZV,v.ID_S_TIPD,v.ID1
)`
const reportGroupMatch = `h.DATIZV=e.datizv AND h.ID_S_TIPD=e.tipd AND h.ID1=e.id1 AND h.IZVOR='WEB'`
const reportItemMatch = `h.ID_PI_DD=i.item_id AND h.IZVOR='WEB'`
const reportKeyMatch = `i.datizv=e.datizv AND i.tipd=e.tipd AND i.id1=e.id1`

func reportArgs(f models.MonthlyHistoryFilter) []any {
	start := time.Date(f.Year, time.Month(f.Month), 1, 0, 0, 0, 0, time.UTC)
	return []any{start.Format(time.DateOnly), start.AddDate(0, 1, 0).Format(time.DateOnly), f.Commission, f.Tipd}
}

func reportInline(column string) string {
	return `DBMS_LOB.GETLENGTH(` + column + `), CASE WHEN DBMS_LOB.GETLENGTH(` + column + `)<=256 THEN DBMS_LOB.SUBSTR(` + column + `,256,1) END`
}

// Only visible page rows join the report views. Stream kinds -1 (T4) and
// 0 (physical item) carry current data, kind 1 carries a single WEB change.
func reportPageSQL(boundary string) string {
	summary := `h.ID hist_id,h.ID_OPERACIJE op_id,SYS_EXTRACT_UTC(h.DATIZM) stamp,h.ID_USER,h.ID_S_KOM,h.NAZIV_POLJA,` +
		reportInline("h.STARA_VREDNOST") + "," + reportInline("h.NOVA_VREDNOST")
	return reportSource + `, totals AS (
 SELECT COUNT(*) n, COUNT(CASE WHEN
 EXISTS (SELECT 1 FROM PGI.PI_DDD_HIST h WHERE ` + reportGroupMatch + `)
 OR EXISTS (SELECT 1 FROM items i JOIN PGI.PI_DD_HIST h ON ` + reportItemMatch + ` WHERE ` + reportKeyMatch + `)
 THEN 1 END) n_hist FROM eligible e
), ranked AS (
 SELECT e.*,ROW_NUMBER() OVER(ORDER BY e.datizv,e.tipd,e.id1) rn FROM eligible e ` + boundary + `
), page_events AS (
 SELECT * FROM ranked WHERE rn<=20
), page_items AS (
 SELECT e.rn,i.* FROM page_events e JOIN items i ON ` + reportKeyMatch + `
), changes(rn,item_id,hist_id,op_id,stamp,id_user,id_s_kom,field_name,old_len,old_val,new_len,new_val) AS (
 SELECT e.rn,NULL,` + summary + ` FROM page_events e JOIN PGI.PI_DDD_HIST h ON ` + reportGroupMatch + `
 UNION ALL
 SELECT i.rn,i.item_id,` + summary + ` FROM page_items i JOIN PGI.PI_DD_HIST h ON ` + reportItemMatch + `
), type_names AS (
 SELECT ID_S_TIPD tipd,TO_CHAR(ID,'TM9') code,MAX(NAZIV) naziv FROM PGI.S_VRPD GROUP BY ID_S_TIPD,ID HAVING COUNT(*)=1
), stream_rows AS (
 SELECT rn,item_id,0 kind,NULL hist_id,NULL op_id,NULL stamp,NULL id_user,NULL id_s_kom,
 NULL field_name,NULL old_len,NULL old_val,NULL new_len,NULL new_val FROM page_items
 UNION ALL
 SELECT rn,item_id,1,hist_id,op_id,MAX(stamp) OVER(PARTITION BY rn,op_id),id_user,id_s_kom,
 field_name,old_len,old_val,new_len,new_val FROM changes
 UNION ALL
 SELECT rn,NULL,-1,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL FROM page_events WHERE tipd=4
)
SELECT t.n,t.n_hist,e.rn,TO_CHAR(e.datizv,'YYYY-MM-DD"T"HH24:MI:SS'),e.tipd,TO_CHAR(e.id1,'TM9'),e.mrc,
 a.kind,TO_CHAR(a.item_id,'TM9'),i.obj,TO_CHAR(i.VREPOC,'HH24:MI'),TO_CHAR(i.VREZAV,'HH24:MI'),
 r.NAZVRPD,TO_CHAR(r.ID_S_VRPD_ZAM,'TM9'),r.NAZVRPD_ZAM,TO_CHAR(r.ID_S_VRPD_VNO,'TM9'),r.NAZVRPD_VNO,
 TO_CHAR(r.ID_S_VRPD_DV,'TM9'),r.NAZVRPD_DV,
 TO_CHAR(a.hist_id,'TM9'),a.op_id,TO_CHAR(a.stamp,` + preparationHistoryTimeSQL + `),
 TRIM(u.FULL_NAME),s.SIFRA,s.NAZIV,a.field_name,
 a.old_len,a.old_val,a.new_len,a.new_val,vo.naziv,vn.naziv,e.selected_codes,TO_CHAR(i.ID2,'TM9'),
 r.VREPOC_EXCEL,r.VREZAV_EXCEL,r.TRAJ_EXCEL,r.TRAJ_RAW,r.TRAJ_VNO,r.TRAJ_DV,
 r.OB_SIF,r.NAZOB,r.POLJE_TRAFO,TO_CHAR(r.VRPD),r.VREM_USL,
 CASE WHEN a.kind=0 THEN r.GRUZR1||'/'||r.UZROK1 END,
 CASE WHEN a.kind=0 THEN r.GRRAZ||'/'||r.RAZLOG END,
 r.TEKST_EXCEL,t4.TEKST,TO_CHAR(r.ID_PI_DD,'TM9'),TO_CHAR(t4.ID1,'TM9')
FROM totals t LEFT JOIN ranked e ON e.rn<=21
LEFT JOIN stream_rows a ON a.rn=e.rn
LEFT JOIN page_items i ON a.kind=0 AND i.rn=a.rn AND i.item_id=a.item_id
LEFT JOIN PGI.PI_MM_V r ON r.ID_PI_DD=i.item_id AND r.DATIZV=i.datizv
 AND r.TIPD=TO_CHAR(i.tipd,'FM9') AND r.ID1=i.id1
LEFT JOIN PGI.PI_T4_MM_V t4 ON a.kind=-1 AND t4.DATIZV=e.datizv
 AND t4.ID_S_TIPD=e.tipd AND t4.ID1=e.id1
LEFT JOIN TED.TIS_USERS u ON u.ID=a.id_user
LEFT JOIN PGI.S_KOM s ON s.ID=a.id_s_kom
LEFT JOIN type_names vo ON vo.tipd=e.tipd AND vo.code=a.old_val AND a.field_name IN ('ID_S_VRPD_ZAM','ID_S_VRPD_DV','ID_S_VRPD_VNO')
LEFT JOIN type_names vn ON vn.tipd=e.tipd AND vn.code=a.new_val AND a.field_name IN ('ID_S_VRPD_ZAM','ID_S_VRPD_DV','ID_S_VRPD_VNO')
ORDER BY e.rn,a.kind,i.ID2,i.VREPOC,a.stamp DESC,NLSSORT(a.op_id,'NLS_SORT=BINARY') DESC,a.item_id NULLS FIRST,a.hist_id`
}

func (m *OracleDBRepo) ListMonthlyHistoryReport(ctx context.Context, f models.MonthlyHistoryFilter, after *models.MonthlyHistoryKey) (models.MonthlyHistoryPage, error) {
	var empty models.MonthlyHistoryPage
	if !f.Valid() || after != nil && !f.Contains(*after) {
		return empty, repository.ErrInvalidPreparationHistory
	}
	args := reportArgs(f)
	boundary := ""
	if after != nil {
		boundary = `CROSS JOIN (SELECT TO_DATE(:5,'YYYY-MM-DD"T"HH24:MI:SS') d,:6 pt,TO_NUMBER(:7) k FROM dual) b
 WHERE e.datizv>b.d OR (e.datizv=b.d AND (e.tipd>b.pt OR (e.tipd=b.pt AND e.id1>b.k)))`
		args = append(args, after.Datizv, after.Tipd, after.ID1)
	}
	trace := historytiming.From(ctx)
	query := reportPageSQL(boundary)
	trace.Mark("build_sql")
	rows, err := m.DB.QueryContext(ctx, query, args...)
	trace.Mark("query")
	if err != nil {
		return empty, err
	}
	defer rows.Close()
	page, err := scanReport(rows, f, trace)
	trace.Mark("fetch_group")
	return page, err
}

func reportValue(v *models.MonthlyHistoryValue) error {
	state := "content"
	switch {
	case v.Length == nil:
		state = "null"
	case *v.Length == 0:
		state = "empty"
	case *v.Length < 0:
		return repository.ErrInvalidPreparationHistoryData
	case *v.Length > 256:
		if v.Value != nil {
			return repository.ErrInvalidPreparationHistoryData
		}
		v.State = state
		return nil
	}
	decoded, err := decodeHistoryLOB(v.Value, state)
	if err != nil {
		return err
	}
	v.Loaded = true
	v.State, v.Value = decoded.State, decoded.Value
	return nil
}

func scanReport(rows *sql.Rows, f models.MonthlyHistoryFilter, trace *historytiming.Trace) (models.MonthlyHistoryPage, error) {
	var empty models.MonthlyHistoryPage
	bad := repository.ErrInvalidPreparationHistoryData
	page := models.MonthlyHistoryPage{Events: []models.MonthlyHistoryEvent{}}
	seen := false
	var t4Seen bool
	var itemIDs map[string]bool
	for rows.Next() {
		if !seen {
			trace.Mark("first_next")
		}
		seen = true
		var rank, point, kind *int
		var selected sql.NullString
		var date, id, mrc, base, column *string
		var item models.MonthlyHistoryItem
		var physical models.PiMM
		var code, description, t4Text, rowID, t4ID *string
		row := &item.Row
		var op models.MonthlyHistoryOperation
		var c models.MonthlyHistoryChange
		var hid, oid, stamp *string
		if err := rows.Scan(&page.Total, &page.WithHistory, &rank, &date, &point, &id, &mrc,
			&kind, &c.ItemID, &item.Object, &item.Start, &item.End, &base,
			&physical.IDSVrpdZAM, &physical.NazvrpdZAM, &physical.IDSVrpdVNO, &physical.NazvrpdVNO, &physical.IDSVrpdDV, &physical.NazvrpdDV,
			&hid, &oid, &stamp, &op.User, &op.Commission.Code, &op.Commission.Name, &column,
			&c.Before.Length, &c.Before.Value, &c.After.Length, &c.After.Value, &c.Before.Name, &c.After.Name, &selected, &item.ID2,
			&row.Start, &row.End, &row.Duration, &physical.TrajRaw, &physical.TrajVNO, &physical.TrajDV,
			&row.ObjectCode, &row.ObjectName, &row.Field, &code, &row.Weather, &row.Cause, &row.Reason,
			&description, &t4Text, &rowID, &t4ID); err != nil {
			return empty, err
		}
		if rank == nil {
			continue
		}
		if *rank == models.MonthlyHistoryPageSize+1 {
			if len(page.Events) != models.MonthlyHistoryPageSize {
				return empty, bad
			}
			page.Next = &page.Events[len(page.Events)-1].Key
			continue
		}
		if date == nil || point == nil || id == nil || *rank < 1 {
			return empty, bad
		}
		key := models.MonthlyHistoryKey{Datizv: *date, Tipd: *point, ID1: *id}
		if *rank == len(page.Events)+1 {
			if !f.Contains(key) {
				return empty, bad
			}
			t4Seen = false
			itemIDs = make(map[string]bool)
			header := models.MonthlyHistoryHeader{
				Date: key.Datizv[:10], MRC: mrc,
				SelectedCommissions: strings.Split(selected.String, ""),
			}
			page.Events = append(page.Events, models.MonthlyHistoryEvent{
				Key: key, Header: header, Items: []models.MonthlyHistoryItem{}, Operations: []models.MonthlyHistoryOperation{},
			})
		}
		if *rank != len(page.Events) {
			return empty, bad
		}
		event := &page.Events[*rank-1]
		if event.Key != key || key.Tipd == 4 && c.ItemID != nil {
			return empty, bad
		}
		if kind == nil {
			return empty, bad
		}
		if *kind == -1 {
			if key.Tipd != 4 || t4ID == nil || *t4ID != key.ID1 || t4Seen {
				return empty, bad
			}
			t4Seen = true
			event.Header.Description = t4Text
			continue
		}
		if *kind == 0 {
			if c.ItemID == nil || rowID == nil || *rowID != *c.ItemID || itemIDs[*c.ItemID] {
				return empty, bad
			}
			item.ID = *c.ItemID
			itemIDs[item.ID] = true
			// As in the detail table, use the description from the last physical row.
			event.Header.Description = description
			if code != nil {
				physical.Vrpd = *code
			}
			if base != nil {
				physical.Nazvrpd = *base
			}
			physical.ResolveMonthlyReportValues(strconv.Itoa(f.Commission))
			item.Kind = physical.EffectiveNazvrpd
			row.TypeName, row.TypeCode, row.EffectiveDuration = physical.EffectiveNazvrpd, physical.EffectiveVrpd, physical.EffectiveTraj
			event.Items = append(event.Items, item)
			continue
		}
		if *kind != 1 || hid == nil || oid == nil || stamp == nil || column == nil {
			return empty, bad
		}
		if reportValue(&c.Before) != nil || reportValue(&c.After) != nil {
			return empty, bad
		}
		field := historyField(*column)
		c.ID, c.Field, c.Label, c.Scope = *hid, field.code, field.label, "dogadjaj"
		if field.commission != "" {
			c.FieldCommission = &field.commission
		}
		if c.ItemID != nil {
			c.Scope = "stavka"
		}
		n := len(event.Operations)
		if n == 0 || event.Operations[n-1].ID != *oid {
			op.ID, op.Time, op.Source = *oid, *stamp, "WEB"
			event.Operations = append(event.Operations, op)
		}
		current := &event.Operations[len(event.Operations)-1]
		current.Changes = append(current.Changes, c)
	}
	if err := rows.Err(); err != nil {
		return empty, err
	}
	if !seen || page.WithHistory > page.Total || len(page.Events) > page.Total {
		return empty, bad
	}
	return page, nil
}

func (m *OracleDBRepo) GetMonthlyHistoryReportValues(ctx context.Context, f models.MonthlyHistoryFilter, d models.MonthlyHistoryDetail) (models.PreparationHistoryValues, error) {
	var result models.PreparationHistoryValues
	if !f.Allows(d) {
		return result, repository.ErrInvalidPreparationHistory
	}
	args := append(reportArgs(f), d.Key.Datizv, d.Key.Tipd, d.Key.ID1, d.ID)
	join := " JOIN PGI.PI_DDD_HIST h ON " + reportGroupMatch
	if d.ItemID != "" {
		join = " JOIN items i ON " + reportKeyMatch + " AND i.item_id=TO_NUMBER(:9) JOIN PGI.PI_DD_HIST h ON " + reportItemMatch
		args = append(args, d.ItemID)
	}
	name := func(col string) string {
		return `CASE WHEN h.NAZIV_POLJA IN ('ID_S_VRPD_ZAM','ID_S_VRPD_DV','ID_S_VRPD_VNO')
 AND DBMS_LOB.GETLENGTH(` + col + `)<=39 THEN (SELECT CASE WHEN COUNT(*)=1 THEN MAX(v.NAZIV) END FROM PGI.S_VRPD v
 WHERE v.ID_S_TIPD=e.tipd AND TO_CHAR(v.ID,'TM9')=DBMS_LOB.SUBSTR(` + col + `,39,1)) END`
	}
	query := reportSource + `, target AS (
 SELECT g.*,TO_NUMBER(k.hid) hist_id FROM eligible g CROSS JOIN
 (SELECT TO_DATE(:5,'YYYY-MM-DD"T"HH24:MI:SS') dt,:6 pt,TO_NUMBER(:7) gid,:8 hid FROM dual) k
 WHERE g.datizv=k.dt AND g.tipd=k.pt AND g.id1=k.gid
)
SELECT h.STARA_VREDNOST,` + historyLOBState("h.STARA_VREDNOST") + `,h.NOVA_VREDNOST,` + historyLOBState("h.NOVA_VREDNOST") + "," + name("h.STARA_VREDNOST") + "," + name("h.NOVA_VREDNOST") + " FROM target e" + join + " WHERE h.ID=e.hist_id"
	var old, newValue, oldName, newName *string
	var oldState, newState string
	trace := historytiming.From(ctx)
	trace.Mark("build_sql")
	err := m.DB.QueryRowContext(ctx, query, args...).Scan(&old, &oldState, &newValue, &newState, &oldName, &newName)
	trace.Mark("detail_query_scan")
	if errors.Is(err, sql.ErrNoRows) {
		return result, repository.ErrPreparationHistoryNotFound
	}
	if err != nil {
		return result, err
	}
	before, err := decodeHistoryLOB(old, oldState)
	if err != nil {
		return result, err
	}
	after, err := decodeHistoryLOB(newValue, newState)
	if err != nil {
		return result, err
	}
	before.Name, after.Name = oldName, newName
	return models.PreparationHistoryValues{ID: d.ID, Before: before, After: after}, nil
}
