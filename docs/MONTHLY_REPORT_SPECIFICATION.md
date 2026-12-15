# PGI – specifikacija za Codex

Merodavna za identitet, autorizaciju, autorstvo i zaključavanje je [AUTHORIZATION_SPECIFICATION.md](AUTHORIZATION_SPECIFICATION.md). Pročitati MONTHLY_REPORT_ANALYSIS.md, MONTHLY_REPORT_PROGRESS.md i postojeće BACKEND_CONTEXT.md / FRONTEND_CONTEXT.md. Raditi fazno; ne menjati stare rute, izveštaje ili šemu bez odobrenja. Prvo pregledati stvarni kod i DDL; predloženi nazivi ruta/modela nisu postojeći ugovor.

## Faza 0 – identitet

Analiza postojećeg Go/React toka završena je u dokumentaciji. Ciljno AD potvrđuje identitet, poslovni profil određuje poslovni pristup, operaciju i obuhvat, uz centralnu rolu gde je usaglašena. Jednoznačan aktivni nalog se traži po `AD_USERNAME`. Stabilni `ID_USER` potiče iz `TED.TIS_USERS.ID`. Backend koristi aktivne redove `TED.TIS_USER_SIFRE` po `ID_USER`; jedan korisnik može imati više TIS šifara. `TIS_USERS.TIS_SIFRA` je nasleđeno polje. Usklađivanje `USERNAME` i uklanjanje redundantnih kolona zahteva zasebnu odobrenu migraciju.

Prilagoditi `getUserOptimized` i postojeći profilni endpoint uz proveru potrošača. Razlikovati `sql.ErrNoRows` od greške baze i koristiti fiksne SQL predikate ili allowlist-u. Stabilni ID u JWT-u, konačno ime claim-a, kompatibilnost postojećih tokena i ugovor profilnog endpointa razraditi pre izmene. Refresh mora proveriti aktuelna prava.

## Faza 1 – backend

Zadržati Gin handler → DatabaseRepo → OracleDBRepo, database/sql i go-ora/v2. Predloženi fajlovi su `cmd/api/piMMPreparation_handlers.go`, `repository/oraclerepo/piMMPreparation.go` i `models/preparation_models.go`. Dopuniti interfejs i JWT grupu ruta. Koristiti prefiks `PGI.`.

Za upis backend proverava validirani JWT, `TIS_USERS.STATUS = 'A'`, rolu `PGI`, aktivna mapiranja (`TIS_USER_SIFRE.STATUS = 'A'`) i tačno jedan mesečni profil preko normalizovane `PGI_KOR.SIFRA_PI`. Profil mora imati `TIP_PRIV_PRIP = 'TEH'`, `TIP_IZV_M = '1'` i aktivnu komisiju. `PGI_KOR.ID_S_KOM` referencira `S_KOM.ID`, a `S_KOM.SIFRA` od 1 do 8 određuje polja. Nula profila znači odbijanje upisa, a više od jednog konflikt konfiguracije. `PGI_KOR.STATUS` se privremeno ne proverava. `TIP_AKC` je informativan. T1–T10 i MRC se ne koriste kao filteri pripreme. Identitet, `ID_KOR`, komisiju i prava utvrđuje server. Klijentski poslovni kontekst služi samo kao validiran filter. Korisnik bez TIS šifre može čitati prema postojećim pravilima. Svi korisnici ovlašćeni za mesečnu pripremu mogu čitati sve događaje izabranog meseca i tačke, uključujući izbore svih osam komisija i komisijske korekcije.

### Matrica izmena
| S_KOM.SIFRA | PI_DDD | PI_DD |
|---|---|---|
| 1 (UP) | KOM1 | — |
| 2 (ZAM) | KOM2, TEKST; OPIST4 samo T4 | OPIS, NAPOMENA_ZAM, ID_S_VRPD_ZAM |
| 3 (VN/VNO) | KOM3 | NAPOMENA_VNO, ID_S_VRPD_VNO, TRAJ_VNO |
| 4 (DV) | KOM4 | NAPOMENA_DV, ID_S_VRPD_DV, TRAJ_DV |
| 5–8 | Odgovarajući KOM5–KOM8 | — |

