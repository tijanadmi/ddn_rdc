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
- [ ] Redosled narednih faza je 91.3 (backend čitanje), odmah zatim 91.6 (osnovna React forma za pregled), pa 91.4 i 91.5 (zaključavanje, čuvanje i istorija, uključujući autorizaciju pojedinačnih izmena polja). Autorizacija postojećih PGI čitanja i ostalih izveštaja je zaseban posao.
- [ ] 91.2.D/E odložene do posle mesečnog PGI. Inventar, rizici i pitanja ostaju u planu. Pre produkcionog DDN puštanja razmotriti kompatibilnost autora i zatečene rizike.
- 91.1 formalno ostaje otvorena. REG-01 čeka Oracle dijagnostiku, REG-02 je zasebna frontend nepravilnost. Oba nalaza su otvorena i ne blokiraju lokalni PGI razvoj.

[Specifikacija](AUTHORIZATION_SPECIFICATION.md) · [Plan 91.2](PHASE_91_2_AUTHORIZATION_PLAN.md)

### Potvrde od 04.12.2026.

- 91.2.B je odobrena. Na poslovnom računaru sa Go 1.27.3 prošli su go build ./..., go vet ./..., svih 13 scenarija TestAuthorizeUser i Oracle integracioni TestGetAuthUserByID. Potvrđeni su ID_USER=1, očekivano AD ime i aktuelne role BI, DDN i PGI.
- Parametrizovani TestGetAuthUserByID već se nalazi u repozitorijumu od a1b65d7. Koristi testni ID, očekivano AD ime i očekivane role iz okruženja.
- Parametrizovani TestGetPGIMonthlyAuthorizationIntegration prošao je za ID_USER 1, 2 i 3. Sa TIS_ORACLE_TEST=0 potvrđen je očekivani SKIP. Namerno pogrešan očekivani ID_S_KOM za ID_USER=1 dao je očekivani FAIL (3 naspram stvarnog 2). Kontrolna provera potvrđuje pouzdanost asercije. Odbijanje neaktivnih naloga, nedostajućih prava i višeznačnih profila provereno je izolovano, bez dodatnih izmena Oracle podataka. [Rezultati i parametri](PHASE_91_2_AUTHORIZATION_PLAN.md)
- Lokalne provere 91.2.C (Go 1.27.4): build i vet paketa cmd/api i repository/oraclerepo su prošli. Test binarni fajlovi iz oba paketa su kompajlirani, ali Windows Application Control je blokirao izvršavanje. Build i vet celog repozitorijuma lokalno su blokirani pristupom module cache-u za zerolog. Git diff --check je prošao.
- Završne provere na poslovnom računaru: go test -count=1 ./... (uključujući cmd/api), go build ./..., go vet ./... i git diff --check su prošli. Git je prijavio samo LF/CRLF upozorenja.
