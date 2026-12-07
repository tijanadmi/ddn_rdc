SET SERVEROUTPUT ON SIZE UNLIMITED

DECLARE
    -- For the independent final audit, set AFTER in a temporary copy.
    audit_mode CONSTANT VARCHAR2(6) := 'BEFORE';
    TYPE date_list IS TABLE OF DATE;
    TYPE number_list IS TABLE OF NUMBER;
    TYPE counts_by_uuid IS TABLE OF PLS_INTEGER INDEX BY VARCHAR2(36);
    points CONSTANT number_list := number_list(1, 2, 3, 3, 3, 4);
    item_groups CONSTANT number_list := number_list(1, 1, 2, 3, 4, 5, 6);

    PROCEDURE demand(ok BOOLEAN, label VARCHAR2) IS
    BEGIN
        IF ok IS NULL OR NOT ok THEN
            RAISE_APPLICATION_ERROR(-20860, 'Fixture audit refused: ' || label);
        END IF;
    END;

    PROCEDURE identity(field VARCHAR2, expected VARCHAR2) IS
    BEGIN
        demand(UPPER(SYS_CONTEXT('USERENV', field)) = UPPER(expected), field);
    END;

    PROCEDURE audit_month(
        month_start DATE, month_end DATE, run_stamp DATE, first_id NUMBER,
        operations VARCHAR2, operation_count PLS_INTEGER,
        expected_group_history PLS_INTEGER, expected_item_history PLS_INTEGER
    ) IS
        month_label CONSTANT VARCHAR2(7) := TO_CHAR(month_start, 'YYYY-MM');
        seen counts_by_uuid;
        dates_for_groups CONSTANT date_list := date_list(
            month_start + 4  + (8*3600+12*60+1)/86400,
            month_start + 9  + (8*3600+12*60+2)/86400,
            month_start + 14 + (8*3600+12*60+3)/86400,
            month_end   - 1  + (8*3600+12*60+4)/86400,
            month_start + 19 + (8*3600+12*60+5)/86400,
            month_start + 24 + (8*3600+12*60+6)/86400
        );
        g NUMBER;
        n NUMBER;
        groups_found NUMBER;
        items_found NUMBER;
        group_history_count PLS_INTEGER := 0;
        item_history_count PLS_INTEGER := 0;
        operation_id VARCHAR2(36);
        expected_start DATE;
        expected_detail NUMBER;

        PROCEDURE record_history(uuid VARCHAR2, user_id NUMBER, kor_id NUMBER, commission NUMBER,
                                 source VARCHAR2, action_type VARCHAR2, field_name VARCHAR2) IS
        BEGIN
            demand(audit_mode = 'BEFORE', month_label || ' remaining history');
            demand(uuid IS NOT NULL AND INSTR(',' || operations || ',', ',' || uuid || ',') > 0,
                month_label || ' unlisted operation');
            demand(source = 'WEB' AND action_type = 'U' AND field_name IS NOT NULL AND
                ((user_id = 1 AND kor_id = 311 AND commission = 2)
                  OR (user_id = 3 AND kor_id = 288 AND commission = 2)
                  OR (user_id = 2 AND kor_id = 92 AND commission = 3)
                  OR (user_id = 4 AND kor_id = 10 AND commission = 4)), month_label || ' history metadata mismatch');
            IF seen.EXISTS(uuid) THEN
                seen(uuid) := seen(uuid) + 1;
            ELSE
                seen(uuid) := 1;
            END IF;
        END;
    BEGIN
        SELECT COUNT(*) INTO n FROM PGI.PI_MM_LOCK WHERE PERIOD = month_start;
        demand(n = 0, month_label || ' lock present (active or expired)');
        SELECT COUNT(*) INTO groups_found FROM PGI.PI_DDD
        WHERE DATIZV >= month_start AND DATIZV < month_end;
        SELECT COUNT(*) INTO items_found FROM PGI.PI_DD
        WHERE (DATIZV >= month_start AND DATIZV < month_end)
           OR ID_PI_DD BETWEEN first_id AND first_id+6;
        IF audit_mode = 'BEFORE' THEN
            demand(groups_found = 6 AND items_found = 7, month_label || ' unexpected physical inventory');
            FOR i IN 1..6 LOOP
                SELECT COUNT(*) INTO n FROM PGI.PI_DDD
                WHERE DATIZV = dates_for_groups(i) AND ID_S_TIPD = points(i)
                  AND ID1 = 90+i AND DATPRI = run_stamp;
                demand(n = 1, month_label || ' group ownership mismatch');
                DBMS_OUTPUT.PUT_LINE('GROUP|' || month_label || '|' || TO_CHAR(dates_for_groups(i),'YYYY-MM-DD"T"HH24:MI:SS')
                    || '|' || points(i) || '|' || (90+i));
            END LOOP;
            FOR i IN 1..7 LOOP
                g := item_groups(i);
                expected_detail := CASE WHEN i = 2 THEN 2 ELSE NULL END;
                expected_start := CASE WHEN i < 7 THEN TRUNC(dates_for_groups(g)) + (5*3600+i*60)/86400 END;
                SELECT COUNT(*) INTO n FROM PGI.PI_DD
                WHERE ID_PI_DD = first_id+i-1 AND DATIZV = dates_for_groups(g)
                  AND ID_S_TIPD = points(g) AND ID1 = 90+g AND DATPRI = run_stamp
                  AND DECODE(ID2,expected_detail,1,0) = 1 AND DECODE(VREPOC,expected_start,1,0) = 1
                  AND (ID_S_TIPD <> 4 OR (ID_S_VRPD = 12 AND ID_S_MRC = 6));
                demand(n = 1, month_label || ' physical item ownership mismatch');
                DBMS_OUTPUT.PUT_LINE('ITEM|' || month_label || '|' || (first_id+i-1) || '|GROUP|' || (90+g));
            END LOOP;
        ELSE
            demand(groups_found = 0 AND items_found = 0, month_label || ' remaining base rows');
        END IF;

        -- Read both by fixture scope and by operation ID so audit rows on a
        -- foreign key cannot disappear from the report or enter cleanup.
        FOR h IN (
            SELECT DATIZV, ID_S_TIPD, ID1, ID_OPERACIJE, ID_USER, ID_KOR, ID_S_KOM, IZVOR, TIP_AKCIJE, NAZIV_POLJA
            FROM PGI.PI_DDD_HIST
            WHERE (DATIZV >= month_start AND DATIZV < month_end)
               OR ID_OPERACIJE IN (SELECT REGEXP_SUBSTR(operations,'[^,]+',1,LEVEL)
                                    FROM DUAL CONNECT BY LEVEL <= operation_count)
        ) LOOP
            record_history(h.ID_OPERACIJE,h.ID_USER,h.ID_KOR,h.ID_S_KOM,h.IZVOR,h.TIP_AKCIJE,h.NAZIV_POLJA);
            demand(h.ID1 BETWEEN 91 AND 96 AND TRUNC(h.ID1) = h.ID1, month_label || ' history group ID mismatch');
            g := h.ID1-90;
            demand(h.DATIZV = dates_for_groups(g) AND h.ID_S_TIPD = points(g), month_label || ' history group key mismatch');
            group_history_count := group_history_count+1;
            DBMS_OUTPUT.PUT_LINE('PI_DDD_HIST|' || month_label || '|' || h.ID1 || '|' || h.ID_OPERACIJE || '|' || h.NAZIV_POLJA);
        END LOOP;
        FOR h IN (
            SELECT ID_PI_DD, ID_OPERACIJE, ID_USER, ID_KOR, ID_S_KOM, IZVOR, TIP_AKCIJE, NAZIV_POLJA
            FROM PGI.PI_DD_HIST
            WHERE ID_PI_DD BETWEEN first_id AND first_id+6
               OR ID_OPERACIJE IN (SELECT REGEXP_SUBSTR(operations,'[^,]+',1,LEVEL)
                                    FROM DUAL CONNECT BY LEVEL <= operation_count)
        ) LOOP
            record_history(h.ID_OPERACIJE,h.ID_USER,h.ID_KOR,h.ID_S_KOM,h.IZVOR,h.TIP_AKCIJE,h.NAZIV_POLJA);
            demand(h.ID_PI_DD BETWEEN first_id AND first_id+6 AND TRUNC(h.ID_PI_DD) = h.ID_PI_DD,
                month_label || ' history item outside manifest');
            item_history_count := item_history_count+1;
            DBMS_OUTPUT.PUT_LINE('PI_DD_HIST|' || month_label || '|' || h.ID_PI_DD || '|' || h.ID_OPERACIJE || '|' || h.NAZIV_POLJA);
        END LOOP;

        IF audit_mode = 'BEFORE' THEN
            demand(group_history_count = expected_group_history AND item_history_count = expected_item_history,
                month_label || ' history inventory differs from expected');
            FOR i IN 1..operation_count LOOP
                operation_id := REGEXP_SUBSTR(operations,'[^,]+',1,i);
                demand(seen.EXISTS(operation_id), month_label || ' approved operation missing: ' || operation_id);
                DBMS_OUTPUT.PUT_LINE('OPERATION|' || month_label || '|' || operation_id || '|' || seen(operation_id));
            END LOOP;
        END IF;
        DBMS_OUTPUT.PUT_LINE('AUDIT|' || audit_mode || '|' || month_label || '|'
            || groups_found || '|' || items_found || '|' || group_history_count || '|' || item_history_count || '|0');
    END;
