# Produkcijska dopuna PGI — radni runbook

Datum pregleda 24.12.2026. Polazište c95f3fd. Sve skripte su neizvršene i blokirane. Potvrđene definicije sa testa i produkcije pribaviti pre odobrenja. Ovaj pregled je statički.

## Nalazi i odluke

| Prioritet | Nalaz | Postupak |
|---|---|---|
| Kritičan | Raniji guard je proveravao samo host i korisnika. | Svih šest skripti proverava pet parametara baze, SESSION_USER i CURRENT_SCHEMA. Svaki placeholder ostaje blokiran. |
| Visok | MAXVALUE od 28 cifara uz NUMBER(19). | Četiri sekvence ograničene na 19 cifara, bez promene početka, cache-a ili načina dodele. Usaglasiti razliku sa testnim DDL-om pre izvršavanja. |
| Visok | DDL ima implicitne commit-e. | Skripte nisu idempotentne. Posle greške ne ponavljati celu skriptu. Utvrditi tačnu poslednju uspešnu operaciju i izraditi odobren nastavak. |
| Visok | PGI mora imati direktan REFERENCES na TED.TIS_USERS(ID). | Potvrditi pravo i jedinstveni/primarni ključ. Nedostajuće pravo pribavlja TED/DBA zasebno uz odobrenje pre 04. |
| Visok | 03 daje prava PI_DD Forms rolama, ali ne dokazuje efektivna TED prava. | Potrebna SELECT nad PI_DD i PI_DDD, UPDATE nad OPIS, DATIZM, NAPOMENA_ZAM/DV/VNO, ID_S_VRPD_ZAM/DV/VNO, TRAJ_DV/VNO na PI_DD i navedene kolone PI_DDD. Potvrditi postojeće privilegije i dodati samo nedostajuće. |
| Visok | Osam vidljivih novih kolona može uticati na INSERT bez liste kolona i SELECT *. | Proveriti Forms, pakete i zavisne objekte. Dva tehnička ID u PI_DD i ID u PI_PI ostaju INVISIBLE. Eksplicitna lista kolona omogućava pristup nevidljivim kolonama. |
| Srednji | SQL*Plus prazne linije i greške kompilacije trigera. | SET SQLBLANKLINES ON; postojeći WHENEVER SQLERROR/OSERROR; proverava se VALID i ENABLED za novonastale trigere. SHOW ERRORS nije samostalna zaštita. |
| Srednji | LOB storage i funkcijski indeksi. | Zadržane isporučene definicije. Potvrditi BASICFILE/SECUREFILE, RETENTION, CHUNK, tablespace i stvarne SYS_EXTRACT_UTC izraze sa testne baze. |

Ne menjati testiranu fizičku strukturu istorijskih tabela, tipove Oracle DATE/TIMESTAMP ili poslovne kolone bez saglasnosti. Brojevi 801.523 PI_PI i 799.999 PI_DD predstavljaju informativni presek.

## Inventar

P = pripremljen radni DDL u ovom direktorijumu. T = testni DDL koji treba dostaviti za poređenje. R = produkcijski DDL koji treba dostaviti. Prazna definicija se ne rekonstruiše.

