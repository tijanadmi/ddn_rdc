-- pi-mm-v-comparison.sql: run BOTH BEFORE and AFTER, in separate verified PGI and TED sessions.
-- Export each grid with stage/role; compare results independently. All queries read-only.
-- Execute the identity SELECT separately first. STOP or error => stop remaining selects.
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

-- Objects, current validity, and dependency inventory (both directions).
SELECT owner,object_name,object_type,status,last_ddl_time
FROM all_objects
WHERE (owner='PGI' AND object_name IN
 ('PI_MM_V','PI_T4_MM_V','PI_MM_PRIP_V','PI_T4_MM_PRIP_V','PI_DD','PI_DDD',
  'PI_TRAJANJE','SLANJE_POGIZV','S_VRPD','S_KOM','V_S_OB','V_S_TR','V_S_SPO','S_NAP','P2_TRAF'))
 OR (owner='TED' AND object_name='TD_NAZIVI')
ORDER BY owner,object_name,object_type;

SELECT owner,name,type,referenced_owner,referenced_name,referenced_type
FROM all_dependencies
WHERE (owner='PGI' AND name='PI_MM_V')
 OR (referenced_owner='PGI' AND referenced_name='PI_MM_V')
ORDER BY owner,name,type,referenced_owner,referenced_name;

SELECT DISTINCT owner,name,type,referenced_owner,referenced_name,referenced_type
FROM all_dependencies
START WITH owner='PGI' AND name='PI_MM_V'
CONNECT BY NOCYCLE PRIOR referenced_owner=owner AND PRIOR referenced_name=name
 AND PRIOR referenced_type=type
ORDER BY owner,name,type,referenced_owner,referenced_name;

-- Recursive dependents visible to the current account; PGI owner inventory is primary.
SELECT DISTINCT owner,name,type,referenced_owner,referenced_name,referenced_type
FROM all_dependencies
START WITH referenced_owner='PGI' AND referenced_name='PI_MM_V'
CONNECT BY NOCYCLE PRIOR owner=referenced_owner AND PRIOR name=referenced_name
 AND PRIOR type=referenced_type
ORDER BY owner,name,type,referenced_owner,referenced_name;

SELECT owner,name,type,line,position,text FROM all_errors
WHERE owner='PGI' AND name IN ('PI_MM_V','PI_T4_MM_V','PI_MM_PRIP_V',
 'PI_T4_MM_PRIP_V','PI_TRAJANJE','SLANJE_POGIZV')
ORDER BY owner,name,type,sequence;

-- Compare owner scope source definitions, not just status.
SELECT object_name,object_type,
       DBMS_METADATA.GET_DDL(CASE object_type WHEN 'PACKAGE' THEN 'PACKAGE_SPEC'
         WHEN 'PACKAGE BODY' THEN 'PACKAGE_BODY' ELSE object_type END,object_name,owner) ddl
FROM all_objects WHERE owner='PGI' AND owner=SYS_CONTEXT('USERENV','SESSION_USER')
 AND object_name IN ('PI_T4_MM_V','PI_MM_PRIP_V','PI_T4_MM_PRIP_V','PI_TRAJANJE','SLANJE_POGIZV')
 AND object_type IN ('VIEW','PACKAGE','PACKAGE BODY','FUNCTION','PROCEDURE')
ORDER BY object_name,object_type;

-- Synonyms and direct grants. Compare BEFORE/AFTER including grantable flag.
SELECT owner,synonym_name,table_owner,table_name,db_link FROM all_synonyms
WHERE synonym_name IN ('PI_MM_V','PI_T4_MM_V','PI_TRAJANJE','S_VRPD','TD_NAZIVI')
 AND owner IN ('PGI','TED','PUBLIC')
ORDER BY owner,synonym_name;

SELECT table_schema,table_name,grantee,privilege,grantable FROM all_tab_privs
WHERE (table_schema='PGI' AND table_name IN
 ('PI_MM_V','PI_T4_MM_V','PI_DD','PI_DDD','PI_MM_PRIP_V','PI_T4_MM_PRIP_V','PI_TRAJANJE','S_VRPD','S_KOM'))
 OR (table_schema='TED' AND table_name='TD_NAZIVI')
ORDER BY table_schema,table_name,grantee,privilege;

