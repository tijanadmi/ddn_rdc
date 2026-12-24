-- PGI - Monthly preparation production migration
-- 02_pi_dd.sql
-- Draft: 24.12.2026
-- Run as PGI during an approved maintenance window.
-- All concurrent writes to PI_DD must be stopped.
-- Requires successful migration of PI_PI.

WHENEVER SQLERROR EXIT FAILURE ROLLBACK
WHENEVER OSERROR EXIT FAILURE ROLLBACK

SET SERVEROUTPUT ON
SET AUTOCOMMIT OFF
SET DEFINE ON
SET VERIFY OFF

DEFINE PROD_HOST = "__UNCONFIRMED__"

VARIABLE rows_before NUMBER

PROMPT 01 - Preflight checks

DECLARE
    v_count NUMBER;
BEGIN
    IF '&PROD_HOST' = '__UNCONFIRMED__'
       OR UPPER(NVL(SYS_CONTEXT('USERENV', 'SERVER_HOST'), '?'))
          <> UPPER('&PROD_HOST')
       OR SYS_CONTEXT('USERENV', 'SESSION_USER') <> 'PGI'
    THEN
        RAISE_APPLICATION_ERROR(
            -20001, 'Incorrect database or session user'
        );
    END IF;

    SELECT COUNT(*)
    INTO v_count
    FROM USER_TAB_COLS
    WHERE TABLE_NAME = 'PI_DD'
      AND COLUMN_NAME IN (
          'NAPOMENA_ZAM', 'ID_S_VRPD_ZAM',
          'NAPOMENA_DV', 'ID_S_VRPD_DV', 'TRAJ_DV',
          'NAPOMENA_VNO', 'ID_S_VRPD_VNO', 'TRAJ_VNO',
          'ID_PI_DD', 'ID_PI_PI'
      );

    IF v_count <> 0 THEN
        RAISE_APPLICATION_ERROR(
            -20002, 'Migration columns already exist'
        );
    END IF;

    SELECT COUNT(*)
    INTO v_count
    FROM USER_OBJECTS
    WHERE OBJECT_NAME IN (
        'PI_DD_ID_SEQ',
        'PI_DD_BI',
        'PI_DD_PK',
        'PI_DD_ID_PI_PI_IND'
    );

    IF v_count <> 0 THEN
        RAISE_APPLICATION_ERROR(
            -20003, 'Migration objects already exist'
        );
    END IF;

    SELECT COUNT(*)
    INTO v_count
    FROM USER_CONSTRAINTS
    WHERE (TABLE_NAME = 'PI_DD'
           AND CONSTRAINT_TYPE = 'P')
       OR CONSTRAINT_NAME = 'PI_DD_PK';

    IF v_count <> 0 THEN
        RAISE_APPLICATION_ERROR(
            -20004, 'Unexpected primary key or constraint'
        );
    END IF;

    SELECT COUNT(*)
    INTO v_count
    FROM USER_TRIGGERS
    WHERE TABLE_NAME = 'PI_DD';

    IF v_count <> 0 THEN
        RAISE_APPLICATION_ERROR(
            -20005, 'Unexpected existing triggers'
        );
    END IF;

    SELECT COUNT(*)
    INTO v_count
    FROM USER_CONSTRAINTS
    WHERE TABLE_NAME = 'PI_PI'
      AND CONSTRAINT_NAME = 'PI_PI_PK'
      AND STATUS = 'ENABLED'
      AND VALIDATED = 'VALIDATED';

    IF v_count <> 1 THEN
        RAISE_APPLICATION_ERROR(
            -20006, 'PI_PI migration not completed'
        );
    END IF;

    SELECT COUNT(*)
    INTO :rows_before
    FROM PGI.PI_DD;

    DBMS_OUTPUT.PUT_LINE(
        'Rows before migration: ' || :rows_before
    );
END;
/

SET DEFINE OFF

PROMPT 02 - Add monthly preparation columns

ALTER TABLE PGI.PI_DD ADD (
    NAPOMENA_ZAM    VARCHAR2(3000 BYTE),
    ID_S_VRPD_ZAM   INTEGER,
    NAPOMENA_DV     VARCHAR2(3000 BYTE),
    ID_S_VRPD_DV    INTEGER,
    TRAJ_DV         VARCHAR2(8 BYTE),
    NAPOMENA_VNO    VARCHAR2(3000 BYTE),
    ID_S_VRPD_VNO   INTEGER,
    TRAJ_VNO        VARCHAR2(8 BYTE),
    ID_PI_DD        NUMBER(19) INVISIBLE,
    ID_PI_PI        NUMBER(19) INVISIBLE
);

