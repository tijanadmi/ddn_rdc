
# Faza 91.2.A – predlog zajedničke autorizacije

Merodavna poslovna pravila su u [AUTHORIZATION_SPECIFICATION.md](AUTHORIZATION_SPECIFICATION.md). Arhitektura 91.2.A je usaglašena i 91.2.B je odobrena. 91.2.C je završena u obuhvatu PGI autorizacionog resolvera za mesečnu pripremu.

### Poslovni pristup PGI i DDN aplikacijama

Za pristup PGI i DDN aplikacijama korisnik mora imati odgovarajući poslovni profil povezan sa aktivnom TIS šifrom. PGI_KOR i DDN_KOR su merodavni izvori poslovnih prava za pristup, čitanje, unos, izmenu, brisanje, dozvoljeni obuhvat podataka i posebne operacije. Čitanje i upis imaju zasebne uslove. JWT rola sama ne daje pristup poslovnim podacima. Da li aktuelna centralna rola ostaje dodatni uslov za opšti pristup PGI i DDN predmet je posebnog dogovora. Više profila je dozvoljeno za opšti pristup. Jednoznačnost se proverava za operaciju koja zahteva jednoznačan profil. Za mesečnu pripremu ostaju svi uslovi iz §6.1, uključujući PGI rolu.

Šeme koriste sve aplikacije i njihov pristup ne treba uslovljavati PGI rolom. Rad zaštite za sada koriste korisnici sa PGI rolom. BI je rola u DDN aplikaciji, a detalji njenih prava se posebno usaglašavaju. Postojeći frontend guard-ovi, pristup i poslovni endpointi ostaju u sadašnjem režimu dok se odgovarajuće faze ne odobre.

## Go/Gin tok

Zadržati authMiddleware kao verifikaciju access JWT-a i izvor centralnog user_id. Za osetljive operacije dodati usku serversku proveru koja preko GetAuthUserByID učitava aktivan nalog i aktuelne role. Ponovo proveriti aktivna mapiranja pri razrešavanju profila. JWT username ostaje za prikaz. Claim role i profil iz /me služe klijentu, a operativnu odluku donosi backend iz aktuelnih podataka. Postojeća čitanja zadržavaju svoj ugovor.

U cmd/api zadržati zajednički pristup nalogu i proveru role, a u repository sloju namenske upite za PGI i DDN. Vratiti mali tipizirani kontekst za operaciju (IDUser i relevantni ID poslovnog profila, komisija ili MRC i TIS šifra). Handler prosleđuje razrešene podatke eksplicitno, odvojeno od zahteva. Metode koje menjaju obuhvat i cilj istovremeno proveravaju relevantne redove u istoj sql.Tx ili u predikatu izmene sa verzijom. Go/Gin testovi koriste postojeći obrazac lažnog DatabaseRepo, a upiti i transakcije testni database/sql drajver ili postojeći mock obrazac, pa Oracle ostaje zasebna integraciona provera. TDN kasnije može koristiti zajedničko učitavanje naloga uz sopstveni resolver i odobrenu matricu.

Predloženo mapiranje: 400 za nevalidan zahtev, 401 za nevažeću autentifikaciju ili odsutan/neaktivan centralni nalog, 403 za nedostajuću rolu, neaktivan/nedostajući odgovarajući poslovni profil ili obuhvat, 409 za višeznačan profil, zastarelu verziju ili konflikt zaključavanja. 404 za potvrđeno nepostojeći zapis kada ga ugovor sme razlikovati od nedostupnog. 503 za potvrđenu privremenu nedostupnost, 500 za neočekivanu grešku. Pre primene mapiranja na postojeće rute pregledati klijentske potrošače. SQL detalji ostaju u serverskim logovima.

## PGI mesečna priprema i paritet lock paketa

Upit u §6.1 autorizacione specifikacije je referenca. Resolver zahteva centralni A, aktivno mapiranje, PGI rolu i tačno jedan PGI_KOR spojen preko normalizovane SIFRA_PI, sa TIP_PRIV_PRIP='TEH', TIP_IZV_M='1' i aktivnom komisijom iz PGI.S_KOM čija je šifra 1–8. Vratiti ID_KOR i ID_S_KOM odvojeno od šifre komisije. PGI_KOR.STATUS se izostavlja zbog nekonzistentnog popunjavanja iz administrativne aplikacije. T1–T10 i MRC se ne koriste za ovu autorizaciju. Matrica dozvoljenih polja i dalje sledi §6.2.

