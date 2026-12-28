-- POSTCHECK: run only after separately approved PI_MM_V replacement on TEST.
-- EMSDB19CTEST only. Run this identity SELECT separately first in TOAD.
-- MATCH is required; if STOP or any error, do not execute the remaining queries.
-- PGI and TED each run in their own approved session. No DDL/DML.
SELECT SYS_CONTEXT('USERENV','DB_NAME') db_name,
       SYS_CONTEXT('USERENV','DB_UNIQUE_NAME') db_unique_name,
       SYS_CONTEXT('USERENV','CON_NAME') con_name,
       SYS_CONTEXT('USERENV','SERVICE_NAME') service_name,
       SYS_CONTEXT('USERENV','SERVER_HOST') server_host,
       SYS_CONTEXT('USERENV','SESSION_USER') session_user,
       CASE WHEN UPPER(SYS_CONTEXT('USERENV','DB_NAME'))='EMSDB'
             AND UPPER(SYS_CONTEXT('USERENV','DB_UNIQUE_NAME'))='EMSCDB'
             AND UPPER(SYS_CONTEXT('USERENV','CON_NAME'))='EMSDB'
             AND UPPER(SYS_CONTEXT('USERENV','SERVICE_NAME'))='EMSDB.EMS.LOCAL'
             AND UPPER(SYS_CONTEXT('USERENV','SERVER_HOST'))='EMSDB19CTEST'
             AND UPPER(SYS_CONTEXT('USERENV','SESSION_USER')) IN ('PGI','TED')
            THEN 'MATCH' ELSE 'STOP' END identity_check
FROM dual;

-- PGI inventory is authoritative. Save complete trigger DDL and enabled/disabled state.
SELECT COUNT(*) visible_triggers FROM all_triggers
WHERE table_owner='PGI' AND table_name='PI_MM_V';

SELECT t.owner,t.trigger_name,t.trigger_type,t.triggering_event,t.status,
       o.status object_status
FROM all_triggers t LEFT JOIN all_objects o
 ON o.owner=t.owner AND o.object_name=t.trigger_name AND o.object_type='TRIGGER'
WHERE t.table_owner='PGI' AND t.table_name='PI_MM_V'
ORDER BY t.owner,t.trigger_name;

SELECT t.owner,t.trigger_name,DBMS_METADATA.GET_DDL('TRIGGER',t.trigger_name,t.owner) trigger_ddl
FROM all_triggers t
WHERE t.table_owner='PGI' AND t.table_name='PI_MM_V'
 AND t.owner=SYS_CONTEXT('USERENV','SESSION_USER') AND t.owner='PGI'
ORDER BY t.trigger_name;

SELECT COUNT(*) column_count,
       CASE WHEN COUNT(*)=127 THEN 'PASS' ELSE 'STOP_REVIEW' END expected_127
FROM all_tab_columns WHERE owner='PGI' AND table_name='PI_MM_V';

WITH expected AS (
 SELECT 118 pos,'ID_PI_DD' col FROM dual UNION ALL SELECT 119,'TRAJ_RAW' FROM dual
 UNION ALL SELECT 120,'ID_S_VRPD_ZAM' FROM dual UNION ALL SELECT 121,'NAZVRPD_ZAM' FROM dual
 UNION ALL SELECT 122,'ID_S_VRPD_DV' FROM dual UNION ALL SELECT 123,'NAZVRPD_DV' FROM dual
 UNION ALL SELECT 124,'ID_S_VRPD_VNO' FROM dual UNION ALL SELECT 125,'NAZVRPD_VNO' FROM dual
 UNION ALL SELECT 126,'TRAJ_DV' FROM dual UNION ALL SELECT 127,'TRAJ_VNO' FROM dual
)
SELECT e.pos,e.col,c.column_name actual_col,c.data_type,c.data_length,c.data_precision,
       c.data_scale,c.char_length,c.char_used,c.nullable,
       CASE WHEN c.column_name=e.col THEN 'PASS' ELSE 'STOP_REVIEW' END status
FROM expected e LEFT JOIN all_tab_columns c
 ON c.owner='PGI' AND c.table_name='PI_MM_V' AND c.column_id=e.pos
ORDER BY e.pos;

-- Export and compare first 117 metadata rows byte-for-byte with BEFORE export.
SELECT column_id,column_name,data_type,data_length,data_precision,data_scale,
       char_length,char_used,nullable
FROM all_tab_columns WHERE owner='PGI' AND table_name='PI_MM_V'
ORDER BY column_id;

SELECT DBMS_METADATA.GET_DDL('VIEW','PI_MM_V','PGI') applied_ddl
FROM dual WHERE SYS_CONTEXT('USERENV','SESSION_USER')='PGI';

