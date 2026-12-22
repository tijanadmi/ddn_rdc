# AUTHORIZATION SPECIFICATION

**Sistem:** TIS – zajednička autentifikacija i autorizacija aplikacija  
**Verzija:** 1.1
**Datum:** 03.12.2026.
**Status:** Usaglašena poslovna pravila; implementacija i integraciona provera u toku

## 1. Namena i obuhvat

Ovaj dokument definiše zajednički model identiteta, autentifikacije, autorizacije i evidentiranja autora za TIS web aplikacije. PGI priprema mesečnog izveštaja predstavlja prvu primenu novog modela. DDN se postepeno usklađuje, a TDN je predmet buduće implementacije. Dokument ne odobrava promenu postojećih poslovnih prava niti automatsku migraciju produkcionih podataka.

Izrazi MUST (obavezno), MUST NOT (zabranjeno) i TODO (otvoreno pitanje) predstavljaju instrukcije za implementaciju.

## 2. Arhitektura

```mermaid
flowchart TD
    AD[Active Directory] --> U[TED.TIS_USERS]
    U --> R[TIS_ROLE_USER / TIS_ROLES]
    U --> S[TIS_USER_SIFRE]
    S --> P[PGI_KOR]
    S --> D[DDN_KOR]
    S --> T[TDN_KOR]
    R --> A[Backend autorizacija operacije]
    P --> A
    D --> A
    T --> A
    A --> DB[Podaci i istorija]
```

Autentifikacija potvrđuje identitet. Aplikativna rola predstavlja centralno dodeljeno pravo. Poslovni profil određuje pristup poslovnim aplikacijama, operacije i obuhvat podataka. Nijedan od ova tri nivoa ne zamenjuje druga dva.

## 3. Centralni identitet

### 3.1 TED.TIS_USERS

| Kolona | Namena |
|---|---|
| ID | Trajni centralni identitet, u poslovnim tabelama ID_USER |
| USERNAME | Postojeće korisničko ime; cilj je usklađivanje sa AD_USERNAME |
| AD_USERNAME | Trenutni ključ za pronalaženje korisnika nakon AD autentifikacije |
| FULL_NAME | Prikaz korisnika |
| STATUS | A – aktivan; P – pasivan |
| TIS_SIFRA | Nasleđeno polje, nije autoritativni izvor mapiranja u novom modelu |
| CREATED_AT, UPDATED_AT | Administrativni podaci |

- Centralni korisnik mora imati STATUS = 'A'. NULL nije aktivan status.
- ID_USER je univerzalni identitet autora. AD ime, TIS šifra i ID poslovnog profila nisu zamena za njega.
- AD identitet mora biti jednoznačno povezan sa centralnim korisnikom. Nedostajuće ili višeznačno mapiranje ne sme dati pristup.
- Postojeće rute čitanja ostaju u sadašnjem režimu do uvođenja odgovarajuće autorizacije. Ciljni pristup poslovnim podacima PGI i DDN zahteva profil preko aktivne TIS šifre prema §4.
- Buduće usklađivanje USERNAME sa AD_USERNAME i uklanjanje redundantnih kolona zahteva zaseban plan migracije, proveru zavisnosti i odobrenje. Ne izvršavati u okviru trenutnog zadatka.

### 3.2 TED.TIS_USER_SIFRE

| Kolona | Namena |
|---|---|
| ID | Primarni ključ |
| ID_USER | FK na TED.TIS_USERS.ID |
| TIS_SIFRA | Poslovna šifra korisnika |
| STATUS | A/P, podrazumevano A |
| CREATED_AT, UPDATED_AT | Administrativni datumi |

Jedan centralni korisnik može imati više TIS šifara. Jedna normalizovana TIS šifra pripada najviše jednom korisniku. Postoje jedinstveni funkcijski indeks UPPER(TRIM(TIS_SIFRA)), indeks ID_USER i mehanizam normalizacije pri upisu. Za autorizaciju koristiti isključivo aktivna mapiranja. Ne pretpostavljati da je AD_USERNAME jednak TIS šifri.

