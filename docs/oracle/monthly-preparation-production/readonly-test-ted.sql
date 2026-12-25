-- TEST EMSDB19CTEST / TED
-- Run this SELECT separately first. Continue only after identity confirmation.
SELECT SYS_CONTEXT('USERENV','DB_NAME') db_name,
 SYS_CONTEXT('USERENV','DB_UNIQUE_NAME') db_unique_name,
 SYS_CONTEXT('USERENV','CON_NAME') con_name,
 SYS_CONTEXT('USERENV','SERVICE_NAME') service_name,
 SYS_CONTEXT('USERENV','SERVER_HOST') server_host,
 SYS_CONTEXT('USERENV','SESSION_USER') session_user,
 CASE WHEN UPPER(SYS_CONTEXT('USERENV','SESSION_USER'))='TED'
 AND UPPER(SYS_CONTEXT('USERENV','DB_NAME'))='EMSDB'
 AND UPPER(SYS_CONTEXT('USERENV','DB_UNIQUE_NAME'))='EMSCDB'
 AND UPPER(SYS_CONTEXT('USERENV','CON_NAME'))='EMSDB'
 AND UPPER(SYS_CONTEXT('USERENV','SERVICE_NAME'))='EMSDB.EMS.LOCAL'
 AND UPPER(SYS_CONTEXT('USERENV','SERVER_HOST'))='EMSDB19CTEST'
 THEN 'MATCH' ELSE 'STOP' END identity_check
FROM dual;

-- Run remaining SELECTs separately after the identity check.
-- Also run the applicable SELECT sections of inventory.sql; omit large counts
-- unless approved on PROD. Missing objects or privileges are findings.
SELECT owner, object_name, object_type, status FROM all_objects
WHERE object_name IN ('PI_PI','PI_DD','PI_DDD','PI_MM_LOCK','PI_MM_LOCK_PR','PI_MM_PRIP_V','PI_T4_MM_PRIP_V','PI_MM_V','PI_T4_MM_V','PI_DD_HIST','PI_DDD_HIST','PI_TRAJANJE','T4_MRC_ZA_DAN','SLANJE_POGIZV','V_S_OB','TD_NAZIVI','PGI_KOR','S_KOM','S_VRPD','S_MRC','S_TIPD','V_S_POLJE_SVA_AP','TIS_USERS','TIS_USER_SIFRE','TIS_ROLE_USER','TIS_ROLES') ORDER BY owner, object_name, object_type;

SELECT owner, synonym_name, table_owner, table_name, db_link FROM all_synonyms
WHERE synonym_name IN ('PI_PI','PI_DD','PI_DDD','PI_MM_LOCK','PI_MM_LOCK_PR','PI_MM_PRIP_V','PI_T4_MM_PRIP_V','PI_MM_V','PI_T4_MM_V','PI_DD_HIST','PI_DDD_HIST','PI_TRAJANJE','T4_MRC_ZA_DAN','SLANJE_POGIZV','V_S_OB','TD_NAZIVI','PGI_KOR','S_KOM','S_VRPD','S_MRC','S_TIPD','V_S_POLJE_SVA_AP','TIS_USERS','TIS_USER_SIFRE','TIS_ROLE_USER','TIS_ROLES') AND owner IN ('PGI','TED','PUBLIC')
ORDER BY owner, synonym_name;

SELECT DISTINCT owner, name, type, referenced_owner, referenced_name, referenced_type
FROM all_dependencies
START WITH owner IN ('PGI','TED') AND name IN ('PI_PI','PI_DD','PI_DDD','PI_MM_LOCK','PI_MM_LOCK_PR','PI_MM_PRIP_V','PI_T4_MM_PRIP_V','PI_MM_V','PI_T4_MM_V','PI_DD_HIST','PI_DDD_HIST','PI_TRAJANJE','T4_MRC_ZA_DAN','SLANJE_POGIZV','V_S_OB','TD_NAZIVI','PGI_KOR','S_KOM','S_VRPD','S_MRC','S_TIPD','V_S_POLJE_SVA_AP','TIS_USERS','TIS_USER_SIFRE','TIS_ROLE_USER','TIS_ROLES')
CONNECT BY NOCYCLE PRIOR referenced_owner=owner AND PRIOR referenced_name=name
 AND PRIOR referenced_type=type
ORDER BY owner,name,type,referenced_owner,referenced_name;