SELECT table_schema,table_name,column_name,grantee,privilege,grantable FROM all_col_privs
WHERE table_schema='PGI' AND table_name IN ('PI_MM_V','PI_DD','PI_DDD','S_VRPD')
ORDER BY table_name,column_name,grantee,privilege;
SELECT role FROM session_roles ORDER BY role;
SELECT role,owner,table_name,column_name,privilege FROM role_tab_privs
WHERE role IN (SELECT role FROM session_roles)
 AND ((owner='PGI' AND table_name IN ('PI_MM_V','PI_DD','PI_DDD','S_VRPD','PI_T4_MM_V'))
 OR (owner='TED' AND table_name='TD_NAZIVI'))
ORDER BY role,owner,table_name,privilege;

-- Dictionary cardinality. Zero duplicate rows expected for each appropriate lookup.
SELECT ID,COUNT(*) matches FROM PGI.S_VRPD GROUP BY ID HAVING COUNT(*)>1 ORDER BY ID;
SELECT ID,ID_S_TIPD,COUNT(*) matches FROM PGI.S_VRPD GROUP BY ID,ID_S_TIPD
HAVING COUNT(*)>1 ORDER BY ID,ID_S_TIPD;
SELECT ID_S_TIPD,COUNT(*) rows_in_dictionary,COUNT(NAZIV) named_rows
FROM PGI.S_VRPD GROUP BY ID_S_TIPD ORDER BY ID_S_TIPD;
SELECT ID,SIFRA,NAZIV FROM PGI.S_KOM ORDER BY ID;

-- Complete retained month inventory, independent of the view.
-- Last documented 6 groups, 7 physical rows, 19 item history, 9 group history, 0 locks.
-- Treat as reference, not proof current data are unchanged; compare fresh BEFORE/AFTER.
SELECT 'PI_DDD' object_name,COUNT(*) total FROM PGI.PI_DDD
 WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
UNION ALL SELECT 'PI_DD',COUNT(*) FROM PGI.PI_DD
 WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
UNION ALL SELECT 'PI_DDD_HIST',COUNT(*) FROM PGI.PI_DDD_HIST
 WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
UNION ALL SELECT 'PI_DD_HIST',COUNT(*) FROM PGI.PI_DD_HIST h JOIN PGI.PI_DD d
 ON d.ID_PI_DD=h.ID_PI_DD WHERE d.DATIZV>=DATE '2099-07-01' AND d.DATIZV<DATE '2099-08-01'
UNION ALL SELECT 'PI_MM_LOCK',COUNT(*) FROM PGI.PI_MM_LOCK WHERE PERIOD=DATE '2099-07-01';

-- Six exact expected keys for RUN_ID 20261221122515 (legacy times preserved).
WITH keys AS (
 SELECT TO_DATE('2099-07-05 08:12:01','YYYY-MM-DD HH24:MI:SS') dt,1 tipd,91 id1 FROM dual
 UNION ALL SELECT TO_DATE('2099-07-10 08:12:02','YYYY-MM-DD HH24:MI:SS'),2,92 FROM dual
 UNION ALL SELECT TO_DATE('2099-07-15 08:12:03','YYYY-MM-DD HH24:MI:SS'),3,93 FROM dual
 UNION ALL SELECT TO_DATE('2099-07-31 08:12:04','YYYY-MM-DD HH24:MI:SS'),3,94 FROM dual
 UNION ALL SELECT TO_DATE('2099-07-20 08:12:05','YYYY-MM-DD HH24:MI:SS'),3,95 FROM dual
 UNION ALL SELECT TO_DATE('2099-07-25 08:12:06','YYYY-MM-DD HH24:MI:SS'),4,96 FROM dual
)
SELECT TO_CHAR(k.dt,'YYYY-MM-DD"T"HH24:MI:SS') full_date,k.tipd,k.id1,
 COUNT(g.ID1) actual_rows,
 COUNT(CASE WHEN g.DATPRI=TO_DATE('20261221122515','YYYYMMDDHH24MISS') THEN 1 END) owned_rows
FROM keys k LEFT JOIN PGI.PI_DDD g ON g.DATIZV=k.dt AND g.ID_S_TIPD=k.tipd AND g.ID1=k.id1
GROUP BY k.dt,k.tipd,k.id1 ORDER BY k.tipd,k.dt,k.id1;
-- Each key must have exactly one actual and owned row. Otherwise STOP and reconcile.

