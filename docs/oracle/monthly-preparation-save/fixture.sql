DECLARE
    -- TOAD F9 inputs: supply these seven binds in the Variables dialog.
    action_name CONSTANT VARCHAR2(12) := :fixture_action;
    period_input CONSTANT VARCHAR2(7) := :fixture_period;
    run_id_input CONSTANT VARCHAR2(14) := :fixture_run_id;
    approval_input CONSTANT VARCHAR2(40) := :fixture_approve;
    item_ids_input CONSTANT VARCHAR2(139) := :fixture_item_ids;
    operations_input CONSTANT VARCHAR2(4000) := :fixture_operations;
    exceptions_input CONSTANT VARCHAR2(4000) := :fixture_history_exceptions;
    validate_cleanup CONSTANT BOOLEAN := action_name = 'CHECK_PURGE';
    uuid_pattern CONSTANT VARCHAR2(80) := '[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}';
    group_total CONSTANT PLS_INTEGER := 6;
    item_total CONSTANT PLS_INTEGER := 7;
    month_start DATE;
    month_end DATE;
    stamp DATE;
    item_count NUMBER;
    group_count NUMBER;
    n NUMBER;
    text_value CLOB;
    row_text CLOB;
    mrc_label VARCHAR2(4000);
    expected_mrc VARCHAR2(4000);
    TYPE dates IS TABLE OF DATE INDEX BY PLS_INTEGER;
    TYPE numbers IS TABLE OF NUMBER INDEX BY PLS_INTEGER;
    TYPE operation_ids IS TABLE OF VARCHAR2(36) INDEX BY PLS_INTEGER;
    TYPE history_rowids IS TABLE OF UROWID INDEX BY PLS_INTEGER;
    report_date dates;
    starts_at dates;
    ends_at dates;
    duration_until dates;
    durations operation_ids;
    calculated_duration VARCHAR2(128);
    TYPE exception_record IS RECORD (user_id NUMBER, kor_id NUMBER, kom_id NUMBER, seen BOOLEAN);
    TYPE exception_map IS TABLE OF exception_record INDEX BY VARCHAR2(36);
    approved_identities exception_map;
    points numbers;
    item_group numbers;
    physical_id numbers;
    event_type numbers;
    detail_no numbers;
    PROCEDURE demand(ok BOOLEAN, stage VARCHAR2) IS
    BEGIN
        IF ok IS NULL OR NOT ok THEN
            RAISE_APPLICATION_ERROR(-20850, 'Fixture refused: ' || stage);
        END IF;
    END;
    PROCEDURE identity(field VARCHAR2, expected VARCHAR2) IS
    BEGIN
        demand(UPPER(SYS_CONTEXT('USERENV', field)) = UPPER(expected), field);
    END;
    PROCEDURE no_locks IS
    BEGIN
        SELECT COUNT(*) INTO n FROM PGI.PI_MM_LOCK WHERE PERIOD = month_start;
        demand(n = 0, 'reserved month contains a lock');
    END;
    PROCEDURE inventory IS
    BEGIN
        SELECT COUNT(*) INTO group_count FROM PGI.PI_DDD
        WHERE DATIZV >= month_start AND DATIZV < month_end;
        SELECT COUNT(*) INTO item_count FROM PGI.PI_DD
        WHERE DATIZV >= month_start AND DATIZV < month_end;
    END;
    PROCEDURE resolve_owned IS
    BEGIN
        inventory;
        demand(group_count = group_total AND item_count = item_total, 'unexpected month inventory');
        FOR i IN 1..group_total LOOP
            SELECT COUNT(*) INTO n FROM PGI.PI_DDD
            WHERE DATIZV = report_date(i) AND ID_S_TIPD = points(i)
              AND ID1 = 90+i AND DATPRI = stamp;
            demand(n = 1, 'group ownership');
        END LOOP;
        FOR i IN 1..item_total LOOP
            SELECT COUNT(*), MIN(ID_PI_DD) INTO n, physical_id(i) FROM PGI.PI_DD
            WHERE DATIZV = report_date(item_group(i)) AND ID_S_TIPD = points(item_group(i))
              AND ID1 = 90+item_group(i) AND DATPRI = stamp
              AND DECODE(VREPOC, starts_at(i), 1, 0) = 1
              AND (ID_S_TIPD <> 3 OR (DECODE(VREZAV, ends_at(i), 1, 0) = 1 AND TRAJ = durations(i)))
              AND DECODE(ID2, detail_no(i), 1, 0) = 1
              AND (ID_S_TIPD <> 4 OR (ID_S_VRPD = 12 AND ID_S_MRC = 6));
            demand(n = 1, 'item ownership');
        END LOOP;
    END;
    PROCEDURE view_counts IS
        groups_found NUMBER;
        items_found NUMBER;
    BEGIN
        FOR point IN 1..3 LOOP
            SELECT COUNT(*), COUNT(DISTINCT ID1) INTO items_found, groups_found
            FROM PGI.PI_MM_PRIP_V
            WHERE DATIZV >= month_start AND DATIZV < month_end AND ID_S_TIPD = point
              AND (point <> 3 OR VREZAV IS NOT NULL OR DATIZV >= month_end-1);
            demand(groups_found = CASE WHEN point = 3 THEN 2 ELSE 1 END
               AND items_found = CASE WHEN point = 2 THEN 1 ELSE 2 END, 'T1-T3 view counts');
            DBMS_OUTPUT.PUT_LINE('VIEW|' || point || '|' || groups_found || '|' || items_found);
        END LOOP;
        SELECT TRIM(NAZIV) INTO expected_mrc FROM TED.S_MRC WHERE ID = 6;
        demand(expected_mrc IS NOT NULL, 'expected T4 dispatch center name');
        SELECT COUNT(*) INTO n FROM PGI.PI_T4_MM_PRIP_V
        WHERE DATIZV = report_date(6) AND ID_S_TIPD = 4 AND ID1 = 96 AND TRIM(MRC) = expected_mrc;
        demand(n = 1, 'T4 view / MRC');
        DBMS_OUTPUT.PUT_LINE('T4_MRC|' || expected_mrc);
        DBMS_OUTPUT.PUT_LINE('VIEW|4|1|0');
    END;
    PROCEDURE parse_exceptions IS
        entry VARCHAR2(200);
        operation_id VARCHAR2(36);
    BEGIN
        FOR i IN 1..REGEXP_COUNT(exceptions_input, ',')+1 LOOP
            entry := REGEXP_SUBSTR(exceptions_input, '[^,]+', 1, i);
            demand(REGEXP_LIKE(entry, '^2099-(06|07)\|[0-9]{14}\|' || uuid_pattern ||
                '(\|[1-9][0-9]{0,18}){2}\|[1-8]$', 'c'), 'invalid identity exception');
            demand(REGEXP_SUBSTR(entry, '[^|]+', 1, 1) = period_input
                AND REGEXP_SUBSTR(entry, '[^|]+', 1, 2) = run_id_input, 'exception scope');
            operation_id := REGEXP_SUBSTR(entry, '[^|]+', 1, 3);
            demand(INSTR(',' || operations_input || ',', ',' || operation_id || ',') > 0
                AND NOT approved_identities.EXISTS(operation_id), 'exception operation not listed or duplicated');
            approved_identities(operation_id).user_id := TO_NUMBER(REGEXP_SUBSTR(entry, '[^|]+', 1, 4));
            approved_identities(operation_id).kor_id := TO_NUMBER(REGEXP_SUBSTR(entry, '[^|]+', 1, 5));
            approved_identities(operation_id).kom_id := TO_NUMBER(REGEXP_SUBSTR(entry, '[^|]+', 1, 6));
            approved_identities(operation_id).seen := FALSE;
        END LOOP;
    END;
    PROCEDURE histories(remove_rows BOOLEAN, check_manifest BOOLEAN DEFAULT FALSE) IS
        group_rows history_rowids;
        item_rows history_rowids;
        group_operations operation_ids;
        item_operations operation_ids;
        group_date DATE;
        group_point NUMBER;
        exception_id VARCHAR2(36);
    BEGIN
        -- Inspect every history row before issuing any delete.
        FOR i IN 1..item_total LOOP
            group_date := NULL;
            group_point := NULL;
            IF i <= group_total THEN
                group_date := report_date(i);
                group_point := points(i);
            END IF;
            FOR h IN (
                SELECT ROWID AS history_row, 1 AS group_row, ID_USER, ID_KOR, ID_S_KOM, IZVOR, TIP_AKCIJE, ID_OPERACIJE
                FROM PGI.PI_DDD_HIST
                WHERE DATIZV = group_date AND ID_S_TIPD = group_point AND ID1 = 90+i
                UNION ALL
                SELECT ROWID, 0, ID_USER, ID_KOR, ID_S_KOM, IZVOR, TIP_AKCIJE, ID_OPERACIJE
                FROM PGI.PI_DD_HIST WHERE ID_PI_DD = physical_id(i)
            ) LOOP
                demand((remove_rows OR check_manifest) AND h.izvor = 'WEB' AND h.tip_akcije = 'U'
                    AND REGEXP_LIKE(h.id_operacije, '^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$', 'c')
                    AND INSTR(',' || operations_input || ',', ',' || h.id_operacije || ',') > 0, 'unexpected history');
                IF approved_identities.EXISTS(h.id_operacije) THEN
                    demand(h.id_user = approved_identities(h.id_operacije).user_id
                        AND h.id_kor = approved_identities(h.id_operacije).kor_id
                        AND h.id_s_kom = approved_identities(h.id_operacije).kom_id, 'history identity exception mismatch');
                    approved_identities(h.id_operacije).seen := TRUE;
                ELSE
                    demand((h.id_user = 1 AND h.id_kor = 311 AND h.id_s_kom = 2)
                      OR (h.id_user = 3 AND h.id_kor = 288 AND h.id_s_kom = 2)
                      OR (h.id_user = 2 AND h.id_kor = 92 AND h.id_s_kom = 3)
                      OR (h.id_user = 4 AND h.id_kor = 10 AND h.id_s_kom = 4), 'unexpected history identity');
                END IF;
                IF h.group_row = 1 THEN
                    group_rows(group_rows.COUNT+1) := h.history_row;
                    group_operations(group_rows.COUNT) := h.id_operacije;
                ELSE
                    item_rows(item_rows.COUNT+1) := h.history_row;
                    item_operations(item_rows.COUNT) := h.id_operacije;
                END IF;
                DBMS_OUTPUT.PUT_LINE('OPERATION|' || h.id_operacije);
            END LOOP;
        END LOOP;
        IF remove_rows OR check_manifest THEN
            exception_id := approved_identities.FIRST;
            WHILE exception_id IS NOT NULL LOOP
                demand(approved_identities(exception_id).seen, 'unused history identity exception');
                exception_id := approved_identities.NEXT(exception_id);
            END LOOP;
        END IF;
        IF remove_rows OR check_manifest THEN
            SELECT COUNT(*) INTO n FROM PGI.PI_DDD_HIST
            WHERE DATIZV >= month_start AND DATIZV < month_end;
            demand(n = group_rows.COUNT, 'unexpected group history inventory');
        END IF;
        IF check_manifest THEN
            DBMS_OUTPUT.PUT_LINE('HISTORY|' || group_rows.COUNT || '|' || item_rows.COUNT);
            RETURN;
        END IF;
        IF remove_rows THEN
            FOR i IN 1..item_rows.COUNT LOOP
                EXECUTE IMMEDIATE 'DELETE FROM PGI.PI_DD_HIST WHERE ROWID = :history_row AND ID_OPERACIJE = :operation_id'
                    USING item_rows(i), item_operations(i);
                demand(SQL%ROWCOUNT = 1, 'item history delete count');
            END LOOP;
            FOR i IN 1..group_rows.COUNT LOOP
                EXECUTE IMMEDIATE 'DELETE FROM PGI.PI_DDD_HIST WHERE ROWID = :history_row AND ID_OPERACIJE = :operation_id'
                    USING group_rows(i), group_operations(i);
                demand(SQL%ROWCOUNT = 1, 'group history delete count');
            END LOOP;
        END IF;
        FOR i IN 1..item_total LOOP
            SELECT COUNT(*) INTO n FROM PGI.PI_DD_HIST WHERE ID_PI_DD = physical_id(i);
            demand(n = 0, 'remaining item history');
        END LOOP;
        SELECT COUNT(*) INTO n FROM PGI.PI_DDD_HIST
        WHERE DATIZV >= month_start AND DATIZV < month_end;
        demand(n = 0, 'remaining group history');
        DBMS_OUTPUT.PUT_LINE('HISTORY|' || group_rows.COUNT || '|' || item_rows.COUNT);
    END;
