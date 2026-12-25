-- Read-only inventory. Run on TEST and PROD under PGI and TED.
SELECT SYS_CONTEXT('USERENV','DB_NAME') db_name,
       SYS_CONTEXT('USERENV','DB_UNIQUE_NAME') db_unique_name,
       SYS_CONTEXT('USERENV','CON_NAME') con_name,
       SYS_CONTEXT('USERENV','SERVICE_NAME') service_name,
       SYS_CONTEXT('USERENV','SERVER_HOST') server_host,
       SYS_CONTEXT('USERENV','SESSION_USER') session_user,
       SYS_CONTEXT('USERENV','CURRENT_SCHEMA') current_schema
FROM dual;

SELECT owner, object_name, object_type, status
FROM all_objects
WHERE (owner='PGI' AND (object_name IN ('PI_PI','PI_DD','PI_DDD',
 'PI_MM_LOCK','PI_MM_LOCK_PR','PI_MM_PRIP_V','PI_T4_MM_PRIP_V',
 'T4_MRC_ZA_DAN','SLANJE_POGIZV','PGI_KOR','S_KOM','S_VRPD','S_MRC')
 OR object_name LIKE 'PI_DD_HIST%' OR object_name LIKE 'PI_DDD_HIST%'
 OR object_name LIKE 'PI_PI_%' OR object_name LIKE 'PI_DD_%'))
 OR (owner='TED' AND object_name IN ('TIS_USERS','TIS_USER_SIFRE','TIS_ROLE_USER','TIS_ROLES'))
ORDER BY owner, object_name, object_type;

SELECT owner, table_name, column_name, data_type, data_length, data_precision,
       data_scale, char_length, char_used, nullable, hidden_column, user_generated
FROM all_tab_cols
WHERE (owner='PGI' AND table_name IN ('PI_PI','PI_DD','PI_DDD','PI_MM_LOCK',
 'PI_DD_HIST','PI_DDD_HIST','PI_MM_PRIP_V','PI_T4_MM_PRIP_V','PGI_KOR','S_KOM','S_VRPD','S_MRC'))
 OR (owner='TED' AND table_name IN ('TIS_USERS','TIS_USER_SIFRE','TIS_ROLE_USER','TIS_ROLES'))
ORDER BY owner, table_name, internal_column_id;

SELECT owner, name, type, referenced_owner, referenced_name, referenced_type
FROM all_dependencies
WHERE owner='PGI' AND (name IN ('PI_MM_LOCK_PR','PI_MM_PRIP_V','PI_T4_MM_PRIP_V',
 'T4_MRC_ZA_DAN','SLANJE_POGIZV') OR referenced_name IN ('PI_PI','PI_DD','PI_DDD'))
ORDER BY owner, name, referenced_owner, referenced_name;

SELECT owner, name, type, line, text FROM all_source
WHERE owner='PGI' AND name IN ('PI_MM_LOCK_PR','T4_MRC_ZA_DAN','SLANJE_POGIZV')
ORDER BY name, type, line;

SELECT owner, index_name, table_name, uniqueness, status, tablespace_name
FROM all_indexes WHERE table_owner='PGI' AND table_name IN
 ('PI_PI','PI_DD','PI_DDD','PI_MM_LOCK','PI_DD_HIST','PI_DDD_HIST');
SELECT index_owner, index_name, column_position, column_expression
FROM all_ind_expressions WHERE table_owner='PGI' AND table_name IN ('PI_DD_HIST','PI_DDD_HIST');
SELECT owner, constraint_name, table_name, constraint_type, status, validated,
       r_owner,r_constraint_name
FROM all_constraints WHERE (owner='PGI' AND table_name IN
 ('PI_PI','PI_DD','PI_DDD','PI_MM_LOCK','PI_DD_HIST','PI_DDD_HIST','PGI_KOR','S_KOM'))
 OR (owner='TED' AND table_name='TIS_USERS');
SELECT owner, constraint_name, table_name, column_name, position
FROM all_cons_columns WHERE (owner='PGI' AND table_name IN
 ('PI_PI','PI_DD','PI_DDD','PI_MM_LOCK','PI_DD_HIST','PI_DDD_HIST','PGI_KOR','S_KOM'))
 OR (owner='TED' AND table_name='TIS_USERS');
