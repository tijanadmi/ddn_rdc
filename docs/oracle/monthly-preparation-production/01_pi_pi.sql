-- PGI - Monthly preparation production migration
-- 01_pi_pi.sql
-- Draft: 24.12.2026
-- Run as PGI during an approved maintenance window.
-- All concurrent writes to PI_PI must be stopped.
-- Do not execute before production host confirmation.

WHENEVER SQLERROR EXIT FAILURE ROLLBACK
WHENEVER OSERROR EXIT FAILURE ROLLBACK

SET SQLBLANKLINES ON
SET SERVEROUTPUT ON
SET AUTOCOMMIT OFF
SET DEFINE ON
SET VERIFY OFF

DEFINE PROD_HOST = "__UNCONFIRMED__"
DEFINE PROD_DB_NAME = "__UNCONFIRMED__"
DEFINE PROD_DB_UNIQUE_NAME = "__UNCONFIRMED__"
DEFINE PROD_CON_NAME = "__UNCONFIRMED__"
DEFINE PROD_SERVICE_NAME = "__UNCONFIRMED__"

VARIABLE rows_before NUMBER

PROMPT 01 - Preflight checks

DECLARE
    v_count NUMBER;
BEGIN
    IF NVL('&PROD_HOST', '__UNCONFIRMED__') = '__UNCONFIRMED__'
       OR UPPER(NVL(SYS_CONTEXT('USERENV', 'SERVER_HOST'), '?')) <> UPPER('&PROD_HOST')
       OR NVL('&PROD_DB_NAME', '__UNCONFIRMED__') = '__UNCONFIRMED__'
       OR UPPER(NVL(SYS_CONTEXT('USERENV', 'DB_NAME'), '?')) <> UPPER('&PROD_DB_NAME')
       OR NVL('&PROD_DB_UNIQUE_NAME', '__UNCONFIRMED__') = '__UNCONFIRMED__'
       OR UPPER(NVL(SYS_CONTEXT('USERENV', 'DB_UNIQUE_NAME'), '?')) <> UPPER('&PROD_DB_UNIQUE_NAME')
       OR NVL('&PROD_CON_NAME', '__UNCONFIRMED__') = '__UNCONFIRMED__'
       OR UPPER(NVL(SYS_CONTEXT('USERENV', 'CON_NAME'), '?')) <> UPPER('&PROD_CON_NAME')
       OR NVL('&PROD_SERVICE_NAME', '__UNCONFIRMED__') = '__UNCONFIRMED__'
       OR UPPER(NVL(SYS_CONTEXT('USERENV', 'SERVICE_NAME'), '?')) <> UPPER('&PROD_SERVICE_NAME')
       OR NVL(SYS_CONTEXT('USERENV', 'SESSION_USER'), '?') <> 'PGI'
       OR NVL(SYS_CONTEXT('USERENV', 'CURRENT_SCHEMA'), '?') <> 'PGI'
    THEN
        RAISE_APPLICATION_ERROR(
            -20001, 'Incorrect database or session user'
        );
    END IF;

    SELECT COUNT(*)
    INTO v_count
    FROM USER_TAB_COLS
    WHERE TABLE_NAME = 'PI_PI'
      AND COLUMN_NAME = 'ID_PI_PI';

    IF v_count <> 0 THEN
        RAISE_APPLICATION_ERROR(
            -20002, 'ID_PI_PI already exists'
        );
    END IF;

    SELECT COUNT(*)
    INTO v_count
    FROM USER_OBJECTS
    WHERE OBJECT_NAME IN (
        'PI_PI_ID_SEQ', 'PI_PI_BI', 'PI_PI_PK'
    );

    IF v_count <> 0 THEN
        RAISE_APPLICATION_ERROR(
            -20003, 'Migration objects already exist'
        );
    END IF;

    SELECT COUNT(*)
    INTO v_count
    FROM USER_CONSTRAINTS
    WHERE (TABLE_NAME = 'PI_PI'
           AND CONSTRAINT_TYPE = 'P')
       OR CONSTRAINT_NAME = 'PI_PI_PK';

    IF v_count <> 0 THEN
        RAISE_APPLICATION_ERROR(
            -20004, 'Unexpected primary key or constraint'
        );
    END IF;

    SELECT COUNT(*)
    INTO v_count
    FROM USER_TRIGGERS
    WHERE TABLE_NAME = 'PI_PI';

    IF v_count <> 0 THEN
        RAISE_APPLICATION_ERROR(
            -20005, 'Unexpected existing triggers'
        );
    END IF;

    SELECT COUNT(*)
    INTO :rows_before
    FROM PGI.PI_PI;

    DBMS_OUTPUT.PUT_LINE(
        'Rows before migration: ' || :rows_before
    );