Primer: jedan korisnik može imati odvojene šifre za dnevni i mesečni PGI profil. To ne znači da ima više centralnih identiteta.

## 4. Aplikativne role

TED.TIS_ROLE_USER povezuje ID_USER sa ID_ROLE; TED.TIS_ROLES definiše CODE i NAME role. Za PGI je potvrđen CODE = 'PGI'. Za ostale aplikacije proveriti postojeće kodove u repozitorijumu i bazi.

Zaštićena poslovna operacija mora proveriti aktivnost centralnog korisnika, odgovarajući poslovni profil, obuhvat operacije i potrebne centralne role prema pravilima te operacije. Frontend ne predstavlja bezbednosnu granicu.

### Poslovni pristup PGI i DDN aplikacijama

Za pristup PGI i DDN aplikacijama korisnik mora imati odgovarajući poslovni profil povezan sa aktivnom TIS šifrom. PGI_KOR i DDN_KOR su merodavni izvori poslovnih prava za pristup, čitanje, unos, izmenu, brisanje, dozvoljeni obuhvat podataka i posebne operacije. Čitanje i upis imaju zasebne uslove. JWT rola sama ne daje pristup poslovnim podacima. Da li aktuelna centralna rola ostaje dodatni uslov za opšti pristup PGI i DDN predmet je posebnog dogovora. Više profila je dozvoljeno za opšti pristup. Jednoznačnost se proverava za operaciju koja zahteva jednoznačan profil. Za mesečnu pripremu ostaju svi uslovi iz §6.1, uključujući PGI rolu.

Šeme koriste sve aplikacije i njihov pristup ne treba uslovljavati PGI rolom. Rad zaštite za sada koriste korisnici sa PGI rolom. BI je rola u DDN aplikaciji, a detalji njenih prava se posebno usaglašavaju. Postojeći frontend guard-ovi, pristup i poslovni endpointi ostaju u sadašnjem režimu dok se odgovarajuće faze ne odobre.

## 5. Autentifikacija i backend kontekst

1. Autentifikovati korisnika preko AD postojećim mehanizmom.
2. Pronaći jednoznačan aktivan centralni nalog preko AD_USERNAME.
3. Učitati aplikativne role i aktivna mapiranja TIS šifara.
4. Formirati pouzdan serverski kontekst korisnika.
5. Za svaku zaštićenu operaciju primeniti odgovarajuću poslovnu autorizaciju.

JWT treba da sadrži stabilni centralni ID_USER (predloženi claim user_id), uz postojeće neophodne claim-ove i vreme isteka. Konkretan naziv claim-a i kompatibilnost postojećih tokena proveriti pre izmene. Backend proverava potpis i važenje tokena; refresh ne sme slepo kopirati zastarela prava. Za upis i druge osetljive operacije ponovo proveriti aktuelni status, rolu i poslovna prava u bazi.

Ne prihvatati ID_USER, username, TIS_SIFRA, ID_KOR ili komisiju iz tela zahteva kao dokaz identiteta ili prava. Ako klijent šalje poslovni kontekst radi filtriranja, backend ga mora validirati. Greška baze pri učitavanju prava nije dozvola za pristup. Ne birati prvi profil iz višeznačnog rezultata.

Postojeći getUserOptimized i /me tok treba pregledati i prilagoditi mapiranju preko TIS_USER_SIFRE. Sačuvati kompatibilnost postojećih klijenata gde je potrebna; ne menjati oblik odgovora bez analize potrošača. Ne uvoditi globalno nova ograničenja čitanja bez provere postojećih pravila.

## 6. PGI – priprema mesečnog izveštaja

### 6.1 Uslovi za poslovni profil

Za upis je potreban tačno jedan profil koji ispunjava sledeće uslove:

```sql
SELECT k.id AS id_kor, k.id_s_kom, s.sifra AS sifra_komisije
FROM ted.tis_users u
JOIN ted.tis_user_sifre us ON us.id_user = u.id
JOIN pgi.pgi_kor k ON UPPER(TRIM(k.sifra_pi)) = us.tis_sifra
JOIN pgi.s_kom s ON s.id = k.id_s_kom
WHERE u.id = :id_user
  AND u.status = 'A'
  AND us.status = 'A'
  AND k.tip_priv_prip = 'TEH'
  AND k.tip_izv_m = '1'
  -- AND k.status = 'A' -- namerno odloženo
  AND s.status = 'A'
  AND s.sifra IN ('1','2','3','4','5','6','7','8')
  AND EXISTS (
    SELECT 1 FROM ted.tis_role_user ru
    JOIN ted.tis_roles r ON r.id = ru.id_role
    WHERE ru.id_user = u.id AND r.code = 'PGI'
  );
```

Nula profila: odbiti upis. Više profila: odbiti upis kao konflikt konfiguracije. TIP_AKC je informativan. T1–T10 i ID_S_MRC nisu filteri za mesečnu pripremu. PGI_KOR.STATUS se privremeno ne proverava zbog nekonzistentnih nasleđenih podataka; ovo nije opšte pravilo za nove tabele. Naknadno čišćenje i aktiviranje provere zahteva posebnu odluku.

### 6.2 Dozvoljena polja

| S_KOM.SIFRA | Izbor u PI_DDD | Dodatna prava u PI_DD |
|---|---|---|
| 1 (UP) | KOM1 | Nema |
| 2 (ZAM) | KOM2 | NAPOMENA_ZAM, ID_S_VRPD_ZAM, OPIS |
| 3 (VN/VNO) | KOM3 | NAPOMENA_VNO, ID_S_VRPD_VNO, TRAJ_VNO |
| 4 (DV) | KOM4 | NAPOMENA_DV, ID_S_VRPD_DV, TRAJ_DV |
| 5–8 | Odgovarajući KOM5–KOM8 | Nema |

ZAM ima ekskluzivno pravo izmene PI_DDD.TEKST; za T4 samo ZAM menja TEKST i OPIST4. Prava izbora ostaju vezana za sopstvenu komisiju. Izbor je grupni: DATIZV, ID_S_TIPD, ID1. Vrednosti 1/0/prazno predstavljaju izabrano/razmatrano ali neizabrano/nerazmatrano. Tačno postupanje sa nasleđenim razmakom i NULL proveriti pre implementacije.

Tabela predstavlja usaglašenu matricu komisija, ne automatsku dozvolu za svaku tačku. Primenljivost korektivnih polja na T3 i eventualno T2 još nije potvrđena; ne omogućavati neodobrene izmene. Backend koristi eksplicitnu allowlist-u polja, bez dinamičkih SQL identifikatora iz zahteva. Originalna polja ne prepisivati komisijskim korekcijama. Pravila kombinovanog izveštaja i usklađivanje OPIS/TEKST ostaju otvoreni.

## 7. DDN – poslovna autorizacija i kompatibilnost

Aktivne TIS šifre povezati sa DDN_KOR.SIFRA_DD preko normalizovanog poređenja. Za operacije koje zahtevaju MRC profil odabrati tačno jedan odgovarajući profil TIP_PRIV_PRIP = 'MRC'. Poslovni obuhvat određuje ID_S_MRC i postojeća pravila konkretne operacije. GLE profili nisu kandidati za MRC upis; više GLE profila nije samo po sebi konflikt. TEH se ne sme automatski tretirati kao MRC.

Postojeći KOR.ADM.DODELA_PRIV_DD razlikuje MRC od GLE i određuje TIP_RDC preko S_MRC. DDN_KOR.STATUS i IZV_KOR za sada nisu novi kriterijumi autorizacije zbog nasleđenih podataka i postojećeg ponašanja. Proveriti sve postojeće DDN operacije i ograničenja pre izmene; ovaj dokument ne daje opštu dozvolu MRC korisniku za svaki upis.