-- Run under TED to establish the actual SELECT privilege on the ten additions.
SELECT ID_PI_DD,TRAJ_RAW,ID_S_VRPD_ZAM,NAZVRPD_ZAM,ID_S_VRPD_DV,NAZVRPD_DV,
       ID_S_VRPD_VNO,NAZVRPD_VNO,TRAJ_DV,TRAJ_VNO
FROM PGI.PI_MM_V WHERE 1=0;

-- Check all control months, including historical periods. T4 has a separate view.
WITH spans AS (
 SELECT '2099-07' period,DATE '2099-07-01' lo,DATE '2099-08-01' hi FROM dual
 UNION ALL SELECT '2020-03',DATE '2020-03-01',DATE '2020-04-01' FROM dual
 UNION ALL SELECT '2020-07',DATE '2020-07-01',DATE '2020-08-01' FROM dual
 UNION ALL SELECT '1999-05',DATE '1999-05-01',DATE '1999-06-01' FROM dual
 UNION ALL SELECT '1999-06',DATE '1999-06-01',DATE '1999-07-01' FROM dual
)
SELECT s.period,v.TIPD,COUNT(*) view_rows,COUNT(DISTINCT v.ID_PI_DD) distinct_items,
       COUNT(*)-COUNT(v.ID_PI_DD) null_id_rows
FROM spans s JOIN PGI.PI_MM_V v ON v.DATIZV>=s.lo AND v.DATIZV<s.hi
GROUP BY s.period,v.TIPD ORDER BY s.period,v.TIPD;

-- Expected zero rows, including IDs duplicated across control months or points.
WITH spans AS (
 SELECT '2099-07' period,DATE '2099-07-01' lo,DATE '2099-08-01' hi FROM dual
 UNION ALL SELECT '2020-03',DATE '2020-03-01',DATE '2020-04-01' FROM dual
 UNION ALL SELECT '2020-07',DATE '2020-07-01',DATE '2020-08-01' FROM dual
 UNION ALL SELECT '1999-05',DATE '1999-05-01',DATE '1999-06-01' FROM dual
 UNION ALL SELECT '1999-06',DATE '1999-06-01',DATE '1999-07-01' FROM dual
)
SELECT v.ID_PI_DD,COUNT(*) occurrences,MIN(s.period) first_period,MAX(s.period) last_period
FROM spans s JOIN PGI.PI_MM_V v ON v.DATIZV>=s.lo AND v.DATIZV<s.hi
GROUP BY v.ID_PI_DD HAVING COUNT(*)<>1 OR v.ID_PI_DD IS NULL;

-- Expected zero missing/extra items or mismatched group/raw columns.
WITH spans AS (
 SELECT '2099-07' period,DATE '2099-07-01' lo,DATE '2099-08-01' hi FROM dual
 UNION ALL SELECT '2020-03',DATE '2020-03-01',DATE '2020-04-01' FROM dual
 UNION ALL SELECT '2020-07',DATE '2020-07-01',DATE '2020-08-01' FROM dual
 UNION ALL SELECT '1999-05',DATE '1999-05-01',DATE '1999-06-01' FROM dual
 UNION ALL SELECT '1999-06',DATE '1999-06-01',DATE '1999-07-01' FROM dual
), b AS (
 SELECT s.period,d.ID_PI_DD,d.DATIZV,d.ID_S_TIPD,d.ID1,d.TRAJ,d.ID_S_VRPD,
        d.ID_S_VRPD_ZAM,d.ID_S_VRPD_DV,d.ID_S_VRPD_VNO,d.TRAJ_DV,d.TRAJ_VNO
 FROM spans s JOIN PGI.PI_DD d ON d.DATIZV>=s.lo AND d.DATIZV<s.hi
 JOIN PGI.PI_DDD g ON g.DATIZV=d.DATIZV AND g.ID_S_TIPD=d.ID_S_TIPD AND g.ID1=d.ID1
 WHERE d.ID_S_TIPD IN (1,2,3) AND d.ID1 IS NOT NULL
), v AS (
 SELECT s.period,v.ID_PI_DD,v.DATIZV,v.TIPD,v.ID1,v.TRAJ_RAW,v.VRPD,
        v.ID_S_VRPD_ZAM,v.ID_S_VRPD_DV,v.ID_S_VRPD_VNO,v.TRAJ_DV,v.TRAJ_VNO
 FROM spans s JOIN PGI.PI_MM_V v ON v.DATIZV>=s.lo AND v.DATIZV<s.hi
)
SELECT COALESCE(b.period,v.period) period,TO_CHAR(COALESCE(b.ID_PI_DD,v.ID_PI_DD),'TM9') physical_id,
       b.DATIZV base_date,v.DATIZV view_date,b.ID_S_TIPD base_point,v.TIPD view_point,
       b.ID1 base_group,v.ID1 view_group
