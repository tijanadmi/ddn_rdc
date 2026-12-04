# DDN RDC backend i Pogonski izveštaj

## Postojeća implementacija

Pregled je zasnovan na izvornom kodu Go repozitorijuma. Definicije Oracle objekata, telo PL/SQL paketa i pravila Oracle Forms aplikacije zahtevaju zasebne izvore za poređenje.

### Arhitektura i Oracle veza

| Sloj | Odgovornost i izvor |
| --- | --- |
| Pokretanje | `main.go` učitava konfiguraciju, registruje drajver `github.com/sijms/go-ora/v2`, otvara zajednički `*sql.DB` preko `sql.Open` i proverava vezu pomoću `PingContext` sa rokom od 15 sekundi. Parametri veze dolaze iz `util/config.go`. |
| HTTP | `cmd/api/server.go` kreira Gin server, podešava CORS sa podrškom za cookie-je i registruje javne rute i grupu sa autentifikacijom. Handleri su razdvojeni po domenu unutar `cmd/api/`. |
| Servisna logika | PGI handler validira upit, mapira ga u parametre repository poziva i formira HTTP odgovor. Poziva `server.store` direktno. Grupisanje PDF podataka je u repository sloju, a prikaz u `pdf/`. Izvori su `cmd/api/piMi_handlers.go`, `cmd/api/pi_mm_report_pdf.go`, `repository/oraclerepo/piMMreport.go` i `pdf/PiMMReport.go`. |
| Repository | Interfejs `DatabaseRepo` iz `repository/repository.go` ubrizgava se u server. `OracleDBRepo` iz `repository/oraclerepo/oraclerepo.go` koristi `database/sql` i ručno napisane SQL upite s bind parametrima. `repository/oraclerepo/helper.go` sadrži pomoćne funkcije za skeniranje rezultata. |
| Modeli | `models/models.go` sadrži PGI listovne modele, parametre, korisničke role i šifarnike. `models/report_models.go` sadrži zasebne strukture za PDF. |

### Prijava i ovlašćenja posle implementacije 91.1

- `POST /users/login` prvo proverava AD kredencijale LDAP bind-om sa `ime@domen`, zatim razrešava jednoznačan nalog po `AD_USERNAME` sa postojećim pravilom poređenja. Broj kandidata proverava se pre `STATUS = 'A'`. Nedostupan LDAP ili Oracle daje 503, a odbijena autentifikacija 401. `util/ldap.go` koristi `ldap://` bez eksplicitnog StartTLS-a. Transport je zasebno bezbednosno pitanje.
- Aktivni JWT koristi HS256 i claimove `id` (UUID), `user_id`, `username`, `role`, `token_type`, `issued_at` i `expired_at`. Access i refresh imaju različit UUID i namenu. Middleware prima access token, a refresh endpoint samo refresh token. Stari tokeni bez centralnog ID-a i namene zahtevaju novu prijavu. Konfigurisana trajanja su ista.
- Middleware stavlja `*token.Payload` u `authorization_payload`. Profilni handler koristi taj kontekst i centralni ID. Refresh ponovo čita centralni nalog, aktivnost i aktuelne role bez legacy profila. Login, refresh i logout koriste iste postavke cookie-ja, uključujući HttpOnly i eksplicitni SameSite=Lax. Cookie-ji se brišu pri odjavi i definitivnom odbijanju dostavljenog refresh tokena ili naloga. Kod privremene infrastrukturne greške ostaju u browseru.
- Logout briše browser cookie-je. Ranije izdati tokeni nisu opozvani. Deaktivacija sprečava naredni refresh, dok postojeće rute koje proveravaju samo access token mogu prihvatiti prethodno izdati token do isteka. Zakašnjeli odgovor koji briše cookie-je može prepisati novu prijavu iz drugog taba. Za sledeću fazu razmotriti da refresh vrati 401 bez Set-Cookie, a klijent prekine obnovu i preusmeri na prijavu. Uspešna prijava tada zamenjuje cookie-je, a eksplicitni logout ih briše. Pre promene ugovora proveriti stvarne hostove i više tabova.
- `GetUserByUsername` i `GetUserByID` popunjavaju isti korisnički profil. `GetAuthUserByID` čita samo centralni nalog i role. `GetActiveTISSifre` učitava aktivne šifre iz `TED.TIS_USER_SIFRE`. DDN/TDN/PGI objekti se razrešavaju po normalizovanoj legacy šifri i aplikativnoj roli. Vraćaju se samo pri jednoznačnom rezultatu. Opcioni objekat predstavlja profil za prikaz. Poslovna autorizacija je zasebna faza.
- Loginov `user` i `GET /users/get_user_by_token` zadržavaju postojeća polja i dodaju `user_id` i `tis_sifre`. Nalog bez aktivnih šifara dobija `tis_sifre: []`. Šifre su deo sopstvenog autentifikovanog profila. Go koristi `int64` i provereno konvertovanje preko `database/sql`; stvarnu preciznost i opseg Oracle kolone potvrditi u testnoj bazi.
- `CreateDDNPrekidPr/K` i `UpdateDDNPrekidPr/K` i dalje kopiraju korisničko ime iz JWT-a u `KorUneo`, koji se upisuje u nasleđenu kolonu `DDN_KOR`.
- PGI liste prolaze JWT middleware. U njihovim handlerima i middleware-u nema posebne provere role `PGI`, komisije korisnika ili privilegije pripreme. Mesečni PDF je registrovan na osnovnom routeru, van JWT grupe. Izvori su `cmd/api/server.go`, `cmd/api/middleware.go` i `cmd/api/pi*_handlers.go`, `cmd/api/pi_mm_report_pdf.go`.

