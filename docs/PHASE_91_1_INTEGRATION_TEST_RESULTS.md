
# Faza 91.1 – zapisnik integracionog testiranja

Rezultati prema evidenciji korisnice od 03.12.2026. Poslovni računar je koristio Go 1.27.3, odobrenu Oracle testnu bazu, stvarni AD, lokalni Go backend na portu 8081 i lokalne React aplikacije (PGI 5102, Šeme 5104). Značajan deo ručnih HTTP i browser provera izveden je kroz Chrome DevTools. [Postupci za ponavljanje](PHASE_91_1_INTEGRATION_TEST_GUIDE.md)

| Korak | Ishod | Nalaz |
| --- | --- | --- |
| C.1–C.2 | PASS | Centralni identitet je TED.TIS_USERS.ID. Vrednosti u testnoj bazi staju u int64. Aktivne šifre dolaze iz TED.TIS_USER_SIFRE, role iz TED.TIS_ROLE_USER i TED.TIS_ROLES. Testni ID 1 ima dve aktivne šifre, role PGI, DDN i BI i više legacy profila. |
| C.3.1–C.3.3.A | PASS, automatizovano | Na privatnom računaru (Go 1.27.4) prošli su TestJWTMaker, TestJWTRejectsInvalidClaims, TestJWTRejectsUnexpectedAlgorithmOrSignature, TestPasetoMaker, TestAuthenticationFlow, TestCentralUserResolution (5/5) i TestBusinessProfileUsesActiveMappings (4/4). Ranija Windows Application Control blokada otklonjena je zvaničnom Go distribucijom. Prethodno su prošli go build ./..., go vet ./... i git diff --check. |
| C.3.3.B | PASS, Oracle integracija | TestGetUser potvrđuje čitanje centralnog korisnika iz stvarne testne baze. Test 0,04 s, paket 0,363 s. |
| C.4 | PASS | Backend je pokrenut na 8081 i registrovao rute. Gin debug, trusted proxies upozorenje i slušanje na svim interfejsima su tehnički dug. |
| C.5 | PASS, pozitivan AD scenario | POST /users/login 200, oba cookie-ja HttpOnly, SameSite=Lax, Path=/, odgovarajući lokalni domen, Secure=false za HTTP. Cache-Control: no-store i lokalni CORS ispravni. Access 15 min, refresh 24 h. Pogrešna AD lozinka nije posebno probana. Pre pokušaja potvrditi politiku zaključavanja. |
| C.6 | PASS | Claimovi id, user_id, username, role, token_type, issued_at, expired_at. Različiti UUID u paru iz prijave, isti centralni ID, ispravne namene, role i rokovi. Backend prihvatio access token. Potpis nije ručno nezavisno verifikovan, pokriven je automatizovano sa algoritmom. |
| C.7 | PASS | Profil iz prijave odgovara GET /users/get_user_by_token i sadrži centralni ID, AD ime, puno ime, role i aktivne šifre. Višeznačni PGI/DDN legacy objekti izostavljeni uz očuvane role. TDN/TDI poslovna autorizacija nije proverena. |
| C.8 | PASS | POST /tokens/renew_access 200, Tokens refreshed, ponovo izdata oba cookie-ja. Posle privremenog uklanjanja BI i COMMIT-a profil i access token sadržali su PGI i DDN. Posle vraćanja BI i ponovnog refresh-a oba su sadržala sve tri role. UUID pre i posle refresh-a nisu nezavisno upoređeni. |
| C.9 | PASS za izvršene scenarije | Posle A → P profil i refresh 401, odbijeni refresh briše oba cookie-ja, nova prijava 401 bez tokena. Posle vraćanja A prijava 200. Postojeći AD nalog bez centralnog reda dobio je 401 bez novih cookie-ja i bez kreiranja reda. Uspešan AD korak u tom pokušaju nije nezavisno potvrđen iz loga. Redosled pokriva automatizovani test. |