FROM b FULL OUTER JOIN v ON v.period=b.period AND v.ID_PI_DD=b.ID_PI_DD
WHERE b.ID_PI_DD IS NULL OR v.ID_PI_DD IS NULL
   OR DECODE(b.DATIZV,v.DATIZV,1,0)=0
   OR DECODE(b.ID_S_TIPD,v.TIPD,1,0)=0 OR DECODE(b.ID1,v.ID1,1,0)=0
   OR DECODE(b.TRAJ,v.TRAJ_RAW,1,0)=0 OR DECODE(b.ID_S_VRPD,v.VRPD,1,0)=0
   OR DECODE(b.ID_S_VRPD_ZAM,v.ID_S_VRPD_ZAM,1,0)=0
   OR DECODE(b.ID_S_VRPD_DV,v.ID_S_VRPD_DV,1,0)=0
   OR DECODE(b.ID_S_VRPD_VNO,v.ID_S_VRPD_VNO,1,0)=0
   OR DECODE(b.TRAJ_DV,v.TRAJ_DV,1,0)=0 OR DECODE(b.TRAJ_VNO,v.TRAJ_VNO,1,0)=0
ORDER BY period,physical_id;

-- Expected no rows: a NULL correction ID must not acquire a correction name.
SELECT TO_CHAR(ID_PI_DD,'TM9') physical_id,TIPD,ID_S_VRPD_ZAM,NAZVRPD_ZAM,
       ID_S_VRPD_DV,NAZVRPD_DV,ID_S_VRPD_VNO,NAZVRPD_VNO
FROM PGI.PI_MM_V
WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
AND ((ID_S_VRPD_ZAM IS NULL AND NAZVRPD_ZAM IS NOT NULL)
 OR (ID_S_VRPD_DV IS NULL AND NAZVRPD_DV IS NOT NULL)
 OR (ID_S_VRPD_VNO IS NULL AND NAZVRPD_VNO IS NOT NULL));

-- Compare correction names to the point-specific dictionary without introducing duplicate rows.
-- Missing or ambiguous dictionary match is a finding; do not discard the ID.
WITH c AS (
 SELECT ID_PI_DD,TIPD,'ZAM' kom,ID_S_VRPD_ZAM vrpd,NAZVRPD_ZAM naziv
 FROM PGI.PI_MM_V WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
 UNION ALL
 SELECT ID_PI_DD,TIPD,'VN',ID_S_VRPD_VNO,NAZVRPD_VNO
 FROM PGI.PI_MM_V WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
 UNION ALL
 SELECT ID_PI_DD,TIPD,'DV',ID_S_VRPD_DV,NAZVRPD_DV
 FROM PGI.PI_MM_V WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
), k AS (
 SELECT ID,ID_S_TIPD,COUNT(*) matches,MIN(NAZIV) naziv
 FROM PGI.S_VRPD GROUP BY ID,ID_S_TIPD
)
SELECT TO_CHAR(c.ID_PI_DD,'TM9') physical_id,c.TIPD,c.kom,c.vrpd,c.naziv view_name,
       NVL(k.matches,0) dictionary_matches,k.naziv dictionary_name,
       CASE WHEN k.matches=1 AND DECODE(c.naziv,k.naziv,1,0)=1 THEN 'PASS'
            ELSE 'REVIEW' END result
FROM c LEFT JOIN k ON k.ID=c.vrpd AND k.ID_S_TIPD=c.TIPD
WHERE c.vrpd IS NOT NULL ORDER BY physical_id,c.kom;

-- Compare effective types and raw duration for all selected commissions (0 = union).
WITH codes AS (SELECT LEVEL-1 kom FROM dual CONNECT BY LEVEL<=9),
selected AS (
 SELECT c.kom,v.ID_PI_DD,v.TIPD,v.DATIZV,v.ID1,v.ID2,
        CASE c.kom WHEN 2 THEN NVL(v.ID_S_VRPD_ZAM,v.VRPD)
                   WHEN 3 THEN NVL(v.ID_S_VRPD_VNO,v.VRPD)
                   WHEN 4 THEN NVL(v.ID_S_VRPD_DV,v.VRPD) ELSE v.VRPD END effective_type,
        v.TRAJ_RAW,
        CASE c.kom WHEN 3 THEN v.TRAJ_VNO WHEN 4 THEN v.TRAJ_DV END commission_duration,
        CASE c.kom WHEN 3 THEN NVL(v.TRAJ_VNO,v.TRAJ_RAW)
                   WHEN 4 THEN NVL(v.TRAJ_DV,v.TRAJ_RAW) ELSE v.TRAJ_RAW END effective_duration
 FROM PGI.PI_MM_V v CROSS JOIN codes c
 WHERE v.DATIZV>=DATE '2099-07-01' AND v.DATIZV<DATE '2099-08-01'
 AND v.TIPD IN (1,2,3)
 AND ((c.kom=0 AND '1' IN (v.KOM1,v.KOM2,v.KOM3,v.KOM4,v.KOM5,v.KOM6,v.KOM7,v.KOM8))
   OR (c.kom<>0 AND DECODE(c.kom,1,v.KOM1,2,v.KOM2,3,v.KOM3,4,v.KOM4,
       5,v.KOM5,6,v.KOM6,7,v.KOM7,8,v.KOM8)='1'))
)
SELECT kom,TIPD,TO_CHAR(DATIZV,'YYYY-MM-DD"T"HH24:MI:SS') full_date,ID1,ID2,
       TO_CHAR(ID_PI_DD,'TM9') physical_id,effective_type,TRAJ_RAW,
       commission_duration,effective_duration,
       CASE WHEN effective_duration IS NULL THEN 'NULL'
            WHEN REGEXP_LIKE(effective_duration,'^[0-9]{1,5}:[0-9]{2}$','c') THEN
                 CASE WHEN TO_NUMBER(SUBSTR(effective_duration,-2)) <
                     CASE WHEN TIPD=3 THEN 24 ELSE 60 END THEN 'VALID_FORMAT'
                      ELSE 'INVALID_FORMAT' END
            ELSE 'INVALID_FORMAT' END duration_state
