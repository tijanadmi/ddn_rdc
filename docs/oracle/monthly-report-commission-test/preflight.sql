-- PRECHECK: existing PI_MM_V before any separately approved replacement.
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

-- Save metadata and exact original DDL (PGI only) as independent rollback artifact.
SELECT COUNT(*) column_count,
       CASE WHEN COUNT(*)=117 THEN 'PASS' ELSE 'STOP_REVIEW' END expected_117
FROM all_tab_columns WHERE owner='PGI' AND table_name='PI_MM_V';

SELECT column_id,column_name,data_type,data_length,data_precision,data_scale,
       char_length,char_used,nullable
FROM all_tab_columns WHERE owner='PGI' AND table_name='PI_MM_V'
ORDER BY column_id;

-- PGI owner only: export the complete CLOB from TOAD, never truncate.
SELECT DBMS_METADATA.GET_DDL('VIEW','PI_MM_V','PGI') original_ddl
FROM dual WHERE SYS_CONTEXT('USERENV','SESSION_USER')='PGI';

-- Required source column metadata. Missing names/types require review.
WITH expected AS (
 SELECT 'ID_PI_DD' col FROM dual UNION ALL SELECT 'TRAJ' FROM dual
 UNION ALL SELECT 'ID_S_VRPD' FROM dual UNION ALL SELECT 'ID_S_VRPD_ZAM' FROM dual
 UNION ALL SELECT 'ID_S_VRPD_DV' FROM dual UNION ALL SELECT 'ID_S_VRPD_VNO' FROM dual
 UNION ALL SELECT 'TRAJ_DV' FROM dual UNION ALL SELECT 'TRAJ_VNO' FROM dual
)
SELECT e.col,c.data_type,c.data_precision,c.data_scale,c.data_length,c.char_length,
       c.char_used,c.nullable,CASE WHEN c.column_name IS NULL THEN 'MISSING' ELSE 'FOUND' END status
FROM expected e LEFT JOIN all_tab_columns c
 ON c.owner='PGI' AND c.table_name='PI_DD' AND c.column_name=e.col
ORDER BY e.col;

-- Existing projection privilege probe (both PGI and TED). Must parse, return zero rows.
SELECT TIPD,DATIZV,ID1,ID2,TRAFO_ID,FUNKC,FUP,TRAJ,TRAJ_EXCEL,VRPD,NAZVRPD,
       KOM1,KOM2,KOM3,KOM4,KOM5,KOM6,KOM7,KOM8
FROM PGI.PI_MM_V WHERE 1=0;

-- Run pi-mm-v-comparison.sql separately in the SAME verified role/session
-- and export ALL result grids as BEFORE (including complete DDL CLOBs).
-- Do not run postcheck until a separately approved PGI ADD-ONLY view replacement.
