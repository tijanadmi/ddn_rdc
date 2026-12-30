# Mesečni pogonski izveštaj po komisijama — plan PI_MM_V

Datum prvobitnog plana: 28.12.2026. Ažurirano: 30.12.2026. **Status: implementacija i završna regresija poslovno prihvaćene na razvojnim granama; lokalni fast-forward merge odobren; main push, produkcijska migracija i ručno objavljivanje čekaju zasebno odobrenje.** Izvor je dostavljeni PI_MM_V_TEST_PREDLOG_2026-12-28.sql, izrađen prema autentičnoj TEST definiciji. Odeljci 1–8 čuvaju prvobitni plan i istorijski postupak provera, odeljak 9 beleži prvo stanje Go implementacije, a odeljci 10–12 predstavljaju važeće stanje i naredne korake.

## 1. Pregled predloga

Eksplicitna lista kolona view-a ima 127 elemenata. Prvih 117 završava sa POLJE_TRAFO, FUP; novih deset je na pozicijama 118–127:

| Pozicija | Kolona | Izvor / namena |
|---|---|---|
| 118 | ID_PI_DD | PI_DD.ID_PI_DD, stabilni fizički identitet stavke |
| 119 | TRAJ_RAW | PI_DD.TRAJ, sirovo originalno trajanje |
| 120 | ID_S_VRPD_ZAM | Sirovi identifikator korekcije ZAM |
| 121 | NAZVRPD_ZAM | Naziv korekcije ZAM iz TED.TD_NAZIVI |
| 122 | ID_S_VRPD_DV | Sirovi identifikator korekcije DV |
| 123 | NAZVRPD_DV | Naziv korekcije DV iz TED.TD_NAZIVI |
| 124 | ID_S_VRPD_VNO | Sirovi identifikator korekcije VN |
| 125 | NAZVRPD_VNO | Naziv korekcije VN iz TED.TD_NAZIVI |
| 126 | TRAJ_DV | Sirovo korigovano trajanje DV |
| 127 | TRAJ_VNO | Sirovo korigovano trajanje VN |

Statičko brojanje projekcija (zarez na najvišem nivou SQL izraza) daje 127 deklarisanih i 127 spoljašnjih SELECT izraza, 126 unutrašnjih, jer se FUP računa spolja. Sve nove kolone su prisutne u unutrašnjem i spoljašnjem SELECT-u u odgovarajućem redosledu. SELECT ALL zadržava postojeće redove; nije SELECT *. Nema dodatnog JOIN-a za novih deset kolona. DDL koristi CREATE OR REPLACE VIEW, BEQUEATH DEFINER, bez FORCE, DROP ili GRANT. Zadržan je puni spoj PI_DDD i PI_DD (DATIZV, ID_S_TIPD, ID1), filter ID1 IS NOT NULL i isključenje T4. Posebno proveriti FUP: TRAFO_ID IS NOT NULL klasifikuje kao TR pre provere drugih FUNKC kategorija; uporediti sa originalnom instaliranom definicijom i potvrditi uticaj na filtre. Pošto je dostavljen predlog, a ne zaseban neizmenjeni izvoz originalnog view-a, tvrdnju da je prvih 117 izraza identično originalu treba proveriti diff-om stvarnih DDL definicija.

Nazivi korekcija se računaju samo kad odgovarajući ID nije NULL. Poziv koristi S_VRPD.ID bez ID_S_TIPD uslova, kao i postojeći NAZVRPD. Proveriti jedinstvenost ID globalno i po tački, stvarnu semantiku TED.TD_NAZIVI i ponašanje za neaktivne/nedostupne šifre. Ne uvoditi STATUS filter koji bi sakrio istorijske vrednosti. Ako naziv nije dostupan, sirovi ID ostaje vidljiv; prisutan ID korekcije određuje efektivnu vrstu, čak i kad naziv nedostaje. Duplikati u postojećim outer JOIN izvorima mogu umnožiti fizičke stavke; novi ID omogućava detekciju. Potvrditi broj redova i COUNT(DISTINCT ID_PI_DD) pre i posle DDL-a, po mesecu i tački, bez proizvoljnog DISTINCT ili izbora jedne stavke.

## 2. Kompatibilnost Go projekcija

| Upit | Izvor | Projekcija / ScanSafe |
|---|---|---|
| GetPiMMByParams | PGI.PI_MM_V | 90 / 90 |
| GetPiMMByParamsByPage | PGI.PI_MM_V | 90 / 90 |
| GetPiMMT4ByParams | PI_T4_MM_V | 16 / 16 |
| GetPiMMT4ByParamsByPage | PI_T4_MM_V | 16 / 16 |
| GetPiMMReportByParams | direktni PI_DDD + PI_DD + V_S_OB | 19 / 19 |

Brojevi potvrđeni statičkom analizom. U failure.go oba mesečna SELECT-a navode kolone eksplicitno, poslednje su FUP i COUNT(*) OVER() AS TOTAL_COUNT; odgovarajući ScanSafe završava Fup i count. Dodavanje kolona u view samo po sebi ne pomera Scan argumente, jer se nove kolone još ne projektuju. PDF i T4 sada ne čitaju PI_MM_V. Dnevni T4 koristi PI_T4_MM_V (t4DD.go), takođe izvan uticaja predloga. Pretraga verzionisanih Go izvora pokazuje samo dva PI_MM_V poziva. SELECT * FROM PGI.PI_MM_V WHERE 1=0 postoji u readonly-test-ted.sql i readonly-prod-ted.sql kao namerna metadata/provera SELECT prava, bez aplikativnog Scan-a. Spoljni Oracle/Forms klijenti, BI i drugi potrošači zahtevaju proveru zavisnosti i sopstvenih eksplicitnih projekcija; samo dodavanje na kraj ne garantuje da SELECT * klijenti sa fiksnim brojem kolona neće biti pogođeni.