### PGI funkcionalnosti, rute i SQL

Sve tabele ispod koriste `GET`. T1 obuhvata ispade i kvarove, T2 isključenja i uključenja, T3 duže kvarove, a T4 problematiku pogona mreže. Registracija je u `cmd/api/server.go`.

| Rute i handler | Parametri i model | Repository i SQL |
| --- | --- | --- |
| `/mesecni`, `/mesecnip` · `listPiMM`, `listPiMMByPage` u `cmd/api/piMi_handlers.go` | `start_date`, `end_date`, `tipd`, `fup`, uz paginaciju za drugu rutu. `ListPiMMParams[ByPage]` → `PiMM`. | `GetPiMMByParams[ByPage]` u `repository/oraclerepo/failure.go`. Čita `PGI.PI_MM_V` po rasponu datuma, tipu i FUP-u. SQL bira događaje označene za komisije `KOM1–KOM8`, uz granu za pojedinačnu komisiju. Oba Go poziva prosleđuju vrednost `0` za izbor bilo koje komisije. Redosled je po `DATIZV, ID1, ID2`. |
| `/mesecnit4`, `/mesecnit4p` · `listPiMMT4`, `listPiMMT4ByPage` u `cmd/api/piMi_handlers.go` | `start_date`, `end_date`, uz paginaciju za drugu rutu. `ListPiMMT4Params[ByPage]` → `PiMMT4`. | `GetPiMMT4ByParams[ByPage]` u `repository/oraclerepo/t4mm.go`. Čita `PI_T4_MM_V` po rasponu datuma sa komisijskim oznakama i opisom T4. |
| `/dnevni`, `/dnevnip` · `listPiDD`, `listPiDDByPage` u `cmd/api/piDD_handlers.go` | `datizv`, `tipd`, `id_s_mrc`, `fup`, uz paginaciju za drugu rutu. `ListPiDDParams[ByPage]` → `PiDD`. | `GetPiDDByParams[ByPage]` u `repository/oraclerepo/piDD.go`. Čita `PGI.PI_DD_V` po datumu, tipu, FUP-u i MRC-u. |
| `/dnevnit4p` · `listPiDDT4` u `cmd/api/piDD_handlers.go` | `datizv`, `id_s_mrc`. `ListPiDDT4Params` → `PiMMT4`. | `GetPiDDT4ByParams` u `repository/oraclerepo/t4DD.go`. Ima granu za čitanje `PI_T4_MM_V` po datumu i granu za čitanje `PI_DD` po datumu, MRC-u i tipu 4. |
| `/pogonski`, `/pogonskip` · `listPiPI`, `listPiPIByPage` u `cmd/api/piPI_handlers.go` | Isti ugovor kao za `/dnevni` i `/dnevnip`. `ListPiDDParams[ByPage]` → `PiDD`. | `GetPiPIByParams[ByPage]` u `repository/oraclerepo/piPI.go`. Čita `PGI.PI_PI_V` po datumu, tipu, FUP-u i MRC-u. |
| `/pogonskit4` · `listPiPIT4` u `cmd/api/piPI_handlers.go` | `datizv`, `id_s_mrc`. `ListPiDDT4Params` → `PiMMT4`. | `GetPiPIT4ByParams` u `repository/oraclerepo/t4PI.go`. Čita `PI_PI` za datum i tip 4, sa zasebnom granom za konkretan MRC. |
| `/reports/pi-mm/pdf` · `getPiMMReportPDF` u `cmd/api/pi_mm_report_pdf.go` | `start_date`, `end_date`, `tipd`, `komisija`. `ListPiMMByParam` → `Report` → PDF. | `GetPiMMReportByParams` u `repository/oraclerepo/piMMreport.go`. Spaja `PI_DDD` i `PI_DD` po datumu, tipu i ID-u događaja, i dopunjava objekat iz `V_S_OB`. Filtrira datum, tip i komisiju (0 znači bilo koja označena komisija). Grupisanje je po tipu, danu i događaju, sa detaljnim redovima. Render je u `pdf/PiMMReport.go`. |

