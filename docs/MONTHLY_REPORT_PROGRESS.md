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
- [ ] Izvršiti 91.1.C.3.3.B i naredne integracione korake na poslovnom računaru prema [vodiču za integraciono testiranje](PHASE_91_1_INTEGRATION_TEST_GUIDE.md).
- [ ] Integraciono potvrditi AD i Oracle, preciznost i opseg `TED.TIS_USERS.ID`, grantove i SQL ponašanje, postojeće browser sesije i kontrolisanu ponovnu prijavu. Proveriti i trku zakašnjelog odgovora koji briše cookie-je posle nove prijave u drugom tabu.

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
- Integraciono potvrditi odobreni JWT i profilni ugovor iz faze 91.1 i kontrolisanu ponovnu prijavu. LDAP transport, opoziv JWT-a, browser ponašanje cookie-ja i javni PDF ostaju posebne bezbednosne teme.
- Razraditi DDN prava po operaciji i migraciju centralnog autora, TDN matricu prava i odnos OPIS/TEKST.
- Proveriti istorijske grupe bez PI_DD/PI_DDD parnjaka i DATIZV sa vremenom.
- Pravila korišćenja komisijskih korekcija u budućoj štampi/Excel i kombinovanom izveštaju nisu definisana; ne menjati postojeće izveštaje.
- Forms namerno zaobilazi lease i web audit. Optimistička provera štiti od ranije nastalih konflikata, ne od kasnijih Forms izmena.
- TED ima široke privilegije; serverska autorizacija obavezna, dugoročno razmotriti servisni nalog sa minimalnim pravima.
- Dokumenti ne sadrže kompletne izvršene DDL skripte; pre implementacije pribaviti stvarne definicije, ne rekonstruisati potpise na osnovu pretpostavki.