Pri implementaciji proširiti oba SELECT-a identičnim redosledom, eksplicitno dodati deset izraza neposredno pre TOTAL_COUNT i dodati istih deset odredišta pre count u oba ScanSafe poziva (100/100). Ako se doda puni grupni datumski ključ izveden iz postojeće DATIZV, projektovati ga i skenirati kao dodatnu 101. kolonu, uz jasan DTO naziv. U postojeći models.PiMM uvesti nova nullable polja za korekcije, nazive i TRAJ_RAW, fizički ID kao decimalni string (eksplicitni TO_CHAR(...,'TM9') bez int64/float64 konverzije). ScanSafe za *string spaja NULL i prazan string; za nove nullable vrednosti koristiti sql.NullString ili *string polje sa odgovarajućim Scan odredištem, sa JSON null kada vrednost nedostaje. Stari JSON ključevi (trajnje, vrpd, naziv_vrpd, id) ostaju kompatibilni. ROWNUM je postojeći redni identitet prikaza, a ne fizički ID. Dodati testove koji vraćaju neprazan red sa međusobno različitim sentinel vrednostima, NULL, velikim decimalnim ID i count, jer postojeći commission SQL test sa praznim redovima proverava bind/query, ali ne i poziciono mapiranje. Proveriti rows.Err() posle iteracije.

## 3. Prikaz i efektivne vrednosti

Odvojiti izvorne, sirove komisijske i efektivne podatke, uz isti ugovor za oba mesečna SELECT-a, PDF i agregate. Usvojena matrica:

| Izbor | Efektivna vrsta | Prikaz trajanja |
|---|---|---|
| 0, UP, TSU, TK, ..., AUT | Izvorni VRPD i NAZVRPD | Postojeći izvorni prikaz |
| ZAM (2) | ZAM ID/naziv ako je ID korekcije prisutan, inače izvorni | Postojeći izvorni prikaz |
| VN (3) | VNO ID/naziv ako je ID korekcije prisutan, inače izvorni | Originalni TRAJ_RAW i odvojeni TRAJ_VNO kada je prisutan |
| DV (4) | DV ID/naziv ako je ID korekcije prisutan, inače izvorni | Originalni TRAJ_RAW i odvojeni TRAJ_DV kada je prisutan |
| T4 | Poseban grupni prikaz i komisijski izbor | Nema novih trajanja ili stavki |

Za zbirni obračun VN/DV koristiti sirovu TRAJ_VNO/TRAJ_DV ako nije NULL, inače TRAJ_RAW. Za sve ostale komisije i izbor 0 koristiti TRAJ_RAW. 00:00 je stvarna nulta vrednost, NULL označava odsustvo vrednosti. TRAJ_RAW je doslovni PI_DD.TRAJ. Stari TRAJ sadrži uslovni CHR(10) za završene događaje, a TRAJ_EXCEL poziva PI_TRAJANJE.VREME_DHM. Zadržati postojeće značenje prikaza TRAJ_EXCEL uz odobrenu korekciju PDF formatiranja, dok se za VN/DV prikazuje raw original i zasebna komisijska vrednost kada postoji. Ove vrednosti sačuvati odvojeno u modelu.

Kada je komisija 0, postojeći filter je unija događaja koje je izabrala bar jedna komisija, bez umnožavanja po broju komisija. Za 1–8 filtrirati KOMn='1'. Izbor komisije je filter čitanja, nezavisan od poslovnog profila pripreme i aktivnog lock-a. Postojeći STAV u listama predstavlja uniju; ako se javno prikazuje u komisijskom režimu, usaglasiti da li ostaje zbirna oznaka ili treba predstavljati izabranu komisiju. Ne menjati PGI autorizaciju i PDF identity binding; main bezbednosni ugovor je već uključen u feature grane. Priprema, istorija, SAVE, lock, dnevni i pogonski izveštaji izvan su ove izmene.

## 4. PDF i zajednički izvor

Trenutni PDF upit radi direktan spoj PI_DDD/PI_DD, razrešava vrste kroz TD_NAZIVI i koristi PI_TRAJANJE.VREME_DHM. Feature grana dinamički bira korekciju vrste za ZAM/VN/DV (NVL), za VN/DV bira PI_DD.TRAJ i zasebnu TRAJ korekciju. Model DetailRow ima Traj, TrajCorrection, TrajCommission, VrstaDogadjaja. Renderer već crta drugi red sa komisijskom vrednošću; 00:00 ostaje vidljivo. PDF grupiše po tipu, formatiranom danu i numeričkom ID1, što može spojiti dva događaja sa istim ID1 i različitim vremenom DATIZV istog dana. Usvojeno: grupisati po punom DATIZV do sekunde, ID_S_TIPD i ID1 (decimalni string), prikazati TEKST jednom po grupi. ID_PI_DD kao stabilan identitet fizičke stavke i završni kriterijum determinističkog sortiranja/paginacije. PDF redni broj raste za svaku fizičku stavku T1–T3, uključujući nastavak preko stranice; T4 broji grupne zapise.

Predlog: jedna Go funkcija za izbor efektivnog tipa i trajanja iz sirovih polja, koju koriste oba list upita i PDF projection. Prvo zadržati direktni PDF izvor i postojeća značenja teksta i punih naziva uzroka, dodati iste raw/ID/naziv vrednosti u njegovu eksplicitnu projekciju i primeniti zajednički resolver. Razmotriti prebacivanje T1–T3 PDF-a na PI_MM_V tek nakon poređenja kardinalnosti, punog datuma i izabranih kolona: view GRUZR1/UZROK1 koristi SKR, PDF koristi NAZIV; ekran koristi TEKST_EXCEL, PDF puni TEKST. Direktna zamena izvora može promeniti sadržaj i broj redova zbog dodatnih outer JOIN-ova. PI_MM_V ne sadrži T4; zadržati poseban postojeći izvor i renderer T4, proveriti broj grupa prema PI_T4_MM_V. Bez proizvoljnih spajanja po ID2 ili VREPOC. Ako se ipak koristi fizičko povezivanje, prethodno potvrditi jedinstvenost ID_PI_DD i punu pripadnost grupi.