| Objekat | P | T | R | Potrebna potvrda |
|---|---|---|---|---|
| PI_PI, PI_DD i ID sekvence, trigere, indekse, PK | 01,02 | TOAD poređenje prijavljeno, kopija potrebna | TOAD poređenje prijavljeno, kopija potrebna | Kapacitet i Forms zavisnosti |
| PI_DDD | 03 grants | struktura potvrđena kao ista | struktura potvrđena kao ista | Efektivna prava |
| PI_MM_LOCK | 04 | pribaviti | novo | FK, REFERENCES, prava |
| PI_DD_HIST, PI_DDD_HIST | 05,06 | pribaviti | novo | LOB, indeksi, sekvence, triggeri |
| PI_MM_LOCK_PR spec/body | nema | pribaviti | proveriti | GET_KOMISIJA, ACQUIRE_LOCK, CHECK_LOCK, HEARTBEAT, RELEASE_LOCK, EXECUTE TED |
| PI_MM_PRIP_V, PI_T4_MM_PRIP_V | nema | pribaviti | proveriti | SELECT TED, zavisnosti |
| T4_MRC_ZA_DAN | nema | pribaviti | proveriti | PI_DD i S_MRC, status |
| SLANJE_POGIZV spec/body | nema | pribaviti | pribaviti | PRENOS_PI_DD i očuvanje izvornog ID |
| PGI_KOR, S_KOM, S_VRPD, S_MRC | nema | pribaviti | pribaviti | aktivni TEH/TIP_IZV_M profili, šifre i SELECT/definer prava |
| TED.TIS_USERS, TIS_USER_SIFRE, TIS_ROLE_USER, TIS_ROLES | nema | pribaviti | pribaviti | aktivan korisnik, aktivne šifre, PGI rola, FK na ID |
| Ostale zavisnosti view-ova i paketa | nema | inventar | inventar | rekurzivna provera ALL_DEPENDENCIES i potrebnih prava |

Referentni Go izvori su piMMPreparation.go, piMMPreparationSave.go, piMMPreparationLock.go, piMMPreparationHistory.go, user.go i pgi_authorization.go. Prava čitanja istorije obuhvataju sve komisije, a prava izmena ostaju u postojećoj matrici. PI_DD.ID_PI_PI je nullable izvorna referenca. MONTHLY_REPORT_ANALYSIS.md navodi da istorijski redovi ne moraju biti povezani. GET je prenosi, SAVE i istorija koriste ID_PI_DD. Ne raditi masovno povezivanje postojećih redova na osnovu ID_SEQ, ID_DOG_SMENE ili ID_STAVKE. Pribaviti oba tela SLANJE_POGIZV i potvrditi pravilo prenosa, eventualne nulte i višestruke veze pre razmatranja dodatnog backfill-a.

## Redosled i oporavak

1. Izvršiti samo read-only inventar iz inventory.sql pod PGI i TED na oba odredišta. Po potrebi DBA dopunjuje metapodatke o nedostupnim objektima. Potvrditi svih pet vrednosti identiteta, verziju, NLS i slobodan prostor/quota PGITIS/PGITISIND. SQL klijent SQL*Plus ili SQLcl u odvojenoj sesiji, UTF-8 klijentsko kodiranje, SPOOL log i provera izlaznog statusa. Nemoj pokretati pojedinačne DDL naredbe iz TOAD F9.
2. Odobriti stvarni produkcijski identitet i finalni DDL. Zatražiti testni dry run na namenskoj kopiji produkcijskog stanja. Proveriti da SQLERROR/OSERROR zaustavljaju klijenta, uključujući pogrešan host. Ne uklanjati placeholder iz radnih fajlova pre odobrenja.
3. DBA priprema i proverava mogućnost povratka konzistentne baze (RMAN/restore point ili dogovoreni ekvivalent), izvoz originalnog DDL-a, grants i definicija zavisnih objekata. Plan oporavka i vreme vraćanja dogovoriti pre početka. Sačuvati broj redova i status objekata. Proceniti UNDO i REDO za dva velika UPDATE-a, prostor za indekse, arhiviranje i standby. Zabeležiti kapacitet i probna trajanja.
4. Zaustaviti PGI saobraćaj i sve upise iz Forms, poslova i prenosa. Potvrditi odsustvo aktivnih pisaca i transakcija sa DBA. Održati pauzu do uspešnog postcheck-a.
5. Izvršiti odvojeno 01 pa 02, uz verifikaciju ukupnog broja redova, svih popunjenih jedinstvenih ID, VALID/ENABLED trigera, ENABLED/VALIDATED PK i validnih indeksa. Backfill commit je eksplicitan. Preći na 03 posle provere stvarnih grantova i postojanja rola. Pribaviti REFERENCES pre 04. Potom 04, 05, 06. Svaki korak mora imati zaseban zapis. Nakon svake greške obustaviti dalje izvršavanje. ROLLBACK klijenta poništava samo otvorenu transakciju, DDL i prethodno potvrđene promene ostaju.
6. Ako je migracija delimična, sačuvati log, uporediti stvarne kolone, sekvence, trigere, indekse, constraints i broj NULL/duplikata. Ne resetovati sekvence ili ponavljati završene korake. Ako je UPDATE već potvrđen, zadržati dodeljene ID; ako nije, proveriti NULL i stanje sekvence. DBA i vlasnik odobravaju tačno ciljanu nastavnu skriptu ili obnovu iz odobrenog bekapa.
7. Instalirati pribavljene i odobrene definicije view-ova i paketa prema stvarnim zavisnostima i njihove minimalne privilegije. Proveriti USER_ERRORS i nove INVALID objekte naspram početnog inventara. Proveriti izvršni ugovor package-a i SELECT pod TED. Testni fixture ne prenositi.
8. Pre otvaranja saobraćaja izvršiti kontrolisani Forms smoke test prenosa, prikaza, unosa i korekcija prema zasebnom odobrenju operativnog tima. Proveriti ID i izvorne veze, dostupnost i integritet poslovnih podataka. Proveriti nove prazne history/lock tabele i sve referencijalne ključeve.
9. Uz pauziran PGI saobraćaj, objaviti sve backend instance sa identity binding ugovorom pre frontend verzije. Potvrditi login/refresh/logout, CORS preflight, HTTPS cookie ponašanje, identity mismatch i sva GET čitanja T1–T4 i istorije. Kontrolisani SAVE/lock smoke zahteva unapred odobren poslovni postupak. Proveriti reverse proxy kanonizaciju /sheme/, PGI base, SPA fallback i zaštitu poverljivih URL/tela u logovima.
10. Zadržati R01–R07 i PRE-01–PRE-03, odloženi Oracle cancellation, optimističku kontrolu zbog Forms-a. Aktivirati pristup tek nakon odobrenja postcheck-a.