Originalni status i rola BI vraćeni su u početno stanje. Višeznačan centralni nalog, nedostupnost Oracle i zaseban NULL status nisu namerno izazivani u zajedničkoj bazi.

## C.10 – tokeni

| Provera | Ishod |
| --- | --- |
| Pristup bez tokena i sa neispravnim tokenom | PASS, 401 u oba slučaja |
| Refresh umesto access i access umesto refresh | Uslovni PASS, 401. Validnost i rok kopiranih tokena nisu potvrđeni neposredno pre oba zahteva. |
| Brisanje cookie-ja nakon neispravnog refresh-a | PASS |
| Pristup posle očekivanog isteka access tokena | Uslovni PASS, 401. Prisustvo access cookie-ja neposredno pre zahteva nije potvrđeno. |
| Refresh posle isteka i ponovno čitanje profila | PASS, 200 i 200 |
| Legacy token | Integraciono neizvršeno, automatizovani testovi prošli. |

Pri ponavljanju koristiti odvojene sesije iz C.10 vodiča i zabeležiti potvrdu roka i prisustva odgovarajućeg cookie-ja. Automatizovani testovi pokrivaju tip, neispravan, istekao i legacy token. Pokušaji iz pogrešnog prozora ili sa pogrešnog origin-a izuzeti su iz rezultata.

## C.11 – regresija i odjava

| Funkcionalnost | Ishod |
| --- | --- |
| Portal, profil, korisnički podaci i avatar | PASS |
| PGI pristup, mesečni i dnevni pregledi, PDF | PASS |
| PGI pogonski pregled | FAIL, REG-01 |
| Filter komisije u postojećem mesečnom pregledu | Neprimenljivo, ekran nema taj filter. |
| DDN pregled, filteri, Excel i BI funkcionalnosti | PASS |
| DDN upis, izmena i brisanje | Neizvršeno, predmet faze autorizacije i autorstva. |
| Šeme i Rad zaštite | PASS za testni nalog |
| Više tabova | PASS uz REG-02. Trka refresh odgovora nije posebno proverena. |
| C.11.7 odjava | PASS, lokalni POST /users/logout 200 i Max-Age=0 za oba cookie-ja, zatim profil i refresh 401. |

BI je rola u DDN-u. Šeme i Rad zaštite nemaju namensku aplikativnu rolu. Postojeći zajednički frontend guard implicitno proverava PGI, pa rezultat naloga sa PGI ne potvrđuje ponašanje naloga bez PGI. Raniji ručni logout na pogrešnoj backend adresi izuzet je iz zvaničnog testa. Logout uklanja cookie-je, a prethodno izdati JWT ostaju bez serverskog opoziva.

## C.12 – status

Faza 91.1 je otvorena za pregled. Pregledati dokaze i dopunske provere, dogovoriti tretman uslovnih i neizvršenih scenarija, pa odlučiti da li oba nalaza zahtevaju ispravku pre zatvaranja ili izdvojenu obradu. [REG-01 i REG-02](PHASE_91_1_REGRESSION_ANALYSIS.md) · [Predlog 91.2.A](PHASE_91_2_AUTHORIZATION_PLAN.md)

### Lokalne ponovne provere u okviru C.12

Sa Go 1.27.4 i TIS_ORACLE_TEST=0 prošli su odabrani izolovani cmd/api i repository/oraclerepo testovi. Windows Application Control je u ovom pokretanju blokirao token.test.exe pre izvršavanja testova. Raniji dostavljeni PASS za token paket ostaje evidentiran. Lokalna Vite HTTP proba reprodukovala je REG-02 bez Go backenda. Oracle i AD nisu korišćeni za ove ponovne provere.

Lokalni pokušaji go build ./... i go vet ./... zaustavljeni su na pristupu Go kešu. Sa izdvojenim build kešom zaustavljeni su prilikom preuzimanja postojeće zerolog zavisnosti zbog zabrane pisanja u Go module cache. Raniji dostavljeni prolazi ostaju evidentirani. Provera git diff --check prošla je u oba repozitorijuma.