-- Freeze full keys and relevant raw columns, including NULL/space choices.
SELECT TO_CHAR(g.DATIZV,'YYYY-MM-DD"T"HH24:MI:SS') full_date,g.ID_S_TIPD,g.ID1,
       TO_CHAR(g.DATPRI,'YYYYMMDDHH24MISS') run_marker,g.DATIZM,
       g.KOM1,g.KOM2,g.KOM3,g.KOM4,g.KOM5,g.KOM6,g.KOM7,g.KOM8,
       ASCII(g.KOM1) a1,ASCII(g.KOM2) a2,ASCII(g.KOM3) a3,ASCII(g.KOM4) a4,
       ASCII(g.KOM5) a5,ASCII(g.KOM6) a6,ASCII(g.KOM7) a7,ASCII(g.KOM8) a8,
       CASE WHEN g.TEKST IS NULL THEN 'NULL'
            WHEN DBMS_LOB.GETLENGTH(g.TEKST)=0 THEN 'EMPTY' ELSE 'CONTENT' END text_state,
       DBMS_LOB.GETLENGTH(g.TEKST) text_chars
FROM PGI.PI_DDD g WHERE g.DATIZV>=DATE '2099-07-01' AND g.DATIZV<DATE '2099-08-01'
ORDER BY g.ID_S_TIPD,g.DATIZV,g.ID1;

SELECT TO_CHAR(d.ID_PI_DD,'TM9') physical_id,
       TO_CHAR(d.DATIZV,'YYYY-MM-DD"T"HH24:MI:SS') full_date,d.ID_S_TIPD,d.ID1,d.ID2,
       TO_CHAR(d.DATPRI,'YYYYMMDDHH24MISS') run_marker,d.DATIZM,
       TO_CHAR(d.VREPOC,'YYYY-MM-DD"T"HH24:MI:SS') begin_at,
       TO_CHAR(d.VREZAV,'YYYY-MM-DD"T"HH24:MI:SS') end_at,
       d.ID_S_VRPD,d.TRAJ,d.ID_S_VRPD_ZAM,d.ID_S_VRPD_DV,d.ID_S_VRPD_VNO,
       d.TRAJ_DV,d.TRAJ_VNO,d.TRAFO_ID
FROM PGI.PI_DD d WHERE d.DATIZV>=DATE '2099-07-01' AND d.DATIZV<DATE '2099-08-01'
ORDER BY d.ID_S_TIPD,d.DATIZV,d.ID1,d.ID2,d.ID_PI_DD;

-- Audit operation membership, count and exact authors; no CLOB content in logs.
SELECT h.ID_OPERACIJE,h.ID_USER,h.ID_KOR,h.ID_S_KOM,COUNT(*) rows_in_operation
FROM PGI.PI_DD_HIST h JOIN PGI.PI_DD d ON d.ID_PI_DD=h.ID_PI_DD
WHERE d.DATIZV>=DATE '2099-07-01' AND d.DATIZV<DATE '2099-08-01'
GROUP BY h.ID_OPERACIJE,h.ID_USER,h.ID_KOR,h.ID_S_KOM ORDER BY h.ID_OPERACIJE,h.ID_USER;
SELECT ID_OPERACIJE,ID_USER,ID_KOR,ID_S_KOM,COUNT(*) rows_in_operation
FROM PGI.PI_DDD_HIST WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
GROUP BY ID_OPERACIJE,ID_USER,ID_KOR,ID_S_KOM ORDER BY ID_OPERACIJE,ID_USER;

-- Existing final report view cardinalities, BEFORE and AFTER, full group keys.
-- July expected base T1=2, T2=1, T3=3 physical rows if fixture unchanged.
-- T3 includes 95 here: PI_MM_V does not apply preparation-only end-of-month filter.
WITH spans AS (
 SELECT '2099-07' period,DATE '2099-07-01' lo,DATE '2099-08-01' hi FROM dual
 UNION ALL SELECT '2020-03',DATE '2020-03-01',DATE '2020-04-01' FROM dual
 UNION ALL SELECT '2020-07',DATE '2020-07-01',DATE '2020-08-01' FROM dual
 UNION ALL SELECT '1999-05',DATE '1999-05-01',DATE '1999-06-01' FROM dual
 UNION ALL SELECT '1999-06',DATE '1999-06-01',DATE '1999-07-01' FROM dual
), grouped AS (
 SELECT s.period,v.TIPD,v.DATIZV,v.ID1,COUNT(*) physical_rows
 FROM spans s JOIN PGI.PI_MM_V v ON v.DATIZV>=s.lo AND v.DATIZV<s.hi
 GROUP BY s.period,v.TIPD,v.DATIZV,v.ID1
)
SELECT period,TIPD,COUNT(*) group_count,SUM(physical_rows) physical_rows
FROM grouped GROUP BY period,TIPD ORDER BY period,TIPD;