PDF formatTrajanje trenutno za trodelni ulaz T1/T2 vraća drugi i treći deo, a za T3 prvi i treći. Odobrena ciljana korekcija za sve komisije uključujući 0: T2 D:HH:MM pretvoriti u ukupne sate i minute (1:02:00 → 26:00), T3 uzeti dane i sate (1:02:00 → 1:02), postojeće dvodelne raw/originalne i komisijske vrednosti sačuvati doslovno. T1 zadržava HH:MM i postojeću semantiku trodelnog prikaza. Validirati granice i overflow; ne uvoditi tiho preračunavanje nevalidnog ulaza. Testirati i 00:00, višednevni T2, T3, dvodelne vrednosti i različite komisije. Očuvati prelom, geometriju, redni broj, drugi nivo trajanja i tekst događaja. Napomene komisija izostaviti. PI_TRAJANJE ne menjati.

## 5. Frontend i obračun

DashboardOperation, MMItem, useT1ForMonth–useT4ForMonth, useListMonthT* i apiMM.js već prenose komisiju u query parametre/ključeve, detalje i PDF. MonthT1Row/MonthT2Row/MonthT3Row trenutno prikazuju trajnje i naziv_vrpd; tabele koriste pk.id (ROWNUM) kao React key. Predlog: proširiti DTO novim poljima i serverom izvedenim efektivnim tipom/nazivom/trajanjem; preurediti odgovarajuće ćelije da prikažu originalni i komisijski red za VN/DV, bez dodatnih napomena. Za stabilan key koristiti ID_PI_DD, uz potvrdu jedinstvenosti. T4 ostaje isti. Očuvati stil, filtre opreme (FUP), query keširanje i navigaciju.

DashboardLayout koristi COUNT(*) OVER() kao broj redova i prosleđuje broj u Stats/MMActivity. IspadiPoDanimaChart broji redove po DATIZV, a IspadiPoVrstiDogChart danas preskače šifre izvan fiksne liste. Usvojeno: T1–T3 broje fizičke stavke, T4 grupne zapise; grafikoni koriste efektivnu vrstu za odabranu komisiju i obuhvataju sve prisutne šifre. Uz dostupni naziv koristiti determinističku boju; nedostupni naziv prikazati uz sirovi efektivni ID. NULL tip voditi u eksplicitnoj kategoriji bez upisane vrste, da zbir kategorija bude jednak broju filtriranih stavki. Ne grupisati dve različite šifre samo zato što imaju isti naziv.

Usvojeni zbir: računati sve filtrirane fizičke stavke celog perioda, uključujući one izvan trenutne stranice. T1/T2 HH:MM računati u celobrojnim minutima; T3 DD:HH u celobrojnim satima. T2 dozvoljava više od 24h, sati T3 su 00–23. Za VN/DV birati odgovarajuću komisijsku korekciju ako je prisutna, inače TRAJ_RAW; ostali i 0 koriste TRAJ_RAW. Ne sabirati različite jedinice. Uz zbir voditi ukupan broj stavki, broj ispravnih, NULL i nevalidnih vrednosti; poznati međuzbir prikazati kao nepotpun ako ima makar jednu NULL ili nevalidnu vrednost. 00:00 je ispravna nula. Originalne i komisijske vrednosti ostaju odvojene. Dodatna pravila za istorijske formate ne pretpostavljati; testirati zatečene sirove vrednosti bez izmene podataka.

## 6. Redosled realizacije i verifikacije

1. Pribaviti originalni TEST DDL/metadata PI_MM_V pre zamene i uporediti 117 postojećih kolona, izraze, tipove i FUP. Pribaviti PI_T4_MM_V i stvarno ponašanje PI_TRAJANJE; potvrditi prava TED, sinonim/owner, zavisne objekte, jedinstvenost šifarnika. Koristiti postojeće readonly-test/prod-pgi/ted.sql i inventory.sql. Predlog sačuvati kao odvojeni odobreni SQL artefakt tek uz dozvolu (ne dodavati u automatske migracije sada).
2. Posebno odobrenje za primenu DDL-a samo na EMSDB19CTEST pod PGI. Sačuvati originalni DDL kao rollback, potvrditi status VALID, SQL greške, 127 kolona, tipove i SELECT pod TED. Oracle DDL implicitno commit-uje; rollback preko vraćanja originalne definicije, ne transakcioni ROLLBACK. Porediti kontrolne podatke i broj stavki pre i posle, npr. mart 2020, veliki istorijski meseci, FUP, NULL i 00:00, pune DATIZV ključeve, T3 nezavršene događaje. Ne menjati podatke.
3. Repository/DTO: proširiti oba list upita i ScanSafe, model, zajedničku funkciju efektivnih vrednosti, stabilan ID/sort. Iskoristiti postojeći TestMonthlyReportCommissionSelection i dodati neprazne Scan redove za 0–8, različite komisijske vrednosti, velik ID, NULL, nepoznatu šifru i greške. Zadržati postojeće HTTP ugovore, PGI autorizaciju, optional PDF identity binding i no-store. T4 i priprema bez funkcionalnih izmena.
4. PDF: uskladiti direktni upit i zajednički resolver, original/korekciju, tačno grupisanje i T4 odvojeno. Testovi PDF modela, svih komisija, T1/T2/T3, 00:00, fallback, brojevi, dugi tekst i prelom. Porediti stvarni prikaz sa Forms/PDF referencom. Ne uvoditi neodobrene promene PI_TRAJANJE.
5. Frontend: ćelije i grafici prema odobrenom ugovoru, serverom usaglašene vrednosti, agregati po usvojenim jedinicama i fizičkim stavkama. Node/browser testovi promene komisije usred perioda, lokalnog filtra, paginacije, query cache-a, grafika, PDF headera i očuvanja pripreme. Testovi za novu kategoriju šifre, 0, NULL i više stavki.
6. Integrisana read-only verifikacija na poslovnom računaru, sa istim periodom/tačkom/komisijom uporediti Oracle, ekran, detalje, agregate, PDF. Zadržati fixture bez DML-a. Go test/build/vet, Node, browser/interceptor, 5 buildova i diff check; WAC-blokirane pakete cmd/api, pdf, util ponoviti uz isključen Oracle opt-in. Proveriti direktan PGI PDF URL, identitetsko vezivanje aplikacije, uloge, PDF Šema i proxy (ranije otvorene provere). Ne spajati u main dok kompletna funkcionalnost i migracija nisu potvrđene.