Na poslovnom računaru je 04.12.2026. pregledan GET_KOMISIJA. Dostavljeni SELECT potvrđuje uslove iz §6.1. Telo paketa nije dostupno u repozitorijumu. Na odobrenoj testnoj bazi nalog sa pravom čitanja izvora može izvršiti:

```sql
SELECT line, text
FROM all_source
WHERE owner='PGI' AND name='PI_MM_LOCK_PR' AND type='PACKAGE BODY'
ORDER BY line;
```

Ako izvor nije vidljiv, pribaviti odobrenu kopiju od DBA. Uporediti normalizaciju šifre i role, A/NULL semantiku, join i aktivnost komisije, tip šifre, odsustvo legacy statusa i T1–T10/MRC filtera, kriterijum broja kandidata, deduplikaciju, povrat ID_KOR/ID_S_KOM i ORA-20051/20054. Na istim fixture-ima uporediti očekivanu odluku za nula, jedan i više kandidata (uključujući dva profila za istu komisiju), neaktivnu komisiju i ulogu uklonjenu posle prijave. Eventualne razlike u rezultatima prijaviti pri integracionom pregledu. Lock pozivi koriste serverski ID_USER, a CHECK_LOCK, poslovni redovi i audit istu sql.Tx. RELEASE zadržava dozvoljeno oslobađanje po periodu, korisniku i tokenu posle gubitka poslovnih prava prema ugovoru paketa.

## DDN – inventar svih javnih upisa u Go routeru