-- Compare base and view cardinality per complete group key in every control month.
WITH spans AS (
 SELECT '2099-07' period,DATE '2099-07-01' lo,DATE '2099-08-01' hi FROM dual
 UNION ALL SELECT '2020-03',DATE '2020-03-01',DATE '2020-04-01' FROM dual
 UNION ALL SELECT '2020-07',DATE '2020-07-01',DATE '2020-08-01' FROM dual
 UNION ALL SELECT '1999-05',DATE '1999-05-01',DATE '1999-06-01' FROM dual
 UNION ALL SELECT '1999-06',DATE '1999-06-01',DATE '1999-07-01' FROM dual
), b AS (
 SELECT s.period,d.DATIZV,d.ID_S_TIPD tipd,d.ID1,COUNT(*) n
 FROM spans s JOIN PGI.PI_DD d ON d.DATIZV>=s.lo AND d.DATIZV<s.hi
 JOIN PGI.PI_DDD g ON d.DATIZV=g.DATIZV AND d.ID_S_TIPD=g.ID_S_TIPD AND d.ID1=g.ID1
 WHERE d.ID_S_TIPD IN (1,2,3) AND d.ID1 IS NOT NULL
 GROUP BY s.period,d.DATIZV,d.ID_S_TIPD,d.ID1
), v AS (
 SELECT s.period,v.DATIZV,v.TIPD,v.ID1,COUNT(*) n
 FROM spans s JOIN PGI.PI_MM_V v ON v.DATIZV>=s.lo AND v.DATIZV<s.hi
 GROUP BY s.period,v.DATIZV,v.TIPD,v.ID1
)
SELECT COALESCE(b.period,v.period) period,COALESCE(b.DATIZV,v.DATIZV) full_date,
       COALESCE(b.tipd,v.TIPD) tipd,COALESCE(b.ID1,v.ID1) ID1,
       NVL(b.n,0) base_rows,NVL(v.n,0) view_rows
FROM b FULL OUTER JOIN v ON b.period=v.period AND b.DATIZV=v.DATIZV
 AND b.tipd=v.TIPD AND b.ID1=v.ID1
WHERE NVL(b.n,0)<>NVL(v.n,0) ORDER BY period,tipd,full_date,ID1;

-- Historical raw TRAJ values with leading/trailing ASCII spaces. Preserve raw bytes.
WITH spans AS (
 SELECT '2099-07' period,DATE '2099-07-01' lo,DATE '2099-08-01' hi FROM dual
 UNION ALL SELECT '2020-03',DATE '2020-03-01',DATE '2020-04-01' FROM dual
 UNION ALL SELECT '2020-07',DATE '2020-07-01',DATE '2020-08-01' FROM dual
 UNION ALL SELECT '1999-05',DATE '1999-05-01',DATE '1999-06-01' FROM dual
 UNION ALL SELECT '1999-06',DATE '1999-06-01',DATE '1999-07-01' FROM dual
)
SELECT s.period,d.ID_S_TIPD tipd,TO_CHAR(d.ID_PI_DD,'TM9') physical_id,
       TO_CHAR(d.DATIZV,'YYYY-MM-DD"T"HH24:MI:SS') full_date,d.TRAJ,
       LENGTH(d.TRAJ) characters,LENGTHB(d.TRAJ) bytes,
       ASCII(SUBSTR(d.TRAJ,1,1)) first_ascii,ASCII(SUBSTR(d.TRAJ,-1,1)) last_ascii,
       DUMP(d.TRAJ,1016) raw_dump
FROM spans s JOIN PGI.PI_DD d ON d.DATIZV>=s.lo AND d.DATIZV<s.hi
WHERE s.period<>'2099-07' AND d.ID_S_TIPD IN (1,2,3)
 AND (SUBSTR(d.TRAJ,1,1)=' ' OR SUBSTR(d.TRAJ,-1,1)=' ')
ORDER BY s.period,d.ID_S_TIPD,d.DATIZV,d.ID_PI_DD;