## 7. Produkcijske odluke

- PI_TRAJANJE ostaje nepromenjen; ne pripremati DDL za paket. Proveriti njegovu stvarnu izlaznu semantiku i upotrebiti postojeću funkciju u skladu sa odobrenim pravilima.
- SLANJE_POGIZV se ručno migrira na produkciju. Potrebna je posebna kontrolisana procedura sa originalnim TEST/PROD definicijama, rezervnom kopijom, verifikacijom zavisnosti i statusa, testiranjem prenosa i rollback planom. Ne uključivati ga u automatski PI_MM_V rollout. Ne generisati backfill PI_DD.ID_PI_PI bez potvrđenog poslovnog ključa i zasebnog odobrenja.
- Produkcijski DDL ostaje blokiran do potvrde identiteta, prava, zavisnosti i odobrenja. Očuvati postojeće grantove i sinonime; pre i posle proveriti status zavisnih objekata. Aplikacija koja eksplicitno traži nove kolone može raditi tek nakon validnog proširenog view-a; koordinisati izdanja i rollback.

Preostalo za potvrdu pre implementacije: značenje STAV u komisijskom prikazu, eventualna razlika vidljivosti T3 između gotovog mesečnog izveštaja i pripreme (ne kopirati T3 WHERE iz pripreme bez potvrde), da li je FUP TRAFO_ID pravilo već u stvarnom originalu, stvarni tipovi/semantika raw/EXCEL i šifarnika. Odluke o brojanju, efektivnim vrednostima, zbiru i PDF formatiranju su usvojene. DDL kompajliranje, metadata i stvarni Oracle podaci nisu provereni u ovoj iteraciji.

## 8. Read-only TEST preflight/postcheck — postupak za TOAD

Odobreni predlog je dostavljeni `PI_MM_V_TEST_PREDLOG_2026-12-28.sql`, SHA-256 `B4BA5101FCBC162D2722407C993EF89D6A613BC97ADD5E8CBA8C8036AB387AD0`. Ovaj dokument priprema samo provere. DDL fajl nije kopiran u automatske migracije i ne izvršava se u ovoj iteraciji.

| SQL | Namena |
|---|---|
| [preflight.sql](oracle/monthly-report-commission-test/preflight.sql) | Stara lista 117 kolona, kompletan originalni DDL pod PGI, metadata izvora novih kolona, SELECT postojeće projekcije pod TED |
| [pi-mm-v-comparison.sql](oracle/monthly-report-commission-test/pi-mm-v-comparison.sql) | Zajednički BEFORE/AFTER inventar, objekti, zavisnosti, sinonimi, grantovi, šifarnici, kardinalnost, FUP, komisijski brojači i julski fixture |
| [postcheck.sql](oracle/monthly-report-commission-test/postcheck.sql) | Nova lista 127 kolona i pozicije 118–127, SELECT pod TED, poređenje fizičkih ID-jeva i raw vrednosti sa bazom, nazivi, efektivne vrednosti i zbir |

1. Na poslovnom računaru otvoriti posebnu TOAD sesiju pod PGI, na EMSDB19CTEST. Izvršiti **samo prvi SELECT** u preflight.sql (F9). Svih šest parametara mora biti `EMSDB | emscdb | EMSDB | emsdb.ems.local | emsdb19ctest | PGI` bez razlikovanja velikih i malih slova, rezultat MATCH. STOP ili greška znači prekinuti postupak. Isto primeniti za svaku narednu skriptu i TED sesiju (poslednji parametar TED). Skripte imaju isključivo SELECT naredbe; prvi SELECT je obavezna ručna kontrola, ne oslanjati se na automatski prekid TOAD Script Runner-a.
2. Pod PGI izvršiti ostale SELECT-e preflight.sql i sačuvati svih 117 metadata redova i pun originalni DDL kroz CLOB editor. Uporediti originalne izraze sa odobrenim predlogom, naročito FUP. Proveriti potrebne PI_DD kolone, postojeći status i uporediti neposredne i rekurzivne zavisnosti. Pod TED ponoviti preflight, osim izvoza DDL-a koji je vlasnički. SELECT sa WHERE 1=0 mora se uspesno parsirati. Ako bilo koji očekivani objekat ili pravo nedostaje, zabeležiti grešku. Ne dodeljivati prava.
3. Pod PGI i TED izvršiti pi-mm-v-comparison.sql, nakon provere identiteta. Sačuvati svaki grid kao BEFORE sa oznakom naloga. Za definicije vlasničkih objekata izvesti puni CLOB, za podatke koristiti samo testne redove, ključeve, vrednosti trajanja, šifre, agregate i dužine. Ne izvoziti duge poslovne tekstove i poverljive podatke. Vidljivost ALL_* metapodataka pod TED može biti manja nego pod PGI; upoređivati BEFORE i AFTER istog naloga.
4. Zadržani jul 2099, RUN_ID 20261221122515: očekivana poslednja poznata inventura je 6 PI_DDD, 7 PI_DD, 19 PI_DD_HIST, 9 PI_DDD_HIST i 0 PI_MM_LOCK. Proveriti šest punih grupnih ključeva, DATPRI marker, fizičke ID-jeve, datume i komisijske izbore, uključujući ASCII razlikovanje NULL i razmaka. Za konačni PI_MM_V očekivati 2 T1, 1 T2 i 3 T3 stavke ako je fixture neizmenjen, dok pripremni T3 filter prikazuje samo 2, a T4 jednu grupu. Uporediti stvarne brojeve i komisijske izbore iz BEFORE izvoza. Zabeležiti i istražiti svako odstupanje pre nastavka; ne praviti nove podatke, ne ponavljati mutirajuće testove i ne čistiti fixture.
5. Pre bilo kakve primene dostaviti preflight rezultate i sačekati posebno odobrenje. Odobreni DDL eventualno izvršiti pod PGI isključivo na prethodno potvrđenom TEST odredištu, u zasebnoj namenskog sesiji bez otvorenih poslovnih transakcija. Sačuvani originalni CREATE OR REPLACE VIEW predstavlja rollback definiciju. Ako se posle DDL-a pojavi greška ili neočekivana razlika, zaustaviti aplikativnu implementaciju, vratiti se na pregled i koristiti originalni DDL samo uz odobrenje. Ne koristiti ROLLBACK kao zamenu za DDL povratak.
6. Posle odvojeno odobrene primene pokrenuti postcheck.sql pod PGI i TED, prvo identitet. Očekivati 127 kolona, tačne pozicije 118–127, tipove saglasne izvorima i prvih 117 metapodataka identičnih BEFORE izvodu. Status view-a VALID, bez novih grešaka, grantovi i sinonimi očuvani, svih deset kolona čitljivo pod TED. Poređenje punih ključeva i ID_PI_DD sa bazom mora vratiti nula neslaganja i duplikata; ne nameštati rezultat DISTINCT-om.
7. Ponovo izvršiti pi-mm-v-comparison.sql pod oba naloga kao AFTER. Brojevi redova i grupa, izbori svih komisija, istorija, lock-ovi, PI_T4_MM_V, pripremni view-ovi, PI_TRAJANJE i SLANJE_POGIZV ostaju isti. FUP mora odgovarati usvojenom CASE izrazu; eventualnu razliku prema BEFORE dati na odobrenje uz dokaz da potiče od namerno potvrđene klasifikacije. Nazivi i kardinalnost šifarnika: nepoznat/višeznačan ID se evidentira i zadržava. Najpre proveriti originalnu semantiku TD_NAZIVI, ne menjati šifarnike.
8. Postcheck prikazuje izabrane stavke za 0–8 i dijagnostički zbir trajanja za ceo jul. 0 je unija bez dupliranja po komisiji. NULL i nevalidne vrednosti prikazati posebnim brojačima, 00:00 je validno. Zbir u minutima za T1/T2, satima za T3; complete_total je NULL kada je nepotpun, known_subtotal je samo poznati deo. SQL parser dijagnostikuje dvodelni format u okviru 8 bajtova i raspon drugog dela, ne zamenjuje buduće aplikativne regresione testove niti samostalno menja istorijske poslovne vrednosti. Za svih 27 kombinacija komisija 0–8 i T1–T3 postoji red. EMPTY označava prazan skup sa nultim brojačima i NULL zbirovima; INCOMPLETE označava postojeće stavke sa nedostajućim ili nevalidnim trajanjem; COMPLETE uključuje i stvarni zbir 0. Proveriti actual rezultate umesto izmišljanja brojeva za pojedinačne komisije.

