# Oracle fixture za integraciono testiranje mesečne pripreme

Jun 2099 je rezervisan za repository paket, jul 2099 za HTTP paket. Svaki period koristi poseban run ID. Koordinirati termin sa vlasnikom testne baze i koristiti jednu pripremu, jedan testni proces i jedno čišćenje po periodu. Završiti sve sesije za mutacije i testne procese pre čišćenja. Za svaku operaciju koristiti novu, namensku TOAD sesiju bez prethodnog otvorenog posla. Izlaz DBMS_OUTPUT čuvati lokalno van repozitorijuma.

## Pokretanje kroz TOAD Editor (F9)

Otvoriti `fixture.sql` na odgovarajućoj Oracle konekciji. Uključiti **DBMS Output** za tu sesiju. Obeležiti blok od `DECLARE` do završnog `END;`, bez samostalne kose crte `/`, pa pritisnuti **F9 (Execute Statement)**. U dijalogu za bind promenljive uneti sledeće vrednosti. Ako TOAD konfiguracija ne nudi unos bindova u PL/SQL-u, u privremenom tabu zameniti samo desne strane sedam deklaracija na vrhu bloka SQL literalima, na primer `:= 'PRECHECK';` ili `:= NULL;`. Ne čuvati popunjene vrednosti u repozitorijumu.

| Bind | Vrednost |
| --- | --- |
| `fixture_action` | `PRECHECK`, `CREATE`, `VERIFY`, `RECOVER`, `CHECK_PURGE`, `CLEANUP` ili `POSTCHECK` |
| `fixture_period` | `2099-06` ili `2099-07` |
| `fixture_run_id` | Jedinstvena UTC oznaka `YYYYMMDDHHMMSS` za taj period |
| `fixture_approve` | SQL `NULL` za PRECHECK, VERIFY, RECOVER i POSTCHECK. Koristiti `CREATE_TEST_FIXTURE` za CREATE, a `CLEANUP_TEST_FIXTURE` ili `CLEANUP_TEST_FIXTURE_WITH_IDENTITIES` za CHECK_PURGE i CLEANUP prema manifestu. |
| `fixture_item_ids` | SQL `NULL` osim za CHECK_PURGE, CLEANUP i POSTCHECK, kada se unosi sedam fizičkih ID-jeva iz manifesta odvojenih zarezom |
| `fixture_operations` | SQL `NULL` osim za CHECK_PURGE ili CLEANUP sa potvrđenim save operacijama, kada se unose odobreni UUID-jevi odvojeni zarezom |
| `fixture_history_exceptions` | SQL `NULL` osim za posebno odobren CHECK_PURGE ili CLEANUP. Format zapisa: `PERIOD\|RUN_ID\|UUID\|ID_USER\|ID_KOR\|ID_S_KOM`. Više zapisa razdvojiti zarezom. |

PRECHECK, VERIFY, RECOVER, CHECK_PURGE i POSTCHECK otvaraju read-only transakciju. Za CHECK_PURGE koristiti isto odobrenje kao za odgovarajući CLEANUP. Blok završava transakciju i vraća grešku TOAD-u ako provera padne. `.sql` wrapperi za SQL*Plus/SQLcl i dalje koriste isti blok. Pri njihovom korišćenju `fixture_item_ids` deklarisati kao `VARCHAR2(139)`.

## 1. PGI priprema

Prijaviti se interaktivno na testni servis sa nalogom PGI. U primeru je jun, za jul promeniti period, spool i run ID. Run ID je jedinstvena UTC vremenska oznaka u formatu YYYYMMDDHHMMSS. Zabeležiti ga pre pokretanja, sačuvati i kod ponovnog povezivanja. Ista vrednost se upisuje u DATPRI grupa i stavki kao nepromenljiva oznaka vlasništva.

Pokrenuti akciju `PRECHECK` pod PGI za oba rezervisana meseca, sa posebnim run ID-jem za svaki. Blok proverava svih šest parametara identiteta. Za CREATE i CLEANUP zahteva i zasebnu oznaku odobrenja.

Potvrditi `CHECKED|PRECHECK`. Pregledati RUN i GROUP zapise iz DBMS_OUTPUT i sačuvati ih pre kreiranja. Provera obuhvata zauzetost celog meseca u poslovnim tabelama, istoriji grupa i lock tabeli, uključujući istekle lock-ove. Proverava se da `PGI.S_VRPD` sadrži vrstu 12 za T4, da `TED.S_MRC` ima naziv za ID 6 i da `PI_DD` nema dodatnih `NOT NULL` kolona koje T4 INSERT ne popunjava. `T4_MRC_ZA_DAN` čita postojeće T4 redove po tačnom `DATIZV`, pa se proverava nakon INSERT-a. Pre prvog CREATE pregledati aktivna CHECK i FK ograničenja za PI_DD read-only upitom ispod. Oracle zatim primenjuje ograničenja pri stvarnom INSERT-u u transakciji fixture-a. PI_DD_HIST nema datum grupe, pa se proverava po stvarnim fizičkim ID nakon njihove dodele, pre commit-a.

```sql
SELECT c.constraint_name, c.constraint_type, cc.column_name,
       c.search_condition_vc, c.r_owner, c.r_constraint_name
FROM all_constraints c
JOIN all_cons_columns cc
  ON cc.owner = c.owner AND cc.constraint_name = c.constraint_name
WHERE c.owner = 'PGI' AND c.table_name = 'PI_DD' AND c.status = 'ENABLED'
  AND c.constraint_type IN ('C', 'R')
ORDER BY c.constraint_name, cc.position;
```

Tek uz odobrenje za DML, u novoj namenskoj PGI sesiji pokrenuti `CREATE` kroz isti blok sa istim periodom i run ID-jem i odobrenjem `CREATE_TEST_FIXTURE`.