SELECT owner, table_name, column_id, column_name, data_type, data_length,
 data_precision, data_scale, char_length, char_used, nullable
FROM all_tab_columns WHERE owner IN ('PGI','TED') AND table_name IN ('PI_PI','PI_DD','PI_DDD','PI_MM_LOCK','PI_MM_LOCK_PR','PI_MM_PRIP_V','PI_T4_MM_PRIP_V','PI_MM_V','PI_T4_MM_V','PI_DD_HIST','PI_DDD_HIST','PI_TRAJANJE','T4_MRC_ZA_DAN','SLANJE_POGIZV','V_S_OB','TD_NAZIVI','PGI_KOR','S_KOM','S_VRPD','S_MRC','S_TIPD','V_S_POLJE_SVA_AP','TIS_USERS','TIS_USER_SIFRE','TIS_ROLE_USER','TIS_ROLES')
ORDER BY owner,table_name,column_id;

SELECT index_owner,index_name,table_owner,table_name,column_position,column_name,descend
FROM all_ind_columns WHERE table_owner IN ('PGI','TED') AND table_name IN ('PI_PI','PI_DD','PI_DDD','PI_MM_LOCK','PI_MM_LOCK_PR','PI_MM_PRIP_V','PI_T4_MM_PRIP_V','PI_MM_V','PI_T4_MM_V','PI_DD_HIST','PI_DDD_HIST','PI_TRAJANJE','T4_MRC_ZA_DAN','SLANJE_POGIZV','V_S_OB','TD_NAZIVI','PGI_KOR','S_KOM','S_VRPD','S_MRC','S_TIPD','V_S_POLJE_SVA_AP','TIS_USERS','TIS_USER_SIFRE','TIS_ROLE_USER','TIS_ROLES')
ORDER BY index_owner,index_name,column_position;

SELECT table_schema,table_name,grantee,privilege,grantable FROM all_tab_privs
WHERE table_schema IN ('PGI','TED') AND table_name IN ('PI_PI','PI_DD','PI_DDD','PI_MM_LOCK','PI_MM_LOCK_PR','PI_MM_PRIP_V','PI_T4_MM_PRIP_V','PI_MM_V','PI_T4_MM_V','PI_DD_HIST','PI_DDD_HIST','PI_TRAJANJE','T4_MRC_ZA_DAN','SLANJE_POGIZV','V_S_OB','TD_NAZIVI','PGI_KOR','S_KOM','S_VRPD','S_MRC','S_TIPD','V_S_POLJE_SVA_AP','TIS_USERS','TIS_USER_SIFRE','TIS_ROLE_USER','TIS_ROLES')
ORDER BY table_schema,table_name,grantee,privilege;

SELECT role FROM session_roles ORDER BY role;
SELECT privilege FROM session_privs ORDER BY privilege;
SELECT role,owner,table_name,column_name,privilege FROM role_tab_privs
WHERE role IN (SELECT role FROM session_roles) AND table_name IN ('PI_PI','PI_DD','PI_DDD','PI_MM_LOCK','PI_MM_LOCK_PR','PI_MM_PRIP_V','PI_T4_MM_PRIP_V','PI_MM_V','PI_T4_MM_V','PI_DD_HIST','PI_DDD_HIST','PI_TRAJANJE','T4_MRC_ZA_DAN','SLANJE_POGIZV','V_S_OB','TD_NAZIVI','PGI_KOR','S_KOM','S_VRPD','S_MRC','S_TIPD','V_S_POLJE_SVA_AP','TIS_USERS','TIS_USER_SIFRE','TIS_ROLE_USER','TIS_ROLES')
ORDER BY role,owner,table_name,privilege;
-- Export full CLOB DDL through the TOAD CLOB editor, without truncation.
SELECT object_name,object_type,
 DBMS_METADATA.GET_DDL(CASE object_type WHEN 'PACKAGE' THEN 'PACKAGE_SPEC'
 WHEN 'PACKAGE BODY' THEN 'PACKAGE_BODY' ELSE object_type END,object_name,owner) ddl