COMMENT ON COLUMN PGI.PI_DD.ID_PI_DD IS
    'Jedinstveni tehnicki identifikator zapisa dnevnog izvestaja';

COMMENT ON COLUMN PGI.PI_DD.ID_PI_PI IS
    'Identifikator izvornog zapisa pogonskog izvestaja';

COMMENT ON COLUMN PGI.PI_DD.POVEZAN IS
    'DOGAĐAJ KOD KOGA SU POVEZANE OBE STRANE DALEKOVODA (RAD ZAŠTITE)';

PROMPT 03 - Create sequence

CREATE SEQUENCE PGI.PI_DD_ID_SEQ
    START WITH 1
    MAXVALUE 9999999999999999999999999999
    MINVALUE 1
    NOCYCLE
    CACHE 1000
    NOORDER
    NOKEEP
    GLOBAL;

PROMPT 04 - Populate technical identifiers

UPDATE PGI.PI_DD
SET ID_PI_DD = PGI.PI_DD_ID_SEQ.NEXTVAL
WHERE ID_PI_DD IS NULL;

DECLARE
    v_total NUMBER;
    v_populated NUMBER;
BEGIN
    SELECT COUNT(*), COUNT(ID_PI_DD)
    INTO v_total, v_populated
    FROM PGI.PI_DD;

    IF v_total <> :rows_before
       OR v_total <> v_populated
    THEN
        RAISE_APPLICATION_ERROR(
            -20007, 'Backfill verification failed'
        );
    END IF;
END;
/

COMMIT;

PROMPT 05 - Create insert trigger

CREATE OR REPLACE TRIGGER PGI.PI_DD_BI
BEFORE INSERT ON PGI.PI_DD
FOR EACH ROW
BEGIN
    :NEW.ID_PI_DD := PGI.PI_DD_ID_SEQ.NEXTVAL;
END;
/

SHOW ERRORS TRIGGER PGI.PI_DD_BI

DECLARE
    v_count NUMBER;
BEGIN
    SELECT COUNT(*)
    INTO v_count
    FROM USER_OBJECTS
    WHERE OBJECT_NAME = 'PI_DD_BI'
      AND OBJECT_TYPE = 'TRIGGER'
      AND STATUS = 'VALID';

    IF v_count <> 1 THEN
        RAISE_APPLICATION_ERROR(
            -20008, 'Trigger is not valid'
        );
    END IF;
END;
/

PROMPT 06 - Create indexes

CREATE UNIQUE INDEX PGI.PI_DD_PK
ON PGI.PI_DD (ID_PI_DD)
TABLESPACE PGITISIND
PCTFREE 10
INITRANS 2
LOGGING
NOPARALLEL;

CREATE INDEX PGI.PI_DD_ID_PI_PI_IND
ON PGI.PI_DD (ID_PI_PI)
TABLESPACE PGITISIND
PCTFREE 10
INITRANS 2
LOGGING
NOPARALLEL;

PROMPT 07 - Create primary key

ALTER TABLE PGI.PI_DD ADD CONSTRAINT PI_DD_PK
    PRIMARY KEY (ID_PI_DD)
    USING INDEX PGI.PI_DD_PK
    ENABLE VALIDATE;

PROMPT 08 - Final verification

SELECT COUNT(*) AS TOTAL_ROWS,
       COUNT(ID_PI_DD) AS POPULATED_IDS,
       COUNT(DISTINCT ID_PI_DD) AS UNIQUE_IDS,
       COUNT(ID_PI_PI) AS LINKED_SOURCE_IDS
FROM PGI.PI_DD;

SELECT OBJECT_NAME, OBJECT_TYPE, STATUS
FROM USER_OBJECTS
WHERE OBJECT_NAME IN (
    'PI_DD_ID_SEQ',
    'PI_DD_BI',
    'PI_DD_PK',
    'PI_DD_ID_PI_PI_IND'
);

SELECT CONSTRAINT_NAME, STATUS, VALIDATED
FROM USER_CONSTRAINTS
WHERE CONSTRAINT_NAME = 'PI_DD_PK';

SELECT TRIGGER_NAME, STATUS
FROM USER_TRIGGERS
WHERE TRIGGER_NAME = 'PI_DD_BI';

PROMPT Migration PI_DD completed.