**Stop kriterijumi:** neidentifikovano okruženje, nedostupan originalni DDL ili DDL postojećeg triggera, neusklađena metadata, greška kompajliranja ili privilegije, neočekivano promenjeni podaci/kardinalnost/fixture, ili nejasna FUP/šifarnik razlika. Sve se rešava pre aplikativnog koda. Nije odobrena primena DDL-a, DML, dodatni Oracle objekti niti migracija SLANJE_POGIZV u ovoj iteraciji.

### Dopuna kontrolnih provera

- BEFORE i AFTER obuhvataju maj i jun 1999, mart i jul 2020, i jul 2099. FUP i kardinalnost punih grupnih ključeva porede se u svim tim periodima. Postcheck dodatno proverava fizičke ID-jeve, NULL identifikatore, duplikate i nedostajuće ili višak stavki u svim periodima.
- Pod PGI sačuvati kompletnu definiciju svakog triggera nad PI_MM_V, njegov status i status objekta pre bilo kakve zamene view-a. Ako trigger postoji, zaustaviti migraciju dok se ne usaglasi njegovo očuvanje i eventualno vraćanje. AFTER uporediti inventar i DDL sa BEFORE. Vidljivost pod TED može biti ograničena.
- Poseban read-only upit izlistava istorijske TRAJ vrednosti sa početnim ili završnim ASCII razmakom, dužinu, granične ASCII kodove i heksadecimalni DUMP. Zadržati sirove vrednosti bez trimovanja ili automatske normalizacije. Nalazi zahtevaju poslovnu procenu.
- Zbirovi važe samo za T1–T3. Prazan skup i nepotpun zbir imaju zasebne statuse; T4 se broji grupno i nema zbir trajanja.

## 9. Implementirani Go ugovor i status verifikacije

Nakon odobrenja implementacije korisnik je potvrdio VALID view sa 127 kolona, sacuvan originalni DDL, TED citanje dodatnih kolona, sest julskih stavki, konkretne ZAM/VN/DV korekcije (DV 24:00) i jedinstvenost S_VRPD.ID. To je parcijalna prakticna Oracle potvrda; prethodno predvidjeno kompletno BEFORE/AFTER poredjenje nije proglaseno zavrsenim.

Obe list projekcije imaju 101 kolonu. Nova polja su:

| JSON | Tip i znacenje |
|---|---|
| id_pi_dd | decimalni string, fizicki identitet |
| datizv_full | string YYYY-MM-DDTHH:mm:ss, lokalno Oracle DATE vreme |
| traj_raw | string ili null, sirovo originalno trajanje |
| id_s_vrpd_zam, id_s_vrpd_dv, id_s_vrpd_vno | decimalni string ili null |
| nazvrpd_zam, nazvrpd_dv, nazvrpd_vno | string ili null |
| traj_dv, traj_vno | string ili null, sirove korekcije |
| effective_vrpd, effective_naziv_vrpd | string ili null, odabrana efektivna vrsta |
| effective_traj | string ili null, vrednost za zbir |
| traj_correction | string ili null, odabrana VN/DV korekcija za drugi red prikaza |

GET /mesecni vraca duration_total za T1-T3: unit (MINUTES/HOURS), physical_rows, valid_rows, null_rows, invalid_rows, known_subtotal, complete_total, total_state. EMPTY ima nulte brojace i null zbirove; INCOMPLETE ima null complete_total; COMPLETE moze imati nulti zbir. Zbir se racuna iz celog filtriranog skupa koji ova ruta vraca. GET /mesecnip ne vraca zbir trenutne stranice. Frontend ce koristiti zbir iz /mesecni; T4 nema duration_total. Postojeci kljucevi vrpd, naziv_vrpd i trajnje zadrzavaju izvorne vrednosti.