Rute su u [server.go:157](../cmd/api/server.go#L157) i [server.go:181](../cmd/api/server.go#L181). Sve prolaze access JWT middleware. Pregledani handleri i SQL ne proveravaju aktuelnu rolu, poslovni profil ni ovlašćeni RDC/MRC. Polja zahteva opisuju zapis. Autor kod četiri glavna handlera potiče iz potpisanog payload.Username i ne dolazi iz request body-ja, ali je to AD ime, dok DDN_KOR očekuje poslovnu TIS šifru. BI danas upravlja vidljivošću više DDN kontrola u Reactu. Za DDN redove ispod kandidat je aplikativna rola DDN i jednoznačan MRC profil gde operacija zahteva MRC, uz potvrdu kako se taj uslov kombinuje sa postojećim BI pravima. Merodavna pravila za BI i delete treba odobriti po operaciji.

| Endpoint i handler | Trenutni zapis, autor i obuhvat | Minimalni predlog |
| --- | --- | --- |
| POST /interruptionofdelivery i /createinterruptionofproduction · [CreateDDNPrekidPr](../cmd/api/interruptionOfDelivery_handlers.go#L374) | [InsertDDNInterruptionOfDeliveryP](../repository/oraclerepo/interruptionOfDelivery.go#L399) kreira P, tip 12, ID_S_MRC iz zahteva i DDN_KOR iz JWT username. Zahtevani MRC može biti tuđ. | Razrešiti DDN/MRC za ciljni centar, validirati zavisni objekat i upisati serversku TIS šifru. Ista pravila za oba ulaza. |
| Unutrašnja posledica P kreiranja | Ista transakcija traži stariji otvoreni događaj po objektu, trafou i zahtevanom MRC, zaključava ga i ažurira VREZAV i VERSION bez novog autora. Predikat nema IND. | Proveriti obuhvat i vrstu prethodnog reda pod lock-om. Potvrditi da li poslovno pravilo traži samo P i kako evidentirati autora te posledice. |
| PUT /interruptionofdelivery/:id/:version i registrovani /interruptionofproduction//:id/:version · [UpdateDDNPrekidPr](../cmd/api/interruptionOfDelivery_handlers.go#L536) | [SQL](../repository/oraclerepo/interruptionOfDelivery.go#L545) upisuje P, tip 12, MRC iz zahteva i autora iz JWT username. Uslov ID/version bez starog MRC ili IND, pa je moguća promena tuđeg reda, centra ili vrste. Frontend koristi putanju sa jednom kosom crtom. Proveriti efektivni routing bez upisa pre izmene. | Server proverava postojeći red, očekivanu vrstu, stari i ciljni MRC, i izvodi TIS šifru. Transfer centra samo po odobrenom pravilu. |
| POST /createinterruptionofusers · [CreateDDNPrekidK](../cmd/api/interruptionOfDelivery_handlers.go#L469) | [SQL](../repository/oraclerepo/interruptionOfDelivery.go#L645) kreira K, tip 11, MRC iz zahteva i DDN_KOR iz JWT username. Podaci mernih mesta takođe iz zahteva. | Razrešiti ciljni MRC i serverskog autora, proveriti objekat i dozvoljene odnose iz šifarnika. |
| PUT /interruptionofusers/:id/:version · [UpdateDDNPrekidK](../cmd/api/interruptionOfDelivery_handlers.go#L630) | [SQL](../repository/oraclerepo/interruptionOfDelivery.go#L710) upisuje K, tip 11, MRC iz zahteva i autora iz JWT username. Uslov samo ID/version, uz isti rizik prelaska centra i vrste kao kod P. | Proveriti postojeći red i ciljni kontekst, uključujući vrstu K, stari/ciljni MRC i TIS šifru. |
| PUT /interruptionofdelivery/:id/:version/bi i /interruptionofdelivery/bi/:id/:version · [UpdateDDNPrekidIspBI](../cmd/api/interruptionOfDelivery_handlers.go#L710) | [SQL](../repository/oraclerepo/interruptionOfDelivery.go#L606) menja BI i VERSION po ID/version. Nema app provere BI, skopa centra, vrste ni upisa autora u Go SQL-u. | Potvrditi tačnu BI/DDN kombinaciju, obuhvat i da li BI zahteva MRC profil. Primeniti istu politiku na oba aliasa i odlučiti o autorstvu. |
| DELETE /interruptionofdelivery/:id/:version · [deleteDDNInterruptionOfDelivery](../cmd/api/interruptionOfDelivery_handlers.go#L754) | [SQL](../repository/oraclerepo/interruptionOfDelivery.go#L13) briše po ID/version, bez provere centra, vrste ili upisa autora u Go SQL-u. | Potvrditi uloge, vrste redova, poslovni profil i obuhvat. Proveriti ciljni red u istoj operaciji. Način auditiranja brisanja dogovoriti posebno. |

Izvan ovih ruta pregledani su router i ExecContext pozivi. Nije nađen još jedan izloženi DDN upis u Go. Oracle Forms/triggeri mogu imati sopstvene posledice i audit, koje kod ne potvrđuje. Verzija služi konkurentnosti. Za MRC resolver filtrirati aktivne šifre i odgovarajući MRC TIP_PRIV_PRIP po kontekstu, bez korišćenja GLE kao MRC, automatskog pretvaranja TEH u MRC ili uvođenja DDN_KOR.STATUS/IZV_KOR. RDC/MRC veze potvrditi iz S_MRC i postojećih pravila KOR.ADM.DODELA_PRIV_DD. Legacy DDN_KOR dobija serverski razrešenu TIS šifru samo za odobrene operacije koje već upisuju autora. ID_USER kao trajni audit identitet zahteva posebnu migraciju, uz očuvanje istorije i Forms kompatibilnosti.

## Redosled pregleda i implementacije

| Korak | Cilj, datoteke, zavisnosti i rizik | Testovi, Oracle provere i prihvatanje |
| --- | --- | --- |
| 91.2.A | Usaglašena zajednička arhitektura i prioritet PGI. DDN matrica ide u odloženu fazu. Dokumenti autorizacije i konteksta. REG-01 čeka dijagnostiku, a REG-02 se rešava zasebno. Nalazi ne blokiraju lokalni PGI razvoj. Za 91.2.C potvrđen je Oracle ugovor. Rizik je promena prava iz pogrešnog tumačenja BI ili postupka Forms. | Read-only pribaviti lock body, DDN kolone, grantove, triggere i Forms pravila. Potvrda DDN politika je preduslov odloženih DDN koraka. |
| 91.2.B | Zajednički korisnički kontekst i HTTP greške u cmd/api, models/models.go, repository/repository.go i user.go. Oslanja se na 91.1 GetAuthUserByID. Rizik je široka promena postojećeg čitanja ili prepoznavanja statusa. | Izolovano: nema tokena, deaktiviran nalog, povučena rola uz validan JWT, greška baze, dozvoljena operacija. Integraciono: aktuelna rola/status i izvršivost SELECT pod TED. Prihvatanje uz stabilne postojeće rute i profilni ugovor. |
| 91.2.C | PGI resolver za mesečnu pripremu u namenskim API/repository metodama i modelima. Lock pozivi, poslovni upisi i istorija pripadaju 91.4/91.5. Zavisnost je paritet GET_KOMISIJA i odobren obuhvat pristupa. Rizik je različit izbor komisije između Go resolvera i Oracle paketa. | Izolovano: 0/1/više profila, lažni autor ili komisija, matrična prava i statusi grešaka. Oracle: potvrđeni GET_KOMISIJA, čitanje pod TED i tri pozitivna integraciona slučaja. Negativni poslovni scenariji pokriveni su izolovano. |
| 91.2.D (odloženo) | DDN P/K autorstvo i skop. Izmene u interruptionOfDelivery_handlers.go, interruptionOfDelivery.go, models i repository interfejsu. Zavisnost je potvrda skopa, uloga i postojećih klijenata. Rizici su promena tuđeg centra i sporedni upis pri P kreiranju. | Izolovano: falsifikovan autor, pogrešan stari/ciljni MRC, vrsta i verzija, više profila, rollback kod P. Integraciono: testni MRC/RDC, Forms čitljivost DDN_KOR, oba aliasa i odobreni fixture-i. Prihvatanje kada je autor TIS šifra i svaki ciljni red u odobrenom obuhvatu. |
| 91.2.E (odloženo) | Odvojeno uskladiti BI/delete i UI kontrole sa odobrenim pravilima. Iste Go datoteke i DDN frontend stranice, row komponente i servisi. Rizik je nenamerna izmena BI prava ili gubitak postojećeg potrošača. | Izolovano: oba BI aliasa, role/profile, stari version i odbijanje nedozvoljenog centra. Oracle: trigger/audit i posledice brisanja na odobrenom fixture-u. Integraciono: vidljivost akcija, pristup i odbijanje van obuhvata, Excel i BI regresija. Prihvatanje prema potpisanoj matrici. |

Redosled nastavka je 91.3 (backend čitanje PGI pripreme), zatim 91.6 (osnovna React forma za pregled podataka), pa 91.4 i 91.5 (zaključavanje, čuvanje izmena i istorija). Autorizacija pojedinačnih izmena polja pripada fazi čuvanja. DDN koraci ostaju za posebnu fazu posle mesečnog PGI. Pre produkcionog DDN puštanja treba pregledati kompatibilnost autora i postojeće nedostatke poslovne autorizacije.

## Implementacija i integraciona provera 91.2.C

Repository poziv GetPGIMonthlyAuthorization prima context.Context i IDUser iz authorizeUser(ctx, "PGI"). SQL zadržava potvrđene JOIN/WHERE uslove GET_KOMISIJA, uključujući proveru aktuelnog naloga i PGI role, i dodaje projekciju TIS šifre, šifre i naziva komisije. FETCH FIRST 2 ROWS ONLY služi razlikovanju nula, jednog i višestrukih kandidata. Nula daje 403 (Oracle ekvivalent -20051), jedan vraća tipizirani kontekst, a dva daju 409 (Oracle ekvivalent -20054), čak i za dva profila iste komisije. ID_S_KOM je identifikator komisije, a S_KOM.SIFRA određuje dozvoljenu KOM kolonu. Za buduće izmene SQL identifikator birati iz eksplicitne mape 1–8 → KOM1–KOM8.

Na poslovnom računaru potvrđeno je da Go SQL koristi ista pravila kao GET_KOMISIJA iz PGI.PI_MM_LOCK_PR. Svih osam komisija u PGI.S_KOM je aktivno. Puni upit, uključujući čitanje naziva komisije, uspešno je izvršen pod nalogom TED na testnoj Oracle bazi. Parametrizovani TestGetPGIMonthlyAuthorizationIntegration u repository/oraclerepo/user_test.go prošao je za sva tri reda.

| ID_USER | TIS_SIFRA | ID_KOR | ID_S_KOM | SIFRA_KOM | NAZIV_KOM |
| --- | --- | --- | --- | --- | --- |
| 1 | PIME16 | 311 | 2 | 2 | ZAM |
| 2 | TD0016 | 92 | 3 | 3 | VN |
| 3 | PIME10 | 288 | 2 | 2 | ZAM |

Sa TIS_ORACLE_TEST=0 potvrđen je očekivani SKIP. Kontrolni pokušaj za ID_USER=1 sa namerno pogrešnim očekivanim ID_S_KOM=3 dao je očekivani FAIL (expected 3, actual 2). Time je provereno da test otkriva pogrešnu očekivanu vrednost. Odbijanje neovlašćenog korisnika u Oracle-u ovim pokušajem nije provereno. Neaktivni nalozi, nedostajuća prava i višeznačni profili pokriveni su izolovanim testovima. Za te scenarije nisu menjani Oracle podaci.

Na poslovnom računaru prošli su go test -count=1 ./... (uključujući cmd/api), go build ./..., go vet ./... i git diff --check, uz LF/CRLF upozorenja.

### Ponavljanje Oracle integracionog testa

Koristiti namenski PowerShell i odobrene testne kredencijale. Pre postavljanja TIS_ORACLE_TEST=1 obavezno proveriti efektivni DB_DRIVER i DB_SOURCE koje učitava TestMain, uključujući procesne override vrednosti i app.env. U Oracle klijentu potvrditi host, port i servis prema odobrenom testnom odredištu i uporediti DB_UNIQUE_NAME, CON_NAME, SERVICE_NAME i SESSION_USER sa očekivanim testnim vrednostima. Koristiti proverenu TED testnu sesiju. Ako se odredište ili nalog ne mogu potvrditi, ostaviti test isključen. [Postupak provere odredišta](PHASE_91_1_INTEGRATION_TEST_GUIDE.md)

| Promenljiva | Vrednost za pokretanje |
| --- | --- |
| TIS_ORACLE_TEST | 1 za odobreno testno odredište, 0 za očekivani SKIP |
| TIS_ORACLE_TEST_USERNAME | AD korisničko ime odobrenog testnog naloga. TestMain zahteva nepraznu vrednost i za ovaj test. |
| TIS_ORACLE_TEST_USER_ID | ID_USER iz izabranog reda |
| TIS_ORACLE_TEST_ID_KOR | ID_KOR iz istog reda |
| TIS_ORACLE_TEST_TIS_SIFRA | TIS_SIFRA iz istog reda |
| TIS_ORACLE_TEST_ID_S_KOM | ID_S_KOM iz istog reda |
| TIS_ORACLE_TEST_SIFRA_KOM | SIFRA_KOM iz istog reda |
| TIS_ORACLE_TEST_NAZIV_KOM | NAZIV_KOM iz istog reda |

Iz korena backend repozitorijuma pokrenuti jednom po referentnom redu, sa odgovarajućim vrednostima u okruženju procesa.

```powershell
go test -count=1 -v ./repository/oraclerepo -run '^TestGetPGIMonthlyAuthorizationIntegration$'
```

Za SKIP ponoviti istu komandu sa TIS_ORACLE_TEST=0. Po završetku zatvoriti namensku sesiju.


## Odluke za pregled

- Ko ima P/K create i update, BI i delete prava, da li i kako je BI uslov uz DDN, i koji od tih tokova zahtevaju MRC profil.
- Da li se dozvoljava više centara po operaciji, kako se računa RDC obuhvat, da li je dozvoljen transfer centra, koje vrste smeju na BI/delete i kako tretirati P automatsko zatvaranje prethodnog događaja.
- Kako evidentirati autora kod BI, brisanja i automatskog zatvaranja, kada odobriti centralni ID_USER audit i koji Forms potrošači očekuju postojeće kolone.
- Potvrditi PGI obuhvat čitanja, prikaz drugih komisija/istorije, primenljivost korekcija na T3/T2 i paritet sa stvarnim Oracle paketom. Paket i Oracle DDL zahtevaju zasebno odobrenje.
- Za naknadnu implementaciju Šema proveriti pristup naloga bez PGI. Rad zaštite zadržava usaglašeni zahtev PGI role. TDN/TDI i buduća promena BI pravila su zasebni predmeti.

## Provera 91.2.B na poslovnom računaru

Na odobrenoj Oracle testnoj bazi prvo potvrditi identitet servisa i efektivnog naloga prema vodiču 91.1. Izvršiti potvrđeni TestGetUser za aktivni fixture i read-only porediti TED.TIS_USERS.STATUS i TED.TIS_ROLE_USER/TIS_ROLES sa očekivanim centralnim ID-em i rolama. Ciljanu HTTP proveru konteksta izvršiti kada buduća odobrena poslovna ruta počne da ga poziva. Sa namenskim fixture-ima očekivati uspeh za aktivni nalog sa potrebnom rolom, 403 ako je rola povučena dok je JWT još važeći i 401 ako je centralni nalog pasivan. Na običnim postojećim rutama ponoviti login, profil, refresh i postojeća čitanja radi provere kompatibilnosti. Simulacija nedostupnosti pripada izolovanom testnom procesu. U zajedničkoj testnoj bazi koristiti postojeće fixture ili dogovorene administrativne izmene sa vraćanjem početnog stanja.
