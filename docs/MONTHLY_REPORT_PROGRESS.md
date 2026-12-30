# PGI – napredak i otvorena pitanja

Stanje prema razgovoru, 30.11.2026. Izmene baze izvršavala i testirala korisnica; dokumentacija nije nezavisna verifikacija baze.

## Završeno / potvrđeno
- [x] Korak 90 – pet dokumenata usklađeno sa AUTHORIZATION_SPECIFICATION.md i provereno.
- [x] Analiza Forms T1–T4, strukture PI_DD/PI_DDD, komisijskog izbora.
- [x] Novi INVISIBLE identifikatori, sekvence, triggeri, backfill i PK/indeksi prema prethodnim koracima; važni paketi validni, ranije invalidni ostali invalidni.
- [x] Izmena SLANJE_POGIZV za prenos ID_PI_PI; završni funkcionalni test još u toku.
- [x] PI_DD_HIST, PI_DDD_HIST i prateći objekti.
- [x] PI_MM_LOCK, PI_MM_LOCK_PR; acquire, zabrana iste komisije ORA-20052, različite komisije, expiry/reacquire, heartbeat, pogrešan token ORA-20053, release, ispravan token CHECK_LOCK OK.
- [x] PI_MM_PRIP_V i PI_T4_MM_PRIP_V, T4 izdvojena.
- [x] Mart 2020 T1: 80 redova, 80 jedinstvenih ID, 57 grupa; poslednji događaj DV134/4, 19:20–14:59, 19:39, N. APU, Sneg. T3 14 redova/14 grupa; T4 13 redova (stari i novi view); T2 nema redova. ID 10: 203 reda/grupe, van obima.
- [x] Prvi povezani web/PGI korisnik: TIS_USERS.ID=1, PGI_KOR.ID=311, ZAM, TEH, TIP_IZV_M=1.
- [x] TED grantovi izvršeni i provereni: SELECT novih view-ova, SELECT/INSERT istorije, EXECUTE lock paketa, SELECT lock tabele, UPDATE KOM1–8/TEKST/OPIST4/DATIZM na PI_DDD. Postojeći široki UPDATE PI_DD ostaje. Nema novih sinonima.

## Centralna autorizacija i zaključavanje u testnoj bazi

- [x] Kreirano centralno mapiranje `TED.TIS_USER_SIFRE` i definisan univerzalni `ID_USER` iz `TED.TIS_USERS.ID`.
- [x] Dodat `ID_USER` u `PGI.PI_DD_HIST`, `PGI.PI_DDD_HIST` i `PGI.PI_MM_LOCK`.
- [x] Izmenjen `PGI.PI_MM_LOCK_PR` za centralni identitet i serversko razrešavanje poslovnog profila.
- [x] Mapirani dodatni AD korisnici za testiranje.
- [x] Kreirana [AUTHORIZATION_SPECIFICATION.md](AUTHORIZATION_SPECIFICATION.md).
- [x] Uspešno završeno svih 12 planiranih testova Oracle paketa prema dostavljenim rezultatima.

| # | Test | Potvrđeni rezultat |
|---|---|---|
| 1 | ACQUIRE_LOCK | Kreiran lock i vraćen token. |
| 2 | Poslovni profil i komisija | Paket ih automatski razrešava iz centralnog korisnika. |
| 3 | Trajanje | Lock važi pet minuta. |
| 4 | HEARTBEAT | Obnovljen rok važenja odgovarajućeg lock-a. |
| 5 | Ponovni acquire | Aktivni lock nije preuzet. |
| 6 | CHECK_LOCK | Validan token prihvaćen. |
| 7 | Pogrešan token | CHECK_LOCK odbijen uz ORA-20053. |
| 8 | RELEASE_LOCK | Odgovarajući lock oslobođen. |
| 9 | Istek | Istekli lock preuzet sa novim tokenom. |
| 10 | Dva korisnika iste komisije | Drugi odbijen dok je lock aktivan, zatim uspešan nakon oslobađanja. |
| 11 | Dve različite komisije | Dva nezavisna lock-a za isti period. |
| 12 | Dve nezavisne Oracle sesije | Druga sesija dobija ORA-30006 dok prva drži transakciju otvorenom. Posle COMMIT prve sesije, druga uspešno izvršava CHECK_LOCK i RELEASE_LOCK. |

Ovi rezultati pokrivaju Oracle paket. Go `sql.Tx` sa CHECK_LOCK, poslovnim upisom i istorijom, HTTP mapiranje grešaka i React tokovi čekaju implementaciju i integracione testove.

## Faza 91.1 – centralni identitet i autentifikacija

- [x] Podfaza A – pregled koda i odobren plan.
- [x] Podfaza B – implementiran Go tok sa centralnim ID-em, tipiziranim tokenima, osvežavanjem aktuelnih rola i profilom preko aktivnih mapiranja.
- [x] Izvršen gofmt i uspešan `go build ./...`.
- [x] Korisnica je na kućnom računaru potvrdila uspešne automatizovane testove: `go test -v ./token`, `go test -v ./cmd/api`, `TestCentralUserResolution` (5/5 podtestova) i `TestBusinessProfileUsesActiveMappings` (4/4 podtestova). Prijavljena zvanična instalacija je Go 1.27.4, uz uključen Smart App Control.
- [x] `TestGetUser` čita `TIS_ORACLE_TEST_USERNAME` i proverava tačno AD ime i pozitivan `IDUser`. Integracioni režim bez imena prekida se pre Oracle konekcije.
- [x] 91.1.C.3.3.A – Korisnica je nakon izmena TestMain i TestGetUser ponovo izvršila izolovane repository testove. TestCentralUserResolution: PASS (5/5 podtestova). TestBusinessProfileUsesActiveMappings: PASS (4/4 podtestova). Ukupno trajanje 9.314 s. Go 1.27.4, Windows amd64, TIS_ORACLE_TEST=0. Windows Application Control nije blokirao izvršavanje.
- [x] Izvršen funkcionalni integracioni krug 91.1.C.3.3.B–C.11. Ishodi i ograničenja su u zapisu C.12 ispod.
- [x] U testnom okruženju potvrđeni su pozitivna AD prijava, Oracle čitanje centralnog ID-a i kontrolisana ponovna prijava. Otvoreni scenariji i trka pri osvežavanju sesije evidentirani su ispod.

## Sledeće faze

- [ ] Korak 91 – priprema preciznog zahteva za implementaciju.
- [ ] Korak 92 – implementacija i integraciono testiranje.
- [x] Analizirano postojeće stanje identiteta u Go i React kodu.
- [ ] Razraditi i odobriti zaseban plan migracije USERNAME/AD_USERNAME i nasleđenog TIS_USERS.TIS_SIFRA prema novom centralnom modelu.
- [ ] Bezbedna migracija i regresioni testovi DDN/TDN/PGI.
- [ ] Preuzeti stvarni DDL novih objekata i package spec/body; proveriti ugovor i transakcije.
- [ ] Backend read/access, lock API, save/audit, istorija, testovi.
- [ ] Frontend pregled, lease, draft/save, istorija, testovi.
- [ ] Integracioni test i plan produkcione migracije.

## Otvorena pitanja / rizici
- Završiti runtime test prenosa PI_PI → PI_DD. Nakon potvrđenog konkurentnog testa paketa u dve Oracle sesije ostaje Go integracioni test sa CHECK_LOCK, upisom i istorijom u istoj sql.Tx.
- Potvrditi FUP razliku TR/DV, prava korekcija T3/T2, eventualni T2 obim, prikaz zaštite, akciju po objektu.
- Potvrditi obuhvat čitanja pripreme, prikaz drugih komisija i čitanje istorije. Potvrditi DATIZM, validaciju praznog TEKST i NULL/razmak u KOM kolonama. Centralni nalog i mapiranje moraju biti aktivni za novi mehanizam. Širenje pravila na postojeće pristupe zahteva proveru potrošača. Čišćenje i eventualno uključivanje provere PGI_KOR.STATUS i DDN_KOR.STATUS zahtevaju zasebnu odluku.
- Pre formalnog zatvaranja dogovoriti obradu preostalih C.12 provera. LDAP transport, opoziv JWT-a, browser ponašanje cookie-ja i javni PDF ostaju posebne bezbednosne teme.
- Razraditi DDN prava po operaciji i migraciju centralnog autora, TDN matricu prava i odnos OPIS/TEKST.
- Proveriti istorijske grupe bez PI_DD/PI_DDD parnjaka i DATIZV sa vremenom.
- Pravila korišćenja komisijskih korekcija u budućoj štampi/Excel i kombinovanom izveštaju nisu definisana; ne menjati postojeće izveštaje.
- Forms namerno zaobilazi lease i web audit. Optimistička provera štiti od ranije nastalih konflikata, ne od kasnijih Forms izmena.
- TED ima široke privilegije; serverska autorizacija obavezna, dugoročno razmotriti servisni nalog sa minimalnim pravima.
- Dokumenti ne sadrže kompletne izvršene DDL skripte; pre implementacije pribaviti stvarne definicije, ne rekonstruisati potpise na osnovu pretpostavki.

## Faza 91.1.C.12 – rezultat od 03.12.2026.

Planirano testiranje je izvršeno u Oracle testnoj bazi uz stvarni AD, lokalni Go backend na 8081 i lokalne React aplikacije. Ovim zapisom ažuriran je raniji status da C.3.3.B i dalji koraci predstoje.

- Automatizovano C.3.1–C.3.3.A je prethodno prošlo na privatnom računaru. Oracle TestGetUser (C.3.3.B) prošao je na poslovnom računaru.
- C.1–C.2 i C.4–C.9 potvrdili su centralni ID, mapiranja, role, pokretanje, pozitivan login, strukturu tokena, profil, aktuelne role pri refresh-u i izvršene scenarije odbijanja naloga. Privremeno menjani status A i rola BI vraćeni su u prvobitno stanje.
- C.10 ima uslovne PASS za zamenu tipa tokena (validnost i rok kopija nisu neposredno provereni) i odbijanje nakon isteka (prisustvo cookie-ja neposredno pre zahteva nije potvrđeno). Bez tokena i sa neispravnim tokenom dobijen je 401, neispravan refresh je obrisao cookie-je, a validan refresh nakon isteka i naknadni profil dali su 200.
- Integraciono neizvršeno ili nepotpuno potvrđeno: pogrešna AD lozinka, višeznačan nalog, Oracle prekid, zaseban NULL status, legacy token, nezavisna potvrda AD koraka za neregistrovan nalog, ručna verifikacija potpisa i poređenje UUID pre/posle refresh-a. Trka među tabovima ostaje otvorena.
- C.11 PASS za portal, profil/avatar, PGI pristup, mesečni/dnevni pregled i PDF, DDN pregled/filtere/Excel i BI, pristup Šemama i Radu zaštite i logout. Više tabova PASS uz REG-02. Filter komisije neprimenljiv. DDN upisi nisu izvršeni.
- REG-01: 500 za /pogonskip, potrebno utvrditi Oracle/Scan uzrok i istorijski ishod. REG-02: potvrđen lokalni Vite 404 za /sheme?orgId=1, uz 200 za /sheme/?orgId=1.
- **Status je otvorena za pregled.** Dogovoriti postupanje sa uslovnim i neizvršenim proverama i odlučiti o oba REG nalaza pre formalnog zatvaranja. Predlog 91.2.A služi za odvojeno odobrenje.

[Detaljni rezultati](PHASE_91_1_INTEGRATION_TEST_RESULTS.md) · [Regresije i dijagnostika](PHASE_91_1_REGRESSION_ANALYSIS.md) · [Plan 91.2.A](PHASE_91_2_AUTHORIZATION_PLAN.md)

## Usaglašavanje 91.2.A i realizacija 91.2.B

- [x] Usaglašena zajednička arhitektura. PGI_KOR i DDN_KOR su merodavni poslovni izvori za pristup aplikaciji, čitanje, upise, obuhvat i posebna prava. Dodatni uslov centralne role za opšti pristup ostaje otvoren.
- [x] Implementiran i izolovano pokriven zajednički kontekst 91.2.B. Pozivalac ciljano proverava aktuelni nalog i potrebnu centralnu rolu. Postojeći endpointi zadržavaju dosadašnji tok.
- [x] 91.2.C završena u obuhvatu PGI autorizacionog resolvera za mesečnu pripremu. Potvrđen je paritet sa GET_KOMISIJA, izvršavanje Go SQL-a pod TED na testnoj bazi i aktivan status svih osam komisija.
- [x] 91.3 – backend čitanje završeno u planiranom obimu. Slede 91.6 (osnovni React pregled), 91.4 (zaključavanje) i 91.5 (upis i istorija, uključujući autorizaciju pojedinačnih izmena polja). Autorizacija postojećih PGI čitanja i ostalih izveštaja je zaseban posao.
- [ ] 91.2.D/E odložene do posle mesečnog PGI. Inventar, rizici i pitanja ostaju u planu. Pre produkcionog DDN puštanja razmotriti kompatibilnost autora i zatečene rizike.
- 91.1 formalno ostaje otvorena. REG-01 čeka Oracle dijagnostiku, REG-02 je zasebna frontend nepravilnost. Oba nalaza su otvorena i ne blokiraju lokalni PGI razvoj.

[Specifikacija](AUTHORIZATION_SPECIFICATION.md) · [Plan 91.2](PHASE_91_2_AUTHORIZATION_PLAN.md)

### Potvrde od 04.12.2026.

- 91.2.B je odobrena. Na poslovnom računaru sa Go 1.27.3 prošli su go build ./..., go vet ./..., svih 13 scenarija TestAuthorizeUser i Oracle integracioni TestGetAuthUserByID. Potvrđeni su ID_USER=1, očekivano AD ime i aktuelne role BI, DDN i PGI.
- Parametrizovani TestGetAuthUserByID već se nalazi u repozitorijumu od a1b65d7. Koristi testni ID, očekivano AD ime i očekivane role iz okruženja.
- Parametrizovani TestGetPGIMonthlyAuthorizationIntegration prošao je za ID_USER 1, 2 i 3. Sa TIS_ORACLE_TEST=0 potvrđen je očekivani SKIP. Namerno pogrešan očekivani ID_S_KOM za ID_USER=1 dao je očekivani FAIL (3 naspram stvarnog 2). Kontrolna provera potvrđuje pouzdanost asercije. Odbijanje neaktivnih naloga, nedostajućih prava i višeznačnih profila provereno je izolovano, bez dodatnih izmena Oracle podataka. [Rezultati i parametri](PHASE_91_2_AUTHORIZATION_PLAN.md)
- Lokalne provere 91.2.C (Go 1.27.4): build i vet paketa cmd/api i repository/oraclerepo su prošli. Test binarni fajlovi iz oba paketa su kompajlirani, ali Windows Application Control je blokirao izvršavanje. Build i vet celog repozitorijuma lokalno su blokirani pristupom module cache-u za zerolog. Git diff --check je prošao.
- Završne provere na poslovnom računaru: go test -count=1 ./... (uključujući cmd/api), go build ./..., go vet ./... i git diff --check su prošli. Git je prijavio samo LF/CRLF upozorenja.

## 91.3.B – ugovor i preliminarne Oracle provere

Usvojeno je čitanje T1–T4 za ceo izabrani mesec i tačku. Korisnici ovlašćeni za mesečnu pripremu vide sve događaje u tom obuhvatu, izbore svih osam komisija i komisijske korekcije. Aktivna komisija je serverski utvrđena. Čitanje čuva odvojene originale i korekcije i razlikuje NULL, razmak, 0 i 1. Grupni izbor i TEKST pripadaju događaju, OPIS stavci, a OPIST4 T4 događaju. T4 ima nula fizičkih stavki.

| Tačka | Najviše grupa | Najviše stavki | Najviše TEKST karaktera | Najviše OPIS karaktera |
| --- | ---: | ---: | ---: | ---: |
| T1 | 375 | 892 | 105842 | 103053 |
| T2 | 472 | 2661 | 163852 | 302772 |
| T3 | 1764 | 1777 | 211918 | 212379 |
| T4 | 52 | 0 | 89344 | — |

Maksimumi pojedinačnih mera mogu biti iz različitih meseci. Komisijske napomene su prema dostavljenim proverama bez sadržaja.

| Tačka i mesec | Redovi SELECT-a | Preliminarno vreme | Nalog |
| --- | ---: | ---: | --- |
| T1 mart 2020. | 80 | prosečno 290 ms | PGI |
| T1 maj 1999. | 892 | 1 s | TED |
| T2 maj 1999. | 2661 | 3 s | TED |
| T2 maj 2018. | 963 | 1 s | TED |
| T2 septembar 2015. | 935 | 1 s | TED |
| T3 jun 1999. | 1777 | 2 s | TED |
| T4 maj 1996. | 52 | 64 ms | TED |
| T4 maj 1999. | 31 | 87 ms | TED |

Dostavljeni rezultati su iz EMSDB19CTEST. Brojevi odgovaraju kontrolnim upitima, a TED ima pristup oba view-a. TOAD Query Viewer prikazuje 25 obrađenih redova. Završna merenja kompletnog repository čitanja sa CLOB sadržajem i veličine JSON-a prikazana su ispod. Ukupno HTTP vreme ostaje za 91.3.D.