Potvrditi `COMMITTED|CREATE`, sedam `ITEM` redova i `T4_MRC|<naziv RDC-a za ID 6>`. Po periodu se kreira šest PI_DDD i sedam PI_DD redova. Sedmi fizički red pripada T4 i deli ceo grupni ključ, uključujući sekunde `DATIZV`. Ima `ID_S_VRPD=12`, `ID_S_MRC=6`, `ID2=NULL` i `VREPOC=NULL`. Pre commita se rezultat funkcije i T4 view-a porede sa `S_MRC.NAZIV` za ID 6. Brojevi grupa/stavki su T1 1/2, T2 1/1, T3 2/2, T4 1/0. Treća T3 grupa ostaje prisutna u osnovnim tabelama radi provere isključenja. T1 sadrži pravi EMPTY_CLOB i početne KOM vrednosti NULL, razmak, 0, 1, T2 pravi NULL, a T3 više od 4000 Unicode znakova. Sekvencu koristi postojeći trigger, sa očekivanim prazninama ako se transakcija poništi.

## 2. TED verifikacija

U zasebnoj sesiji pod TED pokrenuti akciju `VERIFY` kroz isti blok sa istim periodom i run ID-jem. Sačuvati DBMS_OUTPUT sa `CHECKED|VERIFY`, `T4_MRC` i `VIEW|4|1|0`.

VERIFY proverava vlasništvo, odsustvo lock-ova i vidljive redove bez DML-a. Kod ponovnog pokretanja nakon prethodnog SAVE-a prvo usaglasiti stanje i očistiti fixture. SQL VERIFY može rekonstruisati identifikatore, dok Go ReadManifest za početak svežeg testa zahteva i praznu istoriju.

Za buduće Go suite postaviti sledeće promenljive. Testne funkcije koje će koristiti ove postavke pripadaju B.4.3 i B.4.4.

```powershell
$env:TIS_ORACLE_TEST = '1'
$env:TIS_ORACLE_TEST_PREP_SAVE = '1'
$env:TIS_ORACLE_TEST_PREP_SAVE_REPOSITORY = '1'
$env:TIS_ORACLE_TEST_PREP_SAVE_HTTP = '0'
$env:TIS_ORACLE_TEST_LOCK_TARGET = 'EMSDB19CTEST'
$env:TIS_ORACLE_TEST_PREP_SAVE_PERIOD = '2099-06'
$env:TIS_ORACLE_TEST_PREP_SAVE_RUN_ID = '20261207173500'
$env:TIS_ORACLE_TEST_USERNAME = 'tijana.dmitrovic'
```

Za HTTP prebaciti oba suite opt-in-a, period i run ID na julski fixture. Koristiti stvarni repository, sa lokalnim httptest serverom i namenskim JWT ključem za HTTP. Pozvati ReadConfig pre otvaranja baze, ReadManifest pre prve mutacije i CheckProfiles za sva četiri korisnika. Na svakoj nezavisnoj, fizički rezervisanoj TED konekciji za simulaciju Forms izmene pozvati VerifyTED pre DML-a. UPDATE ograničiti na puni ključ iz manifesta, fizički ID gde je primenljivo i odgovarajući DATPRI, uz proveru da je zahvaćen jedan red. Koristiti zaseban timeout za cleanup.

## 3. Manifest i oporavak

Spoolovi i Go Manifest predstavljaju isti inventar. GROUP red nosi redni broj, puni DATIZV, tipd i ID1. ITEM red nosi redni broj, referencu na GROUP, fizički ID_PI_DD, VREPOC i ID2 ili NULL. Sedmi ITEM je fizički T4 red i koristi se za inventar i čišćenje; T4 API zadržava jednu grupu sa nula stavki. RUN nosi period i run ID. Svi datumi ključa su do sekunde, a identifikatori decimalni stringovi. Za svaki uspešan batch dopisati ID_OPERACIJE u operationIds čim se dobije potvrđen rezultat. Posle prekida uporediti istoriju preko tačnih ključeva iz manifesta i tako pronaći ID operacije ako odgovor nije primljen. Ne beležiti sadržaj poslovnih polja ni poverljive podatke.

Ako se klijent prekine oko COMMIT-a, ponovo se povezati sa istim run ID i pokrenuti akciju `RECOVER` uz novu kopiju DBMS_OUTPUT. RECOVER proverava vlasništvo i ispisuje ITEM bez zavisnosti od lock-ova ili view-ova. Uspeh potvrđuje `CHECKED|RECOVER`. Pun ključ grupe uz DATPRI i položaj stavke (VREPOC, ID2) oporavljaju fizičke ID i kada spool iz CREATE nije završen. Ako inventar ne odgovara očekivanju, pregledati stanje samo čitanjem i tražiti zasebno odobrenje za oporavak. Ne pokretati ponovo CREATE dok stanje nije utvrđeno.

## 4. PGI čišćenje

Osloboditi svaki testni lock redovnim release pozivom iz testnog procesa. Skripta za čišćenje odbija svaki lock zapis za period, uključujući istekle. Ako je token izgubljen, zaustaviti test i heartbeat, sačekati istek prema vremenu baze i otvoriti zahtev vlasniku Oracle testne baze. Nakon read-only provere šest parametara, identifikovati red bez čitanja tokena:

```sql
SELECT PERIOD, ID_S_KOM, ID_USER, ID_KOR, DAT_LOCK, DAT_HEARTBEAT, DAT_EXPIRE,
       CASE WHEN DAT_EXPIRE <= SYSTIMESTAMP THEN 'EXPIRED' ELSE 'ACTIVE' END AS LOCK_STATE
FROM PGI.PI_MM_LOCK
WHERE PERIOD = TO_DATE(:fixture_period || '-01', 'FXYYYY-MM-DD')
ORDER BY ID_S_KOM;
```