Listovni modeli i parametri su u `models/models.go`. `PiMM` i `PiDD` nose identifikatore i podatke o vremenu, objektu, uzrocima i drugim detaljima događaja. `PiMMT4` je sažeti red sa MRC-om, tekstom, opisom i komisijskim oznakama. PDF hijerarhija je definisana u `models/report_models.go` kao `Report`, `TipdGroup`, `DayGroup`, `EventGroup` i `DetailRow`.

Listovni odgovor sadrži `dogadjaji` i `total`. Paginirane rute zahtevaju `page_id >= 1` i `page_size` između 5 i 100. Handler računa `(page_id - 1) * page_size`, a SQL koristi `COUNT(*) OVER ()` i `OFFSET … FETCH NEXT`. Oracle konvertuje datume iz formata `dd.mm.yyyy`. Izvori su `cmd/api/piMi_handlers.go`, `cmd/api/piDD_handlers.go`, `cmd/api/piPI_handlers.go` i repository fajlovi navedeni u tabeli.

### Oracle funkcije i šifarnici

- `TED.TD_NAZIVI.TD_DAJ_SIF` razrešava nazive tipa događaja, polja, vrste, grupa uzroka i razloga za PDF, kao i naziv MRC-a u T4 upitima. `TED.TD_NAZIVI.TAB_COL_VAL` čita naziv vremenskih uslova, a `PI_TRAJANJE.VREME_DHM` računa trajanje. Izvori su `repository/oraclerepo/piMMreport.go`, `repository/oraclerepo/t4DD.go` i `repository/oraclerepo/t4PI.go`.
- Susedni DDN upiti pozivaju `PGI.PI_TRAJANJE.VREME_DHM` za trajanje prekida, odnosno `PGI.PI_NAZIVI.NAZ_OBJ` za šifru i naziv objekta u podacima smene. Izvori su `repository/oraclerepo/interruptionOfDelivery.go` i `repository/oraclerepo/smena.go`. U pregledanim PGI čitanjima i PDF toku vide se SQL pozivi funkcija. Direktni pozivi PL/SQL procedura za pripremu mesečnog izveštaja nisu pronađeni.
- Postojeći šifarnici u nastavku dele registraciju u `cmd/api/server.go`, handlere u `cmd/api/interruptionOfDeliveryLOV_handlers.go`, SQL u `repository/oraclerepo/interruptionOfDeliveryLOV.go` i modele u `models/models.go`.