### Implementacija repository sloja

Dostavljeni Oracle metapodaci potvrđuju 85 kolona u PI_MM_PRIP_V i 17 u PI_T4_MM_PRIP_V. T4 DDL i metapodaci se slažu. Projekcije obuhvataju svih 85 i 17 kolona, uključujući STATUS, DATPRI i DATIZM za T4 događaje. Grupni status i datumi kod T1–T3 proveravaju se zajedno sa grupnim tekstom i izborima. T1–T3 vraćaju grupni TEKST i izbore KOM1–KOM8, stavke sa identifikatorima, OPIS, originalna vremena i oba trajanja TRAJ/TRAJ1, podatke za prikaz i odvojene ZAM, VN i DV korekcije. T4 vraća grupni ključ, TEKST, izbore, MRC i OPIST4, sa praznim nizom stavki. FUP se prenosi iz view-a bez dodatne klasifikacije. Upiti čitaju poluotvoreni mesečni opseg, bez limita redova. CLOB se čita direktno iz projekcije. Završne Oracle provere čitanja dugog teksta navedene su ispod. Metapodaci potvrđuju TEKST kao CLOB, DATIZV/VREPOC/VREZAV kao DATE i tehničke ID kao NUMBER(19,0). DATA_LENGTH=4000 za CLOB se ne koristi kao ograničenje teksta. TRAJ, TRAJ1, TRAJ_DV i TRAJ_VNO su VARCHAR2(8) i prenose se bez konverzije. NAPON (NUMBER(5,2)) i SNAGA (NUMBER(8,2)) projektuju se kao nullable decimalni tekst sa tačkom, nezavisno od NLS postavke sesije.

### Oracle integraciona provera 91.3.B

Pre uključivanja TIS_ORACLE_TEST=1 proveriti efektivni DB_SOURCE i DB_DRIVER, testni host, servis i TED nalog prema [vodiču C.3.3.B](PHASE_91_1_INTEGRATION_TEST_GUIDE.md). TestMain zahteva i neprazan TIS_ORACLE_TEST_USERNAME. U namenskoj sesiji za svaki slučaj postaviti sledeće promenljive.

| Promenljiva | Namena |
| --- | --- |
| TIS_ORACLE_TEST_PREP_MONTH | Mesec u formatu YYYY-MM |
| TIS_ORACLE_TEST_PREP_POINT | Tačka 1–4 |
| TIS_ORACLE_TEST_PREP_GROUPS | Očekivani broj grupa |
| TIS_ORACLE_TEST_PREP_ROWS | Očekivani broj fizičkih stavki |
| TIS_ORACLE_TEST_PREP_TOTAL_TEXT | Opcioni zbir dužina TEKST-a u Unicode znakovima, jednom po događaju |
| TIS_ORACLE_TEST_PREP_MAX_TEXT | Opciona očekivana najveća dužina grupnog teksta, u Unicode znakovima |
| TIS_ORACLE_TEST_PREP_TEXT_FRAGMENT | Opcioni, tačno poznati ćirilični fragment grupnog teksta, poželjno blizu kraja dugog CLOB-a |

```powershell
go test -count=1 -v ./repository/oraclerepo -run '^TestGetPiMMPreparationIntegration$'
```

Za mart 2020. očekivati parove grupa/stavki 57/80, 0/0, 14/14 i 13/0 za T1–T4. Za maj 1999. proveriti T1 sa 892 stavke i brojem grupa iz kontrolnog upita za isti mesec, kao i T4 sa 31 grupom i 0 stavki. Potvrditi najveće referentne dužine, 4096 i 5982 znakova, i porediti sadržaj dugog teksta sa Oracle vrednošću. Sa TIS_ORACLE_TEST=0 integracija preskače konekciju. Završni rezultati za ove periode zabeleženi su ispod.

Izolovani testovi pokrivaju mapiranje i NULL novih kolona, redosled projekcije, velike identifikatore, pune datume, duge Unicode tekstove, grupne konflikte i granice meseca. Oracle integracioni test beleži vreme kompletnog repository čitanja, broj grupa i stavki, zbirnu i najveću dužinu TEKST-a, vreme JSON serijalizacije i veličinu JSON-a u bajtovima. Log sadrži samo mere. Vremenski prag prolaza nije uveden. Ukupno HTTP vreme meriće se u 91.3.D.

### 91.3.B.7 – završni rezultati

Ova merenja su istorijski rezultati pre T3 korekcije iz 91.6.C.0.

**91.3.B je završena.** Na poslovnom računaru su za commit 5988288 prošli go test -count=1 ./..., go build ./... i go vet ./.... Svih 12 izvršavanja TestGetPiMMPreparationIntegration prošlo je na EMSDB19CTEST pod nalogom TED.

| Period | Tačka | Grupe | Stavke | Ukupno TEKST karaktera | Max TEKST | Repository ms | JSON marshal ms | JSON bajtova |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 2020-03 | 1 | 57 | 80 | 21694 | 1153 | 352.4293 | 1.7355 | 167183 |
| 2020-03 | 2 | 0 | 0 | 0 | 0 | 6.9734 | 0 | 46 |
| 2020-03 | 3 | 14 | 14 | 5595 | 914 | 215.4605 | 0.5701 | 33997 |
| 2020-03 | 4 | 13 | 0 | 11821 | 3157 | 20.0643 | 0 | 17191 |
| 1999-05 | 1 | 375 | 892 | 105842 | 4096 | 1812.3486 | 8.4698 | 1508536 |
| 1999-05 | 4 | 31 | 0 | 89344 | 5982 | 60.7334 | 0.5047 | 101150 |
| 2010-10 | 1 | 35 | 52 | 9333 | 936 | 259.7844 | 0.8066 | 100310 |
| 1999-05 | 2 | 298 | 2661 | 87616 | 4096 | 4823.6983 | 15.9097 | 3902208 |
| 2018-05 | 2 | 458 | 963 | 149927 | 1157 | 2030.4475 | 10.5883 | 1914430 |
| 2015-09 | 2 | 455 | 935 | 163852 | 2126 | 1989.7007 | 11.6216 | 1871447 |
| 1999-06 | 3 | 1764 | 1777 | 211918 | 400 | 3207.3658 | 14.2111 | 3237001 |
| 1996-05 | 4 | 52 | 0 | 5428 | 434 | 21.9162 | 0 | 18816 |

- Brojevi grupa i stavki provereni su u svih 12 slučajeva, uključujući prazan T2 rezultat i velike istorijske mesece. Svi rezultati su uspešno serijalizovani u JSON.
- Potvrđeno je čitanje CLOB-a dužeg od 4000 karaktera iz oba view-a na testiranim podacima. Za T1, oktobar 2010, potvrđen je konkretan srpski ćirilični fragment.
- Tabela beleži sve izmerene dužine. Opcione očekivane dužine nisu bile zadate za svaki slučaj. Maksimum za T2 u maju 2018. je samo evidentiran, kao i zbir i maksimum za T4 u maju 1996. Kompletan sadržaj svih tekstova nije poređen karakter po karakter.
- Najduže repository čitanje bilo je 4823.6983 ms (oko 4,824 s), a najveći JSON 3902208 bajtova. Oba su iz T2 za maj 1999. Vremena su pojedinačna merenja. HTTP endpointi, React prikaz, zaključavanje i upis nisu bili deo testiranja.

Zadržava se kompletno mesečno čitanje za jednu tačku bez serverske paginacije. React lokalno paginira cele grupe. Dodatne SQL optimizacije se odlažu do konačne procene nakon HTTP i React provera.


## 91.3.D.3 – završna HTTP verifikacija i zatvaranje 91.3

- [x] 91.3.A – analiza.
- [x] 91.3.B – modeli, repository i Oracle integracioni testovi.
- [x] 91.3.C – read-only GET endpointi i izolovani HTTP testovi.
- [x] 91.3.D – funkcionalna HTTP provera, merenja i završna dokumentacija.

Na radnom računaru prošli su `go test -count=1 ./...`, `go build ./...` i `go vet ./...`. Automatizovani HTTP testovi prošli su 26/26, a prethodni Oracle integracioni testovi 12/12.

### Funkcionalni HTTP testovi na EMSDB19CTEST

GET /mesecni/priprema/komisije vratio je HTTP 200 za 5,9497 ms, sa aktivnom komisijom ID 2, šifra „2”, naziv ZAM, i podržanim tačkama 1–4.

| Period | Tačka | Grupe | Stavke | HTTP status | Vreme (ms) |
| --- | --- | ---: | ---: | ---: | ---: |
| 2020-03 | T1 | 57 | 80 | 200 | 350,1278 |
| 2020-03 | T2 | 0 | 0 | 200 | 107,8541 |
| 2020-03 | T3 | 14 | 14 | 200 | 212,2644 |
| 2020-03 | T4 | 13 | 0 | 200 | 16,6789 |

Pregled uzoraka potvrdio je grupni ključ i redne brojeve, izbore svih osam komisija (uključujući druge komisije), grupni TEKST i pojedinačni OPIS, ID_PI_DD kao string, očuvanje NULL vrednosti, odvojene originalne podatke i korekcije komisija 2, 3 i 4 i prikaz srpskih karaktera. T2 vraća dogadjaji: [], T3 zadržava DD:HH, a T4 vraća MRC, TEKST, OPIST4 i stavke: [].

### Negativni HTTP testovi

| Slučaj | Status |
| --- | ---: |
| Mesec 13 | 400 |
| Nedostaje obavezan parametar | 400 |
| Tačka 5 | 400 |
| Dodatni parametar komisija=3 | 400 nakon ponovne prijave |
| Neprijavljen korisnik | 401 |
| Dodatni utm_source na endpointu za komisije | 400 |

Zahtev sa komisija=3 prvobitno je vratio 401. Nakon ponovne prijave vratio je očekivani 400. Prvi ishod je u skladu sa pretpostavkom o isteku access tokena. Tačan uzrok i ishod eventualne obnove tokena nisu nezavisno potvrđeni.

### Veliki meseci pre T3 korekcije

| Period | Tačka | Grupe | Stavke | HTTP status | Vreme (ms) |
| --- | --- | ---: | ---: | ---: | ---: |
| 1999-05 | T1 | 375 | 892 | 200 | 1852,6138 |
| 1999-05 | T2 | 298 | 2661 | 200 | 5048,3114 |
| 1999-06 | T3 | 1764 | 1777 | 200 | 3048,4117 |
| 1999-05 | T4 | 31 | 0 | 200 | 58,599 |

Brojevi grupa i stavki u HTTP odgovorima poklapaju se sa Oracle integracionim testovima. Vremena su pojedinačna merenja. Veličina stvarnih HTTP odgovora i vreme React renderovanja nisu mereni.

### Odluke i preostale provere

Performanse su prihvatljive za početnu verziju. Zadržava se ceo mesec za jednu tačku bez serverske paginacije. U 91.6 predvideti lokalno filtriranje i paginaciju po celim grupama, indikator učitavanja i TanStack Query keširanje. Dodatna Oracle optimizacija trenutno nije potrebna. Performanse ponovo proceniti sa React formom.

Negativni autorizacioni scenariji uz stvarne promene prava u Oracle-u ostaju otvoreni. Pre upisa potvrditi razliku između originalnih, efektivnih i stvarno unetih korekcija. Ostale ranije evidentirane otvorene stavke zadržavaju svoj status.

Sledi 91.6, osnovna read-only React forma za T1–T4. Posle nje slede 91.4 za zaključavanje i 91.5 za upis i istoriju.

## 91.6.C.0 – Forms uslov za T3

**Implementirano.** Postojeći poluotvoreni opseg ostaje na DATIZV. T3 upit dodatno uključuje samo završene stavke iz celog meseca i otvorene stavke poslednjeg dana. Početak poslednjeg dana računa se od ekskluzivne granice, prvi dan narednog meseca minus jedan kalendarski dan, i prosleđuje kao četvrti bind. Grupisanje koristi postojeći spoj na view-u i formira događaje iz vraćenih stavki.

| TIS_ORACLE_TEST_PREP_MONTH | TIS_ORACLE_TEST_PREP_POINT | TIS_ORACLE_TEST_PREP_GROUPS | TIS_ORACLE_TEST_PREP_ROWS |
| --- | ---: | ---: | ---: |
| 1999-06 | 3 | 87 | 87 |
| 2015-03 | 3 | 16 | 18 |
| 2020-03 | 3 | 14 | 14 |

Ove vrednosti potvrđene su direktnim SQL-om na Oracle testnoj bazi. Mart 2015. zadovoljava i kontrolni PI_DD upit i Forms broj grupa. Ranijih 1764/1777 (jun 1999) i 259/263 (mart 2015) dobijeno je bez dodatnog T3 predikata. Prethodne Oracle, JSON i HTTP mere ostaju istorijski rezultati. Za jun 1999. ostaviti opcione očekivane dužine i fragment TEKST-a nezadate dok se ne potvrde nad ispravljenim skupom. Veličinu JSON-a i vremena izmeriti ponovo.

Izolovani testovi proveravaju SQL ugovor, bind granice, prestupni i neprestupni februar i prelazak iz decembra u januar. Oracle integracionu komandu iz prethodnog odeljka ponoviti sa gore navedenim parametrima na potvrđenom testnom odredištu. Go Oracle i stvarne HTTP provere potvrđene su na poslovnom računaru. Rezultati su u završnom zapisu 91.6.E.

## 91.6.E – zatvaranje read-only faze

**91.6 je završena u read-only obimu.** Na poslovnom računaru potvrđeni su prikaz T1–T4 i optimizovane širine kolona, kontrast izabranog reda i aktivne komisije u obe teme, promena teme uz zadržanu selekciju, splitter i nezavisno skrolovanje. Provereni su prikazi za ZAM, VN i DV, dvoredno originalno i efektivno trajanje za VN i DV, proširena lokalna pretraga i formatirani datumi i vremena. Potvrđeni su brojači pronađenih grupa i stavki, paginacija po celim grupama i odvojene poruke za prazan period i pretragu bez pogodaka.

Frontend commitovi obuhvataju početni prikaz u d0f6977, kompaktan raspored u 44ba065, kompletiranje T1–T4 i splitter u be3902c i završne korekcije u d60eb0e. Backend read API je evidentiran u 2445dd7, a Forms uslov za T3 u a2b8ad4. Vite upozorenje o veličini paketa je neblokirajuće.

### T3 – ponovljene Oracle i HTTP provere

Sva tri Oracle integraciona testa sa ispravljenim WHERE uslovom su PASS i potvrđeni su odgovarajući HTTP rezultati. Kompletni go test ./... -count=1, go build ./... i go vet ./... prošli su na poslovnom računaru.

| Period | Događaji | Stavke | Repository vreme (ms) | Ukupno znakova teksta | Maks. tekst | JSON bajtovi |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 1999-06 | 87 | 87 | 229.2619 | 9915 | 393 | 158398 |
| 2015-03 | 16 | 18 | 123.319 | 7724 | 1705 | 43202 |
| 2020-03 | 14 | 14 | 118.871 | 5595 | 914 | 33997 |

Vremena u tabeli su pojedinačna repository merenja. Prethodna merenja sa starim T3 predikatom ostaju istorijska.

Sledeća faza je **91.4 – backend zaključavanje mesečne pripreme**. Pre upisa i dalje treba razjasniti kako razlikovati stvarno unetu komisijsku korekciju od efektivne vrednosti izvedene iz originala. Ostala ranije evidentirana otvorena pitanja zadržavaju status.

## 91.4.B.1.6.D – Odluka posle Oracle dijagnostike

Na poslovnom računaru za EMSDB19CTEST (TED) standardni Go testovi, build i vet su prošli. Originalni test `TestPiMMPreparationLockContextCancellationIntegration` iz commita `c1f8b44` vratio je `service_unavailable` posle 6,0063261 s uz istek context-a od 1 s i bez čekanja na pool. Pao je na tadašnjem kriterijumu od 4 s. Dijagnostički test iz commita `62b69f3` je prošao.

| Context timeout | Ukupno vreme dijagnostičke sonde |
| --- | ---: |
| 1 s | približno 3,007 s |
| 2 s | približno 6,009 s |
| 3 s | približno 6 s |

`V$SESSION` je potvrdio da sesija B čeka necommitovanu transakciju sesije A na događaju `enq: TX - row lock contention` i ostaje blokirana nakon isteka context-a. Kašnjenje nastaje u `ExecContext`. Eksplicitni rollback nije glavni uzrok, a pool čekanje je nula. Potvrđeni su zamenska fizička konekcija, prvi uspešan SQL upit i redovan acquire/release posle otkazivanja. Završna SQL kontrola potvrdila je odsustvo zaostalih slogova. Dijagnostika ne identifikuje pojedinačne Oracle mrežne razmene ni tačan uzrok odloženog prekida. Fiksnih dodatnih pet sekundi nije potvrđeno.

