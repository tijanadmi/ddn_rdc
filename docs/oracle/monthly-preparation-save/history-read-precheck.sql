-- 91.8.B read-only preflight. Run under TED in the confirmed Oracle test
-- environment. Stop if the identity below does not match EMSDB19CTEST.
SELECT SYS_CONTEXT('USERENV', 'DB_NAME') AS db_name,
       SYS_CONTEXT('USERENV', 'DB_UNIQUE_NAME') AS db_unique_name,
       SYS_CONTEXT('USERENV', 'CON_NAME') AS con_name,
       SYS_CONTEXT('USERENV', 'SERVICE_NAME') AS service_name,
       SYS_CONTEXT('USERENV', 'SERVER_HOST') AS server_host,
       SYS_CONTEXT('USERENV', 'SESSION_USER') AS session_user
FROM dual;

SELECT owner, table_name, column_id, column_name, data_type,
       data_precision, data_scale, data_length, char_used, nullable
FROM all_tab_columns
WHERE owner = 'PGI' AND table_name IN ('PI_DD_HIST', 'PI_DDD_HIST')
ORDER BY table_name, column_id;

SELECT i.table_owner, i.table_name, i.owner AS index_owner, i.index_name,
       i.uniqueness, i.index_type, i.status, i.visibility,
       c.column_position, c.column_name, c.descend
FROM all_indexes i
JOIN all_ind_columns c ON c.index_owner = i.owner AND c.index_name = i.index_name
WHERE i.table_owner = 'PGI' AND i.table_name IN ('PI_DD_HIST', 'PI_DDD_HIST')
ORDER BY i.table_name, i.index_name, c.column_position;

SELECT e.index_owner, e.index_name, e.table_name, e.column_position, e.column_expression
FROM all_ind_expressions e
WHERE e.table_owner = 'PGI' AND e.table_name IN ('PI_DD_HIST', 'PI_DDD_HIST')
ORDER BY e.table_name, e.index_name, e.column_position;

-- Visible explicit grants. Owner and system privileges need not appear here.
SELECT table_schema, table_name, grantee, privilege, grantor
FROM all_tab_privs
WHERE privilege IN ('SELECT', 'READ')
  AND (grantee IN (SYS_CONTEXT('USERENV', 'SESSION_USER'), 'PUBLIC')
       OR grantee IN (SELECT role FROM session_roles))
  AND ((table_schema = 'PGI' AND table_name IN
          ('PI_DD_HIST', 'PI_DDD_HIST', 'S_KOM', 'PI_MM_PRIP_V', 'PI_T4_MM_PRIP_V'))
       OR (table_schema = 'TED' AND table_name = 'TIS_USERS'))
ORDER BY table_schema, table_name, grantee, privilege;

-- Effective read privilege / column compatibility. Each statement must
-- succeed with zero rows. No fixture or CLOB content is read or changed.
SELECT id, id_pi_dd, id_operacije, datizm,
       TO_CHAR(SYS_EXTRACT_UTC(datizm), 'YYYY-MM-DD"T"HH24:MI:SS.FF6"Z"') AS utc_stamp,
       stara_vrednost, nova_vrednost, id_user, id_kor, id_s_kom, naziv_polja, izvor
FROM PGI.PI_DD_HIST WHERE 1 = 0;

SELECT id, datizv, id_s_tipd, id1, id_operacije, datizm,
       TO_CHAR(SYS_EXTRACT_UTC(datizm), 'YYYY-MM-DD"T"HH24:MI:SS.FF6"Z"') AS utc_stamp,
       stara_vrednost, nova_vrednost, id_user, id_kor, id_s_kom, naziv_polja, izvor
FROM PGI.PI_DDD_HIST WHERE 1 = 0;

SELECT id, full_name, username FROM TED.TIS_USERS WHERE 1 = 0;
SELECT id, sifra, naziv FROM PGI.S_KOM WHERE 1 = 0;
SELECT datizv, id_s_tipd, id1, id_pi_dd, vrezav FROM PGI.PI_MM_PRIP_V WHERE 1 = 0;
SELECT datizv, id_s_tipd, id1 FROM PGI.PI_T4_MM_PRIP_V WHERE 1 = 0;