Uporediti profil i vreme nastanka sa evidencijom konkretnog testa. Samo uz zasebno odobrenje DBA može u jednoj transakciji zaključati i ukloniti tačno jedan potvrđeni istekli red, uz uslove za PERIOD, ID_S_KOM, ID_USER, ID_KOR i sva tri originalna vremena bez zaokruživanja, kao i ponovnu proveru `DAT_EXPIRE <= SYSTIMESTAMP`. Ako je vrednost promenjena, pogođen broj redova različit od jedan ili vlasništvo ne može da se dokaže, uraditi rollback. Nakon commit-a ponoviti nezavisnu kontrolu odsustva lock-a.

Pokrenuti akciju `CLEANUP` pod PGI sa istim periodom i run ID-jem, sedam fizičkih ID-jeva u redosledu ITEM, odobrenim UUID-jevima ili SQL NULL i odobrenjem `CLEANUP_TEST_FIXTURE`, posle zatvaranja obe vrste testnih sesija.

Skripta proverava i zaključava samo namenske redove pre brisanja. Proverava istoriju po ključevima roditelja, WEB/U metapodacima, dozvoljenom profilu autora i izričito odobrenoj listi operacija iz manifesta. Ako odgovor save operacije nedostaje, prvo pronaći UUID read-only proverom istorije po manifest ključevima i proveriti autora, komisiju, vreme i izvršeni scenario pre dodavanja na listu. Skripta zatim briše istoriju, stavke i zaglavlja u jednoj transakciji. Neočekivani zapis ili nepotpun inventar izaziva rollback. Završne provere zahtevaju nula redova za period u poslovnim tabelama, istoriji grupa i lock tabeli i nula istorijskih redova za prikupljene fizičke ID. Sačuvati COMMITTED|CLEANUP i proveriti rezultate ponovo iz nezavisne sesije, koristeći fizičke ID iz manifesta za istoriju stavki. Ponovo deklarisati iste bindove, postaviti period i run ID, iz manifesta prepisati svih sedam različitih ID_PI_DD odvojenih zarezom i pokrenuti akciju `POSTCHECK`. Uspešna nezavisna provera ispisuje `CLEAN|0|0|0|0|0`.

## Ograničenja verifikacije

Izvršavanje skripti na EMSDB19CTEST, rezultat T4_MRC_ZA_DAN posle kreiranja i provere view-ova potvrđeni su na poslovnom računaru. Ne menjati šifarnike, grantove ni view-ove radi testa. Neaktivna vrsta događaja, prava komisije koja menja samo sopstveni izbor i nepoznat ishod commit-a ostaju izolovani scenariji. U B.4.3 i B.4.4 koriste se stvarni save, istorija, optimistički konflikt i batch rollback.

## Repository test 91.5.B.4.3

Na poslovnom računaru, iz korena backend repozitorijuma, koristiti postojeći junski fixture i sačuvati izlaz pokretanja:

```powershell
$env:TIS_ORACLE_TEST = '1'
$env:TIS_ORACLE_TEST_PREP_SAVE = '1'
$env:TIS_ORACLE_TEST_PREP_SAVE_REPOSITORY = '1'
$env:TIS_ORACLE_TEST_PREP_SAVE_HTTP = '0'
$env:TIS_ORACLE_TEST_LOCK_TARGET = 'EMSDB19CTEST'
$env:TIS_ORACLE_TEST_PREP_SAVE_PERIOD = '2099-06'
$env:TIS_ORACLE_TEST_PREP_SAVE_RUN_ID = '20261207141024'
$env:TIS_ORACLE_TEST_USERNAME = 'tijana.dmitrovic'
go test ./repository/oraclerepo -run '^TestPiMMPreparationSaveIntegration$' -count=1 -v -timeout 3m
$env:TIS_ORACLE_TEST = '0'
$env:TIS_ORACLE_TEST_PREP_SAVE = '0'
$env:TIS_ORACLE_TEST_PREP_SAVE_REPOSITORY = '0'
```

Test očekuje svež fixture. Sačuvati svaki `OPERATION|UUID` za PGI cleanup, čak i kad neki kasniji podtest padne. `UNCERTAIN_OPERATION|UUID` proveriti u obe istorijske tabele prema punim ključevima i autoru pre odluke o čišćenju. Uspešno upisani slogovi i istorija ostaju u pripremljenom junskom fixture-u. Test otpušta svoje lock-ove i pokušava da vrati direktnu Forms izmenu i nakon neuspešne provere. Pre ponavljanja testa očistiti fixture prema runbooku i kreirati novi sa novim run ID-jem. Julski fixture je rezervisan za HTTP testove.

## HTTP test 91.5.B.4.4

Na poslovnom računaru ponoviti julski PRECHECK sa periodom `2099-07` i run ID-jem `20261207144808`. Pod PGI kreirati namenski julski fixture uz odobrenje za DML i pod TED izvršiti VERIFY. Sačuvati manifest sa šest grupa i sedam fizičkih ID-jeva. Junski fixture ostaje za 91.5.B.4.5.

Iz korena backend repozitorijuma, uz postojeću TED konfiguraciju za EMSDB19CTEST:

```powershell
$env:TIS_ORACLE_TEST = '1'
$env:TIS_ORACLE_TEST_PREP_SAVE = '1'
$env:TIS_ORACLE_TEST_PREP_SAVE_REPOSITORY = '0'
$env:TIS_ORACLE_TEST_PREP_SAVE_HTTP = '1'
$env:TIS_ORACLE_TEST_LOCK_TARGET = 'EMSDB19CTEST'
$env:TIS_ORACLE_TEST_PREP_SAVE_PERIOD = '2099-07'
$env:TIS_ORACLE_TEST_PREP_SAVE_RUN_ID = '20261207144808'
$env:TIS_ORACLE_TEST_USERNAME = 'tijana.dmitrovic'

$testLog = Join-Path $env:TEMP "prep-save-http-jul-$(Get-Date -Format yyyyMMdd-HHmmss).log"
try {
    go test ./cmd/api -run '^TestPiMMPreparationSaveHTTPIntegration$' -count=1 -v -timeout 3m 2>&1 |
        Tee-Object -FilePath $testLog
    $testExit = $LASTEXITCODE
} finally {
    $env:TIS_ORACLE_TEST = '0'
    $env:TIS_ORACLE_TEST_PREP_SAVE = '0'
    $env:TIS_ORACLE_TEST_PREP_SAVE_HTTP = '0'
}
Write-Host "Exit code: $testExit"
Write-Host "Log: $testLog"
```

Uspešan test vraća kod 0, upisuje pet operacija sa ukupno osam istorijskih redova i potvrđuje odsustvo julskih lock-ova. Sačuvati `OPERATION|UUID` iz loga i nezavisno potvrditi nula slogova u PI_MM_LOCK za oba rezervisana perioda. Ako se ispiše `UNCERTAIN_OPERATION|UUID`, proveriti istoriju pre odobravanja čišćenja. Test je namenjen svežem julskom fixture-u. Potvrđene izmene i istorija ostaju u bazi do odobrenog čišćenja.

## 91.5.B.4.5 — Kontrolisano čišćenje potvrđenih fixture-a

### 1. Read-only inventar pre brisanja

Zaustaviti procese repozitorijumskog i HTTP testa, zatvoriti njihove sesije i rezervisati termin bez drugih izmena fixture-a. Sačuvati postojeće logove i manifeste. U namenskoj PGI sesiji na EMSDB19CTEST otvoriti [audit-cleanup.sql](audit-cleanup.sql) u TOAD Script Runner-u (F5). Skripta koristi `SET SERVEROUTPUT ON SIZE UNLIMITED` i nema bind dijalog. Pokrenuti sa `audit_mode := 'BEFORE'`. Sačuvati kompletan DBMS_OUTPUT. Očekivano:

```text
AUDIT|BEFORE|2099-06|6|7|11|8|0
AUDIT|BEFORE|2099-07|6|7|6|2|0
AUDIT_PASS|BEFORE|PGI
```

Redosled brojeva je PI_DDD, PI_DD, PI_DDD_HIST, PI_DD_HIST, PI_MM_LOCK. Junski broj istorijskih redova izveden je iz potvrđenih testnih batch-eva. Provera ispisuje svih šest ključeva grupa i svih sedam fizičkih ID-jeva po periodu, proverava DATPRI i pripadnost stavki, zatim popisuje istoriju po ključevima i po UUID-jevima. Svaki od osam junskih i pet julskih UUID-jeva mora da se pojavi u tačno odgovarajućem fixture-u. Ako nedostaje očekivani marker, odstupa bilo koji red ili je prisutan lock, zaustaviti postupak pre CLEANUP-a. Ne pokretati integracione testove nad ovim fixture-ima.

### 2. Dva odvojena CLEANUP izvršavanja pod PGI

Za svaki mesec otvoriti novu namensku PGI sesiju. Napraviti privremenu lokalnu kopiju [fixture.sql](fixture.sql), iznad `DECLARE` dodati `SET SERVEROUTPUT ON SIZE UNLIMITED`, a prvih sedam deklaracija zameniti odgovarajućim blokom ispod. Ostatak skripte i završni `/` ostaviti iz originala. Pokrenuti kroz TOAD Script Runner (F5), po jednu kopiju i jedan period. Skripta sama proverava šest parametara sesije, potvrđuje ključeve i UUID listu i upravlja commit-om ili rollback-om. Sačuvati izlaz junskog čišćenja sa `HISTORY|11|8` i `COMMITTED|CLEANUP` pre pokretanja julskog. Za jul očekivati `HISTORY|6|2` i `COMMITTED|CLEANUP`. Ako dođe do greške ili marker nedostaje, zaustaviti postupak i proveriti stanje čitanjem pre bilo kakvog ponavljanja.

**Jun 2099**

```sql
    action_name CONSTANT VARCHAR2(12) := 'CLEANUP';
    period_input CONSTANT VARCHAR2(7) := '2099-06';
    run_id_input CONSTANT VARCHAR2(14) := '20261207141024';
    approval_input CONSTANT VARCHAR2(40) := 'CLEANUP_TEST_FIXTURE';
    item_ids_input CONSTANT VARCHAR2(139) := '1111001,1111002,1111003,1111004,1111005,1111006,1111007';
    operations_input CONSTANT VARCHAR2(4000) :=
        '3f8aa851-95b5-446c-b221-0ac21580e8f8,51579bcd-354f-4452-8747-2a4b0a273d46,484deb33-083c-4347-83b6-d4feba9796c5,a0c191f5-c116-4f9f-ac18-d0ce5696b0dc,ed274d67-05b0-48e8-b3d4-e0bd004738d0,db581eac-42c0-4ea2-9f21-7a519526ba22,e4ba4ff9-a170-40d1-b9dd-acec15c58c32,30dc1be9-7119-479c-b9c5-a085ea653069';
    exceptions_input CONSTANT VARCHAR2(4000) := NULL;
```

**Jul 2099**

```sql
    action_name CONSTANT VARCHAR2(12) := 'CLEANUP';
    period_input CONSTANT VARCHAR2(7) := '2099-07';
    run_id_input CONSTANT VARCHAR2(14) := '20261207144808';
    approval_input CONSTANT VARCHAR2(40) := 'CLEANUP_TEST_FIXTURE';
    item_ids_input CONSTANT VARCHAR2(139) := '1111008,1111009,1111010,1111011,1111012,1111013,1111014';
    operations_input CONSTANT VARCHAR2(4000) :=
        '7dcc4c29-4fd1-46f9-95a7-752d5f224033,5c6b8929-af2d-41ff-b74b-b49cbbdec52f,123a642d-25a3-4114-ba36-a246127689f6,dd8b0a43-eae1-4281-abfb-dc3ca90f5a70,7f05b259-fbc8-429d-a270-7fb843c09fc4';
    exceptions_input CONSTANT VARCHAR2(4000) := NULL;
```