FROM all_objects WHERE owner=SYS_CONTEXT('USERENV','SESSION_USER')
AND object_name IN ('PI_PI','PI_DD','PI_DDD','PI_MM_LOCK','PI_MM_LOCK_PR','PI_MM_PRIP_V','PI_T4_MM_PRIP_V','PI_MM_V','PI_T4_MM_V','PI_DD_HIST','PI_DDD_HIST','PI_TRAJANJE','T4_MRC_ZA_DAN','SLANJE_POGIZV','V_S_OB','TD_NAZIVI','PGI_KOR','S_KOM','S_VRPD','S_MRC','S_TIPD','V_S_POLJE_SVA_AP','TIS_USERS','TIS_USER_SIFRE','TIS_ROLE_USER','TIS_ROLES')
AND object_type IN ('TABLE','VIEW','FUNCTION','PACKAGE','PACKAGE BODY','PROCEDURE','SYNONYM')
ORDER BY object_name,object_type;

SELECT trigger_name,table_name,status,
 DBMS_METADATA.GET_DDL('TRIGGER',trigger_name,owner) ddl
FROM all_triggers WHERE owner=SYS_CONTEXT('USERENV','SESSION_USER')
AND table_name IN ('PI_PI','PI_DD','PI_DDD','PI_MM_LOCK','PI_MM_LOCK_PR','PI_MM_PRIP_V','PI_T4_MM_PRIP_V','PI_MM_V','PI_T4_MM_V','PI_DD_HIST','PI_DDD_HIST','PI_TRAJANJE','T4_MRC_ZA_DAN','SLANJE_POGIZV','V_S_OB','TD_NAZIVI','PGI_KOR','S_KOM','S_VRPD','S_MRC','S_TIPD','V_S_POLJE_SVA_AP','TIS_USERS','TIS_USER_SIFRE','TIS_ROLE_USER','TIS_ROLES') ORDER BY table_name,trigger_name;

SELECT sequence_name, DBMS_METADATA.GET_DDL('SEQUENCE',sequence_name,sequence_owner) ddl
FROM all_sequences WHERE sequence_owner=SYS_CONTEXT('USERENV','SESSION_USER')
AND sequence_name LIKE 'PI_%' ORDER BY sequence_name;
-- Execute individually only if the objects/columns were confirmed above.
SELECT ID, ID_S_TIPD, COUNT(*) n FROM PGI.S_VRPD GROUP BY ID,ID_S_TIPD HAVING COUNT(*)>1;
SELECT ID_S_TIPD, COUNT(*) n, COUNT(NAZIV) named FROM PGI.S_VRPD GROUP BY ID_S_TIPD ORDER BY ID_S_TIPD;
SELECT * FROM PGI.S_KOM WHERE 1=0;
-- Parse-only projections: no rows returned, no business function invoked.
SELECT * FROM PGI.PI_MM_V WHERE 1=0;
SELECT * FROM PGI.PI_T4_MM_V WHERE 1=0;
SELECT * FROM PGI.PI_MM_PRIP_V WHERE 1=0;
SELECT * FROM PGI.PI_T4_MM_PRIP_V WHERE 1=0;
SELECT ID_PI_DD, DATIZM, ID_OPERACIJE FROM PGI.PI_DD_HIST WHERE 1=0;
SELECT DATIZV, DATIZM, ID_OPERACIJE FROM PGI.PI_DDD_HIST WHERE 1=0;
SELECT ID FROM TED.TIS_USERS WHERE 1=0;
-- Retained fixture: read-only inventory, no cleanup authorisation.
SELECT 'PI_DDD' object_name,COUNT(*) n FROM PGI.PI_DDD WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
UNION ALL SELECT 'PI_DD',COUNT(*) FROM PGI.PI_DD WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
UNION ALL SELECT 'PI_DDD_HIST',COUNT(*) FROM PGI.PI_DDD_HIST WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01';
SELECT h.ID_OPERACIJE, h.ID_USER,h.ID_KOR,h.ID_S_KOM, COUNT(*) n
FROM PGI.PI_DD_HIST h JOIN PGI.PI_DD d ON d.ID_PI_DD=h.ID_PI_DD
WHERE d.DATIZV>=DATE '2099-07-01' AND d.DATIZV<DATE '2099-08-01'
GROUP BY h.ID_OPERACIJE,h.ID_USER,h.ID_KOR,h.ID_S_KOM ORDER BY h.ID_OPERACIJE;
SELECT ID_OPERACIJE,ID_USER,ID_KOR,ID_S_KOM,COUNT(*) n FROM PGI.PI_DDD_HIST
WHERE DATIZV>=DATE '2099-07-01' AND DATIZV<DATE '2099-08-01'
GROUP BY ID_OPERACIJE,ID_USER,ID_KOR,ID_S_KOM ORDER BY ID_OPERACIJE;
