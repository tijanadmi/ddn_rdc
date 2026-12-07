# Oracle fixture za integraciono testiranje mesečne pripreme

Jun 2099 je rezervisan za repository paket, jul 2099 za HTTP paket. Svaki period koristi poseban run ID. Koordinirati termin sa vlasnikom testne baze i koristiti jednu pripremu, jedan testni proces i jedno čišćenje po periodu. Završiti sve sesije za mutacije i testne procese pre čišćenja. Koristiti novu, namensku SQL*Plus ili SQLcl sesiju bez prethodnog otvorenog posla. Spool čuvati lokalno van repozitorijuma.

## 1. PGI priprema

Prijaviti se interaktivno na testni servis sa nalogom PGI. U primeru je jun, za jul promeniti period, spool i run ID. Run ID je jedinstvena UTC vremenska oznaka u formatu YYYYMMDDHHMMSS. Zabeležiti ga pre pokretanja, sačuvati i kod ponovnog povezivanja. Ista vrednost se upisuje u DATPRI grupa i stavki kao nepromenljiva oznaka vlasništva.

Pokrenuti iz korena backend repozitorijuma. SQL skripte same proveravaju svih šest parametara identiteta. Za CREATE i CLEANUP zahtevaju i zasebnu oznaku odobrenja.

```sql
WHENEVER SQLERROR EXIT FAILURE ROLLBACK
WHENEVER OSERROR EXIT FAILURE ROLLBACK
SPOOL prep-save-2099-06-precheck.log
VARIABLE fixture_period VARCHAR2(7)
VARIABLE fixture_run_id VARCHAR2(14)
VARIABLE fixture_approve VARCHAR2(40)
VARIABLE fixture_item_ids VARCHAR2(119)
VARIABLE fixture_operations VARCHAR2(4000)
EXEC :fixture_period := '2099-06'
EXEC :fixture_run_id := '20261207173500'
@docs/oracle/monthly-preparation-save/precheck.sql
SPOOL OFF
```

Potvrditi `CHECKED|PRECHECK`. Pregledati RUN i GROUP zapise iz precheck spoola i sačuvati ih pre kreiranja. Provera obuhvata zauzetost celog meseca u poslovnim tabelama, istoriji grupa i lock tabeli, uključujući istekle lock-ove. Proveravaju se šifarnici i direktan rezultat funkcije za MRC budućeg T4 događaja. Prvi prolaz je read-only. Ako budući datum ne daje MRC ili šifarnik ne prolazi, prijaviti rezultat i zaustaviti se pre kreiranja. PI_DD_HIST nema datum grupe, pa se proverava po stvarnim fizičkim ID nakon njihove dodele, pre commit-a.

Tek uz odobrenje za DML, u istoj ili novoj namenskoj PGI sesiji sa ponovo definisanim istim periodom i run ID:

```sql
SPOOL prep-save-2099-06-create.log
EXEC :fixture_approve := 'CREATE_TEST_FIXTURE'
@docs/oracle/monthly-preparation-save/create.sql
SPOOL OFF
```

Potvrditi zapis COMMITTED|CREATE. Kreiranje i kontrola broja redova u view-ovima su u istoj transakciji. Brojevi grupa/stavki su T1 1/2, T2 1/1, T3 2/2, T4 1/0. Treća T3 grupa ostaje prisutna u osnovnim tabelama radi provere isključenja. T1 sadrži pravi EMPTY_CLOB i početne KOM vrednosti NULL, razmak, 0, 1, T2 pravi NULL, a T3 više od 4000 Unicode znakova. Sekvencu koristi postojeći trigger, sa očekivanim prazninama ako se transakcija poništi.

## 2. TED verifikacija

U zasebnoj sesiji pod TED, ponovo deklarisati pet bind promenljivih i postaviti isti period i run ID. Pokrenuti sledeće pre početka testova i sačuvati izlaz.