SELECT owner, trigger_name, table_name, status
FROM all_triggers WHERE table_owner='PGI' AND table_name IN
 ('PI_PI','PI_DD','PI_DDD','PI_MM_LOCK','PI_DD_HIST','PI_DDD_HIST');
SELECT sequence_owner, sequence_name, min_value, max_value, increment_by, cache_size, last_number
FROM all_sequences WHERE sequence_owner='PGI' AND sequence_name IN
 ('PI_PI_ID_SEQ','PI_DD_ID_SEQ','PI_DD_HIST_SEQ','PI_DDD_HIST_SEQ');
SELECT owner, table_name, column_name, tablespace_name, securefile, in_row, chunk, retention, cache, logging
FROM all_lobs WHERE owner='PGI' AND table_name IN ('PI_DDD','PI_DD_HIST','PI_DDD_HIST');
SELECT table_schema, table_name, grantee, privilege, grantable
FROM all_tab_privs WHERE table_schema IN ('PGI','TED') AND grantee IN
 ('TED','PGI','TIS_PGI_MES','TIS_PGI_MES_DV','TIS_PGI_MES_VNO')
ORDER BY table_schema, table_name, grantee, privilege;
SELECT table_schema, table_name, column_name, grantee, privilege
FROM all_col_privs WHERE table_schema IN ('PGI','TED') AND grantee IN
 ('TED','PGI','TIS_PGI_MES','TIS_PGI_MES_DV','TIS_PGI_MES_VNO');
SELECT role FROM session_roles;
SELECT privilege FROM session_privs;

-- Export exact definitions with TOAD or DBMS_METADATA as owner.
-- Only execute for objects listed as existing by the inventory.
-- Under PGI only: SELECT DBMS_METADATA.GET_DDL('TABLE','PI_DD','PGI') FROM dual;
-- Under PGI only: SELECT DBMS_METADATA.GET_DDL('TABLE','PI_PI','PGI') FROM dual;
-- Under PGI only: SELECT DBMS_METADATA.GET_DDL('TABLE','PI_DDD','PGI') FROM dual;
-- For views, package specification/body, function, sequences, indexes and triggers,
-- use the same GET_DDL with VIEW, PACKAGE_SPEC, PACKAGE_BODY, FUNCTION,
-- SEQUENCE, INDEX and TRIGGER and exact object names from ALL_OBJECTS.
-- DBA: inspect tablespace free/autoextend, quotas, UNDO/REDO/archive and active writers separately.

-- Exact DDL of existing objects, run as the corresponding owner.
-- Client must display full CLOB values (TOAD CLOB editor or SQL*Plus SET LONG).
SELECT object_name, object_type,
       DBMS_METADATA.GET_DDL(
         CASE object_type WHEN 'PACKAGE' THEN 'PACKAGE_SPEC'
                          WHEN 'PACKAGE BODY' THEN 'PACKAGE_BODY'
                          ELSE object_type END, object_name, owner) AS ddl
FROM all_objects
WHERE owner=SYS_CONTEXT('USERENV','SESSION_USER')
  AND ((owner='PGI' AND object_name IN ('PI_MM_LOCK_PR','PI_MM_PRIP_V','PI_T4_MM_PRIP_V',
      'T4_MRC_ZA_DAN','SLANJE_POGIZV','PI_PI','PI_DD','PI_DDD','PI_MM_LOCK','PI_DD_HIST','PI_DDD_HIST',
      'PGI_KOR','S_KOM','S_VRPD','S_MRC','PI_PI_ID_SEQ','PI_DD_ID_SEQ',
      'PI_DD_HIST_SEQ','PI_DDD_HIST_SEQ','PI_PI_BI','PI_DD_BI','PI_DD_HIST_BI','PI_DDD_HIST_BI'))
   OR (owner='TED' AND object_name IN ('TIS_USERS','TIS_USER_SIFRE','TIS_ROLE_USER','TIS_ROLES')))
  AND object_type IN ('TABLE','VIEW','FUNCTION','PACKAGE','PACKAGE BODY','SEQUENCE','TRIGGER')
ORDER BY object_name, object_type;

SELECT object_name, object_type, status FROM user_objects WHERE status <> 'VALID';
SELECT name, type, line, position, text FROM user_errors ORDER BY name, type, sequence;
SELECT tablespace_name, bytes, max_bytes FROM user_ts_quotas;
SELECT parameter, value FROM nls_database_parameters WHERE parameter IN ('NLS_CHARACTERSET','NLS_NCHAR_CHARACTERSET');
SELECT COUNT(*) AS total_pi_pi FROM PGI.PI_PI;
SELECT COUNT(*) AS total_pi_dd FROM PGI.PI_DD;