END;
/

SET DEFINE OFF

PROMPT 02 - Add invisible technical identifier

ALTER TABLE PGI.PI_PI ADD (
    ID_PI_PI NUMBER(19) INVISIBLE
);

COMMENT ON COLUMN PGI.PI_PI.ID_PI_PI IS
    'Jedinstveni tehnicki identifikator zapisa pogonskog izvestaja';

PROMPT 03 - Create sequence

CREATE SEQUENCE PGI.PI_PI_ID_SEQ
    START WITH 1
    MAXVALUE 9999999999999999999
    MINVALUE 1
    NOCYCLE
    CACHE 1000
    NOORDER
    NOKEEP
    GLOBAL;

PROMPT 04 - Populate existing records

UPDATE PGI.PI_PI
SET ID_PI_PI = PGI.PI_PI_ID_SEQ.NEXTVAL
WHERE ID_PI_PI IS NULL;

DECLARE
    v_total NUMBER;
    v_populated NUMBER;
BEGIN
    SELECT COUNT(*), COUNT(ID_PI_PI)
    INTO v_total, v_populated
    FROM PGI.PI_PI;

    IF v_total <> :rows_before
       OR v_total <> v_populated
    THEN
        RAISE_APPLICATION_ERROR(
            -20006, 'Backfill verification failed'
        );
    END IF;
END;
/

COMMIT;

PROMPT 05 - Create insert trigger

CREATE OR REPLACE TRIGGER PGI.PI_PI_BI
BEFORE INSERT ON PGI.PI_PI
FOR EACH ROW
BEGIN
    :NEW.ID_PI_PI := PGI.PI_PI_ID_SEQ.NEXTVAL;
END;
/

SHOW ERRORS TRIGGER PGI.PI_PI_BI

DECLARE
    v_count NUMBER;
BEGIN
    SELECT COUNT(*)
    INTO v_count
    FROM USER_OBJECTS
    WHERE OBJECT_NAME = 'PI_PI_BI'
      AND OBJECT_TYPE = 'TRIGGER'
      AND STATUS = 'VALID'
      AND EXISTS (SELECT 1 FROM USER_TRIGGERS t
                  WHERE t.TRIGGER_NAME = USER_OBJECTS.OBJECT_NAME
                    AND t.STATUS = 'ENABLED');

    IF v_count <> 1 THEN
        RAISE_APPLICATION_ERROR(
            -20007, 'Trigger is not valid'
        );
    END IF;
END;
/

PROMPT 06 - Create unique index

CREATE UNIQUE INDEX PGI.PI_PI_PK
ON PGI.PI_PI (ID_PI_PI)
TABLESPACE PGITISIND
PCTFREE 10
INITRANS 2
LOGGING
NOPARALLEL;

PROMPT 07 - Create primary key

ALTER TABLE PGI.PI_PI ADD CONSTRAINT PI_PI_PK
    PRIMARY KEY (ID_PI_PI)
    USING INDEX PGI.PI_PI_PK
    ENABLE VALIDATE;

PROMPT 08 - Final verification

SELECT COUNT(*) AS TOTAL_ROWS,
       COUNT(ID_PI_PI) AS POPULATED_IDS,
       COUNT(DISTINCT ID_PI_PI) AS UNIQUE_IDS
FROM PGI.PI_PI;

SELECT OBJECT_NAME, OBJECT_TYPE, STATUS
FROM USER_OBJECTS
WHERE OBJECT_NAME IN (
    'PI_PI_ID_SEQ',
    'PI_PI_BI',
    'PI_PI_PK'
);

SELECT CONSTRAINT_NAME, STATUS, VALIDATED
FROM USER_CONSTRAINTS
WHERE CONSTRAINT_NAME = 'PI_PI_PK';

SELECT TRIGGER_NAME, STATUS
FROM USER_TRIGGERS
WHERE TRIGGER_NAME = 'PI_PI_BI';

PROMPT Migration PI_PI completed.