| Rute | Oracle izvori |
| --- | --- |
| `/mrc`, `/mrc/:id`, `/mrciu` | `S_MRC`, uključujući poseban izbor MRC-a za unos |
| `/org`, `/org/:id` | `S_ORG` |
| `/tipprek`, `/tipprek/:id` | `S_TIP_PREK` |
| `/vrprek`, `/vrprek/:id`, `/podvrprek` | `S_VR_PREK`, `S_VRSTA_PREKIDA_P_GEN_V` |
| `/uzrokprek`, `/uzrokprek/:id`, `/poduzrokprek`, `/poduzrokprek/:id` | `S_UZROK_PREK`, `S_PODUZROK_PREK`. Lista poduzroka zavisi od `id_uzrok_prek`. |
| `/mernamesta`, `/mernamesta/:id` | `S_MERNA_MESTA` |
| `/obj/:id`, `/objtsrp`, `/objheteve` | `P0_TRAF` za detalj i `V_S_OB` za liste po MRC-u |
| `/poljage`, `/poljage/:id` | `V_S_POLJE_SVA`, `S_NAP`, `S_FUP` |

### Transakcije i greške

- PGI liste i PDF su čitanja preko `QueryContext` sa zatvaranjem rezultata nakon čitanja. Handleri vraćaju 400 za grešku vezivanja zahteva i 500 za grešku repository-ja ili generisanja PDF-a. Zajednički JSON oblik greške je `{"error": "..."}`. Izvori su `cmd/api/server.go`, `cmd/api/piMi_handlers.go`, `cmd/api/piDD_handlers.go`, `cmd/api/piPI_handlers.go`, `cmd/api/pi_mm_report_pdf.go` i `repository/oraclerepo/piMMreport.go`.
- Primer višekoračnog upisa je `InsertDDNInterruptionOfDeliveryP`, koji koristi `BeginTx`, odloženi rollback pri grešci ili panici, `FOR UPDATE` za prethodni nezavršen događaj i eksplicitan `Commit`. Izmene i brisanje prekida koriste ID i verziju reda. Izvori su `repository/oraclerepo/interruptionOfDelivery.go` i `cmd/api/interruptionOfDelivery_handlers.go`.

## Usaglašeni cilj autorizacije

Merodavna je [AUTHORIZATION_SPECIFICATION.md](AUTHORIZATION_SPECIFICATION.md). AD potvrđuje identitet, centralna rola daje aplikativno ovlašćenje prema pravilima operacije, a poslovni profil određuje poslovni pristup, pravo i obuhvat. Backend razrešava jednoznačan aktivni centralni nalog (`TED.TIS_USERS.STATUS = 'A'`) preko `AD_USERNAME`. Trajni identitet je `TED.TIS_USERS.ID` (`ID_USER`). Jedan nalog može imati više aktivnih TIS šifara preko `TED.TIS_USER_SIFRE`. Nasleđeno `TIS_USERS.TIS_SIFRA` i AD ime se ne koriste za poslovno mapiranje. Usklađivanje `USERNAME` sa AD imenom pripada odobrenoj zasebnoj migraciji.

Faza 91.1 uvodi centralni identitet, tipizirane tokene, aktuelne role pri obnovi i profil preko aktivnih mapiranja. Za narednu poslovnu autorizaciju backend pri upisu i osetljivim operacijama ponovo proverava nalog, rolu, aktivna mapiranja, jednoznačan odgovarajući profil i poslovni obuhvat. Korisnik bez TIS šifre može čitati prema postojećim pravilima.