-- FUP classification snapshot and proposed formula (uses view FUNKC).
-- Compare results BEFORE/AFTER; proposed rule must yield no mismatches AFTER.
WITH s AS (
 SELECT '2099-07' period,DATE '2099-07-01' lo,DATE '2099-08-01' hi FROM dual
 UNION ALL SELECT '2020-03',DATE '2020-03-01',DATE '2020-04-01' FROM dual
 UNION ALL SELECT '2020-07',DATE '2020-07-01',DATE '2020-08-01' FROM dual
 UNION ALL SELECT '1999-05',DATE '1999-05-01',DATE '1999-06-01' FROM dual
 UNION ALL SELECT '1999-06',DATE '1999-06-01',DATE '1999-07-01' FROM dual
), c AS (
 SELECT s.period,v.TIPD,v.FUP,v.TRAFO_ID,v.FUNKC,
 CASE WHEN v.FUNKC IN (1,20,22) OR v.TRAFO_ID IS NOT NULL THEN 'TR'
      WHEN v.FUNKC IN (2,16,18,19,21) THEN 'DV'
      WHEN v.FUNKC=14 THEN 'SS'
      WHEN v.FUNKC IN (4,9,13,5,6) THEN 'SP' ELSE 'O' END proposed_fup
 FROM s JOIN PGI.PI_MM_V v ON v.DATIZV>=s.lo AND v.DATIZV<s.hi
)
SELECT period,TIPD,FUP existing_fup,proposed_fup,COUNT(*) physical_rows,
       SUM(CASE WHEN TRAFO_ID IS NOT NULL THEN 1 ELSE 0 END) with_trafo
FROM c GROUP BY period,TIPD,FUP,proposed_fup ORDER BY period,TIPD,FUP,proposed_fup;

-- Compare commission counts for 0..8 including zero-row combinations.
WITH codes AS (SELECT LEVEL-1 kom FROM dual CONNECT BY LEVEL<=9),
points AS (SELECT LEVEL tipd FROM dual CONNECT BY LEVEL<=4),
rows_in_month AS (
 SELECT TIPD,DATIZV,ID1,KOM1,KOM2,KOM3,KOM4,KOM5,KOM6,KOM7,KOM8
 FROM PGI.PI_MM_V WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
 UNION ALL
 SELECT 4,DATIZV,ID1,KOM1,KOM2,KOM3,KOM4,KOM5,KOM6,KOM7,KOM8
 FROM PGI.PI_T4_MM_V WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
)
SELECT c.kom,p.tipd,COUNT(r.DATIZV) selected_count
FROM codes c CROSS JOIN points p LEFT JOIN rows_in_month r
 ON r.TIPD=p.tipd AND
 ((c.kom=0 AND '1' IN (r.KOM1,r.KOM2,r.KOM3,r.KOM4,r.KOM5,r.KOM6,r.KOM7,r.KOM8))
 OR (c.kom<>0 AND DECODE(c.kom,1,r.KOM1,2,r.KOM2,3,r.KOM3,4,r.KOM4,
          5,r.KOM5,6,r.KOM6,7,r.KOM7,8,r.KOM8)='1'))
GROUP BY c.kom,p.tipd ORDER BY c.kom,p.tipd;

-- Preserve legacy duration and FUP display snapshot per row, full group key retained.
SELECT TO_CHAR(DATIZV,'YYYY-MM-DD"T"HH24:MI:SS') full_date,TIPD,ID1,ID2,
       VREPOC_EXCEL,VREZAV_EXCEL,TRAJ,TRAJ_EXCEL,VRPD,NAZVRPD,FUP,TRAFO_ID,FUNKC
FROM PGI.PI_MM_V WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
ORDER BY TIPD,DATIZV,ID1,ID2,VREPOC;
-- T4 unaffected: compare group keys/MRC without logging full TEKST.
SELECT TO_CHAR(DATIZV,'YYYY-MM-DD"T"HH24:MI:SS') full_date,ID_S_TIPD,ID1,MRC,
       KOM1,KOM2,KOM3,KOM4,KOM5,KOM6,KOM7,KOM8
FROM PGI.PI_T4_MM_V WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
ORDER BY DATIZV,ID1;
-- Compare the preparation view independently (T3 visible rules preserved).
SELECT ID_S_TIPD,COUNT(*) physical_rows FROM PGI.PI_MM_PRIP_V
WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
AND (ID_S_TIPD<>3 OR VREZAV IS NOT NULL OR DATIZV>=DATE '2099-07-31')
GROUP BY ID_S_TIPD ORDER BY ID_S_TIPD;
SELECT COUNT(*) t4_group_rows FROM PGI.PI_T4_MM_PRIP_V
WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01';