BEGIN
    identity('DB_NAME', 'EMSDB');
    identity('DB_UNIQUE_NAME', 'emscdb');
    identity('CON_NAME', 'EMSDB');
    identity('SERVICE_NAME', 'emsdb.ems.local');
    identity('SERVER_HOST', 'emsdb19ctest');
    demand(exceptions_input IS NULL OR action_name IN ('CLEANUP', 'CHECK_PURGE'), 'identity exceptions require CLEANUP');
    IF action_name IN ('CREATE', 'CLEANUP', 'CHECK_PURGE') THEN
        identity('SESSION_USER', 'PGI');
        demand(approval_input = CASE WHEN validate_cleanup THEN 'CLEANUP' ELSE action_name END || '_TEST_FIXTURE' ||
            CASE WHEN exceptions_input IS NOT NULL THEN '_WITH_IDENTITIES' END, 'explicit approval');
    ELSIF action_name = 'PRECHECK' THEN
        identity('SESSION_USER', 'PGI');
    ELSE
        demand(action_name IN ('VERIFY', 'RECOVER', 'POSTCHECK'), 'invalid action');
        demand(UPPER(SYS_CONTEXT('USERENV', 'SESSION_USER')) IN ('TED', 'PGI'), 'SESSION_USER');
    END IF;
    demand(period_input IN ('2099-06', '2099-07'), 'reserved period');
    demand(REGEXP_LIKE(run_id_input, '^[0-9]{14}$'), 'run identifier');
    demand(action_name <> 'CREATE' OR run_id_input <> '20261221122515', 'legacy run identifier reserved');
    IF action_name NOT IN ('CREATE', 'CLEANUP') THEN
        EXECUTE IMMEDIATE 'SET TRANSACTION READ ONLY';
    END IF;
    stamp := TO_DATE(run_id_input, 'FXYYYYMMDDHH24MISS', 'NLS_DATE_LANGUAGE=English');
    month_start := TO_DATE(period_input || '-01', 'FXYYYY-MM-DD');
    month_end := TRUNC(month_start+32, 'MM');
    points(1) := 1; points(2) := 2; points(3) := 3;
    points(4) := 3; points(5) := 3; points(6) := 4;
    report_date(1) := month_start+4; report_date(2) := month_start+9;
    report_date(3) := month_start+14; report_date(4) := month_end-1;
    report_date(5) := month_start+19; report_date(6) := month_start+24;
    FOR i IN 1..group_total LOOP
        -- Existing approved fixture remains addressable by its original full key.
        IF action_name <> 'CREATE' AND period_input = '2099-07' AND run_id_input = '20261221122515' THEN
            report_date(i) := report_date(i) + (8*3600+12*60+i)/86400;
        END IF;
        DBMS_OUTPUT.PUT_LINE('GROUP|' || i || '|' ||
            TO_CHAR(report_date(i), 'YYYY-MM-DD"T"HH24:MI:SS') || '|' || points(i) || '|' || (90+i));
    END LOOP;
    FOR i IN 1..item_total-1 LOOP
        item_group(i) := GREATEST(1, i-1);
        starts_at(i) := TRUNC(report_date(item_group(i))) + (5*3600+i*60)/86400;
        ends_at(i) := starts_at(i)+1/24;
        durations(i) := '01:00';
        detail_no(i) := CASE WHEN i = 2 THEN 2 ELSE NULL END;
        event_type(i) := CASE points(item_group(i)) WHEN 1 THEN 47 WHEN 2 THEN 29 ELSE 51 END;
    END LOOP;
    starts_at(4) := TRUNC(report_date(3))-1+(5*60+4)/1440;
    ends_at(4) := TRUNC(report_date(3))+(7*60+4)/1440;
    duration_until(4) := ends_at(4);
    durations(4) := '1:02';
    FOR i IN 5..6 LOOP
        starts_at(i) := TRUNC(report_date(item_group(i)))-1;
        ends_at(i) := NULL;
        duration_until(i) := TRUNC(report_date(item_group(i)))+1;
        durations(i) := '2:00';
    END LOOP;
    item_group(item_total) := group_total;
    ends_at(item_total) := NULL;
    durations(item_total) := NULL;
    starts_at(item_total) := NULL;
    detail_no(item_total) := NULL;
    DBMS_OUTPUT.PUT_LINE('RUN|' || period_input || '|' || run_id_input);
    IF action_name <> 'RECOVER' THEN
        no_locks;
    END IF;
    IF action_name = 'POSTCHECK' THEN
        inventory;
        demand(group_count = 0 AND item_count = 0, 'final inventory');
        demand(REGEXP_LIKE(item_ids_input, '^[0-9]{1,19}(,[0-9]{1,19}){6}$'), 'seven manifest IDs required');
        FOR i IN 1..item_total LOOP
            physical_id(i) := TO_NUMBER(REGEXP_SUBSTR(item_ids_input, '[^,]+', 1, i));
            demand(physical_id(i) > 0, 'invalid physical item ID');
            FOR j IN 1..i-1 LOOP
                demand(physical_id(i) <> physical_id(j), 'duplicate manifest ID');
            END LOOP;
        END LOOP;
        histories(FALSE);
        DBMS_OUTPUT.PUT_LINE('CLEAN|0|0|0|0|0');
        ROLLBACK;
        RETURN;
    END IF;
    IF action_name IN ('PRECHECK', 'CREATE') THEN
        inventory;
        demand(group_count = 0 AND item_count = 0, 'reserved month is occupied');
        SELECT COUNT(*) INTO n FROM PGI.PI_DDD_HIST
        WHERE DATIZV >= month_start AND DATIZV < month_end;
        demand(n = 0, 'existing group history');
        SELECT COUNT(*) INTO n FROM PGI.S_VRPD WHERE UPPER(STATUS) = 'A'
          AND ((ID_S_TIPD = 1 AND ID IN (47,10))
            OR (ID_S_TIPD = 2 AND ID IN (29,2)) OR (ID_S_TIPD = 3 AND ID IN (51,24)));
        demand(n = 6, 'event types changed');
        SELECT COUNT(*) INTO n FROM TED.V_S_OB
        WHERE OB_ID = 2723 AND TIPOB = 4 AND OB_SIF = 'MV1250';
        demand(n = 1, 'object lookup changed');
        SELECT COUNT(*) INTO n FROM PGI.S_VRPD WHERE ID = 12 AND ID_S_TIPD = 4;
        demand(n = 1, 'T4 event type 12 missing');
        SELECT COUNT(*) INTO n FROM TED.S_MRC WHERE ID = 6 AND TRIM(NAZIV) IS NOT NULL;
        demand(n = 1, 'dispatch center lookup changed');
        EXECUTE IMMEDIATE q'[SELECT COUNT(*) FROM PGI.S_TIPD
            WHERE ID IN (1,2,3,4) AND UPPER(STATUS) = 'A']' INTO n;
        demand(n = 4, 'report points changed');
        demand(TRIM(TED.TD_NAZIVI.TD_DAJ_SIF('S_GRUZR','SKR','ID',1,'Q')) IS NOT NULL
            AND TRIM(TED.TD_NAZIVI.TD_DAJ_SIF('S_UZROK','SKR','ID',31,'Q')) IS NOT NULL
            AND TRIM(TED.TD_NAZIVI.TD_DAJ_SIF('S_GRRAZ','NAZIV','ID',1,'Q')) IS NOT NULL
            AND TRIM(TED.TD_NAZIVI.TD_DAJ_SIF('S_RAZLOG','NAZIV','ID',5,'Q')) IS NOT NULL,
            'cause or reason lookup changed');
        SELECT COUNT(*) INTO n FROM ALL_TAB_COLUMNS
        WHERE OWNER = 'PGI' AND TABLE_NAME = 'PI_DD' AND NULLABLE = 'N'
          AND COLUMN_NAME NOT IN ('ID_PI_DD', 'DATIZV', 'ID_S_TIPD', 'ID1',
                                  'ID_S_VRPD', 'ID_S_MRC', 'DATPRI', 'DATIZM');
        demand(n = 0, 'T4 PI_DD has additional mandatory columns');
    ELSE
        resolve_owned;
    END IF;
    IF action_name = 'CREATE' THEN
        FOR i IN 4..6 LOOP
            EXECUTE IMMEDIATE 'SELECT PGI.PI_TRAJANJE.UZMI_DAT_DEO(
                CAST(:until_at AS TIMESTAMP), CAST(:start_at AS TIMESTAMP), ''DC'') FROM DUAL'
                INTO calculated_duration USING duration_until(i), starts_at(i);
            demand(calculated_duration = durations(i),
                'unexpected T3 duration');
        END LOOP;
        text_value := TO_CLOB('TEST_91_5_B4 ') ||
            TO_CLOB(RPAD(UNISTR('\0410'), 1100, UNISTR('\0410'))) ||
            TO_CLOB(RPAD(UNISTR('\0410'), 1100, UNISTR('\0410'))) ||
            TO_CLOB(RPAD(UNISTR('\0416'), 1100, UNISTR('\0416'))) ||
            TO_CLOB(RPAD(UNISTR('\0416'), 1100, UNISTR('\0416')));
        FOR i IN 1..group_total LOOP
            IF i IN (1,2) THEN
                row_text := NULL;
            ELSIF i = 3 THEN
                row_text := text_value;
            ELSE
                row_text := TO_CLOB('TEST_91_5_B4 group');
            END IF;
            EXECUTE IMMEDIATE q'[
                INSERT INTO PGI.PI_DDD
                    (DATIZV, ID_S_TIPD, ID1, DATPRI, DATIZM, TEKST, OPIST4,
                     KOM1, KOM2, KOM3, KOM4, KOM5, KOM6, KOM7, KOM8)
                VALUES (:report_date, :point, :id, :stamp, DATE '2000-01-01',
                    :text_value,
                    CASE WHEN :t4_slot = 6 THEN 'TEST_91_5_B4 T4' END,
                    NULL, CASE WHEN :space_slot = 1 THEN ' ' END,
                    CASE WHEN :zero_slot = 1 THEN '0' END,
                    CASE WHEN :one_slot = 1 THEN '1' END, NULL, NULL, NULL, NULL)]'
                USING report_date(i), points(i), 90+i, stamp, row_text, i, i, i, i;
        END LOOP;
        FOR i IN 1..item_total-1 LOOP
            EXECUTE IMMEDIATE q'[
                INSERT INTO PGI.PI_DD
                    (DATIZV, ID_S_TIPD, ID1, ID2, ID_S_VRPD, VREPOC, VREZAV, TRAJ,
                     OB_ID, ID_TIPOB, ID_S_MRC, ID1_S_GRUZR, ID1_S_UZROK, ID_S_GRRAZ, ID_S_RAZLOG,
                     DATPRI, DATIZM, OPIS, ID_S_VRPD_ZAM, ID_S_VRPD_VNO, ID_S_VRPD_DV)
                VALUES (:report_date, :point, :id, :detail, :event_type, :start_at,
                    :end_at, :duration,
                    2723, 4, 6, CASE WHEN :cause_group_slot <> 3 THEN 1 END,
                    CASE WHEN :cause_slot <> 3 THEN 31 END,
                    CASE WHEN :reason_group_slot = 3 THEN 1 END, CASE WHEN :reason_slot = 3 THEN 5 END,
                    :stamp, DATE '2000-01-01', 'TEST_91_5_B4 item',
                    CASE WHEN :zam_slot = 2 THEN 10 END, CASE WHEN :vn_slot = 3 THEN 2 END,
                    CASE WHEN :dv_slot = 4 THEN 24 END)
                RETURNING ID_PI_DD INTO :physical_id]'
                USING report_date(item_group(i)), points(item_group(i)), 90+item_group(i),
                    detail_no(i), event_type(i), starts_at(i), ends_at(i), durations(i),
                    i, i, i, i, stamp, i, i, i
                RETURNING INTO physical_id(i);
        END LOOP;
        EXECUTE IMMEDIATE q'[
            INSERT INTO PGI.PI_DD
                (DATIZV, ID_S_TIPD, ID1, ID2, ID_S_VRPD, ID_S_MRC, VREPOC, DATPRI, DATIZM)
            VALUES (:report_date, 4, 96, NULL, 12, 6, NULL, :stamp, DATE '2000-01-01')
            RETURNING ID_PI_DD INTO :physical_id]'
            USING report_date(6), stamp RETURNING INTO physical_id(item_total);
        SELECT TRIM(NAZIV) INTO expected_mrc FROM TED.S_MRC WHERE ID = 6;
        EXECUTE IMMEDIATE 'SELECT PGI.T4_MRC_ZA_DAN(:report_date) FROM DUAL'
            INTO mrc_label USING report_date(6);
        demand(TRIM(mrc_label) = expected_mrc, 'T4 function returned unexpected dispatch center');
        EXECUTE IMMEDIATE 'UPDATE PGI.PI_DDD SET TEKST = EMPTY_CLOB()
            WHERE DATIZV = :report_date AND ID_S_TIPD = 1 AND ID1 = 91 AND DATPRI = :stamp'
            USING report_date(1), stamp;
        demand(SQL%ROWCOUNT = 1, 'EMPTY_CLOB setup');
        resolve_owned;
        histories(FALSE);
        SELECT COUNT(*) INTO n FROM PGI.PI_DDD WHERE DATIZV = report_date(1)
          AND ID_S_TIPD = 1 AND ID1 = 91 AND TEKST IS NOT NULL AND DBMS_LOB.GETLENGTH(TEKST) = 0;
        demand(n = 1, 'EMPTY_CLOB missing');
        SELECT COUNT(*) INTO n FROM PGI.PI_DDD WHERE DATIZV = report_date(2)
          AND ID_S_TIPD = 2 AND ID1 = 92 AND TEKST IS NULL;
        demand(n = 1, 'NULL CLOB missing');
        SELECT COUNT(*) INTO n FROM PGI.PI_DDD WHERE DATIZV = report_date(3)
          AND ID_S_TIPD = 3 AND ID1 = 93 AND DBMS_LOB.GETLENGTH(TEKST) > 4000;
        demand(n = 1, 'large Unicode CLOB missing');
    END IF;
    IF action_name <> 'PRECHECK' THEN
        FOR i IN 1..item_total LOOP
            DBMS_OUTPUT.PUT_LINE('ITEM|' || i || '|' || item_group(i) || '|' ||
                TO_CHAR(physical_id(i),'TM9') || '|' || NVL(TO_CHAR(starts_at(i),'YYYY-MM-DD"T"HH24:MI:SS'), 'NULL') ||
                '|' || NVL(TO_CHAR(detail_no(i),'TM9'), 'NULL'));
        END LOOP;
    END IF;
    IF action_name IN ('CREATE', 'VERIFY') THEN
        view_counts;
    END IF;
    IF action_name IN ('CLEANUP', 'CHECK_PURGE') THEN
        demand(REGEXP_LIKE(item_ids_input, '^[0-9]{1,19}(,[0-9]{1,19}){6}$'), 'seven manifest IDs required');
        FOR i IN 1..item_total LOOP
            demand(physical_id(i) = TO_NUMBER(REGEXP_SUBSTR(item_ids_input, '[^,]+', 1, i)),
                'item differs from manifest');
        END LOOP;
        IF operations_input IS NOT NULL THEN
            demand(REGEXP_LIKE(operations_input,
                '^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}(,[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12})*$', 'c'),
                'invalid manifest operation list');
        END IF;
        IF exceptions_input IS NOT NULL THEN
            parse_exceptions;
        END IF;
    END IF;
    IF validate_cleanup THEN
        histories(remove_rows => FALSE, check_manifest => TRUE);
    ELSIF action_name = 'CLEANUP' THEN
        FOR i IN 1..group_total LOOP
            SELECT ID1 INTO n FROM PGI.PI_DDD
            WHERE DATIZV = report_date(i) AND ID_S_TIPD = points(i) AND ID1 = 90+i
              AND DATPRI = stamp FOR UPDATE NOWAIT;
        END LOOP;
        FOR i IN 1..item_total LOOP
            SELECT ID_PI_DD INTO n FROM PGI.PI_DD
            WHERE ID_PI_DD = physical_id(i) AND DATPRI = stamp FOR UPDATE NOWAIT;
        END LOOP;
        no_locks;
        histories(TRUE);
        FOR i IN 1..item_total LOOP
            EXECUTE IMMEDIATE 'DELETE FROM PGI.PI_DD WHERE ID_PI_DD = :id AND DATPRI = :stamp'
                USING physical_id(i), stamp;
            demand(SQL%ROWCOUNT = 1, 'item delete count');
        END LOOP;
        FOR i IN 1..group_total LOOP
            EXECUTE IMMEDIATE 'DELETE FROM PGI.PI_DDD WHERE DATIZV = :report_date
                AND ID_S_TIPD = :point AND ID1 = :id AND DATPRI = :stamp'
                USING report_date(i), points(i), 90+i, stamp;
            demand(SQL%ROWCOUNT = 1, 'group delete count');
        END LOOP;
        inventory;
        demand(group_count = 0 AND item_count = 0, 'final inventory');
    END IF;
    IF action_name <> 'RECOVER' THEN
        no_locks;
    END IF;
    IF action_name IN ('CREATE', 'CLEANUP') THEN
        COMMIT;
        DBMS_OUTPUT.PUT_LINE('COMMITTED|' || action_name);
    ELSE
        ROLLBACK;
        DBMS_OUTPUT.PUT_LINE('CHECKED|' || action_name);
    END IF;
EXCEPTION
    WHEN OTHERS THEN
        ROLLBACK;
        IF SQLCODE = -20850 THEN RAISE; END IF;
        RAISE_APPLICATION_ERROR(-20851, 'Unexpected Oracle fixture failure, code ' || SQLCODE);
END;
/