Kod Create/UpdateDDNPrekidPr/K i drugih upisa ne koristiti klijentski payload.Username kao autora. Serverski razrešiti TIS šifru odgovarajućeg profila i upisati je u nasleđeno polje autora (DDN_KOR/KorUneo prema stvarnom modelu). Dugoročno dodati centralni ID_USER u odgovarajuće poslovne/audit strukture kroz odobrenu migraciju. Ne menjati istorijske vrednosti niti ukidati kompatibilnost sa Forms aplikacijama.

## 8. TDN i buduće aplikacije

Primena centralnog identiteta, rola i aktivnih mapiranja je zajednička. Poslovna autorizacija je specifična za aplikaciju. Postojeći TDN mehanizam razlikuje TS/RP i ostale profile, uz kontekst trafostanice; detaljna matrica prava nije predmet trenutne implementacije. Ne prenositi PGI ili DDN pravila na TDN bez posebne specifikacije.

## 9. Istorija i autorstvo

PGI.PI_DD_HIST i PGI.PI_DDD_HIST čuvaju istoriju web izmena po polju. ID_USER je obavezan centralni autor; ID_KOR i ID_S_KOM čuvaju poslovni kontekst. PI_DD_HIST identifikuje stavku preko ID_PI_DD; PI_DDD_HIST grupu preko DATIZV, ID_S_TIPD, ID1.

Zajednička polja: ID, ID_USER, ID_KOR, ID_S_KOM, NAZIV_POLJA, STARA_VREDNOST, NOVA_VREDNOST, TIP_AKCIJE, DATIZM, ID_OPERACIJE, IZVOR. Stare i nove vrednosti su CLOB. Jedan batch koristi zajednički ID_OPERACIJE. Upis istorije i poslovna izmena moraju biti u istoj transakciji. Evidentirati stvarne promene, ne neizmenjena polja. Identitet i kontekst određuje backend, ne klijent.

Istorija nema FK prema promenljivim poslovnim zapisima niti centralnom korisniku, radi očuvanja istorijskih podataka. Forms izmene se za sada ne evidentiraju ovim web mehanizmom. Istorija nije potpuni audit svih sistema. Pristup istoriji mora biti autorizovan; tačan obuhvat čitanja definisati u funkcionalnoj specifikaciji.

## 10. PGI zaključavanje i konkurentnost

### 10.1 Aplikativni lock

PGI.PI_MM_LOCK: PERIOD (prvi dan meseca), ID_S_KOM, ID_USER, ID_KOR, LOCK_TOKEN, DAT_LOCK, DAT_HEARTBEAT, DAT_EXPIRE. PK je (PERIOD, ID_S_KOM). Lock važi za mesec i komisiju, nezavisno od tačke izveštaja. Različite komisije mogu paralelno raditi. Ista komisija ne može imati dva aktivna lock-a, čak ni za istog korisnika.

Trajanje je 5 minuta, predviđeni heartbeat na 30 sekundi. Token generiše Oracle i pripada konkretnoj sesiji rada u klijentu. Ne izlagati token drugim korisnicima niti ga zapisivati u logove. Istekli lock može se preuzeti uz novi token.

### 10.2 Paket PGI.PI_MM_LOCK_PR

AUTHID DEFINER. Javni interfejs:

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

ACQUIRE, HEARTBEAT i CHECK ponovo razrešavaju poslovni profil i komisiju. CHECK zaključava odgovarajući red preko FOR UPDATE WAIT 5 i proverava korisnika, profil, token i istek. RELEASE briše samo red koji odgovara periodu, korisniku i tokenu; idempotentan je i omogućava oslobađanje nakon opoziva poslovnih prava. Paket nema COMMIT/ROLLBACK. Pozivalac upravlja transakcijom.

### 10.3 Transakcija čuvanja u Go backendu