-- DBA only, run separately if the account has dictionary privileges.
-- SELECT tablespace_name, segment_space_management, block_size, status
-- FROM dba_tablespaces WHERE tablespace_name IN ('PGITIS','PGITISIND');
-- SELECT tablespace_name, SUM(bytes) free_bytes FROM dba_free_space
-- WHERE tablespace_name IN ('PGITIS','PGITISIND') GROUP BY tablespace_name;
-- SELECT tablespace_name, SUM(bytes) allocated_bytes, SUM(maxbytes) maximum_bytes
-- FROM dba_data_files WHERE tablespace_name IN ('PGITIS','PGITISIND') GROUP BY tablespace_name;
-- SELECT tablespace_name, bytes, max_bytes FROM dba_ts_quotas
-- WHERE username='PGI' AND tablespace_name IN ('PGITIS','PGITISIND');
-- SELECT name,value FROM v$parameter WHERE name IN ('undo_tablespace','undo_retention','db_securefile','compatible');
-- SELECT begin_time,end_time,undoblks,maxquerylen,tuned_undoretention FROM v$undostat ORDER BY begin_time DESC;
-- SELECT group#,bytes,status,archived FROM v$log;
-- SELECT dest_id,status,error FROM v$archive_dest_status WHERE status <> 'INACTIVE';
-- SELECT s.sid,s.serial#,s.username,s.status,s.program FROM v$session s
-- WHERE s.username IN ('PGI','TED') AND s.taddr IS NOT NULL;
-- SELECT grantee,granted_role FROM dba_role_privs START WITH grantee='TED'
-- CONNECT BY NOCYCLE PRIOR granted_role=grantee;

-- Monthly report by commission: exact existing definitions, as the object owner.
SELECT owner, object_name, object_type, status FROM all_objects
WHERE object_name IN ('PI_MM_V','PI_T4_MM_V','PI_TRAJANJE','V_S_OB','TD_NAZIVI')
ORDER BY owner, object_name, object_type;
SELECT owner, table_name, column_name, data_type, data_length, data_precision, data_scale
FROM all_tab_cols WHERE table_name IN ('PI_MM_V','PI_T4_MM_V','V_S_OB','S_VRPD')
ORDER BY owner, table_name, column_id;
SELECT owner, name, type, referenced_owner, referenced_name, referenced_type
FROM all_dependencies WHERE name IN ('PI_MM_V','PI_T4_MM_V','PI_TRAJANJE','TD_NAZIVI','SLANJE_POGIZV')
ORDER BY owner, name, referenced_owner, referenced_name;
SELECT object_name, object_type,
       DBMS_METADATA.GET_DDL(CASE object_type WHEN 'PACKAGE' THEN 'PACKAGE_SPEC'
           WHEN 'PACKAGE BODY' THEN 'PACKAGE_BODY' ELSE object_type END, object_name, owner) ddl
FROM all_objects WHERE owner=SYS_CONTEXT('USERENV','SESSION_USER')
 AND object_name IN ('PI_MM_V','PI_T4_MM_V','PI_TRAJANJE','V_S_OB','TD_NAZIVI')
 AND object_type IN ('VIEW','FUNCTION','PACKAGE','PACKAGE BODY');
-- History lookup: duplicates globally and within point; no active-status filter.
SELECT ID, COUNT(*) n FROM PGI.S_VRPD GROUP BY ID HAVING COUNT(*) > 1;
SELECT ID, ID_S_TIPD, COUNT(*) n FROM PGI.S_VRPD GROUP BY ID, ID_S_TIPD HAVING COUNT(*) > 1;
SELECT ID_S_TIPD, COUNT(*) n, COUNT(NAZIV) named FROM PGI.S_VRPD GROUP BY ID_S_TIPD ORDER BY ID_S_TIPD;
SELECT table_schema, table_name, grantee, privilege FROM all_tab_privs
WHERE table_name IN ('S_VRPD','PI_MM_V','PI_T4_MM_V','PI_TRAJANJE','V_S_OB','TD_NAZIVI')
ORDER BY table_schema, table_name, grantee, privilege;
