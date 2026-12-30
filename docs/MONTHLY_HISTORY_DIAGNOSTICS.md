# Dijagnostika GET /mesecni/istorija

Prijavljen slučaj je jul 2099, T1, sve komisije, jedan događaj sa dve stavke. Chrome je izmerio 34,73 s čekanja i 0,84 ms preuzimanja. Vreme čekanja uključuje put do prvog bajta. Kratko preuzimanje ne meri vreme koje je backend potrošio na Oracle ili pripremu JSON-a.

## Merenje HTTP zahteva

Logovanje je podrazumevano isključeno. Samo vrednost `1` uključuje merenje pri pokretanju servera. Log ne sadrži parametre, zaglavlja, kolačiće, identitete, tekst greške ili sadržaj odgovora.

U PowerShell sesiji iz koje se pokreće backend postaviti `$env:TIS_MONTHLY_HISTORY_TIMING = "1"` i ponovo pokrenuti aplikaciju na uobičajen način. Na TEST okruženju otvoriti istoriju, izabrati Sve komisije i T1. Za izolovan zahtev koristiti direktnu putanju `/pogonski-izvestaj/mesecni/istorija?month=7&year=2099&komisija=0&tipd=1` u razvojnoj verziji sa dozvoljenom godinom 2099. Ostaviti karticu u fokusu do kraja. Ponoviti povratkom fokusa u karticu. Za gašenje ukloniti promenljivu i ponovo pokrenuti server.

Obe GET rute su u JWT grupi. Postojeći preparationAccessLogger preskače zaštićene putanje. Privremeni log daje samo redni broj u procesu, kanonsku rutu, trajanja, HTTP status i indikator prekida. X-History-Trace u Network panelu odgovara polju trace. Za prekinut zahtev bez zaglavlja pratiti par start/end u konzoli. Status 0 označava otkazan kontekst bez upisanog odgovora. Otkaz na klijentu ne garantuje da je Oracle odmah prekinuo izvršavanje.

| Polje u ms | Obuhvat |
| --- | --- |
| jwt | Middleware do ulaska u handler, uključujući proveru tokena |
| auth_identity | Provera korisnika, PGI prava, profila i očekivanog identiteta |
| params, build_sql | Validacija, kursor, bindovi i izrada SQL-a |
| query | QueryContext sa eventualnim čekanjem na konekciju i početnim čitanjem drajvera |
| first_next, fetch_group | Prvi Next, zatim preuzimanje, Scan, dekodiranje i grupisanje |
| list_return, prepare | Zatvaranje rezultata i povratak, zatim kursor i odgovor liste |
| detail_query_scan, detail_return | Upit i čitanje punih vrednosti, zatim dekodiranje i povratak |
| before_json, json, write | Provera prekida, Gin kodiranje do prvog Write i upis u HTTP writer |
| total | Ukupno vreme na serveru. Ne dodavati drugim merenjima. |

Uporediti zahteve pojedinačno. Preklapanje start/end otkriva konkurentne zahteve. Ako server meri znatno kraće od Chrome-a, proveriti posrednički server i mrežu. Ako dominira query, proveriti i čekanje na slobodnu konekciju. Ako dominira fetch_group, proveriti količinu CLOB podataka i broj redova posle spajanja.

## Izolacija Oracle rada

Lista koristi jedan SELECT i jedan konzistentan snimak. Go tajmer ne može da odvoji izvršavanje pojedinačnih CTE-ova tog SELECT-a. Sledeći test zasebno izvršava isključivo čitanja na jednoj provereno TEST konekciji. Zahteva postojeći testni app.env u korenu backend repozitorijuma. Pokrenuti samo imenovani test u zasebnom PowerShell prozoru, zatim zatvoriti prozor da se ne zadrži Oracle opt-in.