- **PGI mesečna priprema.** Potrebni su rola `PGI`, tačno jedan profil sa `TEH` i `TIP_IZV_M = '1'` i aktivna komisija čija je `S_KOM.SIFRA` od 1 do 8. Komisija i `ID_KOR` potiču iz serverski razrešenog profila. `TIP_AKC` je informativan. `T1–T10` i `ID_S_MRC` se ne koriste kao filteri pripreme. Status `PGI_KOR` se privremeno izostavlja zbog nasleđenih nekonzistentnosti.
- **DDN.** Za operaciju koja zahteva MRC profil razrešiti tačno jedan odgovarajući `MRC` profil preko aktivnih šifara i `DDN_KOR.SIFRA_DD`. Obuhvat određuju `ID_S_MRC` i pravila operacije. `GLE` ne ulazi u MRC izbor, a `TEH` se ne tretira kao MRC. `DDN_KOR.STATUS` i `IZV_KOR` se za sada ne uvode kao kriterijumi. U nasleđeno polje `DDN_KOR` / `KorUneo` upisati serverski razrešenu TIS šifru odgovarajućeg profila radi Forms kompatibilnosti. Klijent ne određuje autora. Centralni autor DDN upisa zahteva zasebno odobrenu migraciju.
- **TDN.** Zajednički model pokriva identitet, role i aktivna mapiranja. Matrica poslovnih prava ostaje predmet zasebne specifikacije.

## Predlog Go integracije PGI pripreme

Zadržati Gin i `DatabaseRepo` / `OracleDBRepo`. Dodati namenske rute u autentifikovanu grupu, modele i repository metode. Za poslovne izvore koristiti analizu Forms blokova, izvora i pravila. Opseg čitanja pripreme ostaje otvoren. Postojeći read-only izveštaji i PDF imaju svoje ugovore.

Pozvati `PGI.PI_MM_LOCK_PR` sa periodom i serverskim `ID_USER`. Oracle vraća token pri `ACQUIRE_LOCK`; `HEARTBEAT`, `CHECK_LOCK` i `RELEASE_LOCK` primaju taj token. Paket nema `COMMIT` ni `ROLLBACK`. Pri čuvanju obavezno izvršiti `CHECK_LOCK` (`FOR UPDATE WAIT 5`), poslovne izmene i upis istorije u istoj `sql.Tx`. Zaključati poslovne redove u doslednom redosledu i pod zaključavanjem proveriti originalne vrednosti relevantnih polja. Forms može pisati mimo aplikativnog lock-a. U istoriji evidentirati stvarne promene sa obaveznim `ID_USER`, poslovnim `ID_KOR` i `ID_S_KOM` i zajedničkim `ID_OPERACIJE`. Greška bilo kog koraka poništava ceo upis.

Predloženi HTTP ugovor je `ORA-20051 → 403`, `ORA-20052/20053/20054 i ORA-30006 → 409`, `ORA-20055 → 400`. Konflikt originalnih vrednosti takođe daje 409. Koristiti 401 za neuspešnu autentifikaciju i odgovarajući 5xx za neočekivane greške, bez SQL detalja u odgovoru. Oracle paket je testiran u testnoj bazi prema evidenciji. Go pozivi, zajednička transakcija i HTTP mapiranje čekaju implementaciju i integracionu proveru.

## Potvrde i tehnički dug posle C.12

Dana 03.12.2026. pozitivan AD login, Oracle čitanje, centralni profil, obnova rola, opoziv pristupa profilu i refresh-u pri pasivnom nalogu i lokalni logout potvrđeni su u testnom okruženju. Go int64 odgovara zatečenim Oracle vrednostima. Promene statusa i role BI vraćene su u početno stanje. JWT access/refresh traju 15 min/24 h u korišćenoj konfiguraciji. Detalji o uslovnim i neizvršenim proverama su u [zapisniku](PHASE_91_1_INTEGRATION_TEST_RESULTS.md).