PDF SQL koristi 30 kolona uz 30 Scan odredista, zadrzava direktan spoj i pune nazive uzroka i koristi isti Go resolver. Puni DATIZV i decimalni ID1 razlikuju dogadjaje istog dana, dok ID_PI_DD stabilizuje redosled stavki. T2 D:HH:MM daje ukupne sate i minute; T3 dane i sate. Puni CLOB se i dalje cita iz postojeceg izvora. Autorizacione rute, T4 zaseban prikaz, priprema i Oracle objekti nisu menjani.

## 10. Završna poslovna verifikacija — 30.12.2026.

Korisnik je potvrdio uspešnu završnu regresiju i praktično prihvatanje mesečnih izveštaja po komisijama i vizuelnog ujednačavanja PGI. U oba lokalna repozitorijuma proveren je `feature/pgi-monthly-report-commission`; lokalni vrhovi odgovaraju udaljenim ref-ovima.

| Repozitorijum | Verifikovani razvojni SHA | Trenutni main SHA (lokalno i origin) |
|---|---|---|
| ddn_rdc | `9d97e28907d75e3e54abe6564eaa205c04408b5c` | `86d41cae0b6ccf4abb08c8a16259a0608dffde1f` |
| tis_frontend | `24081927522b63fe9623e41b189805c7a6ea09c2` | `c4822dac60422c8161664e7a18ef938b5f1e1c11` |

| Provera na poslovnom računaru | Rezultat |
|---|---|
| Go test svih sedam testnih paketa, TIS_ORACLE_TEST=0 | 7/7 PASS |
| Go build, go vet | PASS |
| Node | 96/96 PASS |
| Interceptor | 8/8 PASS |
| Chromium (uključujući prethodno neuspešnu paginaciju) | 59/59 PASS |
| Production build svih pet aplikacija | 5/5 PASS |
| Git diff --check | PASS oba repozitorijuma |

Poslovni rezultat obuhvata i ranije WAC blokirane Go pakete. Prethodni lokalni BLOCKED nalazi, kao i neuspeh browser testa izazvan DevTools prekrivanjem dugmeta, ostaju istorijska evidencija. Radna stabla na poslovnom računaru bila su čista. U kućnom frontend workspace-u originalni lokalni Markdown nacrt ostaje untracked i sačuvan.

### Konačno prihvaćeno ponašanje

- T1–T3 broje filtrirane fizičke stavke, T4 grupne zapise. Izbor 0 predstavlja uniju izabranih događaja svih osam komisija, bez umnožavanja po komisiji. Za izbor 0 primenjuju se izvorna vrsta i trajanje.
- Za ZAM/VN/DV efektivna vrsta koristi prisutnu korekciju i izvorni fallback. VN/DV konačni ekran i PDF prikazuju jednu efektivnu vrednost trajanja, uključujući 00:00. Priprema zadržava originalne i korigovane vrednosti za rad komisija. T2 trodelno trajanje formatira se u ukupne sate i minute, a T3 u dane i sate.
- Oba list SELECT-a imaju eksplicitnu projekciju 101 kolone, fizički ID kao decimalni string i pun ključ događaja. Tekst grupe T1–T3 prikazuje se jednom nakon njene poslednje stavke, uz proveru granice stranice. PDF zadržava direktan izvor i isti resolver. Grafikoni mesečnog izveštaja obuhvataju sve efektivne šifre i koriste stabilne boje prema šiframa.
- Backend `duration_total` ostaje dostupan za T1–T3 nad celim filtriranim skupom (MINUTES za T1/T2, HOURS za T3, EMPTY/COMPLETE/INCOMPLETE). U skladu sa naknadnom poslovnom odlukom uklonjen je frontend panel ukupnog trajanja i dodatni zahtevi potrebni samo za taj prikaz.
- Prihvaćeni su kompaktni dashboardi, detaljni prikazi, jedinstvena tipografija, fiksirana zaglavlja, skrolovanje, paginacija, povratak sa T1–T4 i očuvanje meseca/godine/komisije ili datuma/RDC-a. Korekcija neuspešnog Chromium testa pripada testnoj infrastrukturi i ne menja poslovnu funkcionalnost.
- Pristup svim mesečnim report endpointima ostaje zasnovan na autentifikaciji i PGI roli. Svih osam komisija je dostupno autorizovanom korisniku. PDF preuzimanje iz aplikacije koristi vezivanje identiteta; direktan pristup autorizovanog korisnika sa važećim JWT-om je dopušten uz proveru binding zaglavlja kad je prisutno. Prava pripreme ostaju odvojena.

Prethodno je na EMSDB19CTEST potvrđen originalni sačuvani DDL, VALID PI_MM_V sa 127 kolona, TED SELECT novih deset kolona, svih šest stavki julskog fixture-a, jedinstvenost S_VRPD.ID i konkretne korekcije. Stvarni API rezultati na commitu fa0dca0: jul 2099 T1/ZAM dve stavke (Traj. kvar i Ispad), 120 MINUTES COMPLETE; T2/ZAM jedna stavka Uključeno, 60 MINUTES COMPLETE; T1/DV EMPTY; T3/0 EMPTY u HOURS. Ovi potvrđeni rezultati i poslovno prihvatanje ne zatvaraju kompletnu BEFORE/AFTER Oracle proceduru, istorijsku kardinalnost svih kontrolnih perioda niti produkcijske provere. Završni Go testovi imali su Oracle opt-in isključen. Testni fixture jul 2099, RUN_ID 20261221122515, ostaje sačuvan za kontrolisano čišćenje uz zasebno odobrenje; poslednji evidentirani inventar istorije 19 PI_DD_HIST i 9 PI_DDD_HIST, 0 lock slogova.

## 11. Zavisnost od Oracle produkcione migracije