1. Validirati zahtev i identitet; razrešiti aktuelna prava.
2. Započeti sql.Tx.
3. Izvršiti CHECK_LOCK preko iste transakcije sa serverskim ID_USER.
4. Zaključati relevantne poslovne redove, u doslednom redosledu; proveriti period, ključeve, dozvoljena polja i originalne vrednosti.
5. Odbiti konflikt; ne prepisivati tuđe komisijske kolone. Validirati poslovna pravila (uključujući obavezni TEKST gde je primenljivo).
6. Izvršiti ciljane UPDATE naredbe i upis istorije sa istim ID_OPERACIJE.
7. COMMIT; na bilo koju grešku ROLLBACK.

CHECK_LOCK, poslovni UPDATE i istorija ne smeju koristiti odvojene konekcije van sql.Tx. Lock je koordinacija web korisnika, ne zamena za optimističku kontrolu. Oracle Forms ne poštuje novi aplikativni lock. Originalne vrednosti relevantnih polja zato su obavezne; proveravati ih pod fizičkim zaključavanjem reda. Ne odbijati izmene samo zbog promene nepovezanog komisijskog polja. Za CLOB koristiti bezbedno poređenje sadržaja, uz definisanu NULL semantiku.

### 10.4 Greške

| Oracle greška | Predloženi HTTP | Značenje |
|---|---|---|
| -20051 | 403 | Nema odgovarajućih prava |
| -20052 | 409 | Aktivno zaključavanje već postoji |
| -20053 | 409 | Nevažeći, istekao ili tuđi lock |
| -20054 | 409 | Višeznačan poslovni profil |
| -20055 | 400 | Neispravni parametri |
| ORA-30006 | 409 | Istek čekanja fizičkog zaključavanja |

Neautentifikovan zahtev: 401. Autentifikovan bez prava: 403. Konflikt originalnih vrednosti: 409. Neočekivane greške: odgovarajući 5xx, bez izlaganja SQL detalja klijentu. HTTP mapiranje je ugovor za buduću implementaciju, još nije integraciono testirano.

## 11. Frontend

Frontend prikazuje dozvoljene akcije na osnovu serverski utvrđenih prava. Bez aktivnog lock-a prikaz pripreme je read-only ako korisnik ima pravo čitanja. Heartbeat održava lock tokom rada; nakon gubitka lock-a onemogućiti čuvanje, sačuvati lokalne neupisane izmene koliko je moguće i ponuditi ponovno učitavanje/preuzimanje. Ne oslanjati se na unload događaj kao garanciju oslobađanja. Ne preuzimati lock automatski preko aktivnog lock-a drugog taba. Prava i lock ponovo proverava backend pri svakom upisu.

## 12. Migracija i ograničenja

- TIS_USER_SIFRE, centralni ID_USER u PGI istoriji i lock tabeli, kao i izmenjeni Oracle paket pripremljeni su u testnom okruženju prema dosadašnjem radu.
- Ne izvršavati destruktivnu migraciju USERNAME/AD_USERNAME/TIS_SIFRA niti istorijskih podataka.
- Ne uvoditi proveru PGI_KOR.STATUS ili DDN_KOR.STATUS bez čišćenja i odobrenja.
- Ne menjati postojeće PDF i read-only PGI funkcije u okviru ove autorizacione izmene bez zasebnog zahteva.
- Ne uvoditi SYS_CONTEXT kao obavezni web identitet; ako postojeći view zavisi od konteksta, posebno analizirati ponašanje connection pool-a.
- Proveriti stvarne grantove servisnog naloga TED i direktne grantove potrebne definer-rights paketu. Ne širiti privilegije bez potrebe.
- Odvojeno evidentirati postojeće bezbednosne teme: LDAP transport, JWT refresh/revocation, cookie konfiguracija, javni PDF endpoint. Ne smatrati ih rešenim ovim dokumentom.

## 13. Testovi i kriterijumi prihvatanja

### 13.1 Oracle paket – izvršeno u testnoj bazi

Prema rezultatima dostavljenim tokom testiranja, uspešno je završeno 12 planiranih provera:

- ACQUIRE_LOCK i automatsko razrešavanje poslovnog profila/komisije.
- Petominutno trajanje i HEARTBEAT.
- Odbijanje ponovnog preuzimanja aktivnog lock-a.
- CHECK_LOCK sa validnim i pogrešnim tokenom.
- RELEASE_LOCK i preuzimanje isteklog lock-a sa novim tokenom.
- Dva korisnika iste komisije: drugi odbijen, zatim uspešan nakon release.
- Dve različite komisije: nezavisni lock-ovi za isti period.
- Dve nezavisne Oracle sesije: ORA-30006 tokom otvorene transakcije; uspešan CHECK i RELEASE nakon COMMIT prve sesije.

Ovo potvrđuje planirane scenarije paketa, ne kompletan web sistem.

### 13.2 Obavezni budući integracioni testovi

- Aktivan/pasivan centralni korisnik, nedostajuća rola, neaktivno mapiranje, neaktivna komisija, nula i više odgovarajućih profila.
- Jedan AD nalog sa dnevnim i mesečnim TIS profilom; pravilno razrešavanje za svaku operaciju.
- Falsifikovani ID_USER, username, komisija, ID_KOR i nedozvoljeno polje u zahtevu ne daju dodatna prava.
- Opoziv prava nakon prijave i ponašanje refresh tokena.
- Go transakcija: CHECK_LOCK i poslovni UPDATE koriste isti sql.Tx; greška istorije poništava poslovni UPDATE i obrnuto.
- Konflikt sa Forms izmenom; nezavisne izmene različitih komisijskih polja bez gubitka podataka.
- Istek lock-a, gubitak mreže, više tabova, heartbeat i pravilna obrada 409.
- DDN serversko određivanje autora i provera poslovnog obuhvata, bez regresije Forms kompatibilnosti.
- Regresija postojećih PGI izveštaja, DDN i autentifikacije.

## 14. Instrukcije za Codex

Pre implementacije pročitati ovaj dokument i postojeće BACKEND_CONTEXT.md, FRONTEND_CONTEXT.md, MONTHLY_REPORT_ANALYSIS.md, MONTHLY_REPORT_SPECIFICATION.md i MONTHLY_REPORT_PROGRESS.md. Proveriti stvarno stanje koda, SQL objekata i grantova; prijaviti neslaganja umesto nagađanja. Zajedničku autorizaciju držati odvojeno od aplikativnih pravila. Koristiti postojeću Go/Gin/repository i React arhitekturu. Ne menjati poslovna pravila, ne dodavati neodobrene privilegije i ne izvršavati produkcione DDL/DML naredbe. Predložiti faze i testove pre širokih izmena.

## 15. Otvorena pitanja

- Tačna migracija JWT claim-ova, /me ugovora i postojećih tokena.
- Detaljna DDN autorizacija po operaciji i migracija centralnog autora.
- TDN matrica poslovnih prava.
- Primenljivost komisijskih korekcija na T3/T2, NULL/razmak, OPIS/TEKST i kombinovani izveštaj.
- Pravila čitanja istorije i prikaza drugih komisija.
- Čišćenje statusa nasleđenih profila i produkciona migracija.
- Integracioni testovi web sistema i runtime provera prenosa novih fizičkih identifikatora PI_PI → PI_DD.

Otvorena pitanja nisu dozvola za samostalno definisanje poslovnih pravila.

## 91.7.E.3.3.0 – Provera ishoda odjave

Implementiran je javni `GET /users/logout-status` sa postojećim CORS pravilima i `Cache-Control: no-store`. Handler čita samo imena iz svih Cookie zaglavlja, bez autentifikacionog middleware-a, pristupa bazi, provere prava, izdavanja ili obnove tokena i bez Set-Cookie.

| HTTP 200 | Značenje u primljenom zahtevu |
|---|---|
| `{"status":"signed_out"}` | Nema ni access_token ni refresh_token |
| `{"status":"session_present"}` | Prisutan je bar jedan od njih, čak i sa praznom, neispravnom ili isteklom vrednošću |