| Vrsta | Evidencija za naredni pregled |
| --- | --- |
| Funkcionalna nepravilnost | REG-01, postojeći PGI pogonski pregled vraća HTTP 500 za konkretan filter. Uzrok zahteva Oracle/HTTP dijagnostiku. [Analiza](PHASE_91_1_REGRESSION_ANALYSIS.md) |
| Poznato ograničenje | Logout nema serversko opozivanje. Prethodno izdati access token ostaje upotrebljiv do isteka na rutama bez provere aktuelnog statusa. |
| Bezbednost sesije | Analizirati refresh rotation i serversku evidenciju sesija, istovremeni refresh iz više tabova i mogućnost da zakašnjeli neuspešni refresh obriše cookie-je nove prijave. |
| Kompatibilnost | Login JSON i dalje sadrži access token uz HttpOnly cookie-je. Popisati potrošače pre uklanjanja. Pregledati nulte UUID vrednosti i prazna/neprimenljiva refresh polja nasleđenog session odgovora. |
| Transport i izloženost | Analizirati LDAPS/StartTLS, PDF rute van JWT middleware-a, Gin debug režim i trusted proxies, kao i loopback bind za lokalne testove. |
| Buduća poslovna autorizacija | BI je rola u DDN-u i njena prava zahtevaju posebnu odluku. Proveriti sve DDN upise, sačuvati Forms TIS šifru i razrešiti autora na serveru. Legacy profil se bira po operaciji i jednoznačnosti. TDN/TDI ostaju predmet posebne specifikacije. [Predlog 91.2.A](PHASE_91_2_AUTHORIZATION_PLAN.md) |

## 91.2.B – zajednički korisnički kontekst

`Server.authorizeUser` je namenjen operacijama iza postojećeg access JWT middleware-a. Preko `user_id` i `GetAuthUserByID` učitava aktivni centralni nalog i aktuelne role. Pozivalac navodi potrebnu rolu ili koristi proveru samo centralnog naloga. Vraćeni `models.AuthUser` daje centralni ID budućem PGI/DDN resolveru. Provera je ciljano dostupna novim operacijama. Postojeće rute nastavljaju da koriste dosadašnji tok.

Aktuelna centralna rola i poslovna prava imaju zasebne provere. PGI_KOR i DDN_KOR preko aktivnih TIS mapiranja odlučuju o poslovnom pristupu, čitanju, upisima, obuhvatu i posebnim pravima u narednim fazama. Opšti pristup može imati više profila, dok operacija sa zahtevom za jednoznačnost odbija višeznačnost. Dodatni uslov centralne role za opšti PGI/DDN pristup ostaje otvoren. Mesečna priprema i dalje zahteva PGI i detaljna prava prema §6.1.

Centralni kontekst razlikuje 401 (nevažeći kontekst ili nalog), 403 (nedostaje tražena aktuelna rola), 503 (prepoznata nedostupnost veze ili rok zahteva) i 500 (neočekivan rezultat/greška). Budući resolver mapira konflikt poslovnog profila na 409. [Plan 91.2](PHASE_91_2_AUTHORIZATION_PLAN.md)

## 91.2.C – PGI autorizacija mesečne pripreme

Server.authorizePGIMonthlyPreparation koristi authorizeUser sa PGI rolom, pa prosleđuje IDUser u GetPGIMonthlyAuthorization. Repository SQL ponavlja proveru naloga i role i koristi iste uslove izbora kao GET_KOMISIJA. Tip models.PGIMonthlyAuthorization odvaja IDSKom od SifraKom. Nula kandidata daje 403, dva daju 409, a infrastrukturne greške zadržavaju zajedničko mapiranje. Resolver je spreman za buduće namenske operacije. Faza 91.2.C je završena u obuhvatu resolvera. Go SQL je potvrđen prema GET_KOMISIJA i uspešno izvršen pod TED u Oracle testnoj bazi. Svih osam komisija je aktivno, a tri pozitivna parametrizovana integraciona testa su prošla. Neaktivni nalozi, nedostajuća prava i višeznačnost pokriveni su izolovano. [Rezultati, parametri i provera testnog odredišta](PHASE_91_2_AUTHORIZATION_PLAN.md)

Naredni redosled je 91.3 za backend čitanje, zatim 91.6 za osnovni React pregled, pa 91.4 i 91.5 za zaključavanje, čuvanje i istoriju. Autorizacija konkretnih izmena polja pripada fazi čuvanja. DDN autorizacija ostaje odložena.