### 3. POSTCHECK i nezavisna završna verifikacija

1. Pod PGI ponoviti isti postupak sa svežim privremenim kopijama `fixture.sql`, jednom za jun i jednom za jul. Zadržati iste `period_input`, `run_id_input` i `item_ids_input`. Postaviti `action_name := 'POSTCHECK'`, `approval_input := NULL` i `operations_input := NULL` i `exceptions_input := NULL`, uz nepromenjene tipove deklaracija. Očekivati `CLEAN|0|0|0|0|0` za oba meseca.
2. U novoj PGI sesiji i nezavisnoj TED sesiji pokrenuti `audit-cleanup.sql` kroz F5 iz privremene kopije sa `audit_mode := 'AFTER'`. Provera čita oba perioda, svih 14 fizičkih ID-jeva i svih 13 UUID-jeva u obe istorijske tabele. U svakoj sesiji očekivati `AUDIT|AFTER|2099-06|0|0|0|0|0` i `AUDIT|AFTER|2099-07|0|0|0|0|0`, zatim `AUDIT_PASS|AFTER|PGI` odnosno `AUDIT_PASS|AFTER|TED`.
3. Sačuvati BEFORE izlaz, dva CLEANUP izlaza, oba POSTCHECK izlaza i oba nezavisna AFTER izlaza. Ne pokretati testove čuvanja nakon čišćenja radi potvrde praznog inventara.

### 4. Kriterijumi za formalno zatvaranje 91.5

- Dokumentovani PASS za repository i HTTP integracione testove na poslovnom računaru, zajedno sa manifestima, logovima i odobrenim UUID-jevima.
- Read-only BEFORE potvrđuje kompletne inventare i nula lock slogova. Oba ograničena CLEANUP izvršavanja imaju potvrđen commit.
- Oba POSTCHECK prolaza i nezavisni AFTER pod PGI i TED potvrđuju nula osnovnih, istorijskih i lock slogova u predviđenom obuhvatu, uključujući sva 14 fizička ID-ja i 13 UUID-jeva.
- Sačuvani su izlazi i potvrđeni Go unit testovi, build, vet i git diff --check. Evidentirana ranija pretprodukcijska pitanja ostaju otvorena prema postojećoj specifikaciji.
- Vlasnik faze potvrđuje rezultate i dokumentuje zatvaranje 91.5.B.4.5 i 91.5. Početak 91.7 zahteva tu potvrdu.

### 5. Potvrđeni rezultati i zatvaranje

`TestPiMMPreparationSaveIntegration` je prošao za 4,51 s na commitu `19bdca7843b753a8ea374778ca099d6c4360e48b`, a `TestPiMMPreparationSaveHTTPIntegration` za 2,46 s na commitu `3ab3cedfc3058cd527d4f190acf690abc5ce76d7`. Oba testa i svi podtestovi završeni su izlaznim kodom 0. Go unit testovi, build, vet i git diff --check potvrđeni su na poslovnom računaru.

Na poslovnom računaru na EMSDB19CTEST potvrđeni su BEFORE audit pod PGI i TED, dva odvojena CLEANUP izvršavanja pod PGI, oba POSTCHECK prolaza i nezavisni AFTER audit pod PGI i TED.

| Period | Run ID | BEFORE (PI_DDD / PI_DD / PI_DDD_HIST / PI_DD_HIST / PI_MM_LOCK) | CLEANUP pod PGI | POSTCHECK pod PGI |
| --- | --- | --- | --- | --- |
| 2099-06 | `20261207141024` | `6 / 7 / 11 / 8 / 0` | `HISTORY\|11\|8`, `COMMITTED\|CLEANUP` | `HISTORY\|0\|0`, `CLEAN\|0\|0\|0\|0\|0` |
| 2099-07 | `20261207144808` | `6 / 7 / 6 / 2 / 0` | `HISTORY\|6\|2`, `COMMITTED\|CLEANUP` | `HISTORY\|0\|0`, `CLEAN\|0\|0\|0\|0\|0` |

BEFORE je potvrdio pune ključeve grupa, svih 14 fizičkih ID-jeva, oznake DATPRI, pripadnost istorije i svih osam junskih i pet julskih UUID-jeva. Obe sesije su vratile `AUDIT_PASS|BEFORE|PGI` odnosno `AUDIT_PASS|BEFORE|TED`.

Kontrolisanim čišćenjem uklonjena su **53 testna sloga**. Uklonjeno je 12 iz PI_DDD, 14 iz PI_DD, 17 iz PI_DDD_HIST i 10 iz PI_DD_HIST. AFTER je u svakoj sesiji potvrdio `AUDIT|AFTER|2099-06|0|0|0|0|0` i `AUDIT|AFTER|2099-07|0|0|0|0|0`, uz `AUDIT_PASS|AFTER|PGI` i `AUDIT_PASS|AFTER|TED`. Potvrđeno je odsustvo osnovnih, istorijskih i lock slogova, uključujući svih 14 fizičkih ID-jeva i svih 13 operacionih UUID-jeva.