Matrica komisijskih korekcija važi za T1–T3. ZAM jedina menja zajedničke tekstove. T4 obuhvata samo PI_DDD: svaka komisija može da promeni sopstveni KOM, a ZAM dodatno može da promeni TEKST i OPIST4. Originalne vrste i trajanja ostaju netaknuti. Nema dodavanja/brisanja događaja. SQL kolone birati isključivo iz serverske whitelist-e; bind svih vrednosti. Odbiti nedozvoljena polja, ne ignorisati ih.

### Predloženi API (uskladiti sa postojećim konvencijama)
- `GET /mesecni/priprema/komisije` (implementirano u 91.7.E.3.3.0) zahteva autentifikaciju i postojeću autorizaciju mesečne pripreme. Bez parametara, uz `Cache-Control: no-store`. Primer odgovora HTTP 200

  ```json
  {"aktivnaKomisija":{"id":42,"sifra":"2","naziv":"ZAM"},"podrzaneTacke":[1,2,3,4],"aktivniProfil":{"idUser":7,"idKor":99}}
  ```

  `aktivniProfil.idUser` (ID_USER), `aktivniProfil.idKor` (PGI_KOR.ID) i `aktivnaKomisija.id` (ID_S_KOM) potiču iz iste serverske autorizacije. Nema dodatnog upita. Go tipovi int64 i int sami ne garantuju preciznost u JavaScript-u. Za uspešan odgovor sva tri broja moraju biti u opsegu 1–9007199254740991. Neispravan rezultat daje 500 bez profila. Ostaju postojeće greške sa poljem `error` (400 parametri, 401 autentifikacija, 403 prava, 409 višestruki profili čak i unutar iste komisije, 500 interna greška, 503 nedostupnost). Klijent ne određuje identitet. U planiranoj E.3.3.B pre oporavka zaključavanja proveriti svež uspešan odgovor i sva tri identifikatora.


- `GET /mesecni/priprema?month=3&year=2020&tipd=1` vraća autorizovane grupe, `totalGroups` i `totalRows`. T4 koristi poseban izvor bez `PI_DD` redova. Vraća se ceo mesec za jednu tačku, bez serverske paginacije i odsecanja. Filtriranje i lokalna vizuelna paginacija pripadaju React prikazu. Stranica obuhvata cele grupe događaja sa svim stavkama.
- `GET /mesecni/priprema/lock` vraća dozvoljeno stanje bez tuđeg tokena. `POST /mesecni/priprema/lock` eksplicitno preuzima lock i vraća token sesije. `PUT /mesecni/priprema/lock/heartbeat` održava ga, a `POST /mesecni/priprema/lock/release` idempotentno oslobađa odgovarajući red.
- `POST /mesecni/priprema/izmene` čuva atomski batch grupa i redova sa tokenom, periodom, tačkom i originalnim i novim vrednostima. Prava i autor se utvrđuju serverom.
- `GET /mesecni/priprema/vrste-dogadjaja?tipd=1` vraća aktivne vrste događaja za T1–T3. Koristi PGI mesečnu autorizaciju, bez zahteva za zaključavanjem. Odgovor sadrži `tipd` i niz `vrste` sa `id` kao decimalnim stringom, `sifra` i `naziv`.
- `GET /mesecni/priprema/istorija` predviđa autorizovan paginiran pregled po ključu grupe ili `ID_PI_DD`. Tačan obuhvat čitanja ostaje otvoren.
- `GET /mesecni/priprema/objekat` predviđa pregled povezanih tačaka 1–3. Izmene kroz ovaj ekran čekaju potvrdu pravila.