```sql
SPOOL prep-save-2099-06-ted.log
@docs/oracle/monthly-preparation-save/verify.sql
SPOOL OFF
```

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

Spoolovi i Go Manifest predstavljaju isti inventar. GROUP red nosi redni broj, puni DATIZV, tipd i ID1. ITEM red nosi redni broj, referencu na GROUP, fizički ID_PI_DD, VREPOC i ID2 ili NULL. RUN nosi period i run ID. Svi datumi ključa su do sekunde, a identifikatori decimalni stringovi. Za svaki uspešan batch dopisati ID_OPERACIJE u operationIds čim se dobije potvrđen rezultat. Posle prekida uporediti istoriju preko tačnih ključeva iz manifesta i tako pronaći ID operacije ako odgovor nije primljen. Ne beležiti sadržaj poslovnih polja ni poverljive podatke.

Ako se klijent prekine oko COMMIT-a, ponovo se povezati sa istim run ID i pokrenuti `@docs/oracle/monthly-preparation-save/recover.sql` uz novi spool. RECOVER proverava vlasništvo i ispisuje ITEM bez zavisnosti od lock-ova ili view-ova. Uspeh potvrđuje `CHECKED|RECOVER`. Pun ključ grupe uz DATPRI i položaj stavke (VREPOC, ID2) oporavljaju fizičke ID i kada spool iz CREATE nije završen. Ako inventar ne odgovara očekivanju, pregledati stanje samo čitanjem i tražiti zasebno odobrenje za oporavak. Ne pokretati ponovo CREATE dok stanje nije utvrđeno.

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

Pokrenuti PGI cleanup sa istim bindovima i run ID posle zatvaranja obe vrste testnih sesija.

```sql
SPOOL prep-save-2099-06-cleanup.log
-- Set fixture_item_ids to the six physical IDs from ITEM, in manifest order.
-- Set fixture_operations to the comma-separated approved UUIDs, or NULL if no writes were recorded.
EXEC :fixture_approve := 'CLEANUP_TEST_FIXTURE'
@docs/oracle/monthly-preparation-save/cleanup.sql
SPOOL OFF
```

Skripta proverava i zaključava samo namenske redove pre brisanja. Proverava istoriju po ključevima roditelja, WEB/U metapodacima, dozvoljenom profilu autora i izričito odobrenoj listi operacija iz manifesta. Ako odgovor save operacije nedostaje, prvo pronaći UUID read-only proverom istorije po manifest ključevima i proveriti autora, komisiju, vreme i izvršeni scenario pre dodavanja na listu. Skripta zatim briše istoriju, stavke i zaglavlja u jednoj transakciji. Neočekivani zapis ili nepotpun inventar izaziva rollback. Završne provere zahtevaju nula redova za period u poslovnim tabelama, istoriji grupa i lock tabeli i nula istorijskih redova za prikupljene fizičke ID. Sačuvati COMMITTED|CLEANUP i proveriti rezultate ponovo iz nezavisne sesije, koristeći fizičke ID iz manifesta za istoriju stavki. Ponovo deklarisati iste bindove, postaviti period i run ID, iz manifesta prepisati svih šest različitih ID_PI_DD odvojenih zarezom i pokrenuti `@docs/oracle/monthly-preparation-save/postcheck.sql`. Uspešna nezavisna provera ispisuje `CLEAN|0|0|0|0|0`.

## Provere koje predstoje

Kompajliranje i izvršavanje skripti na EMSDB19CTEST, budući datum u T4_MRC_ZA_DAN i puna provera view-ova na pripremljenim podacima čekaju odobrenje i proveru na poslovnom računaru. Ne menjati šifarnike, grantove ni view-ove radi testa. Neaktivna vrsta događaja, prava komisije koja menja samo sopstveni izbor i nepoznat ishod commit-a ostaju izolovani scenariji. U B.4.3 i B.4.4 koriste se stvarni save, istorija, optimistički konflikt i batch rollback.