**91.5.B.4.5 i kompletna faza 91.5 su završene.** Očišćeni periodi ostaju prazni. Za eventualnu novu integracionu proveru potreban je novi namenski fixture i novi run ID prema ovom postupku. Ranija pretprodukcijska pitanja i ograničenja ostaju evidentirana. Sledeća faza je **91.7 – Implementacija editovanja React forme**. [Projektni napredak](../../MONTHLY_REPORT_PROGRESS.md#formalno-zatvaranje-faze-915)


## Budući ciklusi posle 91.7.G.2

Pre novog CLEANUP-a proveriti novi manifest kroz nezavisni read-only inventar po punim ključevima, fizičkim ID-jevima i UUID-jevima. Za svaku operaciju potvrditi tačnog autora i da sve istorijske stavke te operacije pripadaju fixture-u. Privremeni VN profil iz završenog julskog ciklusa bio je razlog za uvođenje izuzetaka. Odobrenje važi samo za konkretni novi ciklus. Istorijski audit i njegovi manifesti ostaju evidencija svog ciklusa.

Potpuno sintetički primer parametara, samo za prikaz formata:

```sql
action_name CONSTANT VARCHAR2(12) := 'CLEANUP';
period_input CONSTANT VARCHAR2(7) := '2099-07';
run_id_input CONSTANT VARCHAR2(14) := '20261212091500';
approval_input CONSTANT VARCHAR2(40) := 'CLEANUP_TEST_FIXTURE_WITH_IDENTITIES';
item_ids_input CONSTANT VARCHAR2(139) := '9000001,9000002,9000003,9000004,9000005,9000006,9000007';
operations_input CONSTANT VARCHAR2(4000) := '11111111-2222-4333-8444-555555555555';
exceptions_input CONSTANT VARCHAR2(4000) := '2099-07|20261212091500|11111111-2222-4333-8444-555555555555|101|202|3';
```

Bez izuzetaka koristiti `CLEANUP_TEST_FIXTURE` i `exceptions_input := NULL`. Za POSTCHECK obe liste operacija i izuzetaka postaviti na NULL. Ne pokretati čišćenje ako identitet nedostaje ili odstupa. Prvo proveriti sve slogove te operacije, pa odobriti jedan tačan identitet po UUID-u. Skripta odbija duplikate, pogrešan period ili run ID, izuzetak koji nije na listi operacija, identitet koji odstupa i izuzetak bez odgovarajućeg istorijskog sloga.

| Period | ID1 | VREPOC | VREZAV | TRAJ | T3 vidljiv |
| --- | --- | --- | --- | --- | --- |
| 2099-06 | 93 | 14.06.2099. 05:04 | 15.06.2099. 07:04 | 1:02 | Da |
| 2099-06 | 94 | 29.06.2099. 00:00 | NULL | 2:00 | Da |
| 2099-06 | 95 | 19.06.2099. 00:00 | NULL | 2:00 | Ne |
| 2099-07 | 93 | 14.07.2099. 05:04 | 15.07.2099. 07:04 | 1:02 | Da |
| 2099-07 | 94 | 30.07.2099. 00:00 | NULL | 2:00 | Da |
| 2099-07 | 95 | 19.07.2099. 00:00 | NULL | 2:00 | Ne |

Vremena su do sekunde, `:00`. CREATE proverava trajanje pre prvog DML-a preko `PGI.PI_TRAJANJE.UZMI_DAT_DEO` u formatu DC. Otvorenim događajima računa do ponoći posle datuma izveštaja. Ako poziv ili rezultat odstupa, zaustaviti ciklus i proveriti instalirani potpis i izlaz funkcije. Izvršavanje ove nove putanje nad Oracle bazom još nije provereno.

Pri prvoj odobrenoj Oracle proveri nad novim fixture-om uporediti inventar pre i posle svakog negativnog scenarija. Proveriti redom pogrešan format, nedostajuću komponentu, duplirani UUID, pogrešan period ili run ID, UUID izvan liste operacija, pogrešan trojni identitet i pravilno formatiran ali neiskorišćen izuzetak. Očekuje se odbijanje bez COMMITTED markera i identičan inventar. Zatim potvrditi odgovarajući CLEANUP i nezavisni POSTCHECK. Završeni istorijski ciklusi služe samo kao evidencija.

## G.3 — završna Oracle verifikacija

Za novu proveru neiskorišćenog izuzetka ovaj read-only postupak sa CHECK_PURGE ima prednost nad ranijim negativnim CLEANUP postupkom.

Koristiti namenski EMSDB19CTEST. Na računaru sa poslovnom mrežom pod PGI i TED pre rada proveriti svih šest parametara. Očekivano je `EMSDB | emscdb | EMSDB | emsdb.ems.local | emsdb19ctest | PGI` ili `TED`, neosetljivo na veličinu slova. Odstupanje zaustavlja postupak.

```sql
SELECT SYS_CONTEXT('USERENV','DB_NAME') AS DB_NAME,
       SYS_CONTEXT('USERENV','DB_UNIQUE_NAME') AS DB_UNIQUE_NAME,
       SYS_CONTEXT('USERENV','CON_NAME') AS CON_NAME,
       SYS_CONTEXT('USERENV','SERVICE_NAME') AS SERVICE_NAME,
       SYS_CONTEXT('USERENV','SERVER_HOST') AS SERVER_HOST,
       SYS_CONTEXT('USERENV','SESSION_USER') AS SESSION_USER
FROM DUAL;

WITH samples AS (
    SELECT '06/93' AS fixture_group, TIMESTAMP '2099-06-15 07:04:00' AS until_at, TIMESTAMP '2099-06-14 05:04:00' AS start_at FROM DUAL
    UNION ALL SELECT '06/94', TIMESTAMP '2099-07-01 00:00:00', TIMESTAMP '2099-06-29 00:00:00' FROM DUAL
    UNION ALL SELECT '06/95', TIMESTAMP '2099-06-21 00:00:00', TIMESTAMP '2099-06-19 00:00:00' FROM DUAL
    UNION ALL SELECT '07/93', TIMESTAMP '2099-07-15 07:04:00', TIMESTAMP '2099-07-14 05:04:00' FROM DUAL
    UNION ALL SELECT '07/94', TIMESTAMP '2099-08-01 00:00:00', TIMESTAMP '2099-07-30 00:00:00' FROM DUAL
    UNION ALL SELECT '07/95', TIMESTAMP '2099-07-21 00:00:00', TIMESTAMP '2099-07-19 00:00:00' FROM DUAL
)
SELECT fixture_group, PGI.PI_TRAJANJE.UZMI_DAT_DEO(until_at, start_at, 'DC') AS TRAJ
FROM samples ORDER BY fixture_group;
```

Pod PGI očekivati za oba meseca `1:02, 2:00, 2:00`. Generisati zasebne nove UTC oznake u PowerShell-u:

```powershell
$runJune = [DateTime]::UtcNow.ToString('yyyyMMddHHmmss')
Start-Sleep -Seconds 1
$runJuly = [DateTime]::UtcNow.ToString('yyyyMMddHHmmss')
Write-Output "2099-06: $runJune"
Write-Output "2099-07: $runJuly"
```

Za svaki mesec koristiti njegov RUN_ID i sveže namenske TOAD sesije. U privremenoj kopiji `fixture.sql` za svako izvršavanje zameniti sedam bind izraza literalima prema tabeli. `period_input` i `run_id_input` su obavezni u svakom redu. Koristiti F9 bez završne kose crte ili Script Runner sa samostalnom kosom crtom i `SET SERVEROUTPUT ON SIZE UNLIMITED`.

| Korisnik | `action_name` | `approval_input` | `item_ids_input` | `operations_input` | `exceptions_input` | Očekivanje |
|---|---|---|---|---|---|---|
| PGI | PRECHECK | NULL | NULL | NULL | NULL | CHECKED\|PRECHECK |
| PGI | CREATE | CREATE_TEST_FIXTURE | NULL | NULL | NULL | COMMITTED\|CREATE, 6 GROUP i 7 ITEM |
| TED | VERIFY | NULL | NULL | NULL | NULL | CHECKED\|VERIFY, T1–T4 1/2, 1/1, 2/2, 1/0 |
| PGI | CHECK_PURGE | CLEANUP_TEST_FIXTURE_WITH_IDENTITIES | novi ITEM ID-jevi | stvarni UUID-jevi i sintetički UUID | legitimni i sintetički izuzetak | ORA-20850 sa `unused history identity exception` |
| PGI | CHECK_PURGE | CLEANUP_TEST_FIXTURE_WITH_IDENTITIES | novi ITEM ID-jevi | stvarni UUID-jevi | legitimni izuzeci | HISTORY i CHECKED\|CHECK_PURGE |
| PGI | CLEANUP | odgovarajuće odobrenje | novi ITEM ID-jevi | stvarni UUID-jevi ili NULL | legitimni izuzeci ili NULL | COMMITTED\|CLEANUP |
| TED | POSTCHECK | NULL | novi ITEM ID-jevi | NULL | NULL | CLEAN\|0\|0\|0\|0\|0 |

`CHECK_PURGE` ima 11 znakova i koristi postojeći `VARCHAR2(12)`. Bira se direktno u zajedničkom bloku. Ovaj režim pokreće Oracle read-only transakciju, koristi iste provere manifesta i istorije i završava sa ROLLBACK. CLEANUP u novoj sesiji ponavlja validaciju i zaključavanje redova. Koristiti julski fixture za UI i istoriju i nad njim oba CHECK_PURGE pokušaja. Jun koristiti za proveru trajanja i read-only prikaza, zatim redovni CLEANUP. Identitet van podrazumevane liste koristiti samo ako već postoji odobren nalog, bez izmene mapiranja ili privilegija. Bez takvog naloga osnovni CHECK_PURGE scenariji mogu se izvesti sa standardnim autorima i sintetičkim izuzetkom, dok je ponovna funkcionalna verifikacija legitimnog nestandardnog autora BLOCKED.

Pod TED nakon VERIFY proveriti original naspram API vidljivosti. U upitima zameniti :period, :run_id i liste literalima svog manifesta:

```sql
SELECT ID_PI_DD, ID1, DATIZV, VREPOC, VREZAV, TRAJ
FROM PGI.PI_DD
WHERE ID_S_TIPD = 3
  AND DATPRI = TO_DATE(:run_id, 'FXYYYYMMDDHH24MISS')
  AND DATIZV >= TO_DATE(:period || '-01','FXYYYY-MM-DD')
  AND DATIZV < ADD_MONTHS(TO_DATE(:period || '-01','FXYYYY-MM-DD'),1)
ORDER BY ID1;

SELECT ID1, DATIZV, VREZAV, TRAJ
FROM PGI.PI_MM_PRIP_V
WHERE ID_S_TIPD = 3
  AND DATIZV >= TO_DATE(:period || '-01','FXYYYY-MM-DD')
  AND DATIZV < ADD_MONTHS(TO_DATE(:period || '-01','FXYYYY-MM-DD'),1)
  AND (VREZAV IS NOT NULL OR DATIZV >= ADD_MONTHS(TO_DATE(:period || '-01','FXYYYY-MM-DD'),1)-1)
ORDER BY ID1;

SELECT 'PI_DDD_HIST' AS source, COUNT(*) AS rows_found FROM PGI.PI_DDD_HIST
WHERE ID_OPERACIJE IN (:operation_ids)
UNION ALL
SELECT 'PI_DD_HIST', COUNT(*) FROM PGI.PI_DD_HIST WHERE ID_OPERACIJE IN (:operation_ids);

SELECT 'PI_DD' AS source, COUNT(*) AS rows_found FROM PGI.PI_DD
WHERE ID_PI_DD IN (:item_ids)
UNION ALL
SELECT 'PI_DD_HIST', COUNT(*) FROM PGI.PI_DD_HIST WHERE ID_PI_DD IN (:item_ids);
```

Za sintetički UUID prvo očekivati nulu u obe istorijske tabele bez filtera perioda. Dodati ga na kraj liste stvarnih operacija i formirati unos `PERIOD|RUN_ID|UUID|ID_USER|ID_KOR|ID_S_KOM` sa sintaksički ispravnom trojkom i istim periodom/run ID-jem. Pre i posle oba CHECK_PURGE pokušaja pod TED sačuvati i porediti iste G/I/H/L upite iz frontend vodiča, uključujući ključeve, istorijske identifikatore i vrednosti. Oba pokušaja moraju ostaviti podatke identičnim, bez COMMITTED markera. Za kontrolni pozitivan pokušaj ukloniti sintetički unos iz obe liste. Ako legitimnih izuzetaka nema, tada koristiti `CLEANUP_TEST_FIXTURE` i NULL za izuzetke. Nakon stvarnog CLEANUP-a, nezavisni POSTCHECK i oba završna upita za svaki period moraju vratiti nule. U listu UUID-jeva za završnu proveru uključiti sve stvarne operacije tog novog ciklusa.

PASS zahteva traženi marker ili tačan razlog odbijanja i odgovarajući nezavisni snapshot. FAIL je odstupanje u vrednosti, inventaru, poruci ili neočekivani upis. BLOCKED je nedostatak odobrenja, testnog profila ili pristupa, ili ranije zaštitno odbijanje koje spreči ciljanu proveru. Pri FAIL-u prekinuti zavisne korake i proveriti stanje čitanjem. Fixture 2099-07 / 20261214110932 iz ciklusa 14.12.2026. je očišćen. Njegovi identifikatori su arhivski.

### Arhivski zapis G.3 — 15.12.2026.

Backend `934788add03fff6758ba01095ec0a3cdce1b8c01` verifikovan je na bazi sa identitetom `EMSDB | emscdb | EMSDB | emsdb.ems.local | emsdb19ctest`. Direktna provera funkcije dala je `1:02`, `2:00`, `2:00` za oba meseca. CREATE i VERIFY iz repozitorijumske skripte su PASS. Za oba meseca potvrđena je T3 vidljivost grupa 93 i 94 i odsustvo grupe 95 iz prikaza.

| Period | RUN_ID | Fizički ID-jevi | Inventar pre čišćenja | Završni status |
|---|---|---|---|---|
| 2099-06 | `20261215121730` | `1112008–1112014` | 6 grupa, 7 stavki, bez istorije | **CLEANED AND VERIFIED** |
| 2099-07 | `20261215121732` | `1112015–1112021` | 6 grupa, 7 stavki, 3 grupna istorijska zapisa i 1 istorijski zapis stavke | **CLEANED AND VERIFIED** |

Četiri stvarne julske operacije, samo za arhivsku evidenciju:

- `af799a1b-00e3-421f-9e6c-036070c86477`
- `3eaa3e72-be22-408c-87c5-de53bf732a6a`
- `b5ae9ee0-ff6f-4807-9c7c-7ff502b6f628`
- `aae65366-21d5-4d97-92e4-23df478ff093`

**TEST01 6.2.9 je PASS.** Negativni CHECK_PURGE koristio je sve četiri stvarne operacije i sintetički UUID `11111111-2222-4333-8444-555555555555`, prethodno potvrđen kao odsutan iz obe istorijske tabele. Rezultat je bio `ORA-20850: Fixture refused: unused history identity exception`. Pozitivan CHECK_PURGE sa četiri stvarna UUID-a, `CLEANUP_TEST_FIXTURE` i bez izuzetaka dao je `HISTORY|3|1` i `CHECKED|CHECK_PURGE`.

Tri nezavisna TED snimka (pre, posle negativnog i posle pozitivnog pokušaja) imala su iste prikazane vrednosti, ključeve, fizičke ID-jeve, DATPRI/DATIZM, istorijske ID-jeve, ROWID vrednosti, UUID-jeve, autore i istorijske vrednosti. Za grupne CLOB-ove poređeni su NULL/CLOB stanje i dužina. Legitimni nestandardni autor nije ponovo praktično testiran 15.12.2026. Prethodni uspešni CLEANUP od 14.12.2026. ostaje zaseban dokaz.

PGI CLEANUP prošao je za oba perioda. Nezavisni TED POSTCHECK vratio je `CLEAN|0|0|0|0|0` za svaki period. Završna SQL kontrola potvrdila je nulu u PI_DDD, PI_DD, PI_DDD_HIST i PI_MM_LOCK po periodima, u PI_DD i PI_DD_HIST po svih 14 fizičkih ID-jeva i u obe istorijske tabele po četiri stvarna UUID-a. Ukupno je uklonjeno 30 testnih redova. RUN_ID vrednosti, fizički ID-jevi i UUID-jevi ovog ciklusa ostaju arhivski.

### DATIZV pravilo od 25.12.2026.

Novi CREATE fixture koristi DATIZV u ponoć, VREPOC/VREZAV ostaju puna vremena događaja. Sve akcije koriste isti generisani ključ. Postojeći julski fixture RUN_ID 20261221122515 ostaje sa starim punim vremenom 08:12:01–08:12:06 u VERIFY/RECOVER/CHECK_PURGE/CLEANUP/POSTCHECK. CREATE sa tim run ID je odbijen. Go helper koristi isti izuzetak, a istorijski audit-cleanup.sql ostaje vezan za ranije manifeste. Ne koristiti stari audit za novi fixture. Ne menjati postojeće redove. Testovi sintetičkih punih datuma ostaju. Trenutni fixture ima 19 PI_DD_HIST i 9 PI_DDD_HIST, 0 fizičkih i 0 aktivnih lock slogova, prema proveri 25.12; ne ponavljati mutirajuću integraciju nad njim.