~~~powershell
$env:TIS_ORACLE_TEST = "1"
$env:TIS_HISTORY_DIAGNOSTICS_TARGET = "EMSDB19CTEST"
$env:TIS_HISTORY_PLAN = "1"
go test ./repository/oraclerepo -run '^TestMonthlyHistoryTimingOracle$' -count=1 -v
~~~

Pre prve probe `VerifyTED` na istoj rezervisanoj konekciji proverava `SYS_CONTEXT('USERENV', ...)`. Očekuje DB_NAME=EMSDB, DB_UNIQUE_NAME=emscdb, CON_NAME=EMSDB, SERVICE_NAME=emsdb.ems.local, SERVER_HOST=EMSDB19CTEST i SESSION_USER=TED. Greška ili nepodudarnost prekida test pre merenja. Parametri su fiksni za prvu stranicu, jul 2099, komisija 0, T1. Proveriti da original vraća jedan događaj i dve stavke. Original, bounded i original_warm moraju dati isti kompletan odgovor. Test ne ispisuje sadržaj odgovora. Zasebne probe totals, page_keys, page_items, projection, group_history i item_history uključuju zajedničke preduslove. Njihova vremena se ne sabiraju i nisu direktna vremena operatora originalnog plana. Projection ispituje T1 polja iz PI_MM_V, a istorijske probe čitaju WEB vrednosti pre završnog spajanja šifarnika i sortiranja.

Opcioni TIS_HISTORY_PLAN traži dodatno izvršavanje obe varijante sa gather_plan_statistics i čitanje redova plana preko DBMS_XPLAN.DISPLAY_CURSOR u istoj sesiji. Test šalje samo SELECT upite. Ne koristi EXPLAIN PLAN, DDL, DML ili upis u PLAN_TABLE. `plan_table_output` je kolona rezultata funkcije DISPLAY_CURSOR. Ako plan nije dostupan, evidentirati ograničenje. Ne menjati prava ili Oracle objekte. Uporediti Starts, A-Rows, Buffers i A-Time za pristup osnovnim tabelama pogleda, spajanja i sortiranja. Vremena nadređenih i podređenih operatora mogu se preklapati.

## Kako odlučiti o optimizaciji

1. Završni LEFT JOIN na PI_MM_V povezuje samo vidljive stavke stranice po fizičkom ID-ju i celom ključu. To ne garantuje mali fizički pristup pogledu. Testna varijanta bounded dodaje direktne granične datume i T1 samo u taj spoj. Ako je ponovljivo brža od oba originala uz manje čitanja i isti rezultat, predloženi prvi korak su ekvivalentni bindovani predikati u ON delu. Za sve tačke sačuvati uniju. Proveriti i T4 granu, koja postoji u tekstu upita i kada je izabran T1.
2. Ako su i page_keys ili totals spori, prvo proveriti EXISTS nad PI_MM_V, DISTINCT u items i presek sa pripremom. Brojači se po ugovoru računaju za ceo filtrirani skup. Zadržati proveru prava i uslov T3.
3. Ako su istorijske probe brze, a ceo plan spor, proveriti završne spojeve, grupisanje S_VRPD i sortiranje. Ako je problem samo projekcija, razmotriti izdvajanje uskog skupa ključeva pre poslovnih izraza. Izbeći N+1 i promenu snimka podataka.
4. U Chromium testu meriti otvaranje, fokus, promenu filtera i HTTP 500 odvojeno. StrictMode u razvoju može prekinuti prvi fetch. Provera identiteta na focus/visibilitychange privremeno isključuje upit. Vraćanje u ready uz staleTime 0 može ponovo učitati iste podatke. Predlog je objediniti uzastopne provere istog povratka fokusa i proveriti mogućnost izbegavanja duplog čitanja uz očuvanje obavezne provere identiteta, prava i svežine podataka. Ne isključivati zaštitu pristupa.

Za analizu su dovoljni redovi history start/end, zbirna vremena proba i redovi plana. Ne slati kolačiće, JWT, zaglavlje identiteta, kompletan HAR, sadržaj CLOB-a ili app.env.