BEGIN
    identity('DB_NAME', 'EMSDB');
    identity('DB_UNIQUE_NAME', 'emscdb');
    identity('CON_NAME', 'EMSDB');
    identity('SERVICE_NAME', 'emsdb.ems.local');
    identity('SERVER_HOST', 'emsdb19ctest');
    demand(UPPER(SYS_CONTEXT('USERENV','SESSION_USER')) IN ('PGI','TED'), 'SESSION_USER');
    demand(audit_mode IN ('BEFORE','AFTER'), 'invalid audit mode');
    EXECUTE IMMEDIATE 'SET TRANSACTION READ ONLY';
    audit_month(DATE '2099-06-01', DATE '2099-07-01', TO_DATE('20261207141024','FXYYYYMMDDHH24MISS'),
        1111001,
        '3f8aa851-95b5-446c-b221-0ac21580e8f8,51579bcd-354f-4452-8747-2a4b0a273d46,484deb33-083c-4347-83b6-d4feba9796c5,a0c191f5-c116-4f9f-ac18-d0ce5696b0dc,ed274d67-05b0-48e8-b3d4-e0bd004738d0,db581eac-42c0-4ea2-9f21-7a519526ba22,e4ba4ff9-a170-40d1-b9dd-acec15c58c32,30dc1be9-7119-479c-b9c5-a085ea653069',
        8, 11, 8);
    audit_month(DATE '2099-07-01', DATE '2099-08-01', TO_DATE('20261207144808','FXYYYYMMDDHH24MISS'),
        1111008,
        '7dcc4c29-4fd1-46f9-95a7-752d5f224033,5c6b8929-af2d-41ff-b74b-b49cbbdec52f,123a642d-25a3-4114-ba36-a246127689f6,dd8b0a43-eae1-4281-abfb-dc3ca90f5a70,7f05b259-fbc8-429d-a270-7fb843c09fc4',
        5, 6, 2);
    ROLLBACK;
    DBMS_OUTPUT.PUT_LINE('AUDIT_PASS|' || audit_mode || '|' || SYS_CONTEXT('USERENV','SESSION_USER'));
EXCEPTION
    WHEN OTHERS THEN
        ROLLBACK;
        RAISE;
END;
/