Novi backend u `repository/oraclerepo/failure.go` (GetPiMMByParams i GetPiMMByParamsByPage) eksplicitno zahteva `PGI.PI_MM_V` sa deset dodatih kolona iz odeljka 1. To važi i za izbor komisije 0 i za ostale komisije, jer se kolone projektuju pre primene resolvera. Ako je na produkciji još uvek stara definicija sa 117 kolona, novi upit neće uspešno parsirati nedostajuće kolone (očekivana Oracle ORA-00904). Stari backend zahteva 90 eksplicitnih projekcija i načelno je kompatibilan sa proširenim view-om samo uz očuvanje stare semantike, tipova, prava i kardinalnosti; proveriti to sa starim backend artefaktom pre aktivacije novog.

PDF direktni upit ima dodatne zavisnosti od fizičkog ID i komisijskih kolona PI_DD i postojeće funkcije za nazive. Potrebni su svi ostali ranije planirani objekti i prava za pripremu, lock, SAVE i istoriju ako još nisu instalirani na produkciji. Prošireni PI_MM_V nije zamena za kompletnu migraciju pripreme.

Obavezni redosled pripreme Oracle migracije:

1. Pribaviti i potvrditi identitet stvarnog produkcionog okruženja pod oba naloga PGI/TED, kompletne originalne TEST/PROD definicije, privilegije, statuse, trigger DDL, zavisnosti i skladišne/kapacitetne parametre. Koristiti read-only inventar iz [monthly-preparation-production runbook-a](oracle/monthly-preparation-production/README.md). Postojeće produkcijske DDL skripte imaju nepotvrđen identitet i ostaju blokirane.
2. Uskladiti kompletne definicije PI_DD/PI_DDD, pripremnih view-ova, istorije i lock infrastrukture i prošireni PI_MM_V prema stvarnim zavisnostima. Pripremiti produkcionu verziju DDL-a na osnovu autentičnog PROD originala. Odvojeno potvrditi FUP, TD_NAZIVI i S_VRPD, kompatibilnost spoljašnjih SELECT * klijenata, Forms/BI zavisnosti i postojeće grantove. Pripremljene TEST skripte iz odeljka 8 imaju TEST zaštitu; koristiti ih na TEST-u. Za PROD pripremiti prilagođene read-only kontrole tek nakon potvrde identiteta i odobrenja.
3. Dopuniti pun BEFORE/AFTER dokaz za odabrane periode, fizičke identifikatore, duplikate, kardinalnost i FUP. Jul 2099 je TEST fixture; produkcionu proveru raditi nad odobrenim read-only istorijskim periodima. Sačuvati originalni PROD DDL i svaki relevantan trigger/grant. PI_TRAJANJE i PI_T4_MM_V zadržati. SLANJE_POGIZV ostaje zasebna ručna produkciona migracija; analizirati PRENOS_PI_DD i eventualni inicijalni PI_DD.ID_PI_PI ↔ PI_PI.ID_PI_PI odnos bez generisanja nepotvrđenog backfill-a.
4. Tek u posebno odobrenom terminu, uz pauziranje PGI saobraćaja i odobreni plan povratka, DBA izvršava pripremne zavisnosti i proširenje PI_MM_V. Pre novog backenda potvrditi VALID view, tačnih 127 kolona i 10 dodatih izraza, očuvane stare projekcije, SELECT pod TED, sve relevantne statuse, prava i BEFORE/AFTER rezultate. Oracle DDL ima implicitni commit; povratak view-a radi se odobrenim originalnim CREATE OR REPLACE DDL-om, a povratak drugih objekata prema zasebnom runbook-u.

## 12. Plan spajanja i kontrolisanog objavljivanja

### Provera automatskog deploymenta — 30.12.2026.

| Provera | ddn_rdc | tis_frontend |
|---|---|---|
| Verzionisani deployment workflow/CI konfiguracija na main i feature | Nema pronađenih | Nema pronađenih |
| Lokalni nestandardni Git hooks / core.hooksPath | Nema pronađenih | Nema pronađenih |
| GitHub Actions API (read-only, HTTP 200) | Jedan Dependency Graph workflow (`dynamic/dependabot/update-graph`) | 0 workflow-a |
| GitHub deployments API (HTTP 200) | 0 evidentiranih | 0 evidentiranih |
| GitHub Pages API | HTTP 404 | HTTP 404 |
| GitHub hooks API bez admin autentifikacije | HTTP 401 | HTTP 401 |

Lokalni i udaljeni SHA svih četiri ref-a potvrđeni su read-only git ls-remote proverom. Nema dokaza da GitHub Actions u ovim repozitorijumima trenutno objavljuje produkciju na push main. Lokalni merge sam po sebi ne menja udaljeni ref; u pregledanom lokalnom hook setup-u nije pronađena automatizacija spajanja ili deploymenta. GitHub Pages 404 i Webhooks 401 ostavljaju proveru podešavanja otvorenom. Automatski deployment putem GitHub Webhooks/Apps, eksternog CI/CD-a, schedulera ili produkcionog servera koji prati main nije isključen. Korisnik je 30.12.2026. izričito potvrdio da se frontend i backend produkcijski objavljuju isključivo ručno i da push na main ne pokreće automatski produkcijski deployment. Ovom operativnom potvrdom razrešeno je pitanje načina objavljivanja; prethodni ograničeni API nalazi ostaju zabeleženi. Main push i ručno objavljivanje i dalje zahtevaju odvojena odobrenja.

### Redosled Git integracije (predlog, čeka odobrenje)

1. Pregledati i posebno commitovati upravo pripremljene dokumentacione izmene na pripadajućim feature granama. Originalno untracked uputstvo ne uključivati. Sačuvati prethodno odobreno uputstvo 1.0 i lokalne WIP grane.
2. U oba repozitorijuma ponovo proveriti udaljene main i feature SHA, čisto radno stablo i `git merge-base --is-ancestor main feature/pgi-monthly-report-commission`. Danas je main predak feature-a na oba repozitorijuma (exit 0), pa je fast-forward spoj moguć bez očekivanog konflikta i bez dodatnog merge commita. Ako se ref-ovi promene, prvo pregledati nov diff i eventualno lokalno uskladiti feature sa aktuelnim main, pa ponoviti regresiju.
3. Posle posebnog odobrenja za lokalni merge, u svakom poslovnom workspace-u (backend `D:\go_workspace\ddn_rdc`, frontend `D:\react_workspace\tis_frontend`) preći na main i izvršiti samo fast-forward komande. Proveriti diff i sadržaj finalnog stabla. Nema automatskog pusha.