FROM selected ORDER BY kom,TIPD,DATIZV,ID1,ID2,ID_PI_DD;

-- Aggregate diagnostics on ALL selected physical rows, not on a page.
-- Unit MINUTES for T1/T2, HOURS for T3. NULL and invalid values are counted
-- separately; total is NULL if incomplete. Bound numeric conversion to the
-- actual 8-byte duration representation; historical outliers must be reviewed.
WITH codes AS (SELECT LEVEL-1 kom FROM dual CONNECT BY LEVEL<=9),
selected AS (
 SELECT c.kom,v.TIPD,
        CASE c.kom WHEN 3 THEN NVL(v.TRAJ_VNO,v.TRAJ_RAW)
                   WHEN 4 THEN NVL(v.TRAJ_DV,v.TRAJ_RAW) ELSE v.TRAJ_RAW END duration_value
 FROM PGI.PI_MM_V v CROSS JOIN codes c
 WHERE v.DATIZV>=DATE '2099-07-01' AND v.DATIZV<DATE '2099-08-01'
 AND v.TIPD IN (1,2,3)
 AND ((c.kom=0 AND '1' IN (v.KOM1,v.KOM2,v.KOM3,v.KOM4,v.KOM5,v.KOM6,v.KOM7,v.KOM8))
   OR (c.kom<>0 AND DECODE(c.kom,1,v.KOM1,2,v.KOM2,3,v.KOM3,4,v.KOM4,
       5,v.KOM5,6,v.KOM6,7,v.KOM7,8,v.KOM8)='1'))
), parsed AS (
 SELECT kom,TIPD,duration_value,
 CASE WHEN REGEXP_LIKE(duration_value,'^[0-9]{1,5}:[0-9]{2}$','c') THEN
   CASE WHEN TO_NUMBER(SUBSTR(duration_value,-2)) < CASE WHEN TIPD=3 THEN 24 ELSE 60 END
   THEN TO_NUMBER(SUBSTR(duration_value,1,INSTR(duration_value,':')-1))
       * CASE WHEN TIPD=3 THEN 24 ELSE 60 END + TO_NUMBER(SUBSTR(duration_value,-2))
   END END units_value
 FROM selected
)
SELECT c.kom,p.TIPD,CASE WHEN p.TIPD=3 THEN 'HOURS' ELSE 'MINUTES' END unit,
       COUNT(r.kom) physical_rows,COUNT(r.units_value) valid_rows,
       COUNT(r.kom)-COUNT(r.duration_value) null_rows,
       COUNT(r.duration_value)-COUNT(r.units_value) invalid_rows,
       SUM(r.units_value) known_subtotal,
       CASE WHEN COUNT(r.kom)>0 AND COUNT(r.kom)=COUNT(r.units_value)
            THEN SUM(r.units_value) END complete_total,
       CASE WHEN COUNT(r.kom)=0 THEN 'EMPTY'
            WHEN COUNT(r.kom)=COUNT(r.units_value) THEN 'COMPLETE'
            ELSE 'INCOMPLETE' END total_state
FROM codes c CROSS JOIN (SELECT LEVEL tipd FROM dual CONNECT BY LEVEL<=3) p
LEFT JOIN parsed r ON r.kom=c.kom AND r.TIPD=p.TIPD
GROUP BY c.kom,p.TIPD ORDER BY c.kom,p.TIPD;

-- Run pi-mm-v-comparison.sql in the same verified role/session; compare all
-- AFTER grids to BEFORE, allow only approved FUP changes and ten new columns.
-- No cleanup, SAVE, lock acquisition or other mutation.