Nijedna SQL skripta nije izvršena ovim pregledom. Otvoreni su stvarni DDL, privilegije, skladišni parametri, Forms zavisnosti, plan kapaciteta i produkcijski identitet.

### Oracle reference

SQL*Plus WHENEVER SQLERROR reacts to SQL/PLSQL errors, but not every SQL*Plus command error. Confirm the client recognizes SET/DEFINE/WHENEVER and review its output for SP2 errors before any approved migration. A failed compilation may still have created an invalid object; the explicit VALID/ENABLED check is therefore required.

- [WHENEVER SQLERROR](https://docs.oracle.com/en/database/oracle/oracle-database/21/sqpug/WHENEVER-SQLERROR.html)
- [SQL*Plus SET variables](https://docs.oracle.com/en/database/oracle/oracle-database/26/sqpug/SET-system-variable-summary.html)
- [Oracle invisible columns](https://docs.oracle.com/en/database/oracle/oracle-database/26/admin/managing-tables.html)

Postcheck.sql je read-only završni pregled. Očekuje se total = populated = unique za oba nova fizička identifikatora, bez nedozvoljenih izvornih veza, bez novih INVALID objekata, prazne nove history/lock tabele pre otvaranja saobraćaja i uspešni zero-row SELECT upiti pod TED. Očuvati poređenje sa početnim popisom i metapodacima iz inventory.sql. Efektivni UPDATE/INSERT/EXECUTE potvrditi iz grantova i aktivnih rola, a stvarne mutacije isključivo zasebno odobrenim smoke postupkom.

Preflight 04 sada dodatno zahteva dokaz direktnog REFERENCES granta, na nivou kolone ID ili cele TED.TIS_USERS tabele, i proverava kolizije naziva ograničenja. 05 proverava kolizije naziva istorijskih ograničenja. Ne dodeljuje nova prava automatski. Oracle dokumentacija potvrđuje implicitni commit DDL-a i razlike LOB storage tipova, a stvarni DDL iz oba okruženja ostaje neophodan.
- [COMMIT](https://docs.oracle.com/en/database/oracle/oracle-database/19/sqlrf/COMMIT.html)
- [Oracle LOB storage](https://docs.oracle.com/en/database/oracle/oracle-database/19/adlob/using-oracle-LOBs-storage.html)

### Otvorena odluka o prenosu izvornog ID

Posebno pre produkcijske migracije analizirati testnu i produkcijsku specifikaciju i telo SLANJE_POGIZV, naročito PRENOS_PI_DD i sve pozivaoce. Potvrditi kada i kako se PI_DD.ID_PI_PI popunjava za nove prenose i da li je uopšte potreban inicijalni backfill postojećih redova. Ako se razmatra dopuna, prvo read-only utvrditi stvarni poslovni ključ iz definicija, broj nultih, jednoznačnih i višeznačnih kandidata i uticaj na ponovljene prenose. Bez potvrde ne generisati veze; postojeća nullable kolona ostaje dozvoljena. Ne koristiti proizvoljan izbor kandidata niti pretpostavljati jedinstvenost ključa. Pred izvršavanje ponoviti potvrdu svih pet parametara identiteta produkcije i PGI sesije; svih šest skripti trenutno statički potvrđeno blokirano sa __UNCONFIRMED__ vrednostima.

## Dopuna 25.12.2026 — mesečni izveštaj po komisijama

Postojeći ekran i detalji koriste PI_MM_V (T1–T3) i PI_T4_MM_V (T4). Go PDF koristi direktan spoj PI_DDD/PI_DD preko punog ključa, V_S_OB, TED.TD_NAZIVI i PI_TRAJANJE.VREME_DHM. Inventar je dopunjen tačnim read-only metapodacima i DDL upitima za ove objekte. Potrebno je dostaviti njihove stvarne testne i produkcijske definicije, posebno fizički ID u PI_MM_V, semantiku TRAJ_EXCEL, T3 i eventualne agregacije. Ne pretpostavljati jedinstvenost ID2 ili vremena početka. S_VRPD lookup istorije koristi ID i ID_S_TIPD, bez STATUS uslova; proveriti duplikate i SELECT privilegiju TED.
Opcioni parametar komisija 0–8 uveden je u četiri postojeće GET rute. Podrazumevano 0 zadržava raniji izbor bilo koje komisije. React izbor komisije povezan sa brojačima, detaljima i PDF zahtevom. PDF koristi postojeći direktni spoj punog ključa i kolone korekcija ZAM/VN/DV za T1–T3, za VN/DV prikazuje originalni TRAJ i dodatnu komisijsku vrednost u drugom redu. Mesečni SQL opseg uključuje ceo poslednji dan. Ovaj deo nije proveravan nad Oracle bazom. Ekranske korekcije i zbirne vrednosti čekaju stvarni DDL i potpunu verifikaciju. Ne objavljivati novu funkcionalnost pre usklađivanja svih prikaza. Ne menjati postojeći DDL i ne izvršavati migraciju. Napomene komisija izostaviti iz novog izveštaja; originalna i efektivna vremena, uključujući 00:00, moraju biti odvojena. Izvorni datumski i fizički ključevi ostaju nepromenjeni.

Dodatno otvorena predprodukcijska odluka: postojeća ruta /reports/pi-mm/pdf registrovana je izvan authRoutes grupe u cmd/api/server.go. Proveriti stvarnu proxy zaštitu i direktan pristup bez prijave, posebno pre objavljivanja komisijskih korekcija. Potrebno je usaglasiti ciljani PGI pristup PDF-u uz očuvanje legitimnih postojećih pozivalaca. Zajednička autentifikacija u ovoj iteraciji nije menjana.

Brojači postojeće mesečne stranice koriste COUNT(*) OVER () nad PI_MM_V/PI_T4_MM_V, a ne eksplicitno brojenje punih grupnih ključeva. Potvrditi da li je poslovni broj na glavnoj stranici broj fizičkih stavki ili grupa događaja, i da li je potrebno zadržati oba. Postojeći grafikoni broje redove po datumu / nazivu vrste, pa se korekcije i zbirno trajanje ne mogu smatrati usaglašenim dok ekran ne dobije isti efektivni izvor kao PDF.