Privremeno se prihvata odloženo otkazivanje zbog potvrđenog oporavka i čišćenja u testiranim scenarijima. Originalni test zadržava rok od 1 s, upozorava preko 4 s i pada preko 10 s. Watchdog je 12 s, a krajnji rok procesa 60 s. Funkcionalne provere i provere čišćenja ostaju obavezne. Prag od 10 s važi privremeno za integracioni test. Produkcioni odziv i oporavak, uključujući HTTP rokove i ponašanje frontenda, obavezno ponovo proceniti pre produkcije. [Usvojena specifikacija](MONTHLY_REPORT_SPECIFICATION.md#otkazivanje-acquire-poziva)

### Završna verifikacija i zatvaranje 91.4.B

Na poslovnom računaru, nakon commita `de385611db6c82615d25cf7a23988ff5a2ad701d`, prošli su `go test ./... -count=1` za sve pakete, `go build ./...` i `go vet ./...`. Korigovani `TestPiMMPreparationLockContextCancellationIntegration` prošao je na EMSDB19CTEST pod nalogom TED za 6,11 s.

| Provera | Rezultat |
| --- | --- |
| Rok context-a | 1 s |
| Trajanje repository operacije | 6,0077528 s |
| Istek context-a | `true` |
| Kategorija greške | `service_unavailable` |
| Čekanje na pool | 0 čekanja, 0 s |
| Evidencija prekoračenja cilja od 4 s | Upozorenje evidentirano |
| Funkcionalne i bezbednosne asercije | Sve prošle |
| Završna SQL kontrola `PGI.PI_MM_LOCK` | Nema slogova za januar, februar, mart i april 2099. |

Tehničko ograničenje odloženog otkazivanja ostaje evidentirano. Prag od 10 s privremeno važi za prihvatljivost integracionog testa. Produkcioni odziv i oporavak obavezno ponovo proceniti pre produkcije.

**Faza 91.4.B je završena.** Sledeća faza je **91.4.C – Implementacija HTTP handlera i ruta za zaključavanje mesečne pripreme**.

## 91.4.C – Završna HTTP verifikacija

Na poslovnom računaru proverena je implementacija iz commita `9a467935ace7b5ce37f03c0fb3e9c040e11e8a39`. Svi izolovani HTTP testovi prošli su bez Oracle konekcije.

| Testni skup | PASS |
| --- | ---: |
| `TestPiMMPreparationLockRoutes` | 33 |
| `TestPiMMPreparationLockRepositoryErrors` | 15 |
| `TestPiMMPreparationLockProtectedURLs` | 19 |
| `TestPiMMPreparationLockCORS` | 8 |
| **Ukupno** | **75** |

Prošli su i `go test ./... -count=1` za sve pakete, `go build ./...` i `go vet ./...`. Potvrđeni su status, acquire, heartbeat i release, autorizacija, validacija, mapiranje grešaka, zaštita tokena i CORS preflight. [Usvojeni HTTP ugovor](MONTHLY_REPORT_SPECIFICATION.md#http-ugovor-za-zaključavanje)

**Faza 91.4.C je završena.** Sledeća faza je **91.4.D – Integraciono testiranje HTTP endpointa sa stvarnom Oracle bazom**. Pre produkcije ostaju otvorene ponovna procena odloženog Oracle otkazivanja i provera zaštite poverljivih podataka u logovima eventualnog reverse proxy-ja.

## 91.4.D – HTTP integracija sa Oracle testnom bazom

Svih **11 provera** faze 91.4.D uspešno je završeno.

| Provera | Potvrđeni rezultat |
| --- | --- |
| D.1 | Potvrđeno Oracle testno okruženje. |
| D.2 | GET slobodnog perioda vratio je 200. |
| D.3 | Acquire je vratio 201 i validan token dužine 32 znaka. |
| D.4 | GET zauzetog perioda vratio je 200 bez otkrivanja tokena. |
| D.5 | Ponovni acquire istog korisnika vratio je 409 i `lock_occupied`. |
| D.6 | Različiti korisnici ZAM komisije ne mogu istovremeno zaključati isti period. |
| D.7 | ZAM i VN istovremeno drže nezavisna zaključavanja za isti period. |
| D.8 | Heartbeat je vratio 200 i produžio preostalo vreme sa 141 na 299 s. |
| D.9 | Heartbeat sa pogrešnim tokenom vratio je 409 i `lock_invalid_or_expired`. |
| D.10 | Release i ponovljeni release vratili su 204. Naknadni GET potvrdio je slobodan period. |
| D.11 | Završna kontrola potvrdila je da nema preostalih slogova za namenski testni mesec. |

D.1–D.5 i D.8–D.10 provereni su manuelno, a automatizovani `TestPiMMPreparationLockHTTPIntegration` obuhvatio je D.6, D.7 i D.11. Test iz commita `03480694cb0a1f32e050f7ea177800f909e9495f` prošao je na poslovnom računaru 7.12.2026.

```text
D.6: different users in ZAM
D.7: simultaneous locks for ZAM and VN
D.11: final SQL check for all rows in the dedicated month
PASS: TestPiMMPreparationLockHTTPIntegration (0.20s)
PASS
ok github.com/tijanadmi/ddn_rdc/cmd/api 0.478s
```

Nezavisna završna SQL kontrola `PGI.PI_MM_LOCK` za januar–maj 2099. vratila je **0 redova**. Potvrđeno je preskakanje testa bez eksplicitnog opt-in. Test namerno ne obuhvata LDAP autentifikaciju drugih korisnika. Implementacija dodatnog integracionog testa nije menjala produkcioni kod.

## 91.4.E – Formalno zatvaranje faze 91.4

**Faze 91.4.D i 91.4.E su završene. Faza 91.4 – zaključavanje pripreme mesečnog pogonskog izveštaja – završena je u planiranom obimu.**

Pre produkcije ostaje obavezna ponovna procena kašnjenja Oracle otkazivanja i provera logovanja poverljivih podataka na eventualnom reverse proxy sloju. Oracle Forms radi mimo web mehanizma zaključavanja, pa čuvanje izmena mora da uključi optimističku kontrolu originalnih vrednosti.

Sledeća faza je **91.5 – čuvanje izmena i istorija promena**. Specifikacija repository koraka usaglašena je u 91.5.B.1.

## 91.5.B.1 – Potvrđeni Oracle podaci i pravila čuvanja

Na testnoj bazi potvrđeni su ključevi `PI_DD.ID_PI_DD` (NUMBER(19,0)) i `PI_DDD(DATIZV, ID_S_TIPD, ID1)`, uz sekunde u DATIZV i bez fizičkog FK između stavke i grupe. Potvrđeni su sirovi podaci o korekcijama u instaliranim view-ovima i AL32UTF8 sa BYTE ograničenjima za VARCHAR2 polja. Potvrđeni su potrebni TED grantovi za čitanje, ciljani update, upis istorije i CHECK_LOCK. Istorijski ID dodeljuju postojeći insert triggeri. Poslovne tabele nemaju update trigere.

Usaglašeni su matrica prava po komisiji i tački, nezavisni OPIS i TEKST, očuvanje istorijskih NULL i EMPTY_CLOB pri izmeni drugih polja, validacija aktivne vrste događaja, formati trajanja i čuvanje jednog atomskog batch-a. Originalne vrednosti za poređenje i istoriju potiču iz fizičkih polja. Forms radi mimo web zaključavanja, pa je optimistička kontrola obavezna.

## 91.5.B.2 – Repository za čuvanje i istoriju

Implementirani su modeli batch-a, tipizirane greške, transakcioni save i LOV aktivnih vrsta za T1–T3. Autorizacija, CHECK_LOCK, zaključavanje i provera poslovnih redova, ciljani update i istorija koriste istu transakciju. Redosled je mesečno zaključavanje, PI_DDD po punom ključu i PI_DD po numeričkom ID-ju. Poslovni redovi koriste `FOR UPDATE OF DATIZM WAIT 5`. Konflikt čekanja ili Oracle deadlock daje `lock_busy`. T3 proverava isti uslov vidljivosti kao postojeće čitanje. No-op zadržava postojeće vrednosti i istoriju, a neuspešan commit ne pokreće ponovni pokušaj.

Save proverava NULL i EMPTY_CLOB u Oracle-u i koristi `DBMS_LOB.COMPARE` za neprazan sadržaj. Istorija čuva NULL, `EMPTY_CLOB()` ili CLOB bind, prema potvrđenoj fizičkoj vrednosti. U postojećoj go-ora v2.9.0 putanji za LOB locator, nulta dužina dekodiranog sadržaja može biti predstavljena kao NULL. Postojeći GET zato nije pouzdan izvor razlike bez posebnog SQL indikatora. Predlog za sledeći korak je čitanje eksplicitnog SQL stanja (NULL, prazno, sadržaj) uz puni CLOB i provera konkretne Oracle konfiguracije nad oba pripremna view-a. GET ugovor nije menjan u ovom koraku.

Izolovani testovi pokrivaju matricu prava, validaciju vrednosti i identifikatora, duplikate, T3 uslov, no-op, konflikt, istoriju, rollback i nepoznat ishod commita. Ciljani testovi i kompletan `go test ./... -count=1`, `go build ./...` i `go vet ./...` prošli su lokalno sa isključenim Oracle testovima. Oracle DML nije pokretan. U sledećem koraku, uz posebno odobrenje, proveriti oba istorijska CLOB polja za NULL, EMPTY_CLOB, razmak i tekst duži od 4000 bajtova sa ćirilicom i latinicom. Proveriti očuvanje TEKST pri drugim izmenama, atomsku istoriju i rollback, paralelne izmene dve komisije, konflikt istog polja i zadržavanje lock-a. Naknadna potvrda fizičkog tipa ID_OPERACIJE evidentirana je u 91.5.B.2.1.

**91.5.B.2 je završena u predviđenom obimu implementacije i izolovanih repository provera.** Oracle DML integraciona verifikacija pripada 91.5.B.4.

## 91.5.B.2.1 – Očuvanje stanja TEKST i završni pregled repository sloja

Na Oracle testnoj bazi potvrđen je `ID_OPERACIJE VARCHAR2(64 BYTE) NOT NULL` u obe istorijske tabele. Kanonski tekstualni UUID ostaje ugovor repository-ja.

GET za T1–T4 čita puni CLOB i dodatnu internu projekciju `TEKST_STATE`. Oracle NULL ostaje JSON `null`, EMPTY_CLOB daje JSON `""` i kada drajver pošalje NULL, a CONTENT zahteva neprazan validan UTF-8 sadržaj. Nepoznat indikator ili neslaganje sa sadržajem prekida čitanje. Grupno poređenje koristi normalizovanu reprezentaciju sa očuvanom razlikom NULL i EMPTY_CLOB. Ugovor odgovora i view-ovi ostaju isti.

GET čuva puni ključ sa sekundama, decimalne ID stringove, razmak u KOM i sirove nullable komisijske korekcije. SAVE koristi te vrednosti za optimističko poređenje odgovarajućih fizičkih polja. Postojeći EMPTY_CLOB može biti original TEKST izmene, dok nova prazna vrednost nije dozvoljena. Efektivne vrednosti služe prikazu.

Pregled koda potvrdio je autorizaciju, CHECK_LOCK, zaključavanje po doslednom redosledu, T3 proveru pripadnosti i poređenje originala pod zaključavanjem u istoj transakciji. Ciljani update i istorija obuhvataju stvarne izmene, a no-op ne menja DATIZM. Save zadržava lock, ne ponavlja commit i ne vraća bind podatke u greškama. Postojeći user i PGI pozivi zadržavaju iste upite i pravila, uz nov pristup preko iste transakcije za save.

Izolovani testovi su prošireni na sva stanja CLOB-a kroz T1–T4, odsutan sadržaj u CONTENT stanju, Unicode preko 4000 bajtova, JSON i grupnu konzistentnost. `go build ./...`, `go vet ./...` i `git diff --check` prošli su. Ciljani testovi su kompajlirani. Windows Application Control blokirao je izvršavanje njihovog binarnog fajla, kao i izvršavanje paketa `cmd/api` i `repository/oraclerepo` u punom testu. `models`, `token` i `util` prošli su. Oracle integracioni testovi nisu pokretani.

Predložena Oracle provera čitanja je poređenje GET izlaza sa SQL indikatorom stanja nad oba view-a za NULL, EMPTY_CLOB i pun Unicode CLOB, uključujući ponovljene redove iste grupe. **91.5.B.2.1 je završena u predviđenom obimu.** Read-only rezultati za korekciju GET čitanja evidentirani su u 91.5.B.2.2.

## 91.5.B.2.2 – Read-only Oracle provera čitanja TEKST

Pripremljen je `TestGetPiMMPreparationCLOBIntegration`. Test koristi postojeći Oracle testni repository i proveru svih šest parametara okruženja. Zahteva `TIS_ORACLE_TEST=1`, `TIS_ORACLE_TEST_PREP_CLOB=1`, `TIS_ORACLE_TEST_LOCK_TARGET=EMSDB19CTEST` i postojeći obavezni `TIS_ORACLE_TEST_USERNAME`. Ciljani `-run '^TestGetPiMMPreparationCLOBIntegration$'` bira samo proveru čitanja.

Test traži postojeće događaje za T1–T3 preko PI_MM_PRIP_V i za T4 preko PI_T4_MM_PRIP_V. Zasebno proverava Oracle NULL, EMPTY_CLOB, neprazan CLOB, Unicode, sadržaj preko 4000 bajtova i grupu sa više različitih fizičkih stavki za T1–T3. Za T3 traži samo stavke vidljive po postojećem pravilu pripreme. Ako nema pogodnog događaja, slučaj evidentira kao SKIP i ostavlja nepotvrđenim. T4 nema fizičke stavke.

SQL nad PI_DDD nezavisno utvrđuje NULL i dužinu CLOB-a. GET proverava broj stavki u grupi i vraća `nil`, prazan string ili puni sadržaj. JSON zadržava `null`, `""` ili isti tekst. Za neprazan CLOB Oracle poredi UTF-8 fragmente sa skladištenim CLOB-om pomoću DBMS_LOB.COMPARE. Pored sadržaja proverava se i ukupna pokrivenost izvornog CLOB-a. Upiti su SELECT bez zaključavanja, a tekst se ne ispisuje u logovima.

Lokalno su prošli `go test ./cmd/api -count=1`, `go build ./...`, `go vet ./...` i `git diff --check`. Windows Application Control blokirao je repository test u zasebnom i punom pokretanju. Ostali testirani paketi prošli su u završnom punom pokretanju.

### Završni rezultati na poslovnom računaru

Implementacija je preneta commitom `2bdeea0` — `Implement monthly preparation save repository and CLOB verification`.

| Provera | Rezultat |
| --- | --- |
| `go test ./repository/oraclerepo -count=1` | PASS |
| `go test ./cmd/api -count=1` | PASS |
| `go test ./... -count=1` | PASS |
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `git diff --check` | PASS, uz poznato LF/CRLF upozorenje za `go.mod` |

Read-only `TestGetPiMMPreparationCLOBIntegration` prošao je nad **EMSDB19CTEST** pod nalogom **TED** za **17,48 s**, sa **21 PASS, 3 SKIP i 0 FAIL**.

| Preskočeni scenario | Razlog |
| --- | --- |
| `T1/EMPTY_CLOB` | Nije pronađen odgovarajući postojeći događaj. Scenario ostaje pojedinačno nepotvrđen. |
| `T3/over_4000_bytes` | Nije pronađen odgovarajući postojeći događaj. Scenario ostaje pojedinačno nepotvrđen. |
| `T4/group_with_multiple_items` | Provera nije primenljiva jer T4 nema detaljne stavke. |

Dva nepotvrđena slučaja ne blokiraju nastavak razvoja, jer je zajednička CLOB logika uspešno proverena na ostalim tačkama. **91.5.B.2.2 je završena u predviđenom read-only obimu.**

Stvarno čuvanje podataka, upis istorije, optimistički konflikti, transakcioni rollback i ostali Oracle DML scenariji još nisu integraciono verifikovani. Provere ostaju za **91.5.B.4**. Implementacija **91.5.B.3** evidentirana je ispod.

## 91.5.B.3 – HTTP save i LOV

Implementirani su JWT endpointi POST `/mesecni/priprema/izmene` i GET `/mesecni/priprema/vrste-dogadjaja`, sa postojećim repository metodama. Save ima strogo JSON dekodiranje, limit tela od 20 MiB i 413 `payload_too_large`. LOV traži PGI mesečnu autorizaciju i radi bez lock-a. Obe rute imaju `no-store` i stabilne kodove grešaka. Postojeći JWT, PGI i lock ugovori zadržavaju prethodne formate odgovora.

Neuspešan commit vraća `save_commit_failed` sa nepoznatim ishodom i bez ponavljanja operacije. Otkazivanje se javno mapira na 500 `internal_error`, kao u lock handlerima. Zaštita osetljivih URL-ova i logova važi za save pre Gin rutiranja.

Dodati su izolovani HTTP testovi za ugovor, validaciju, granice transportnog limita, autorizaciju, konflikt, commit, logove i CORS. Oracle DML i stvarna verifikacija upisa ostaju za 91.5.B.4.

Lokalno su prošli `go test ./cmd/api -count=1`, `go build ./...`, `go vet ./...` i `git diff --check`. U punom `go test ./... -count=1` prošli su HTTP i ostali izvršeni paketi, dok je Windows Application Control blokirao izvršavanje testnog binarnog fajla za `repository/oraclerepo`. Oracle integracioni testovi nisu pokretani.

Završni pregled potvrdio je da se opt-in format grešaka primenjuje samo na save i LOV, a save poziva repository najviše jednom sa identitetom iz verifikovanog JWT-a. Odgovor 200 sledi tek posle uspešnog repository rezultata. Save sada prihvata `application/json` bez charset parametra ili sa `charset=utf-8` bez obzira na velika i mala slova. Drugi ili prazan charset i neispravno zaglavlje odbijaju se pre repository poziva. Dodato je sedam regresionih podtestova. Usklađen je opis primene matrice na T1–T3 i posebnih pravila T4, uz postojeća komisijska prava.

Nakon korekcije prošli su `go build ./...`, `go vet ./...` i `git diff --check`. Windows Application Control blokirao je pokretanje `cmd/api` testnog binarnog fajla u zasebnom i punom pokretanju, kao i `repository/oraclerepo` u punom pokretanju. `models`, `token` i `util` prošli su. Završna Go verifikacija i izvršavanje novih charset podtestova čekaju poslovni računar.

### Završna Go verifikacija i zatvaranje 91.5.B.3

Na poslovnom računaru uspešno su izvršene sve preostale provere za commit `b955c820d828583fb5dfe7ec8b4717580b97bef8`.

| Provera | Rezultat |
| --- | --- |
| `go test ./cmd/api -count=1` | PASS, 0,436 s |
| `go test ./repository/oraclerepo -count=1` | PASS, 0,228 s |
| `go test ./... -count=1` | PASS za sve pakete koji sadrže testove |
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `git diff --check` | PASS, uz poznato LF/CRLF upozorenje za `go.mod` |

Time su završene i provere koje je Windows Application Control blokirao na kućnom računaru. **91.5.B.3 je završena u predviđenom obimu HTTP i izolovanih Go provera.**

Oracle integraciona verifikacija stvarnog čuvanja, istorije, konflikata i rollbacka pripada 91.5.B.4. Redosled je 91.5.B.4.1 analiza i plan, 91.5.B.4.2 priprema testnih podataka i zaštite, 91.5.B.4.3 repository Oracle testovi, 91.5.B.4.4 HTTP Oracle testovi i 91.5.B.4.5 čišćenje i završna verifikacija.

### 91.5.B.4.1 — Završena analiza Oracle SAVE integracionog testiranja

Usvojen je plan provera repository i HTTP sloja, sa zasebnim rezervisanim periodima, namenskim podacima i oporavkom posle prekida. Na testnoj bazi potvrđeni su dostupnost perioda, ključevi, trigeri, podaci šifarnika, četiri centralna PGI profila i granice postojećih TED privilegija. PGI priprema i čisti fixture, a TED koristi aplikativni repository i namenske Forms simulacije. KOM-only i neaktivne vrste događaja ostaju izolovane provere.

### 91.5.B.4.2 — Pripremljene skripte i zaštite

**Implementacija testne infrastrukture je završena. Faza 91.5.B.4.2 ostaje otvorena do verifikacije na poslovnom računaru.**

Dodat je [runbook za Oracle fixture](oracle/monthly-preparation-save/README.md) sa SQL skriptama za read-only preflight, kreiranje, proveru, čišćenje i nezavisnu završnu proveru. Skripte fiksiraju svih šest parametara Oracle identiteta, primenjuju PGI/TED ograničenja i zahtevaju eksplicitno odobrenje za mutacije. Jun 2099 pripada repository testu, a jul 2099 HTTP testu. Po mesecu je predviđeno šest grupa sa šest stavki, sa zasebnim T1 EMPTY_CLOB, T2 NULL i velikim T3 Unicode CLOB sadržajem. Lokalne manifest evidencije čuvaju pune ključeve, fizičke ID, oznaku DATPRI i naknadne ID_OPERACIJE. Čišćenje staje ako postoji ijedan lock zapis za period ili ako vlasništvo i inventar nisu potvrđeni.

Go pomoćne funkcije obezbeđuju opt-in, proveru identiteta sesije i profila i čitanje početnog manifesta. Postojeći repository lock test koristi istu proveru TED okruženja. Rezultati Go build-a i vet-a su PASS. U punom Go testu prošli su repository/oraclerepo, models, token i util, dok je Windows Application Control blokirao izvršavanje cmd/api i novog pomoćnog paketa. Ciljani TestPreparationLockTestTarget je prošao. Oracle skripte i integracioni testovi nisu izvršeni.

Pre odobrenja DML-a na poslovnom računaru izvršiti read-only preflight, uključujući T4_MRC_ZA_DAN za oba rezervisana meseca. Prvo kreiranje i provere view-ova zahtevaju zasebno odobrenje. Repository i HTTP integracioni scenariji ostaju za 91.5.B.4.3 i 91.5.B.4.4.

Završnim statičkim pregledom dodata je read-only transakcija za provere i poseban RECOVER za obnovu manifesta nezavisno od lock-a i view-ova. Cleanup zahteva šest fizičkih ID iz manifesta i eksplicitno odobrene UUID operacija; svaki drugi zapis zaustavlja čišćenje. Runbook opisuje izdvojeni DBA postupak za izgubljen token i istekao lock. Ponovljeni Go testovi potvrdili su pomoćni paket i TestPreparationLockTestTarget; Windows Application Control je pri toj proveri blokirao samo cmd/api. Oracle DML i Oracle izvršavanje skripti nisu obavljeni.

#### Korekcija fixture T4 po Oracle precheck

Na EMSDB19CTEST prvobitni PRECHECK vratio je ORA-20850, ponieważ funkcja T4_MRC_ZA_DAN čita T4 stavke iz PI_DD za tačan DATIZV, dok rezervisani mesec pre kreiranja mora biti prazan. Provera funkcije premeštena je posle INSERT-a. Fixture po periodu sada sadrži šest PI_DDD i sedam PI_DD redova. T4 fizički red ima puni ključ zaglavlja, ID_S_VRPD 12 i ID_S_MRC 6. CREATE pre commita proverava rezultat funkcije i view-a prema nazivu RDC-a iz S_MRC. API prikaz ostaje jedna grupa i nula stavki.

Jedan zajednički PL/SQL blok sa izdvojenim parametrima može da se izvrši direktno u TOAD Editoru (F9). SQL*Plus/SQLcl wrapperi dele isti blok. Manifest, recovery, cleanup, postcheck i Go helper obuhvataju svih sedam fizičkih redova. Faza ostaje otvorena za ponovni read-only preflight u TOAD-u za oba meseca i Oracle verifikaciju pripremljenih podataka nakon odobrenja DML-a.

#### Formalno zatvaranje 91.5.B.4.2

Na poslovnom računaru nad commitom `d7b1bce117f23ad7f8b7e33a5cd92486c04853d1` prošli su svi Go unit testovi, build, vet i git diff --check. Na EMSDB19CTEST prošao je PRECHECK za oba perioda, kao i junski CREATE pod PGI i VERIFY pod TED. Potvrđeni su `T4_MRC|RDC Beograd`, `VIEW|1|1|2`, `VIEW|2|1|1`, `VIEW|3|2|2` i `VIEW|4|1|0`.

Junski fixture za repository test koristi period `2099-06`, run ID `20261207141024` i fizičke ID `1111001,1111002,1111003,1111004,1111005,1111006,1111007`. Potvrđeno je šest PI_DDD i sedam PI_DD redova. Za budući HTTP fixture period `2099-07`, run ID `20261207144808`, PRECHECK je prošao. Julski podaci još nisu kreirani. Potvrđeno je izvršavanje kroz TOAD Script Runner sa direktno zadatim parametrima u privremenoj kopiji i `SET SERVEROUTPUT ON SIZE UNLIMITED`.

**91.5.B.4.2 je završena u predviđenom obimu.**

### 91.5.B.4.3 — Repository Oracle integracioni test

`TestPiMMPreparationSaveIntegration` koristi postojeću TED zaštitu, junski manifest i postojeće profile ZAM, VN i DV. Obuhvata SAVE za T1–T4, prava i validaciju, povezivanje fizičkih stavki, CLOB, kontrolu istorije po polju, no-op, istovremene izmene različitih komisija, zaključavanje i konflikt posle direktne izmene iz odvojene Oracle sesije. Poseban podtest koristi produkcionu transakcionu funkciju da izvrši DML, proverava podatke i istoriju unutar transakcije i zatim radi eksplicitni rollback. Izolovani testovi i dalje pokrivaju neuspešno čuvanje i nepoznat ishod commita.

Test oslobađa svoje lock-ove i poništava simuliranu Forms izmenu. Uspešno commitovane fixture izmene i istorija ostaju za odobreno PGI čišćenje, uz UUID-jeve iz `OPERATION` izlaza. Oracle repository integracioni test čeka poslovni računar. HTTP integracioni testovi pripadaju 91.5.B.4.4.

Lokalno su prošli Go build, vet i provera razmaka. U punom Go testu sa isključenim Oracle opt-in-om prošli su repository/oraclerepo, models, token i util. Windows Application Control blokirao je izvršavanje cmd/api i internal/testsupport/preparationsave, kao i naknadno ciljano pokretanje repository/oraclerepo nakon završne dopune testa. Oracle integracioni test nije pokretan.

#### Formalno zatvaranje 91.5.B.4.3

Na poslovnom računaru, nad commitom `19bdca7843b753a8ea374778ca099d6c4360e48b`, prošli su svi Go unit testovi, build, vet i git diff --check. `TestPiMMPreparationSaveIntegration` je prošao za 4,51 s, sa izlaznim kodom 0. Prošli su svi podtestovi, uključujući paralelne izmene komisija, konflikt nakon simulirane Forms izmene i rollback nakon stvarnog DML-a. Završna SQL provera PI_MM_LOCK za jun i jul 2099. vratila je nula redova. Log je sačuvan na poslovnom računaru u `C:\temp\prep-save-repository-jun-20261207-160817.log`.

Junski fixture `2099-06`, run ID `20261207141024`, ostaje u bazi za kontrolisano čišćenje u 91.5.B.4.5. Sledeći potvrđeni ID_OPERACIJE pripadaju tom izvršavanju:

- `3f8aa851-95b5-446c-b221-0ac21580e8f8`
- `51579bcd-354f-4452-8747-2a4b0a273d46`
- `484deb33-083c-4347-83b6-d4feba9796c5`
- `a0c191f5-c116-4f9f-ac18-d0ce5696b0dc`
- `ed274d67-05b0-48e8-b3d4-e0bd004738d0`
- `db581eac-42c0-4ea2-9f21-7a519526ba22`
- `e4ba4ff9-a170-40d1-b9dd-acec15c58c32`
- `30dc1be9-7119-479c-b9c5-a085ea653069`

**91.5.B.4.3 je završena.** Repository integracioni test se ne ponavlja nad izmenjenim junskim fixture-om.

### 91.5.B.4.4 — HTTP Oracle integracioni test

Dodat je `TestPiMMPreparationSaveHTTPIntegration` za period `2099-07`, run ID `20261207144808`. PRECHECK je potvrđen na poslovnom računaru. Pre izvršavanja testa potrebno je pripremiti julski fixture prema runbooku. Test koristi stvarni Gin router, JWT middleware sa testnim ključem, autorizaciju, lock rute i Oracle repository. Pokriva LOV bez lock-a, autorizaciju, validaciju, SAVE T1–T4, no-op, zastareli batch, istoriju i očuvanje lock-a nakon čuvanja. Završna read-only SQL provera traži nula lock redova za jul. Potvrđene SAVE operacije ostaju u fixture-u za 91.5.B.4.5. Oracle izvršavanje testa čeka poslovni računar.

Lokalno su prošli Go build, vet i git diff --check. U punom Go testu sa isključenim Oracle opt-in-om prošli su models, token i util. Windows Application Control blokirao je izvršavanje cmd/api, repository/oraclerepo i internal/testsupport/preparationsave u punom pokretanju. Naknadni ciljani go test ./cmd/api -count=1 je prošao. Oracle HTTP integracioni test nije izvršen.

#### Formalno zatvaranje 91.5.B.4.4

Na poslovnom računaru, nad commitom `3ab3cedfc3058cd527d4f190acf690abc5ce76d7`, prošli su svi Go unit testovi, build, vet i git diff --check. Julski PRECHECK, CREATE pod PGI i VERIFY pod TED su prošli. `TestPiMMPreparationSaveHTTPIntegration` i svi podtestovi završeni su rezultatom PASS za 2,46 s i izlaznim kodom 0. Nezavisni upit PI_MM_LOCK vratio je nula redova za oba meseca. U julu je potvrđeno dva PI_DD_HIST i šest PI_DDD_HIST redova. Log je `C:\temp\prep-save-http-jul-20261207-163247.log`.

Julski fixture `2099-07`, run ID `20261207144808`, ima šest PI_DDD i sedam PI_DD redova, sa fizičkim ID `1111008,1111009,1111010,1111011,1111012,1111013,1111014`. Potvrđeni ID_OPERACIJE:

- `7dcc4c29-4fd1-46f9-95a7-752d5f224033`
- `5c6b8929-af2d-41ff-b74b-b49cbbdec52f`
- `123a642d-25a3-4114-ba36-a246127689f6`
- `dd8b0a43-eae1-4281-abfb-dc3ca90f5a70`
- `7f05b259-fbc8-429d-a270-7fb843c09fc4`

**91.5.B.4.4 je završena.**

### 91.5.B.4.5 — Kontrolisano čišćenje i završna verifikacija

U [runbooku](oracle/monthly-preparation-save/README.md#915b45--kontrolisano-čišćenje-potvrđenih-fixture-a) sačuvani su postupak, manifesti i završni kriterijumi.

Na poslovnom računaru na EMSDB19CTEST potvrđeni su BEFORE audit pod PGI i TED, dva odvojena CLEANUP izvršavanja pod PGI, oba POSTCHECK prolaza i nezavisni AFTER audit pod PGI i TED.

| Period | Run ID | BEFORE (PI_DDD / PI_DD / PI_DDD_HIST / PI_DD_HIST / PI_MM_LOCK) | CLEANUP pod PGI | POSTCHECK pod PGI |
| --- | --- | --- | --- | --- |
| 2099-06 | `20261207141024` | `6 / 7 / 11 / 8 / 0` | `HISTORY\|11\|8`, `COMMITTED\|CLEANUP` | `HISTORY\|0\|0`, `CLEAN\|0\|0\|0\|0\|0` |
| 2099-07 | `20261207144808` | `6 / 7 / 6 / 2 / 0` | `HISTORY\|6\|2`, `COMMITTED\|CLEANUP` | `HISTORY\|0\|0`, `CLEAN\|0\|0\|0\|0\|0` |

BEFORE je potvrdio pune ključeve grupa, svih 14 fizičkih ID-jeva, oznake DATPRI, pripadnost istorije i svih osam junskih i pet julskih UUID-jeva. Obe sesije su vratile `AUDIT_PASS|BEFORE|PGI` odnosno `AUDIT_PASS|BEFORE|TED`.

Kontrolisanim čišćenjem uklonjena su **53 testna sloga**. Uklonjeno je 12 iz PI_DDD, 14 iz PI_DD, 17 iz PI_DDD_HIST i 10 iz PI_DD_HIST. AFTER je u svakoj sesiji potvrdio `AUDIT|AFTER|2099-06|0|0|0|0|0` i `AUDIT|AFTER|2099-07|0|0|0|0|0`, uz `AUDIT_PASS|AFTER|PGI` i `AUDIT_PASS|AFTER|TED`. Potvrđeno je odsustvo osnovnih, istorijskih i lock slogova, uključujući svih 14 fizičkih ID-jeva i svih 13 operacionih UUID-jeva.

### Formalno zatvaranje faze 91.5

`TestPiMMPreparationSaveIntegration` je prošao za 4,51 s na commitu `19bdca7843b753a8ea374778ca099d6c4360e48b`, a `TestPiMMPreparationSaveHTTPIntegration` za 2,46 s na commitu `3ab3cedfc3058cd527d4f190acf690abc5ce76d7`. Oba testa i svi podtestovi završeni su izlaznim kodom 0. Go unit testovi, build, vet i git diff --check potvrđeni su na poslovnom računaru.

**91.5.B.4.5 i 91.5 – Čuvanje izmena i istorija promena uspešno su završene u predviđenom obimu.**

Pre produkcije ostaju ponovna procena odloženog Oracle otkazivanja i HTTP oporavka i provera zaštite poverljivih podataka u logovima eventualnog reverse proxy-ja. Oracle Forms i dalje radi izvan web mehanizma zaključavanja, pa je optimistička kontrola originalnih vrednosti obavezna. Ranije evidentirana ograničenja integracionih scenarija ostaju na snazi. [Specifikacija](MONTHLY_REPORT_SPECIFICATION.md)

Sledeća faza je **91.7 – Implementacija editovanja React forme**. Implementacija nije započeta.

### 91.7.A — Odobren plan React editovanja

Odobreni su namenski PGI transport za mutation zahteve bez replay-a, jedan aktivan draft za izabranu tačku i potvrda „сачувај / одбаци / остани“ pri promeni tačke. Lock se zadržava za isti period. Token se koristi u izvornom obliku koji vraća backend, u memoriji taba. Token i poslovne vrednosti ne evidentiraju se u aplikativnim logovima, storage-u ili TanStack mutation cache-u. Standardni browser Network panel može prikazati HTTP zahteve.

Odluka o prelasku PGI aplikacije na data router odložena je do 91.7.E. Izmene routinga, zajedničkog layout-a i odjave zahtevaju zasebnu analizu i odobrenje. Prikaz istorije pripada 91.8. Odobreni su testovi čistih funkcija bez novih zavisnosti, kontrolisani HTTP scenariji i manuelne provere na poslovnom računaru. Razrada i redosled B–F nalaze se u `tis_frontend/docs/MONTHLY_PREPARATION_EDITING_PLAN.md`.

### 91.7.B — API servisi i model editovanja

**Implementirano, izvršavanje testova još nije verifikovano.** Dodati su PGI lock/SAVE/LOV servisi, read-only query hookovi, matrica prava i validacija, sirovi draft i atomski batch sa granicom od 20 MiB UTF-8 JSON-a. Pripremljeni su izolovani Node testovi pravila, draft-a i transporta. Postojeći Go ugovori i Oracle objekti koriste se bez izmena.

Izvršeni su statički pregled i git diff --check. Zbog privremenog ograničenja na kućnom računaru nisu pokretani Go test/build/vet, npm test/build/install, Node testovi, razvojni serveri, Oracle skripte i integracioni testovi. Za početak 91.7.C predviđena je provera Node testova i PGI build-a na poslovnom računaru i zasebno odobrenje za lease lifecycle. 91.7.C nije započeta.

### 91.7.C — Lease lifecycle i režimi editovanja

Odobren je izuzetak za nastavak statičke implementacije pre verifikacije 91.7.B. Frontend 91.7.C je implementiran u postojećoj formi, sa statusom vlasnika, eksplicitnim acquire-om, svežim čitanjem pre editovanja, memorijskim tokenom, heartbeat-om na 30 sekundi i eksplicitnim release-om. Prelaz T1–T4 zadržava lease, dok promena meseca ili godine zahteva završetak prethodne sesije. Nepotvrđen i izgubljen lease blokiraju editovanje. SAVE dugme je onemogućeno do implementacije tog toka.

91.7.B i 91.7.C ostaju neverifikovane izvršavanjem testova. Pripremljeni su izolovani lifecycle testovi bez novih zavisnosti, a lokalno su izvršeni samo statički pregled i git diff --check. Node, npm i Go testovi, build, vet, instalacije, serveri i Oracle provere nisu pokretani. Detalji i rizici su u `tis_frontend/docs/MONTHLY_PREPARATION_EDITING_PLAN.md`. 91.7.D nije započeta.

### 91.7.D — Poslovne kontrole i lokalni draft

Frontend je proširen poslovnim kontrolama prema komisijskoj matrici za T1–T4. Grupni izbor aktivne komisije uređuje se u panelu komisija, a ostala dozvoljena polja u panelu detalja. Prikaz razlikuje izvorne, sirove i efektivne vrednosti, koristi LOV i dopušta reset korekcije na NULL. Lokalni draft čuva sirove originale preko refetch-a i prikazuje lokalne izmene bez upisa. Promena tačke sa draft-om zahteva potvrdu odbacivanja, završetak sesije prvo zahteva potvrđeno odbacivanje, a reload i zatvaranje taba mogu prikazati browser upozorenje. SAVE i potpuna navigaciona zaštita ostaju za 91.7.E.

91.7.B–D su implementirane, ali još neverifikovane izvršavanjem testova. Za 91.7.D izvršeni su samo statički pregled i git diff --check. Testovi, build, vet, instalacije, serveri i Oracle provere nisu pokretani. Go poslovni kod, Oracle objekti i routing nisu menjani. Detalji su u `tis_frontend/docs/MONTHLY_PREPARATION_EDITING_PLAN.md`. 91.7.E nije započeta.

### 91.7.E.1 — SAVE, konflikti i oporavak

Odobrena je podela 91.7.E na SAVE i oporavak (E.1), analizu navigacije (E.2) i implementaciju navigacione zaštite uz odobrenje (E.3). E.1 je implementirana u React formi. SAVE koristi postojeći atomski API bez replay-a. Potvrđen commit briše poslati draft i pokreće sveže čitanje uz zadržavanje lock-a. Konflikt i nepoznat ishod zadržavaju draft i omogućavaju poređenje sa odvojeno pročitanim stanjem. Isti batch sa nepotvrđenim ishodom ostaje blokiran u otvorenoj formi. Lokalni dijalozi pokrivaju promenu tačke, perioda i završetak editovanja.

91.7.E.1 je implementirana, ali neverifikovana izvršavanjem testova. Statički pregled i git diff --check prošli su. Testovi, build, vet, instalacije, serveri i Oracle skripte nisu pokretani. Go aplikativni kod i Oracle objekti nisu menjani. Razrada je u `tis_frontend/docs/MONTHLY_PREPARATION_EDITING_PLAN.md`. 91.7.E.2 nije započeta.

### 91.7.E.2 — Završena analiza i odobren pravac za zaštitu navigacije

Odobren je prelazak samo PGI aplikacije na data router uz isti basename, rute i URL-ove, sa useBlocker-om i opcionim PGI guard ulazima u zajedničkom layout-u i odjavi. Odobreno je „Напусти и сачекај истек“ uz potvrdu za nepotvrđeni release. Automatski keepalive release je odložen, a postojeći SAVE timeout od dva minuta ostaje do funkcionalne verifikacije. Zaštitu draft-a pri prinudnom gubitku autentifikacije treba zasebno razraditi. Nije odobren storage za draft ili token.

Ciljana korekcija frontenda u 91.7.E.1 klasifikuje HTTP 408 i nečitljiv ili prekinut SAVE odgovor kao nepoznat ishod. Čitljiva potvrđena odbijanja zadržavaju postojeće kodove bez retry-ja ili replay-a. Pripremljeni su regresioni testovi. Izvršeni su samo statički pregled i git diff --check, bez lokalnog izvršavanja testova, build-a, vet-a, instalacija, servera ili Oracle skripti.

Precizan postupak na poslovnom računaru je u `tis_frontend/docs/MONTHLY_PREPARATION_FRONTEND_TEST_GUIDE.md`. 91.7.B–E.1 još čekaju izvršavanje testova. **91.7.E.3 je odložena do uspešne osnovne funkcionalne verifikacije i zasebnog odobrenja početka.**

## 91.7.F — Korekcije nakon funkcionalne provere 08.12.2026.

Frontend c8a402a i backend b46e217 provereni su na poslovnom računaru. Prošla su 34 frontend testa, PGI build i kompletne Go provere. ZAM je potvrdio T1–T4, grupni i višeredni SAVE, NULL/razmak/EMPTY_CLOB, dugačak CLOB, 409 konflikt sa atomarnim odbijanjem i očuvanje draft-a. Očišćen je prethodni julski fixture sa 21 istorijskim redom iz devet operacija. Završna provera osnovnih, istorijskih i lock slogova dala je nula redova.

F.1 daje aditivni access_token_expires_at u odgovoru za osvežavanje cookie autentifikacije. PGI koristi koordinisani refresh pre mutation zahteva i kontrolisanu obnovu heartbeat-a. SAVE, acquire i release zadržavaju jedan pokušaj po akciji. U F.2 otkazani PGI GET se zaustavlja bez internog 500, dok timeout i stvarne greške zadržavaju postojeći tok. F.3 zadržava pet minuta i heartbeat na 30 sekundi. Oracle objekti i konfiguracija zaključavanja ostaju u postojećoj verziji.

Lokalno su prošli Go build, vet i diff --check. Kompletan Go paket testova ostaje za ponavljanje na poslovnom računaru zbog Windows Application Control blokade pojedinih testnih izvršnih fajlova. Oracle integracioni opt-in je bio isključen. Frontend Node testovi i PGI/portal build prošli su, uz uobičajeno PGI upozorenje o veličini paketa.

F.4 obuhvata inline editore i doterivanje režima izmene. F.5 vodi objedinjenu verifikaciju u frontend dokumentu docs/MONTHLY_PREPARATION_FRONTEND_TEST_GUIDE.md, sa svežim julskim fixture-om i novom listom operacija. Funkcionalne provere ovih korekcija na EMSDB19CTEST još predstoje. 91.7 i pretprodukcijska pitanja ostaju otvoreni. E.3 ostaje odložena.

## 91.7 — Funkcionalna provera 09.12.2026.

Potvrđeni su isti lock kroz T1–T4, blokada drugog taba, paralelni ZAM/DV upis različitih polja iste stavke i nezavisni release. Potvrđeni su višestruki refresh uz očuvan nacrt, kratki prekid mreže, istek i eksplicitni reacquire, Forms konflikt pre SAVE-a i eksplicitni SAVE nakon zadržavanja izmene. Provereni su ZAM T1–T3 i CLOB preko 4000 znakova, DV trajanje/vrsta/napomena/izbor, NULL reset bez izmene originala, istorija, navigacija uz Ostani i Odbaci i potvrda čuvanja.

DEF-05 je ručno korigovan u frontendu 5341a2f. Preostale grane evidentirane su u frontend vodiču. DEF-06 čeka odluku za 24:00 na T1 i maksimum T2. Backend poslovna pravila i API ugovori ostaju isti.

Namerno je zadržan fixture 2099-07, RUN_ID 20261209094239, sa 6 događaja, 7 stavki (1111022–1111028), 9 WEB operacija i 20 istorijskih zapisa. Na kraju testiranja nije bilo aktivnih zaključavanja. Lease ostaje pet minuta uz heartbeat na 30 sekundi. 91.7 ostaje otvorena, a E.3 odložena.

## 91.7 — Provere 10.12.2026. i DEF-06

Na poslovnom računaru prošli su frontend regresija 43/43, interceptor 8/8 sa Chromium integracijom, production build 5/5, backend testovi bez Oracle opt-in-a, build i vet i UI kontrolna lista 6/6.

Sve stvarne SQL provere interceptora su prošle. A nije upisao podatke ili istoriju. B je upisao tačno jednom bez dupliranja posle oporavka. C je zadržao zaključavanje do eksplicitnog RELEASE-a. D je uklonio zaključavanje, a ponovljeni RELEASE je prošao bez neželjenih posledica. Postojeći fixture ostaje za naredne provere.

Backend i frontend sada usklađeno primenjuju DEF-06. T1 zahteva tačno pet ASCII znakova u formatu HH:MM i ograničen je na 24:00 uključivo. T2 prihvata legitimna trajanja preko 24 sata, uključujući 29:57, sa minutima 00–59. T3 dozvoljava sate 00–23 u formatu DD:HH. Zadržani su osmobajtni limit i NULL reset. Funkcionalne provere novih granica i UI korekcija zakazane su za 11.12.2026. prema frontend vodiču. E.3 ostaje odložena.

## 91.7.G.1 — Резултати 09–11.12.2026. и преостали рад

Пословни рачунар 11.12.2026: frontend 44/44, interceptor 8/8 са Chromium-ом, build свих пет апликација, go test ./... -count=1 (укључујући cmd/api, без Oracle opt-in тестова), build, vet и diff check су PASS. Детаљни функционални резултати и статуси непроверених грана су у frontend водичу, одељак 15. DEF01, DEF05 и DEF06 потврђени су у тестираним гранама. DEF02 и DEF04 нису репродуковани у последњој провери. Variation упозорење није уочено. UI13 и UI14 остају отворени.

Потврђени су A–D interceptor сценарији без аутоматског replay-а или лажне потврде, са опоравком чувања и експлицитним поновним ослобађањем. Поновљени A/C 11.12. су визуелно PASS. Потврђене су DV/VN границе трајања кроз 40 провера, шест чувања и додатни VN NULL reset, без преписивања између комисија.

Fixture 2099-07 / RUN_ID 20261209094239: пре чишћења 6 PI_DDD, 7 PI_DD, 10 PI_DDD_HIST, 33 PI_DD_HIST, 0 PI_MM_LOCK и 29 UUID-јева. Први покушај је одбијен као unexpected history због привременог VN мапирања (ID_USER=4, ID_KOR=92, ID_S_KOM=3) за четири TRAJ_VNO реда 45–48. Након локално одобреног изузетка за конкретан период, RUN_ID, идентитет и четири проверене операције, CLEANUP је потврдио HISTORY|10|33 и COMMITTED|CLEANUP. ТЕД POSTCHECK је потврдио HISTORY|0|0 и CLEAN|0|0|0|0|0. Уклоњено је 56 редова. Изворно DV мапирање је враћено и проверено. Поновни CLEANUP није потребан. Изузетак није трајна дозвола.

Предлог TEST01 је одобрење по конкретном UUID-ју, тројном идентитету, периоду и RUN_ID-ју, уз све досадашње провере. TEST02 предлаже реалистичне T3 интервале у будућем fixture-у уз непромењене кључеве и бројеве. Оба предлога чекају G.2. Правила дневног Forms израчунавања су одвојено забележена у MONTHLY_REPORT_ANALYSIS.md.

## 91.7.G.2 — циљане корекције и припрема следећег тестног циклуса

TEST01 уводи посебно одобрење CLEANUP-а за тачно наведене комбинације периода, RUN_ID-а, UUID-а и идентитета аутора. TEST02 прилагођава будуће T3 fixture-е за јун и јул и проверава датуме и оригинално трајање у SQL-у и Go инвентару. Претходни audit припада завршеном циклусу. Вредности, пример параметара и поступак су у Oracle runbook-у. Oracle извршавање је NOT RUN. Навигациона фаза E.3 остаје одложена.

Локалне провере G.2: Go тестови свих пакета прошли су са искљученим Oracle opt-in опцијама у завршном пролазу. Претходни пролаз је био BLOCKED за cmd/api због Windows Application Control-а. Build, vet и статичка провера fixture скрипти и wrapper-а су PASS. Провера PL/SQL компилације и извршавања, негативних CLEANUP сценарија и излаза UZMI_DAT_DEO на EMSDB19CTEST остаје NOT RUN.

## 91.7.G.3 — завршне корекције

Радни рачунар 14.12.2026: Go test/build/vet без Oracle opt-in-а, Node 44/44, interceptor/Chromium 9/9, build 5/5 и diff PASS. UI13 је делимично потврђен, UI14 је PASS, UI15 је нови захтев. TEST01: осам негативних PASS, 6.2.9 BLOCKED јер је ранија провера идентитета зауставила поступак. Позитивни CLEANUP са изузетком дао је HISTORY|1|9 и COMMITTED|CLEANUP. TED POSTCHECK и независне контроле потврдили су нула редова и одсуство свих шест UUID-јева. Fixture 2099-07 / 20261214110932, ID 1112001–1112007, потпуно је уклоњен и припада архиви.

Пренета је TEST02 исправка потврђена у локалној TOAD копији за јул. TEST01 добија CHECK_PURGE read-only проверу која користи исту валидацију као CLEANUP. Извршавање трајне верзије над Oracle-ом за оба месеца и нови негативни и позитивни CHECK_PURGE су NOT RUN. То је било стање пре завршне верификације 15.12.2026.

Нова локална регресија: TestFixtureT3Times PASS за оба периода, Go build и vet PASS. За cmd/api и repository/oraclerepo извршавање је BLOCKED због Windows Application Control-а; остали Go пакети са тестовима су прошли. Oracle провере су NOT RUN.

### 91.7.G.3 — формално затворена 15.12.2026.

Потврђене верзије су frontend `cf891d83de3e21dacaf294266cebdacfc329325d` и backend `934788add03fff6758ba01095ec0a3cdce1b8c01`. Пренос је извршен fast-forward поступком уз очуване локалне измене. Go test без Oracle opt-in-а прошао је за све пакете, укључујући раније локално блокиране `cmd/api` и `repository/oraclerepo`. Build, vet и diff check завршили су кодом 0. Упозорење LF/CRLF за локални `go.mod` није функционални дефект.

UI13 28/28, DV UI14 21/21, UI15 6/6 и први SAVE после конфликта 9/9 су PASS. VN није поновљен у овом практичном циклусу. TEST02 је PASS за оба резервисана периода. TEST01 6.2.9 је сада PASS, као и позитиван CHECK_PURGE. Легитимни нестандардни аутор није поново провераван. Успешан CLEANUP од 14.12.2026. остаје евидентиран.

Оба fixture-а су **CLEANED AND VERIFIED**. PGI CLEANUP и независни TED POSTCHECK прошли су за оба периода. Завршни инвентар је нула и уклоњено је 30 тестних редова. Снимци CHECK_PURGE упоређују приказане вредности, а за групни CLOB стање и дужину. Број захтева за обнову токена није поново независно проверен. Обухват је циљана G.3 регресија. E.3 чека посебно одобрење. [Oracle runbook](oracle/monthly-preparation-save/README.md)

## 91.7.E.3.3.0 – Backend priprema završena i verifikovana 15.12.2026.

Prihvaćena je analiza E.3.2 i odobrene su obe dopune. Implementirani su [O-1, identitet aktivnog profila](MONTHLY_REPORT_SPECIFICATION.md) i [O-2, provera kolačića pri odjavi](AUTHORIZATION_SPECIFICATION.md). Dodati su izolovani testovi TestPreparationIdentity, TestLogoutStatus i TestLogoutStatusCookieScope i ažuriran je TestPiMMPreparationRoutes.

Naredna faza E.3.3.A (navigacija i kontrolisana odjava) spremna je za zasebno odobrenje implementacije. Pre E.3.3.B (zaštita autentifikacije i oporavak) obavezni su zaseban pregled i automatizovana verifikacija A. U tom preseku A i B još nisu bile započete.

Provera na kućnom računaru (Windows amd64, Go 1.27.4, Oracle opt-in isključen)

- PASS — `go build ./...`, `go vet ./...`, `git diff --check` i formatiranje izmenjenih Go fajlova.
- BLOCKED — ciljani API testovi i kompletna regresija `go test ./... -count=1`. Windows Application Control blokirao je api.test.exe i oraclerepo.test.exe pre izvršavanja.
- PASS u kompletnoj regresiji — internal/testsupport/preparationsave, models, token i util.

### Verifikacija na poslovnom računaru 15.12.2026.

Verifikovan je commit `ec73a7c7c3c4523319bb6a7b8060aea5a8379748`. Preuzimanje izmena postupkom fast-forward sačuvalo je lokalne `go.mod` i `precheck-jun.log`. Svih devet Oracle opt-in zastavica imalo je vrednost 0. Oracle integracioni testovi nisu pokretani, testni događaji nisu kreirani i korisnička mapiranja nisu menjana.

Ciljani testovi završeni su za 0,324 s. Sve grupe su prošle (PASS).

| Test | Rezultat |
|---|---|
| TestAuthenticationFlow | PASS |
| TestLogoutStatus | PASS (12/12) |
| TestLogoutStatusCookieScope | PASS |
| TestAuthorizePGIMonthlyPreparation | PASS (9/9) |
| TestPiMMPreparationRoutes | PASS |
| TestPreparationIdentity | PASS (12/12) |

Kompletna regresija `go test ./... -count=1`, `go build ./...`, `go vet ./...` i `git diff --check` završene su sa PASS (izlazni kod 0 za svaku komandu). Paketi `cmd/api` i `repository/oraclerepo`, prethodno blokirani na kućnom računaru, uspešno su prošli na poslovnom računaru. Poznato LF/CRLF upozorenje za lokalni `go.mod` nije blokiralo proveru.

### Praktična provera u Chrome Incognito režimu

Lokalno HTTP razvojno okruženje koristilo je backend `localhost:8081`, TIS portal `localhost:5100` i Pogonski izveštaj `localhost:5102`, uz `FRONTEND_DOMAIN=localhost` i `SECURE_COOKIE=false`.

**O-1 — PASS.** `GET /mesecni/priprema/komisije` vratio je HTTP 200 i `Cache-Control: no-store`. Potvrđen je aktivni profil sa `aktivniProfil.idUser=1`, `aktivniProfil.idKor=311`, `aktivnaKomisija.id=2`, šifrom `"2"` i nazivom `"ZAM"`.

**O-2 — PASS.** Posle prijave vizuelno su potvrđeni `access_token` i `refresh_token`. Oba su imala `Domain=localhost`, `Path=/`, `HttpOnly=true`, `Secure=false` i `SameSite=Lax`.

| Provera GET /users/logout-status | Rezultat |
|---|---|
| Pre prijave | HTTP 200, `Cache-Control: no-store`, `signed_out` |
| Posle prijave | HTTP 200, `Cache-Control: no-store`, `session_present` |
| 5.8.A — samo access_token | HTTP 200, `Cache-Control: no-store`, `session_present`. Posle instrukcije za uklanjanje refresh_token odgovor je bio očekivan. Odsustvo refresh_token u trenutku zahteva nije nezavisno vizuelno potvrđeno. Izolovani automatizovani test je prošao. |
| 5.8.B — samo refresh_token | `session_present`. Uz zatvorene ostale aplikacione tabove direktno je otvoren backend endpoint. Posle brisanja access_token i osvežavanja vizuelno je potvrđeno da je ostao samo refresh_token i da access_token nije ponovo kreiran. |
| Redovna odjava preko TIS portala | Vizuelno potvrđeno odsustvo oba kolačića. Dodatni GET vratio je HTTP 200, `Cache-Control: no-store`, `signed_out`. |

Prvi pokušaj 5.8.B nije bio izolovan. Dok je frontend bio aktivan, access_token je ponovo kreiran. Verovatan uzrok je automatska obnova, ali konkretan zahtev za obnovu nije analiziran. Nema potvrđenih funkcionalnih defekata O-1 ili O-2.

**Pre produkcije** proveriti atribute i slanje oba kolačića kroz stvarnu HTTPS konfiguraciju i rizik paralelne obnove iz drugog taba prema [specifikaciji autorizacije](AUTHORIZATION_SPECIFICATION.md).

### E.3.3.A – završena i prihvaćena 22.12.2026.

UI-16 je otklonjena i automatizovano i praktično verifikovana na poslovnom računaru sa frontend SHA `2c71a33a3f4d5c60e77957fb63f01260179fca6c` i backend SHA `3435b8b2b7bc3a0c636bf58b9fd4f8f1ff2560f9`. Praktični ciklusi 21.12. i 22.12. su 21/21 i 5/5 PASS. Ranije odobrene automatizovane provere su 70/70 Node i interceptor, 24/24 Chromium i 5/5 produkcijskih buildova.

Nezavisni SELECT za `2099-07 / 20261221122515` potvrdio je PI_DDD 6, PI_DD 7, PI_DDD_HIST 0, PI_DD_HIST 7, PI_MM_LOCK 0, ukupno 20 redova. Dva nova istorijska zapisa pripadaju OPIS-u stavke 1113002 (ID istorije 206 i 301), završni DATIZM 22.12.2026. 14:45:15. Fixture je **namerno zadržan** za moguće E.3.3.B provere. Pre ponovne upotrebe utvrditi početno stanje i pogodnost za scenario, a nakon poslednje upotrebe izvršiti kontrolisano čišćenje.

A29.4, A36 i rizici R01–R07 ostaju otvoreni u dokumentovanom obimu. R07 je dopunjen rezultatima Back/Forward i konkurentne navigacije. PRE-03 ostaje kriterijum za njegovo zatvaranje. E.3.3.B je sledeća planirana faza, E.3.3.B i E.3.4 nisu započete, a 91.7 ostaje otvorena.

### E.3.3.B — korekcija ABA rizika

Implementirano je obavezno vezivanje poslovnih PGI zahteva za očekivani identitet. Novi ugovor je opisan u AUTHORIZATION_SPECIFICATION.md. Handler provere koriste potvrđeni serverski kontekst, a ACQUIRE, HEARTBEAT i SAVE proveravaju profil i u odgovarajućoj transakciji. Oracle objekti, podaci i julski fixture ostaju van ove izmene. Automatizovane provere koriste testne zamene. Praktična verifikacija oba usklađena build-a i formalno zatvaranje faze ostaju otvoreni.

### E.3.3.B — poslovna verifikacija 23.12.2026.

Testirani su backend `786ac7c` i frontend `9513817`. Go test, build, vet i git diff --check prošli su na poslovnom računaru. Frontend Node 80/80, Chromium i interceptor 59/59 i produkcijski buildovi 5/5 takođe su PASS.

Praktično su potvrđeni oporavak posle privremenog prekida autentifikacije uz zadržane lokalne izmene, istek i ponovno sticanje zaključavanja, konflikt nakon simulirane Forms izmene, izolacija pri promeni korisnika, nepoznati ishodi SAVE i RELEASE A–D i kontrolisana odjava uz prethodno čuvanje. Portal, DDN i Rad zaštite potvrđeni su u testiranom obimu. Kontrolisani ABA test, pomeranje sata i provera accessibility stabla ostaju automatizovani dokazi. Zaseban završni zapis stvarnog 409/CORS i stvarnog čitača ekrana nije dostavljen.

Na julskom fixture-u `2099-07 / 20261221122515`, stavka `1113002`, potvrđena su četiri nova istorijska sloga 302, 303, 304 i 305. Završni broj istorijskih slogova je 11, poslednji ID 305, a provera zaključavanja vraća nula slogova. Fixture zadržati za naredna testiranja. Pre ponovne upotrebe snimiti početni inventar. Čišćenje nije izvršeno.

R01–R02 (zakasneli refresh/logout), R03–R05 (ciljni HTTPS/proxy, kolačići, transportna isporuka), R06 (preostala regresija drugih TIS aplikacija) i R07 (PRE-03 Back/Forward) ostaju otvoreni, uključujući ograničenja A29.4 i A36. Faza 91.7 ostaje formalno otvorena.

### 91.8.B — read-only models i repository istorije

Implementirano je čitanje WEB istorije za dostupnu grupu ili tačno povezanu fizičku stavku, sa T3 pravilom poslednjeg dana i grupnim T4. Liste koriste 20 celih operacija, deterministički keyset kursor, aktuelne nazive korisnika i komisije preko opcionih spojeva i poslovne oznake polja. DATIZM se prema dostavljenom DDL-u tretira kao TIMESTAMP(6) WITH TIME ZONE, uz normalizaciju trenutka u UTC i očuvanje mikrosekundi. Za pojedinačno istorijsko polje detalj čita pun CLOB par uz očuvanje NULL, EMPTY_CLOB i literalnog razmaka.

Pripremljen je read-only [TED precheck](oracle/monthly-preparation-save/history-read-precheck.sql) za potvrdu metapodataka, postojećih indeksa i efektivnih SELECT prava na EMSDB19CTEST. Oracle nije kontaktiran. Nema DML, lock poziva, promena fixture-a ni novih HTTP ruta. Server će u 91.8.C primeniti postojeću PGI autorizaciju i obavezno vezivanje E.3.3.B na obe istorijske rute. 91.8.C čeka pregled.

Lokalno su ciljano prošli `TestPreparationHistory*` sa Go testnim drajverom, kao i `go build ./...` i `go vet ./...`. U kompletnom `go test ./... -count=1` bez Oracle opt-in-a prošli su `models` i `internal/testsupport/preparationsave`. Windows Application Control blokirao je izvršavanje `cmd/api`, `repository/oraclerepo`, `token` i `util` u tom prolazu. Ponoviti kompletnu izolovanu Go regresiju i odvojeni Oracle read-only precheck na poslovnom računaru.

### 91.8.C — HTTP i frontend pregleda istorije

Dodate su autentifikovane GET rute /mesecni/priprema/istorija i /mesecni/priprema/istorija/vrednosti. Obe koriste postojeću PGI autorizaciju, obavezno vezivanje identiteta E.3.3.B i read-only repository proveru pripadnosti. Kursor je vezan za pun ciljni ključ. Primenjeni su no-store, stabilni kodovi grešaka i redakcija istorijskih URL-ova u aplikativnim logovima. CLOB vrednosti se učitavaju pojedinačno, bez pristupa drugim istorijskim redovima samo na osnovu njihovog ID-ja.

Frontend dijalog koristi tačnu selekciju, poslovno zaglavlje T1–T4 i lokalno lenjo učitavanje. Istorija ne započinje niti oslobađa zaključavanje, ne menja draft i ne poziva SAVE. Autorizacioni i identity binding HTTP test je kompajliran. Windows Application Control blokirao je pokretanje cmd/api, uključujući ciljanu proveru. U lokalnoj Go regresiji sa isključenim Oracle testovima prošli su repository/oraclerepo i internal/testsupport/preparationsave, dok su cmd/api, models, token i util blokirani. Go build i vet su PASS. Oracle i fixture nisu kontaktirani.

91.8.B/C su prihvaćene u dostavljenom obimu za objavu radi poslovne verifikacije. Završna frontend regresija je Node 80/80, Chromium/interceptor 61/61 i produkcijski build 5/5. 91.7 i 91.8 ostaju formalno otvorene do praktične verifikacije. Zadržati postojeći julski fixture, bez DDL-a, DML-a i čišćenja. Redosled provera je u frontend dokumentu MONTHLY_PREPARATION_HISTORY_PLAN.md.

## Poslovna verifikacija 24.12.2026.

Na poslovnom računaru, frontend 0c6d68f i backend c95f3fd kao polazište za završne korekcije. EMSDB19CTEST. Kompletna Go regresija, ciljani HTTP i repository testovi, build i vet PASS. Node 80/80 PASS, Chromium i interceptor 61/61 PASS nakon zaustavljanja ranije pokrenutih dev servera. Produkcijski buildovi pet aplikacija PASS. Posle promene redosleda polja istorije PGI build i praktična vizuelna provera PASS. Oracle read-only precheck PASS.

- REG-02 Šeme: portal, F5, Back/Forward i promena organizacije PASS; stvarni produkcijski reverse proxy još nije proveren.
- Istorija događaja i stavki T1–T4, grupisanje prema ID_OPERACIJE, pregled istorije drugih komisija PASS. Korisnik Miloš (DV, ID_USER=4, ID_KOR=10, ID_S_KOM=4) pregledao je izmene korisnika Tijana iz ZAM komisije.
- Očuvanje lokalnih izmena, selekcije i zaključavanja pri istoriji PASS. CLOB preko 4000 karaktera sa ćirilicom i razlikovanje NULL i jednog razmaka PASS.
- Prvi klik po povratku fokusa, privremeni gubitak prijave i automatski oporavak sa draftom, promena identiteta uz uklanjanje prethodnih lokalnih izmena PASS.
- Istek, ponovno preuzimanje i oslobađanje zaključavanja PASS.
- Interceptor A: intercepted=1, forwarded=0, interception=off PASS. Osvežavanje kod nepotvrđenog SAVE ishoda čuva lokalnu izmenu bez ponovnog slanja zahteva PASS.
- Paginacija preko 20 operacija i odbacivanje zakasnelih odgovora potvrđeni su automatizovano. Nisu praktično provereni na stvarnom fixture-u.

Jul 2099, RUN_ID 20261221122515: PI_DD_HIST 13, PI_DDD_HIST 3, aktivna zaključavanja 0. Ovaj podatak ne potvrđuje odsustvo fizičkih isteklih lock slogova. Fixture ostaje sačuvan. Prethodni inventari predstavljaju istorijske preseke.

### Završni obuhvat A

Kompaktne komande, redizajn dijaloga konflikta/nepoznatog SAVE ishoda i uputstvo 1.0 kandidat u zasebnoj kartici. Završne korekcije zahtevaju poslovnu potvrdu obe teme, manje rezolucije, skrolovanja dugih vrednosti i stalno vidljivih komandi, stabilnosti prvog klika, očuvanja drafta/lock-a pri otvaranju uputstva i produkcijskog base path-a. Preuzimanje/štampa PDF-a i povratak na formu proveriti tokom aktivnih izmena. Autentične ilustracije i službeni nazivi komisija još se čekaju. Originalno lokalno uputstvo je sačuvano. Faze 91.7 i 91.8 ostaju formalno otvorene. R01–R07 i PRE-01–PRE-03 ostaju otvoreni.

### Lokalne provere završnih korekcija A

Node 80/80 PASS. Chromium i interceptor 61/61 PASS, uključujući UI-16, navigaciju i istoriju. Dodatno ponovljen ciljani Chromium test sa stvarnim otvaranjem uputstva u novom tabu, očuvanjem lokalne vrednosti i broja SAVE zahteva, dimenzijama akcija 33 px i footerom konflikta u svetloj temi 1280 px i tamnoj 800 px: PASS. Produkcijski build svih pet aplikacija PASS uz poznata Vite upozorenja o veličini većih paketa. Stvarni Vite preview HTML i PDF na /pogonski-izvestaj/monthly-preparation-guide/ PASS; public i build kopije imaju identične SHA-256 vrednosti. PDF generisan lokalno u Chromium-u, 15 stranica, finalna vizuelna kontrola štampe predstoji. HTML tema prati browser/OS prefers-color-scheme. Uputstvo sadrži samo demonstracioni materijal i statički je Vite resurs. Konačna provera izgleda i ponašanja u poslovnom okruženju predstoji.

Git diff --check PASS uz LF/CRLF upozorenja. Go izvor nije menjan, pa Go regresija nije ponavljana u ovoj iteraciji. Nijedan Oracle upit, DDL, DML ili cleanup nije izvršen.

### Produkcijski obuhvat B — statički pregled

Svih šest radnih migracionih skripti u docs/oracle/monthly-preparation-production pregledano. Zaštite identiteta dopunjene i ostaju blokirane, četiri sekvence ograničene na NUMBER(19), dodate SQLBLANKLINES i VALID/ENABLED provere i preflight direktnog REFERENCES i kolizije ograničenja. Lokalna statička provera svih šest guard-ova PASS. README, inventory.sql i postcheck.sql pripremljeni. Stvarna Oracle sintaksa, DDL, prava i kapacitet čekaju poslovnu verifikaciju i odobrenje. Nije menjana Go implementacija.

## Poslovna verifikacija 25.12.2026.

Na poslovnom računaru, frontend f1d87bf i backend 6088a9f, EMSDB19CTEST: Go test/build/vet PASS, Node 80/80 PASS, Chromium/interceptor 61/61 PASS, svih pet produkcijskih buildova i Git diff provere PASS. Usaglašene dimenzije, boje i ikone komandi, dijalozi u obe teme i stalno vidljive akcije odobreni su. Prvi klik nakon povratka fokusa, otvaranje uputstva u novoj kartici, PDF/print preview i očuvanje lokalne izmene TEST_UI_GUIDE, selekcije i lock-a po povratku PASS.

Julski fixture 2099-07, RUN_ID 20261221122515: PI_DD_HIST 19, PI_DDD_HIST 9, ukupno lock slogova 0, aktivno 0. Dodatna istorija nastala je tokom demonstracije korisniku. Fixture ostaje sačuvan. Ne pokretati mutirajuće testove nad postojećim izmenjenim fixture-om niti cleanup bez odobrenja.

91.7 je praktično verifikovana i korisnički odobrena. 91.8 ostaje otvorena do završne korisničke potvrde prikaza naziva vrste događaja. R01–R07, PRE-01–PRE-03 i produkcijski proxy ostaju evidentirani. Uputstvo 1.0 odobreno za upotrebu; S_KOM oznake UP, ZAM, VN, DV, TSU, TK, ..., AUT potvrđene, bez izmišljanja punih naziva. Zadržati demonstracione ilustracije i anonimnu dostupnost statičkog uputstva; pre poverljivog sadržaja uvesti zaštitu.

Nove korekcije: istorija vrste događaja vraća opcioni naziv uz originalni decimalni ID za obe vrednosti, bez STATUS filtera; nepoznat/višeznačan ID ostaje vidljiv, null/razmak ne menjaju semantiku. Oracle potvrda jedinstvenosti ID/ID_S_TIPD i privilegije predstoji. Novi fixture DATIZV u ponoć; postojeći julski manifest zadržava pun originalni ključ. SQL i Go helper su usaglašeni za konkretni zadržani run ID. Nema Oracle mutacija.

Mesečni izveštaj po komisijama je poseban obavezan predprodukcijski obuhvat. Uveden opcioni komisija parametar 0–8 na četiri postojeće list GET rute, zadržan postojeći podrazumevani izbor. React izbor prosleđuje komisiju glavnoj listi, detaljima i PDF-u, sa odvojenim query ključevima. PDF projekcija za ZAM/VN/DV koristi korekcije vrste sa fallback-om i zaseban drugi red trajanja za VN/DV. Mesečni period obuhvata i ceo poslednji dan. Ekranski prikaz korekcija i zbirni proračuni, kao i praktična potvrda PDF ugovora, čekaju stvarne DDL definicije PI_MM_V/PI_T4_MM_V i PI_TRAJANJE. Ne izvoditi proizvoljno povezivanje stavki preko ID2 ili vremena. SQL inventar dopunjen. Zbirni pregled izmena planira se zasebno.

Predprodukcijska kontrola PDF-a: postojeći /reports/pi-mm/pdf registrovan je izvan JWT grupe; stvarnu zaštitu direktnog pristupa proveriti u ciljnom okruženju i usaglasiti zaštitu pre objavljivanja komisijskih korekcija. Zajednička autentifikacija nije menjana.

### Lokalne provere 25.12.2026.

- Node 81/81 PASS; kompletni Chromium/interceptor 62/62 PASS (uključujući novu selekciju komisije i razrešen naziv vrste uz fallback ID). Jedan raniji kompletan Chromium ciklus nije prošao novi klik kroz dashboard; test je stabilizovan korišćenjem postojećeg mehanizma aktivacije linka, ponovljena kompletna regresija PASS.
- Produkcijski build svih pet aplikacija PASS nakon uputstva i istorije; završni PGI build nakon komisijske selekcije PASS. Poznata upozorenja o veličini paketa ostaju neblokirajuća.
- Uputstvo 1.0 renderovano i svih 15 stranica pregledano, numeracija i ćirilica PASS. Šest demonstracionih ilustracija identično izvorima. Dev i production preview direktni URL-ovi HTML/PDF PASS; public i build kopije identične.
- Go kompletna regresija sa TIS_ORACLE_TEST=0: cmd/api, repository/oraclerepo, internal/testsupport/preparationsave, models i token PASS, util BLOCKED (Windows Application Control); go build i vet PASS. Dodatni ciljani repository test PASS, sintetički test PDF renderovanja BLOCKED (Windows Application Control), vet PASS. Nije menjana sigurnosna politika. Ponoviti kompletan Go test i PDF test na poslovnom računaru.
- Git diff --check oba repozitorijuma PASS uz poznata LF/CRLF upozorenja. Originalno uputstvo untracked, SHA-256 4F3F461C5450B67C09620B982C66242037C13685B344E5CA1A025CC22A6DDAC8.
- Oracle operacije, mutirajući testovi, fixture cleanup, commit i push nisu izvršeni. Ekranska korekcija vrste/trajanja i zbirni proračuni ostaju otvoreni do dostavljanja stvarnih Oracle definicija; ne puštati delimičan mesečni izveštaj u produkciju.

## Poslovna verifikacija istorije 28.12.2026.

Korisnik je potvrdio uspešnu praktičnu verifikaciju faze 91.8, uključujući prikaz poslovnog naziva vrste događaja „Uključeno“ umesto numeričkog ID-a 2. Prethodno otvorena praktična potvrda razrešavanja naziva je PASS. Evidencija je zasnovana na dostavljenoj potvrdi, bez dodatnog pristupa Oracle bazi. Raniji automatizovani i praktični rezultati ostaju istorijska evidencija. Nepotvrđeni pretprodukcijski rizici ostaju otvoreni.

Korisničko uputstvo 1.0, status „Одобрено за употребу“, revizija 28.12.2026: uklonjene radne napomene i rezervisana mesta, zadržano šest postojećih demonstracionih ilustracija sa uzastopnim poslovnim naslovima 1–6. Markdown i HTML/PDF usaglašeni, svih 15 A4 PDF stranica renderovano i vizuelno pregledano, uključujući tabele, ćirilicu, ilustracije i numeraciju. Originalni lokalni nacrt ostaje neizmenjen i untracked. Nema promena aplikativne funkcionalnosti, razvojnih grana ili fixture-a.

Na osnovu korisničkog odobrenja, faze **91.7 – editovanje mesečne pripreme** i **91.8 – pregled istorije izmena** formalno su završene 28.12.2026. u odobrenom obimu. Preostale pretprodukcijske provere, PDF autorizacija i mesečni izveštaj po komisijama ostaju zasebne aktivnosti. Zadržani testni fixture ostaje sačuvan.

## Lokalno izdvajanje i PDF korekcija (25.12.2026.)

WIP grana je lokalna. feature/pgi-monthly-report-commission je zasnovana na izdvojenom main-u; poređenje njenog stabla sa WIP stablom je identično. Main nema komisijske izvršne izmene. Originalni nacrt ostaje untracked; fixture se ne koristi za mutirajuće provere.

Nezavisna main regresija: frontend Node 80/80, Chromium/interceptor 61/61, produkcijski build 5/5 PASS. Backend cmd/api, internal/testsupport/preparationsave, models i token PASS; repository/oraclerepo i util BLOCKED Windows Application Control. Go build i vet PASS. Prvi pokušaj sa sandbox ograničenim pristupom Go cache-u nije uspeo; ponovljen je standardni postupak sa odobrenim pristupom cache-u, bez promene Application Control politike. Oracle opt-in isključen.

PDF pravo je usaglašeno sa aktuelnim server-side ugovorom mesečnih listi: postojeći Access JWT middleware. Nema dodatnog PGI profila pripreme, komisijskog ograničenja ili lock-a. Trenutne list rute ne proveravaju aktivnost centralnog naloga po svakom zahtevu niti posebno PGI_KOR; eventualno zajedničko pooštravanje čitanja je zasebna poslovna odluka. PDF handler validira ulaze, koristi generičke greške i no-store pre auth middleware-a na kanonskoj ruti. Druge PDF rute i CORS su nepromenjeni. Frontend otvara karticu uz klik, koristi apiFetch GET i postojeći refresh, proverava očekivani centralni identitet pre i posle PDF odgovora i prikazuje samo PDF Blob; odjava blokira prikaz. Provere pre/posle nisu serversko vezivanje identiteta protiv ABA promene cookie-ja. PDF grana je početna implementacija, praktični browser test direktnog URL-a, popup-a, isteka/obnove i promene identiteta ostaje za poslovnu verifikaciju. Na produkcijskom proxy-ju proveriti da nema keširanja ni curenja poslovnog sadržaja. Statičko demonstraciono uputstvo ostaje zaseban resurs.

Koordinisano objavljivanje: odvojeno od komisijske feature grane, prvo verifikovati oba PDF fix commita kao par na EMSDB19CTEST, uskladiti backend i frontend izdanja u istom prozoru objavljivanja (frontend GET transport može raditi i sa starim serverom, ali zaštita postoji tek po objavljivanju servera). Potvrditi direktni anonimni URL 401, autorizovani PDF 200/no-store, istek i obnovu cookie-ja i ostale PDF rute. Ne objavljivati samo frontend kao završenu bezbednosnu korekciju. Push nije odobren.
PDF fix lokalno: 85/85 Node PASS (pet novih testova: isti identitet, početna i naknadna promena identiteta, greška/vrsta odgovora, odjava). PGI build PASS. Backend TestPiMMReportPDFProtection i TestPiMMReportPDFSuccess kompajlirani, izvršavanje BLOCKED Windows Application Control; build/vet PASS. Na poslovnom računaru uz TIS_ORACLE_TEST=0 i sve ostale opt-in vrednosti 0 izvršiti go test ./cmd/api -run '^TestPiMMReportPDF(Protection|Success)$' -count=1 i kompletnu regresiju iz plana. Browser PDF scenariji i stvarna proxy verifikacija ostaju NOT RUN. Nema Oracle operacija.
### Potvrđena prava čitanja i vezivanje identiteta (naknadna odluka)

Pre korekcije, četiri liste (/mesecni, /mesecnip, /mesecnit4, /mesecnit4p) imale su samo authMiddleware, koji verifikuje Access cookie/JWT. React ProtectedRoute proverava PGI, ali direktan API poziv nije imao serversku PGI proveru. Ove četiri rute obuhvataju dashboard, detalje, filtere, brojanje i zbirne grafikone; PDF je peti endpoint. Sada sve koriste istu izdvojenu Gin grupu, no-store pre JWT provere i authorizeUser(ctx, "PGI") za aktuelnu centralnu rolu i aktivnost naloga. Nema zahteva za PGI_KOR, TEH, TIP_IZV_M, komisijsko članstvo, lock ili pravo upisa. Svih osam komisija i postojeći izbor 0 imaju ista prava čitanja. Ova korekcija menja prethodno opisani JWT-only ugovor. Dnevne, druge PDF i pripremne rute ostaju nepromenjene.

E.3.3.B vezuje trojku centralni korisnik/poslovni profil/komisija, što bi neopravdano ograničilo čitanje izveštaja. Primena istog principa na samo centralni ID: novi X-PGI-Report-Identity header klijent šalje iz potvrđenog identiteta, server ga poredi sa centralnim korisnikom verifikovanog Access JWT-a i odbija razliku, duplikat ili praznu vrednost sa 409 report_identity_mismatch pre poslovnog repository poziva. Uspešan odgovor na vezani zahtev vraća potvrđeni isti header. CORS dozvoljava taj header i izlaže ga odgovoru, bez promene origin liste. Direktan PDF URL bez tog headera i dalje radi za trenutno autorizovanog PGI korisnika. Klijentski ID ne daje pravo i ne bira komisiju. Browser PDF fetch zahteva potvrđeni header, pa odbija stari server bez ugovora, čak i kada vrati PDF 200. Refresh/replay bezbednog GET zadržava očekivani ID; ABA promena između prethodne i naknadne provere odbija se na serveru ako PDF zahtev koristi drugog korisnika. Dodatne provere pre/posle uključuju PGI rolu i stanje odjave. Već otvoren ili preuzet dokument ne može se opozvati iz browsera ili lokalnog diska. Direktni URL koristi aktuelni cookie, a ne identitet iz neke ranije kartice.

Pripremljeni testovi: TestPGIMonthlyReportAuthorization (5 ruta × 8 slučajeva: anonimni, opozvana PGI rola sa starim JWT-om, neaktivan, baza nedostupna, ABA, dupli/prazni binding, dopušten PGI bez profila), TestPGIMonthlyReportReadAndCORS (4 uspešne liste i preflight), TestPiMMReportPDFProtection (10 slučajeva), TestPiMMReportPDFSuccess (0–8, bez uslova pripreme), frontend dodatni slučajevi 409, nepostojeći/pogrešan response header i opozvana rola. Praktično proveriti 401/403/409 i 200/no-store u obe teme, PDF svih komisija nakon kompletiranja komisijske feature grane, promenu kolačića tokom fetch/refresh, direktan legitimni URL, nevažeće cookie-je, refresh samo jednom, CORS/OPTIONS, povratak sa portala, popup, logout, reverse proxy i ostale PDF rute. Koristiti zasebne testne naloge, bez izmene Oracle mapiranja. Ako nema odgovarajućeg postojećeg naloga bez PGI, scenario ostaje NOT RUN. Stara feature grana ostaje izdvojena i mora pre objavljivanja preuzeti odobrenu bezbednosnu korekciju; ne spajati sa main sada. PDF frontend koji zahteva response binding objaviti koordinisano sa backendom (backend prvi ili isti prozor). Stvarna Oracle/proxy provera NOT RUN.
Verifikacija 26.12.2026: frontend Node 88/88 PASS, PGI production build PASS. Backend Go build/vet PASS; novi HTTP testovi kompajlirani, izvršavanje BLOCKED (Windows Application Control). Kompletna Go regresija: internal/testsupport/preparationsave, models i token PASS; cmd/api, repository/oraclerepo i util BLOCKED. Ponoviti na poslovnom računaru uz sve Oracle opt-in vrednosti 0, uključujući `go test ./cmd/api -run '^(TestPiMMReportPDF|TestPGIMonthlyReport)' -count=1`. Git diff --check PASS. Oracle i praktična PDF verifikacija NOT RUN. Bez spajanja grana ili produkcionog objavljivanja; WIP ostaje lokalni.

### Dopuna PDF identity binding nakon praktične provere

Na grani `fix/pgi-pdf-authorization` praktično je potvrđeno da server prihvata direktan PGI PDF URL bez `X-PGI-Report-Identity`. Poslovna odluka potvrđuje da je direktni pristup u drugoj kartici istog browsera dozvoljen uz važeći Access JWT i aktuelnu centralnu PGI rolu. Zaglavlje ostaje opciono za GET /reports/pi-mm/pdf. Ako je prisutno, prazna, nekanonska, višestruka ili druga neispravna vrednost vraća 400 `invalid_report_identity`, a kanonski pozitivni ID različit od verifikovanog ID_USER vraća 409 `report_identity_mismatch`. Repo za izveštaj se ne poziva ni u jednom odbijenom slučaju. PDF iz PGI aplikacije i dalje šalje očekivani ID i traži potvrđeni response header. Svih devet komisijskih vrednosti 0–8 dostupno je bez edit profila i lock-a. No-store se zadržava; list rute i njihov opcioni header, CORS i druge PDF rute ostaju nepromenjeni.

Statički pregled oba repozitorijuma: aktivni PGI MMItem koristi apiFetch i već šalje vezani ID. DDN ima staru definiciju openPiMmPdfReport bez pozivaoca; aktivni DayCard koristi openSmenaPdfReport i zasebnu rutu. Stariji ručni PowerShell vodič dopunjen je postupkom za fix granu. Eksterni klijenti van pregledanih repozitorijuma nisu potvrđeni. Objavljivanje mora biti koordinisano sa frontend PDF transportom iz iste fix grane.

TestPiMMReportPDFIdentityHeader pokriva 11 odbijenih zaglavlja i odsustvo čitanja izveštaja. TestPiMMReportPDFSuccess pokriva svih devet komisijskih vrednosti sa i bez zaglavlja (18 pozitivnih scenarija). Postojeće auth/validacione/CORS i list regresije ostaju. Očekivani rezultat direktnog URL-a sa prijavljenim PGI korisnikom i klika na PDF u novom frontend-u je 200 sa dokumentom. Nema commit-a, merge-a ili push-a do pregleda.

Provera nakon konačne poslovne odluke: go build i go vet PASS, ciljani HTTP testovi kompajlirani, izvršavanje BLOCKED Windows Application Control. Git diff --check PASS. Oracle opt-in vrednosti 0; Oracle i browser provere nisu ponavljane.


## Lokalni merge PDF autorizacije — 28.12.2026.

Korisnik je na poslovnom računaru potvrdio praktični pristup mesečnom PGI PDF-u i poslovno pravilo da prijavljeni PGI korisnik sme direktnim URL-om otvoriti izveštaj u drugoj kartici istog browsera. Odobren je lokalni merge backend fix grane f61221dec6bd37e59b7370c9b0829404a58295cf i frontend fix grane 868b4e03b8cdece8d824de60689017bb8afc1e56 u main. Direktan pristup koristi važeći Access JWT i aktuelnu centralnu PGI rolu. PGI aplikativni PDF transport nastavlja vezivanje identiteta, a server proverava svako prosleđeno zaglavlje; odsustvo zaglavlja dopušteno je pri direktnom pristupu. Izabrana komisija nije ograničena komisijskim profilom korisnika. Nema zahteva za pravo izmene ili lock.

PDF Šema — NOT RUN u praktičnoj proveri zbog nedostupne mrežne lokacije. Statičko poređenje main i fix grana potvrđuje identičnu registraciju GET /getshemepdf/:id, handler getShemaPDF u cmd/api/shema_handlers.go i frontend href u apps/sheme/src/features/jsdsSheme/ShemaList.jsx. Praktična provera korisnika bez PGI role i produkcionog reverse proxy-ja (uključujući no-store i direktan pristup) ostaje otvorena. Ne pripisivati tim scenarijima PASS iz izolovanih testova. Ostali raniji nalazi i pretprodukcijska ograničenja ostaju evidentirani.

Završeno uputstvo 1.0 i zatvaranje faza 91.7/91.8 iz kasnijih main commitova sačuvani su. Grana feature/pgi-monthly-report-commission ostaje nezavisna. Oracle podaci, fixture i razvojne grane nisu menjani. Lokalni merge čeka odobrenje push-a.

Regresija spojenog main-a bez Oracle opt-in-a: Node 88/88 PASS, Chromium/interceptor 61/61 PASS, produkcijski build svih pet aplikacija 5/5 PASS (poznata Vite upozorenja o veličini paketa). Go paketi internal/testsupport/preparationsave, models i token PASS; cmd/api, repository/oraclerepo i util kompajlirani, izvršavanje BLOCKED Windows Application Control. Go build i vet PASS. Git diff --check PASS uz LF/CRLF upozorenja. Nije menjana bezbednosna politika. Nezavisno poređenje potvrdilo je da je izvršni kod PDF korekcije identičan fix grani, a komisijske izmene odsutne. PDF uputstvo u public i build kopiji ima isti SHA-256 74B2732A1762C160EF25E811B51D2AE7E9C11E6933DD9873A244B1B1C8EA9732. Regresiju blokiranih Go paketa ponoviti na poslovnom računaru uz TIS_ORACLE_TEST=0 i ostale opt-in vrednosti 0. Nema push-a pre odobrenja.

## Završna regresija na poslovnom računaru — 28.12.2026.

Na main verzijama backend `a87894c96cb7ef7d963ec50da4a39cf8b99f14e7` i frontend `1eafb0478492614bb3a03f1e49a9cbdede714565` korisnik je potvrdio završnu regresiju: Go testovi svih paketa, uključujući prethodno blokirane WAC pakete cmd/api, repository/oraclerepo i util, go build, go vet i git diff --check — PASS. TIS_ORACLE_TEST=0. Frontend Node 88/88, interceptor 8/8, browser 53/53 (ukupno 61/61 Chromium/interceptor), production build 5/5 — PASS. Ovo su dostavljeni rezultati poslovnog računara; prethodni lokalni BLOCKED nalazi ostaju istorijska evidencija.

PGI PDF Šema praktično ostaje NOT RUN zbog nedostupne mrežne lokacije; ruta, handler i frontend URL statički su potvrđeni kao nepromenjeni. Praktična provera naloga bez PGI role i produkcionog reverse proxy-ja ostaje otvorena, kao i ostali dokumentovani pretprodukcijski rizici. Faze 91.7 i 91.8 zadržavaju status završene. Komisijski izveštaj je i dalje zaseban razvojni obuhvat. Zadržani fixture nije predmet ove regresije niti čišćenja.

## Lokalno usklađivanje komisijske razvojne grane

Feature/pgi-monthly-report-commission lokalno je usklađena sa main nakon završne poslovne regresije 28.12.2026. Backend merge bez konflikta; frontend konflikt jedino u MMItem.jsx, razrešen kombinovanjem izabrane komisije i očekivanog centralnog user_id za postojeći PDF transport. Nije uvedena dodatna poslovna logika. Poređenje sa main potvrđuje identičnu registraciju svih pet PGI report ruta, authorizePGIMonthlyReport, PDF handler sa opcionim validiranim bindingom, kao i nepromenjenu pripremu (GET/SAVE/lock/identity) i frontend PDF transport. Direktan autorizovani pristup bez headera ostaje podržan; stvarni HTTP testovi blokirani WAC, ranija praktična potvrda odnosi se na main. U postojeći Chromium scenario komisije dodata je provera klika za komisiju 4, zahteva sa identitetom i prihvatanja sintetičkog vezanog PDF Blob-a. Scenario PASS.

Lokalna regresija feature grane: Node 89/89 PASS, Chromium/interceptor 62/62 PASS (8 interceptor + 54 browser), production build 5/5 PASS. Go internal/testsupport/preparationsave, models, repository/oraclerepo i token PASS (uključujući postojeće repository testove komisije); cmd/api, pdf i util BLOCKED Windows Application Control. Go build, vet i Git diff --check PASS. Oracle opt-in isključen; bez Oracle operacija. Testirane main i feature verzije ne treba poistovećivati. Dodatna praktična verifikacija komisijskog izveštaja, stvarni Oracle izvori/agregati, praktični non-PGI nalog, PDF Šema i produkcijski proxy ostaju otvoreni. Završeno uputstvo i originalni lokalni nacrt sačuvani. Main dokumentacioni commit i merge feature grana ostaju lokalni do posebnog odobrenja push-a.

Na poslovnom računaru ponoviti WAC-blokirane testove baš na komisijskoj feature grani: uz `TIS_ORACLE_TEST=0` i sve ostale Oracle opt-in vrednosti 0 izvršiti `go test ./cmd/api ./pdf ./util -count=1`, zatim kompletnu `go test ./... -count=1` regresiju. Rezultate ove grane evidentirati odvojeno od već potvrđenog main-a.

## Analiza proširenja PI_MM_V za komisijski izveštaj

Na feature/pgi-monthly-report-commission pregledan je dostavljeni PI_MM_V_TEST_PREDLOG_2026-12-28.sql. Plan i statički nalazi su u [MONTHLY_REPORT_COMMISSION_VIEW_PLAN.md](MONTHLY_REPORT_COMMISSION_VIEW_PLAN.md). Predlog ima 127 kolona (117 postojećih i deset novih na kraju); oba Go list upita eksplicitno čitaju 90 kolona uz 90 Scan argumenata. PDF trenutno koristi direktni spoj i zahteva usaglašavanje izvora efektivnih vrednosti. PI_TRAJANJE se ne menja. SLANJE_POGIZV ručno se migrira na produkciju u posebnom odobrenom postupku. Nema Oracle izvršavanja, izmene aplikativnog koda, commit-a ili push-a. Implementacija i stvarna verifikacija čekaju usaglašavanje plana i odobrenje.

Poslovne odluke za komisijski izveštaj su odobrene: brojanje fizičkih stavki T1–T3 i grupa T4, puni grupni ključ u PDF-u, ID_PI_DD kao stabilni ID, efektivni tip ZAM/VN/DV, TRAJ_RAW ili prisutna korekcija VN/DV za zbir celog filtriranog skupa, različite jedinice T1/T2 i T3 i vidljiv nepotpun zbir. Odobrena je ciljana buduća korekcija PDF formatTrajanje za T2 i T3, uključujući komisiju 0. Ažuriran plan [MONTHLY_REPORT_COMMISSION_VIEW_PLAN.md](MONTHLY_REPORT_COMMISSION_VIEW_PLAN.md) i pripremljene tri read-only SQL skripte u oracle/monthly-report-commission-test (preflight, zajedničko BEFORE/AFTER poređenje, postcheck). Primena DDL-a, aplikativna implementacija i Oracle verifikacija čekaju pregled i posebno odobrenje. PI_TRAJANJE i PI_T4_MM_V ostaju nepromenjeni; SLANJE_POGIZV predmet ručne produkcione migracije.

Odobrene dopune read-only SQL kontrola: inventar i potpuni DDL triggera nad PI_MM_V, jul 2020 u BEFORE/AFTER poređenju, fizički identiteti i kardinalnost u svim odabranim istorijskim periodima, dijagnostika sirovog TRAJ sa graničnim razmacima, agregati samo T1–T3 sa EMPTY/COMPLETE/INCOMPLETE statusima. Oracle izvršavanje i primena DDL-a ostaju otvoreni. Fixture se ne menja i ne čisti.
### Komisijski izvestaj - Go implementacija

Korisnik je potvrdio prakticne Oracle TEST provere: originalni PI_MM_V DDL je sacuvan i identican prethodno dostavljenom, prosireni view je VALID sa 127 kolona, TED cita svih deset novih kolona, zadrzano je sest julskih stavki (2099), potvrdjene su ZAM/VN/DV korekcije ukljucujuci DV 24:00, a S_VRPD nema duplikata ID. Kompletna BEFORE/AFTER procedura i istorijske kardinalnosti nisu time formalno potvrdjene.

Oba list upita imaju 101 projekciju i Scan odrediste, sa punim DATIZV do sekunde i fizickim ID kao decimalnim stringom. Postojeci JSON kljucevi ostaju. Nova polja: id_pi_dd, datizv_full, traj_raw, id_s_vrpd_zam/dv/vno, nazvrpd_zam/dv/vno, traj_dv, traj_vno, effective_vrpd, effective_naziv_vrpd, effective_traj i traj_correction. Sirove i efektivne nullable vrednosti se cuvaju kao JSON null ili string. Nepoznata korekcija vrste zadrzava ID i ne pozajmljuje originalni naziv.

GET /mesecni vraca duration_total za T1-T3 nad svim filtriranim stavkama, sa unit, physical_rows, valid_rows, null_rows, invalid_rows, known_subtotal, complete_total i total_state (EMPTY/COMPLETE/INCOMPLETE). Paginirani GET /mesecnip zadrzava ugovor po stranici i ne vraca parcijalni zbir; klijent koristi zbir iz /mesecni. PDF zadrzava direktan izvor, koristi isti resolver, puni grupni kljuc i fizicki ID; T2 trodelno vreme pretvara u ukupne sate, T3 uzima dane i sate. Oracle i integrisana prakticna verifikacija ostaju otvorene.
Lokalna regresija nad radnim izmenama, TIS_ORACLE_TEST=0 i procesni GOCACHE u TEMP/pgi-go-build-commission: cmd/api, models, pdf, repository/oraclerepo, token, util PASS. internal/testsupport/preparationsave BLOCKED (Windows Application Control pri izvrsavanju test.exe); go test ./... zato nije kompletan PASS. Go build i vet PASS (build je prijavio upozorenje o upisu stat cache-a modula), Git diff --check PASS. Ponoviti kompletne Go provere na poslovnom racunaru. Oracle nije kontaktiran.
### Komisijski izveštaj – efektivno trajanje u PDF-u

Po novom poslovnom zahtevu konačni mesečni izveštaj T1–T3 za VN i DV prikazuje jednu efektivnu vrednost trajanja (postojeća korekcija ili sirovo originalno trajanje ako korekcije nema). 00:00 je prisutna korekcija. PDF repository koristi već postojeći resolver; drugi red ćelije trajanja ostaje prazan uz očuvanu geometriju i formatiranje T1–T3. Ostale komisije, T4, autorizacija, trajanje u pripremi i API sirove vrednosti ostaju očuvani.

Dodati testovi izbora PDF trajanja za T1–T3, obe komisije, NULL, 00:00, fallback i T4. Go build i vet PASS, internal/testsupport/preparationsave, token i util PASS; cmd/api, models, pdf i repository/oraclerepo BLOCKED Windows Application Control. Ciljani PDF/repository testovi ponovo BLOCKED. TIS_ORACLE_TEST=0, bez Oracle pristupa. Ponoviti kompletnu Go regresiju i praktični PDF pregled na poslovnom računaru. Git diff --check PASS.
Dopunska provera izbora 0 (Sve komisije): svih pet SQL upita (T1–T3 kompletni/paginirani, T4 kompletni/paginirani i PDF) koristi jedan OR uslov nad KOM1–KOM8 sa vrednošću '1'. Komisijski izbor ne umnožava redove; kardinalnost samih Oracle izvora predmet je ranije planiranog BEFORE/AFTER poređenja. Resolver za 0 zadržava originalni tip, naziv i sirovo trajanje za obračun, a ekran i PDF zadržavaju postojeću izvornu prikaznu/formatiranu vrednost. Dodati regresioni testovi SQL uslova, originalnih vrednosti uz prisutne komisijske korekcije i PDF za sve tri tačke. Statička provera svih pet predikata PASS. Ponovljeni Go build i vet PASS; internal/testsupport/preparationsave, token i util PASS, cmd/api, models, pdf, repository/oraclerepo BLOCKED WAC. Oracle verifikacija nije izvršavana.

## Završna regresija komisijskih izveštaja i vizuelnog ujednačavanja PGI — 30.12.2026.

Korisnik je potvrdio praktično prihvatanje funkcionalnosti mesečnih izveštaja po komisijama i usaglašenog vizuelnog prikaza mesečnih, dnevnih i pogonskih izveštaja. Potvrđeni razvojni SHA: backend `9d97e28907d75e3e54abe6564eaa205c04408b5c`, frontend `24081927522b63fe9623e41b189805c7a6ea09c2`. Oba na poslovnom računaru imaju čista radna stabla. Lokalni i udaljeni ref-ovi potvrđeni read-only proverom.

- Backend: svih 7 Go testnih paketa PASS, TIS_ORACLE_TEST=0; go build, go vet i git diff --check PASS. Ranija WAC ograničenja zatvorena su za ovu verifikovanu verziju.
- Frontend: Node 96/96, interceptor 8/8, Chromium 59/59, produkcijski build 5/5 i git diff --check PASS. Raniji neuspeh daily second page bio je posledica DevTools prekrivanja dugmeta u testu; ponovljeni poslovni ciklus sa korekcijom testa PASS.
- Prihvaćeno ponašanje obuhvata efektivne vrste i trajanja, izbor 0 kao uniju, brojanje fizičkih stavki T1–T3 i grupa T4, stabilan ID, grupni tekst, paginaciju, zajedničke kompaktne stilove, fiksirana zaglavlja, obe teme i povratak uz očuvanje konteksta. Konačni ekran i PDF prikazuju jednu efektivnu VN/DV vrednost; frontend panel ukupnog trajanja uklonjen je po odobrenju, dok backend obračun ostaje dostupan kao duration_total. Priprema zadržava odvojene sirove i komisijske vrednosti.
- Parcijalne Oracle TEST provere 127-kolonskog PI_MM_V, TED prava, konkretnih ZAM/VN/DV korekcija i julskog API rezultata ostaju potvrđene. Kompletna BEFORE/AFTER Oracle procedura i produkcijska verifikacija ostaju otvorene, kao i raniji pretprodukcijski rizici R01–R07, PRE-01–PRE-03, A29.4/A36, odloženo Oracle otkazivanje, proxy logovi, Forms optimistička kontrola, non-PGI praktični pristup i PDF Šema.
- Novi backend zahteva svih deset dodatih kolona proširenog PI_MM_V u oba SELECT-a za T1–T3, čak i komisija=0. Pre objave potvrditi kompatibilnost i instalaciju produkcionog view-a sa 127 kolona, sve preostale Oracle objekte/privilegije i postcheck. PI_TRAJANJE i PI_T4_MM_V ostaju nepromenjeni; SLANJE_POGIZV se ručno migrira, analiza eventualnog PI_DD.ID_PI_PI backfill-a ostaje zasebna. Testni fixture jul 2099 ostaje sačuvan za odobreno čišćenje.
- Uputstvo 1.0 ostaje odobreno za upotrebu i očuvano. Faze 91.7 i 91.8 ostaju završene.

Plan i status [MONTHLY_REPORT_COMMISSION_VIEW_PLAN.md](MONTHLY_REPORT_COMMISSION_VIEW_PLAN.md#12-plan-spajanja-i-kontrolisanog-objavljivanja) sadrže redosled spajanja, uslove produkcione migracije, postcheck, rollback i nalaze GitHub provere. Obe main grane su preci odgovarajućih feature grana. Nema pronađenog verzionisanog deployment workflow-a; GitHub API pokazuje samo Dependency Graph workflow na backendu, bez deployment zapisa u oba repozitorijuma. Webhooks/API pristup je ograničen. Korisnik je 30.12.2026. potvrdio da su frontend i backend produkcijska objavljivanja isključivo ručna i da push na main ne pokreće automatski deployment.

Status funkcionalnosti: praktično prihvaćena i završno regresiono verifikovana na razvojnim granama. Odobreni su dokumentacioni commit/push na feature grani i lokalni fast-forward merge u main uz završnu regresiju. Main push, ručni produkcijski deployment i Oracle migracija čekaju zasebna odobrenja.