Oba HttpOnly kolačića koriste Domain iz FRONTEND_DOMAIN (prazno znači samo host), Path=/, SameSite=Lax i Secure iz SECURE_COOKIE. Pozvati isti API kao za login i logout sa credentials=include. Proveriti da domen odgovara API hostu, da je veza HTTPS kada je Secure uključen i da je poziv same-site. CORS dozvola sama ne omogućava slanje Lax kolačića u cross-site fetch zahtevu. [Praktična provera od 15.12.2026.](MONTHLY_REPORT_PROGRESS.md) obuhvatila je lokalno HTTP razvojno okruženje. Pre produkcije potvrditi Domain, Path, Secure i SameSite za oba kolačića i njihovo slanje na /users/logout-status kroz stvarnu HTTPS konfiguraciju.

Odsustvo važi samo za taj zahtev. Endpoint ne opoziva izdate JWT tokene i ne poništava sve sesije. Drugi tab može pokrenuti obnovu pre odjave i primiti Set-Cookie posle provere. Time ponovo uspostavlja sesiju čak i posle signed_out. Pre produkcije proveriti rizik paralelne obnove iz drugog TIS taba na stvarnoj instalaciji. U ovoj fazi nema koordinacije tabova. Za smanjenje rizika zatvoriti ostale TIS tabove pre odjave. Ponovna provera može otkriti već završenu obnovu, ali ne isključuje kasniju.

### E.3.3.A – kontrolisana odjava, prihvaćena 22.12.2026.

U istoj PGI instanci posle provere autentifikacije zaustaviti nove automatske obnove, uključujući one iz zakasnelih odgovora. Sačekati započete obnove pre jednog POST /users/logout. Nepoznat ishod proveriti direktnim GET zahtevom bez automatske obnove i bez ponavljanja POST-a. Greška ili neočekivan odgovor ostavljaju ishod nepotvrđenim. Globalni login, refresh i logout ostaju nepromenjeni.

Praktična potvrda obuhvata odustajanje od odjave i nastavak uz vidljivi redosled SAVE 200 → RELEASE 204 → LOGOUT 200. Ograničenja kasnih odgovora, transportnog ponavljanja i produkcijske konfiguracije ostaju otvorena. [Evidencija verifikacije](MONTHLY_REPORT_PROGRESS.md)

### E.3.3.B — vezivanje poslovnog PGI zahteva za identitet

Inicijalni autentifikovani i autorizovani GET komisija vraća `identityBindingVersion: 1` bez zaglavlja očekivanog identiteta. Svih sedam poslovnih operacija mesečne pripreme zahteva `X-PGI-Preparation-Identity: ID_USER:ID_KOR:ID_S_KOM`. Vrednosti su kanonski pozitivni decimalni brojevi do 9007199254740991. Neispravno ili odsutno zaglavlje daje `400 invalid_request`, a neusaglašen identitet `409 preparation_identity_mismatch`. Klijentski tuple je uslov konkretnog zahteva. Verifikovan JWT, postojeća autorizacija i serverski utvrđen profil određuju prava.

GET podataka, LOV i status lock-a porede tuple sa autorizovanim profilom. ACQUIRE i HEARTBEAT ponovo proveravaju profil unutar transakcije pre PL/SQL poziva. SAVE poredi tuple sa istim transakcionim profilom koji određuje CHECK_LOCK, dozvoljena polja i autora istorije. RELEASE sintaksno proverava ceo tuple, a centralni ID poredi sa aktivnim autentifikovanim korisnikom. Paket i dalje određuje vlasništvo nad periodom i tokenom, uz oslobađanje posle gubitka PGI prava i postojeću idempotentnost.

CORS dopušta novo zaglavlje uz postojeće dozvoljene origin vrednosti. Stari frontend nema obavezno zaglavlje, a novi traži podršku verzije ugovora. Koordinisano uvesti sve backend instance pre novog frontenda dok je poslovni saobraćaj pripreme pauziran. Pri povratku na staru implementaciju obustaviti tu funkcionalnost, jer stari par verzija vraća rizik A → B → A.