Datumi grupe moraju očuvati tačan Oracle ključ; proveriti da li DATIZV ima vreme pre korišćenja date-only formata. Period filter >= početak meseca i < početak sledećeg. Sort DATIZV, ID_S_TIPD, ID1, ID2, VREPOC, ID_PI_DD; broj grupe DENSE_RANK ili grupisanje u Go. NUMBER(19) ID prenositi kao decimalni string radi JS preciznosti. JSON razlikuje izostavljeno polje (bez izmene) od null (brisanje vrednosti). TEKST CLOB čitati u celosti u okviru mesečnog rezultata. Izbore KOM1–KOM8 vratiti na nivou događaja i sačuvati NULL, razmak, 0 i 1. ID1 i ID2 sačuvati kao izvorne vrednosti, uključujući ID2=0 i ID2=NULL. RBR je izvedeni redni broj događaja, a redniBrojStavke je izvedeni redni broj unutar događaja. Trajanje string, ne time-of-day. Proveriti Oracle BYTE limite, LOV validnost i trostanje. Za T3 ne pretvarati DD:HH u HH:MM. T2 je u obimu čitanja.

Repository modeli obuhvataju punu projekciju pripremnih view-ova. Zadržati nullable vrednosti, datum sa sekundama i decimalne stringove za tehničke identifikatore. Kod T1–T3 proveravati konzistentnost TEKST-a, svih izbora i statusa i datuma grupe među stavkama. Javni read-only JSON ugovor realizovan je u 91.3.C sa namenskim DTO-om. Backend čitanje 91.3.A–D je završeno u planiranom obimu. Read-only React pregled 91.6 za T1–T4 je verifikovan i završen. Sledi backend zaključavanje u 91.4, pa upis i istorija u 91.5. SQL upiti se zadržavaju do ponovne procene performansi nakon React provere. [Završna HTTP verifikacija](MONTHLY_REPORT_PROGRESS.md#913d3--završna-http-verifikacija-i-zatvaranje-913)


**T3 – odabir stavki.** U poluotvorenom mesečnom opsegu uključiti stavku kada VREZAV nije NULL ili kada DATIZV pripada poslednjem kalendarskom danu. Repository računa početak poslednjeg dana iz ekskluzivne gornje granice i prosleđuje ga kao bind. Predikat se primenjuje nad DATIZV bez TRUNC. Grupisanje i brojači nastaju iz rezultata tog upita. Pravilo važi samo za T3 i primenjuje se na serveru.


### Zaključavanje

`PGI.PI_MM_LOCK` ima PK `(PERIOD, ID_S_KOM)` i kolone `ID_USER` (centralni vlasnik), `ID_KOR` (poslovni profil), `LOCK_TOKEN`, `DAT_LOCK`, `DAT_HEARTBEAT` i `DAT_EXPIRE`. Period je prvi dan meseca. Lock važi 5 minuta, heartbeat je na 30 sekundi. Jedan lock pokriva sve tačke za istu komisiju i mesec. Različite komisije rade nezavisno. Oracle generiše token konkretne sesije rada, a istekli lock se može preuzeti novim tokenom. Token ne izlagati drugim korisnicima i ne logovati ga.

`PGI.PI_MM_LOCK_PR` radi kao `AUTHID DEFINER`, bez `COMMIT` i `ROLLBACK`. Usaglašeni javni interfejs:

```sql
ACQUIRE_LOCK(P_PERIOD IN DATE, P_ID_USER IN INTEGER,
             P_LOCK_TOKEN OUT VARCHAR2);
HEARTBEAT(P_PERIOD IN DATE, P_ID_USER IN INTEGER,
          P_LOCK_TOKEN IN VARCHAR2);
CHECK_LOCK(P_PERIOD IN DATE, P_ID_USER IN INTEGER,
           P_LOCK_TOKEN IN VARCHAR2);
RELEASE_LOCK(P_PERIOD IN DATE, P_ID_USER IN INTEGER,
             P_LOCK_TOKEN IN VARCHAR2);
```

ACQUIRE, HEARTBEAT i CHECK ponovo razrešavaju profil i komisiju. CHECK koristi `FOR UPDATE WAIT 5` i proverava vlasnika, profil, token i istek. RELEASE briše samo odgovarajući period, korisnika i token. Idempotentan je i radi nakon opoziva poslovnih prava. Go pozivalac upravlja transakcijom. Acquire, heartbeat i release koriste kratke transakcije. Proveriti instalirani DDL, potpise i grantove pre implementacije.

### Otkazivanje acquire poziva

Context timeout pokreće otkazivanje, ali ne garantuje trenutni prekid Oracle operacije. Na testnoj bazi originalni repository poziv trajao je 6,0063261 s uz rok od 1 s. Dijagnostička sonda je za rokove od 1, 2 i 3 s izmerila približno 3,007 s, 6,009 s i 6 s. Kašnjenje je potvrđeno unutar `ExecContext` pri čekanju na zaključani red. Uzorkovanje Oracle sesije ne otkriva tačan uzrok odloženog mrežnog prekida. Ograničenje se privremeno prihvata zbog potvrđenog oporavka konekcije, naknadnog acquire/release ciklusa i odsustva zaostalih slogova.

Originalni Oracle integracioni test koristi context timeout od 1 s. Cilj je ukupni odziv do 4 s, a prekoračenje cilja se evidentira kao upozorenje. Odziv preko 10 s je neuspeh testa. Watchdog na 12 s oslobađa blokirajuću transakciju. Testni proces pokretati sa `-timeout=60s`. Deset sekundi je privremeni kriterijum prihvatljivosti integracionog testa, a ne garantovani maksimalni odziv produkcione aplikacije. Pre produkcije obavezno ponovo proceniti odziv i oporavak pri konkurentnim zahtevima.

HTTP sloj vraća uspešan acquire samo posle potvrđenog commit-a. Ne uvoditi automatsko ponavljanje acquire zahteva, uključujući slučaj nepoznatog ishoda. Frontend sprečava višestruko slanje zahteva za početak izmena, prikazuje stanje čekanja i daje odgovarajuću poruku pri neuspehu. Pre produkcije razmotriti HTTP timeout i oporavak nakon neuspešnog zahteva, uključujući proveru stanja zaključavanja. [Rezultati dijagnostike](MONTHLY_REPORT_PROGRESS.md#914b16d--odluka-posle-oracle-dijagnostike)

Faza 91.4.B je završena nakon uspešnog izvršavanja korigovanog Oracle testa na EMSDB19CTEST pod nalogom TED. Izmerenih 6,0077528 s uz rok context-a od 1 s dalo je očekivano upozorenje preko 4 s. Sve funkcionalne i bezbednosne asercije su prošle. Sledeća faza je 91.4.C – implementacija HTTP handlera i ruta za zaključavanje mesečne pripreme. [Završni rezultati](MONTHLY_REPORT_PROGRESS.md#završna-verifikacija-i-zatvaranje-914b)

### HTTP ugovor za zaključavanje

Sve četiri rute su u JWT grupi. GET, acquire i heartbeat koriste `authorizePGIMonthlyPreparation`. Release koristi `authorizeUser(ctx, "")`, pa aktivni centralni korisnik može osloboditi sopstveni lock i nakon gubitka PGI role ili profila. Identitet i komisija dolaze sa servera. Jedno zaključavanje obuhvata sve tačke za mesec i komisiju.

| Metod i ruta | Zahtev | Uspešan odgovor |
| --- | --- | --- |
| GET `/mesecni/priprema/lock` | Query `year` i `month` | 200, status za komisiju korisnika, uz isteklo zaključavanje prikazano kao slobodno |
| POST `/mesecni/priprema/lock` | JSON `year` i `month` | 201, status i `lockToken` posle potvrđenog commita |
| PUT `/mesecni/priprema/lock/heartbeat` | JSON `year`, `month` i `lockToken` | 200, obnovljeni status postojećeg aktivnog zaključavanja |
| POST `/mesecni/priprema/lock/release` | JSON `year`, `month` i `lockToken` | 204, prazno telo, uključujući ponovljeni release |

Status sadrži `period` sa `year` i `month`, `locked`, `owner` sa `fullName` i `expiresInSeconds`. Za slobodan period `owner` i `expiresInSeconds` su `null`. GET i heartbeat ne vraćaju token, interne identifikatore vlasnika ni identitet browser taba.

Mesec je ceo broj od 1 do 12, a godina od 1 do 9999, uz isključen decembar 9999. GET zahteva tačno po jednu vrednost za oba parametra. Mutation rute prihvataju samo `application/json` i odbijaju query parametre, nepoznata, nedostajuća i duplirana polja, neispravan JSON i dodatni sadržaj posle objekta. Ulazni token ima tačno 32 heksadecimalna znaka. Klijent ne zadaje korisnika, profil, komisiju ili tačku.

| HTTP | Javni kod ili odgovor |
| --- | --- |
| 400 | `invalid_request` |
| 401 | Postojeći autentifikacioni odgovor za neautentifikovanog ili neaktivnog korisnika |
| 403 | `preparation_forbidden` ili postojeći autorizacioni odgovor |
| 409 | `lock_occupied`, `lock_invalid_or_expired`, `ambiguous_profile` ili `lock_busy`. Autorizacioni resolver zadržava postojeći odgovor za višeznačan profil. |
| 503 | `service_unavailable` ili postojeći odgovor za nedostupnost pri autorizaciji |
| 500 | `internal_error` ili postojeći odgovor za internu grešku autorizacije |
| 500 / 503 | `lock_commit_failed`, uz 503 kada repository grešku klasifikuje kao privremenu |

Svi odgovori lock ruta imaju `Cache-Control: no-store`. Kanonske rute izostavljene su iz Gin access loga, a recovery ne ispisuje sadržaj zahteva ili panike. Pre Gin rutiranja, zasnovano na `EscapedPath()`, nestandardne lock putanje se odbijaju bez preusmeravanja. Dodatno dekodiranje samo klasifikuje zahtev i ne menja putanju. Ograničeno je na osam slojeva i 16 KiB po vrednosti kojoj je potrebno dodatno dekodiranje. Prekoračenja se odbijaju. Naziv `lockToken` u query parametrima, uključujući enkodirane varijante, proverava se i nezavisno od putanje. Sumnjivi zahtevi se odbijaju pre Gin logovanja i dobijaju `no-store`. Postojeća CORS politika ostaje na snazi.

Zaštita obuhvata aplikativni HTTP sloj. Pre produkcije proveriti logove eventualnog reverse proxy-ja i ponovo proceniti odloženo otkazivanje Oracle operacije. Faza 91.4.C je završena na osnovu izolovanih HTTP i kompletnih Go provera. Faza 91.4.D potvrdila je HTTP integraciju sa stvarnom Oracle testnom bazom. [Rezultati provera](MONTHLY_REPORT_PROGRESS.md#914c--završna-http-verifikacija)

### Završetak zaključavanja

Svih 11 provera faze 91.4.D prošlo je. Manuelni HTTP testovi potvrdili su status, acquire, ponovni acquire, heartbeat, odbijanje pogrešnog tokena i idempotentan release. Automatizovani HTTP Oracle test potvrdio je konflikt između različitih korisnika iste komisije za isti period i međusobnu izolaciju zaključavanja različitih komisija. Nezavisna SQL kontrola za januar–maj 2099. potvrdila je odsustvo zaostalih slogova.

Faze 91.4.D i 91.4.E su završene, kao i faza 91.4 u celini. Sledeća je 91.5 – čuvanje izmena i istorija promena. Implementacija sledi posle usaglašavanja specifikacije. Pre produkcije ostaju obavezne ponovna procena odloženog Oracle otkazivanja i kontrola poverljivih podataka u logovima eventualnog reverse proxy-ja. Forms ne koristi web zaključavanje, pa je optimistička provera originalnih vrednosti pri čuvanju obavezna. [Završni rezultati](MONTHLY_REPORT_PROGRESS.md#914d--http-integracija-sa-oracle-testnom-bazom)

### HTTP ugovor za čuvanje

Save prima jedan JSON objekat sa `year`, `month`, `tipd`, `lockToken` i nizom `dogadjaji`. Događaji nose puni ključ do sekunde i opcione nizove izmena i stavki. Svaka poslata izmena zahteva `polje`, `original` i `novo`. Identifikatori ostaju decimalni stringovi. Eksplicitni NULL, razmak i prazan CLOB ostaju zasebne vrednosti. Nepoznati i duplirani ključevi, nevalidan UTF-8 i neupareni Unicode surrogate označavaju neispravan zahtev.

Save prihvata `application/json` bez charset parametra ili sa `charset=utf-8` bez obzira na velika i mala slova. Prazan ili drugi charset i neispravno Content-Type zaglavlje daju 400 `invalid_request` pre repository poziva. Telo save zahteva ograničeno je na 20 MiB, uključujući zahteve bez Content-Length. Prekoračenje daje 413 `payload_too_large`. Save koristi validirani centralni identitet iz JWT-a. Repository proverava PGI profil i lock u istoj transakciji. Prazan batch prolazi iste provere. Save i LOV koriste stabilne kodove autentifikacionih i autorizacionih grešaka i `Cache-Control: no-store`.

Posle potvrđenog commita odgovor 200 vraća `idOperacije` i brojače `izmenjenoDogadjaja`, `izmenjenoStavki` i `izmenjenoPolja`. Za no-op ID je null i brojači su nula. Kod `original_value_conflict` odgovor 409 vraća prvi konflikt u nizu `konflikti` sa ključem, opcionim ID-jem stavke i poljem. Nepoznat ishod commita daje `save_commit_failed` uz 500 ili 503 za privremenu grešku, `ishod: "unknown"` i `idOperacije`, koji može biti null. Nema automatskog retry-ja. `operation_canceled` se javno mapira na 500 `internal_error`, kao kod lock endpointa.

Zaštita osetljivih URL-ova primenjuje se pre Gin rutiranja. Logovi i greške izostavljaju lockToken i sadržaj zahteva. Postojeća CORS politika i limit tela lock handlera ostaju na snazi.

### Transakcije, konkurentnost i istorija

Validirati zahtev i razrešiti aktuelna prava. U jednoj `sql.Tx` pozvati `CHECK_LOCK` sa serverskim `ID_USER`, zaključati poslovne redove doslednim redosledom, proveriti period, tačku, ključeve, dozvoljena polja i originalne vrednosti. Proveru originala raditi pod fizičkim zaključavanjem za relevantna polja. Promena nepovezanog komisijskog polja sama po sebi nije konflikt. Različite komisije mogu kratko čekati na isti fizički red, a ciljane izmene čuvaju tuđe kolone. Forms radi mimo aplikativnog lock-a, pa je ova optimistička provera obavezna i ne sprečava kasnije Forms upise. Proveriti CLOB poređenje, NULL/razmak, semantiku `DATIZM` i validaciju istorijski praznog `TEKST`.

Poslovni UPDATE i upis istorije izvršiti u istoj `sql.Tx` kao `CHECK_LOCK`; commit ide tek po uspehu svih koraka. Svaka greška poništava ceo batch. `PGI.PI_DD_HIST` identifikuje detalj preko `ID_PI_DD`, a `PGI.PI_DDD_HIST` grupu preko `DATIZV, ID_S_TIPD, ID1`. Evidentirati samo stvarno promenjena polja, sa CLOB starom i novom vrednošću, obaveznim `ID_USER`, poslovnim `ID_KOR` i `ID_S_KOM`, vremenom, akcijom, web izvorom i zajedničkim `ID_OPERACIJE`. Autor i kontekst dolaze sa servera. Forms izmene nisu u ovoj istoriji.

Predloženi ugovor grešaka je 401 za izostalu autentifikaciju, `ORA-20051 → 403`, `ORA-20052/20053/20054 i ORA-30006 → 409`, `ORA-20055 → 400`. Konflikt originalnih vrednosti daje 409, a neočekivane greške odgovarajući 5xx bez internih SQL detalja.

## Faza 2 – frontend

Završena faza 91.6 obuhvata read-only pregled T1–T4 sa indikatorom učitavanja, TanStack Query keširanjem, pretragom i paginacijom po celim grupama, panelom komisija i promenljivom visinom tabele i detalja. Za VN i DV prikazuju se originalno i efektivno trajanje, uz očuvane izvorne vrednosti. Tumačenje stvarno unetih korekcija ostaje odluka pre upisa. Dodatne mogućnosti opisane ispod slede u naknadnim fazama. [Završna provera 91.6](MONTHLY_REPORT_PROGRESS.md#916e--zatvaranje-read-only-faze)
Postojeći JS/React 19, Vite, React Router, TanStack Query v5, styled-components i shared UI/API. Nova stavka menija Priprema mesečnog izveštaja, ruta /mesecni/priprema; postojeći pregledi netaknuti. Predloženi pages/MonthlyPreparation.jsx, features/monthlyPreparation/, services/apiMMPreparation.js; proveriti stvarnu lokaciju shared API. Koristiti apiFetch (credentials/refresh), postojeći useUser i UI komponente. Query namespace ['pgi','mesecni','priprema', ...]; ne mešati postojeće ključeve.

Period mesec/godina; tabovi T1/T2/T3/T4. Zajednički header, status komisije i lease, broj grupa/redova, izabrani red, save/cancel, istorija. T1/T3 zajednička tabela sa konfiguracijom kolona; T4 posebna tabela MRC i tekst. Izbori svih komisija i njihove korekcije su vidljivi, a samo sopstveni izbor je izmenljiv; izbor na nivou grupe, ne detalja. Lokalni draft sa originalnim vrednostima; bez automatskog snimanja. Read-only pregled bez lock-a za korisnika sa pravom čitanja. Eksplicitno započeti pripremu. Heartbeat je na 30 s, istek nakon 5 min. Pri gubitku mreže ili nepotvrđenom lock-u onemogućiti čuvanje, sačuvati draft i omogućiti proveru stanja po povratku veze. Pri 409 postupiti prema uzroku i sačuvati draft za poređenje. Osloboditi lock pri završetku. Izlazak iz stranice je best effort. Drugi browser tab ne preuzima aktivni lock automatski. Ne oslanjati se na frontend kao bezbednosnu kontrolu. Upozoriti na nesnimljene izmene pri promeni perioda/izlasku; lease isti kroz tabove istog meseca. Posle save invalidirati relevantne query-je; ne pregaziti draft refetch-om. Editor TEKST u modalu, OPIS i komisijska napomena uz izabrani red; T4 OPIST4. Odnos OPIS/TEKST i pravila kombinovanog izveštaja ostaju otvoreni. Prazan T2 prikazuje se kao rezultat bez događaja.

## Faza 3 – testovi
Referentni mart 2020: T1 57 grupa/80 redova, T3 14/14, T4 13 grupa/0 fizičkih stavki, T2 0/0. Test prava svake komisije, pokušaj izmene tuđih polja, falsifikovan korisnik/token, dva korisnika iste komisije, različite komisije, expiry/heartbeat/release, konflikt Forms izmene, rollback podataka i istorije, CLOB i null/space, granice perioda, stabilno grupisanje, T3 dugo trajanje, T4 bez detalja, regresija postojećih login/report/PDF/Excel ruta. Testirati sa TED servisnim nalogom. Ne koristiti produkciju za testove. Oracle paket ima 12 izvršenih provera prema evidenciji napretka. Web integracioni testovi još predstoje, uključujući pasivan nalog, neaktivno mapiranje, neaktivnu komisiju, dnevni i mesečni profil istog naloga, višeznačnost, opoziv prava, zajedničku sql.Tx, ORA-30006, gubitak mreže i više tabova.