```powershell
git status -sb
git fetch origin main feature/pgi-monthly-report-commission
git rev-parse main origin/main
git rev-parse feature/pgi-monthly-report-commission origin/feature/pgi-monthly-report-commission
git merge-base --is-ancestor main feature/pgi-monthly-report-commission
git diff --check main...feature/pgi-monthly-report-commission
# Nastaviti samo ako je prethodna provera uspešna i lokalni/udaljeni ref-ovi su usklađeni.
git switch main
git merge --ff-only feature/pgi-monthly-report-commission
git status -sb
git log -1 --oneline
git diff --check
```

4. Ponoviti nezavisnu regresiju oba spojena main stabla na poslovnom računaru. U backendu postaviti sve postojeće TIS_ORACLE_TEST* opt-in vrednosti na 0 za tekući PowerShell, zatim `go test ./... -count=1`, `go build ./...`, `go vet ./...`. U frontendu izvršiti 96 Node testova, interceptor i browser 67/67 u Chrome-u, `npm.cmd run build` svih pet aplikacija i Git diff proveru. Proveriti uputstvo 1.0, autorizaciju, identity binding, pripremu, T4, PDF, efektivne vrednosti i fiksirana zaglavlja. Oracle aplikativni smoke na TEST-u zahteva odvojeno usaglašen plan, bez ponavljanja mutacija nad zadržanim fixture-om.
5. Nakon potvrde deployment mehanizma, odobrenja migracije i lokalne integracije, planirati običan push main za oba repozitorijuma, bez force. Prema potvrđenom ručnom deploymentu, odobreni main ref može se objaviti odvojeno, dok produkciona verzija ostaje na prethodnom potvrđenom artefaktu. Ručno objavljivanje novog para aplikacija sledi tek nakon odobrenog Oracle postcheck-a.
6. U odobrenom rollout terminu: pauzirati PGI saobraćaj i završiti aktivne sesije; potvrditi Oracle preduslove iz odeljka 11; objaviti sve backend instance sa novim ugovorom, proveriti sve report i pripremne GET rute i PDF u ciljnom okruženju; potom objaviti frontend, proveriti base URL, cache i uputstvo; izvršiti smoke provere i tek nakon odobrenja otvoriti saobraćaj. Izbegavati istovremenu dostupnost neusaglašenih backend/frontend verzija. Faze 91.7/91.8 zadržavaju prethodno formalno zatvaranje.
7. Povratak: unapred evidentirati trenutne instalirane backend/frontend artefakte i kompletan originalni PROD Oracle DDL. Pri neuspehu zadržati pauzu, vratiti kompatibilan prethodni frontend i backend par; prošireni view može ostati samo ako je potvrđena kompatibilnost stare verzije. Ako je potrebno vratiti staru Oracle definiciju, prvo ukloniti novi backend koji zahteva dodatne kolone, pa pod odobrenjem DBA vratiti originalni DDL i proveriti prava, status i kardinalnost. Git ref-ove korigovati kroz posebnu odobrenu revert strategiju bez force push-a. Ne resetovati sekvence niti menjati istorijske podatke kao deo aplikativnog rollback-a.

### Otvorene pretprodukcijske provere

- Potvrda produkcijskog Oracle identiteta, stvarnih definicija, grantova, zavisnosti i punog BEFORE/AFTER poređenja. Dokumentovani FUP/TRAJ/šifarnik nalazi i kompletna Oracle poređenja odeljka 8 ostaju zasebni dokazi koje treba prikupiti.
- Praktični non-PGI nalog za sve report rute i PDF; autorizovani direktni URL, opcioni binding header pri direktnom pristupu i obavezna provera prosleđenog headera, `Cache-Control: no-store`, CORS, HTTPS/proxy i sprečavanje izlaganja osetljivih podataka u proxy logovima. PDF Šema je NOT RUN zbog nedostupne mrežne lokacije (statički nepromenjena ruta/handler/URL); REG-02 produkcijski /sheme/ redirect i SPA fallback čekaju ciljnu proveru.
- R01–R07, PRE-01–PRE-03, A29.4 i preostali obim A36 iz [frontend plana editovanja](../../../react_workspace/tis_frontend/docs/MONTHLY_PREPARATION_EDITING_PLAN.md) i vodiča: zakašnjeli refresh/logout, cookie/HTTPS, transportno ponavljanje, HTTP/2 i HTTP/3, brzo Back/Forward, preostala praktična regresija drugih TIS aplikacija. Ponovna procena odloženog Oracle cancellation-a pre produkcije. Forms i dalje ne koristi web lock; optimistička kontrola ostaje obavezna.
- Konačna procena stvarnog HTTP/frontend odziva i kapaciteta, uključujući velike mesece, u ciljnom okruženju. Poznata Vite upozorenja o veličini paketa ostaju neblokirajuća. Uputstvo 1.0 ostaje odobreno sa demonstracionim podacima i statičkom dostupnošću; poverljiv sadržaj zahteva zasebnu zaštitu.
- Kontrolisano čišćenje zadržanog TEST fixture-a, SLANJE_POGIZV i eventualni backfill izvornog ključa ostaju zasebno odobrene aktivnosti. Nikakva Oracle operacija nije izvršena u ovoj dokumentacionoj iteraciji.

**Odluka 30.12.2026:** funkcionalnost i vizuelni standard su poslovno prihvaćeni. Korisnik je odobrio dokumentacione commit/push operacije na razvojnoj grani i lokalni fast-forward merge u main sa završnom regresijom. Main push, ručno produkcijsko objavljivanje i Oracle migracija čekaju posebna odobrenja.
