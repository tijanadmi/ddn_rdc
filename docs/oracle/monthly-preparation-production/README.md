# Produkcijska migracija PGI — operativni runbook

**31.12.2026. • STOP pre 01.** [Stanje produkcije, identitet i matrica privilegija](STATUS_20261231.md). Odobrena osnova je backend main `3d0fb07` i frontend main `d4cfe7e`. Zbirna istorija sa `feature/pgi-monthly-history-report` je izuzeta. Postojeća pojedinačna istorija ostaje u obuhvatu.

Migracija poslovnih tabela odložena je do narednog radnog dana. Pre nastavka DBA mora potvrditi svež upotrebljiv bekap podataka, postupak i vreme oporavka, kapacitet uključujući UNDO/REDO i termin bez Forms upisa i prenosa. Sačuvane DDL definicije nisu zamena za bekap podataka. Ovaj dokument ne odobrava izvršavanje.

## Nalazi i odluke

| Prioritet | Nalaz | Postupak |
|---|---|---|
| Kritičan | Raniji guard je proveravao samo host i korisnika. | Svih šest skripti proverava pet parametara baze, SESSION_USER i CURRENT_SCHEMA. Svaki placeholder ostaje blokiran. |
| Visok | MAXVALUE od 28 cifara uz NUMBER(19). | Četiri sekvence ograničene na 19 cifara, bez promene početka, cache-a ili načina dodele. Sekvence istorije usklađene su uz namernu produkcijsku granicu od 19 cifara. |
| Visok | DDL ima implicitne commit-e. | Skripte nisu idempotentne. Posle greške ne ponavljati celu skriptu. Utvrditi tačnu poslednju uspešnu operaciju i izraditi odobren nastavak. |
| Visok | PGI mora imati direktan REFERENCES na TED.TIS_USERS(ID). | Pravo potvrđeno 31.12. Ponovo proveriti pravo i jedinstveni/primarni ključ. Nedostajuće pravo pribavlja TED/DBA zasebno uz odobrenje pre 04. |
| Visok | 03 daje prava PI_DD Forms rolama, ali ne dokazuje efektivna TED prava. | Potrebna SELECT nad PI_DD i PI_DDD, UPDATE nad OPIS, DATIZM, NAPOMENA_ZAM/DV/VNO, ID_S_VRPD_ZAM/DV/VNO, TRAJ_DV/VNO na PI_DD i navedene kolone PI_DDD. Potvrditi postojeće privilegije i dodati samo nedostajuće. |
| Visok | Osam vidljivih novih kolona može uticati na INSERT bez liste kolona i SELECT *. | Proveriti Forms, pakete i zavisne objekte. Dva tehnička ID u PI_DD i ID u PI_PI ostaju INVISIBLE. Eksplicitna lista kolona omogućava pristup nevidljivim kolonama. |
| Srednji | SQL*Plus prazne linije i greške kompilacije trigera. | SET SQLBLANKLINES ON; postojeći WHENEVER SQLERROR/OSERROR; proverava se VALID i ENABLED za novonastale trigere. SHOW ERRORS nije samostalna zaštita. |
| Srednji | LOB i funkcijski indeksi. | TEST koristi BASICFILE i SYS_EXTRACT_UTC("DATIZM"). U 05 eksplicitno navedena sva četiri BASICFILE skladišta. Pre termina proveriti produkcijski DB_SECUREFILE i uslove skladištenja sa DBA. |

Ne menjati testiranu fizičku strukturu istorijskih tabela, tipove Oracle DATE/TIMESTAMP ili poslovne kolone bez saglasnosti. Brojevi 801.523 PI_PI i 799.999 PI_DD predstavljaju informativni presek.

## Inventar

P označava lokalne skripte, T nalaz na TEST, a R stanje na PROD. Arhivirati odobrene definicije. Prazna definicija se ne rekonstruiše.

| Objekat | P | T | R | Potrebna potvrda |
|---|---|---|---|---|
| PI_PI, PI_DD i ID sekvence, trigere, indekse, PK | 01,02 | TOAD poređenje prijavljeno, kopija potrebna | TOAD poređenje prijavljeno, kopija potrebna | Kapacitet i Forms zavisnosti |
| PI_DDD | 03 grants | struktura potvrđena kao ista | struktura potvrđena kao ista | Efektivna prava |
| PI_MM_LOCK | 04 | logički usklađeno | novo | FK, REFERENCES, prava |
| PI_DD_HIST, PI_DDD_HIST | 05,06 | strukture, BASICFILE i sekvence potvrđeni | novo | proveriti trigere i stvarno skladištenje |
| PI_MM_LOCK_PR spec/body | nema | pribaviti | proveriti | GET_KOMISIJA, ACQUIRE_LOCK, CHECK_LOCK, HEARTBEAT, RELEASE_LOCK, EXECUTE TED |
| PI_MM_PRIP_V, PI_T4_MM_PRIP_V | nema | pregledano 85 i 17 kolona | instalirati | SELECT TED, zavisnosti |
| T4_MRC_ZA_DAN, PI_T4_MM_V | nema | identično PROD | bez reinstalacije | VALID, T4 rezultati |
| PI_MM_V | nema | 127 kolona i FUP korekcija za TRAFO_ID | 117 kolona | PUBLIC pristup proširenoj projekciji |
| SLANJE_POGIZV spec/body | nema | tela upoređena | lokalna izmena pripremljena | PRENOS_PI_DD i očuvanje izvornog ID |
| PGI_KOR, S_KOM, S_VRPD, S_MRC | nema | pribaviti | pribaviti | aktivni TEH/TIP_IZV_M profili, šifre i SELECT/definer prava |
| TED.TIS_USERS, TIS_USER_SIFRE, TIS_ROLE_USER, TIS_ROLES | nema | četiri direktna SELECT za PGI | tri čekaju odobreno izvršavanje | aktivan korisnik, aktivne šifre, PGI rola, FK na ID |
| Ostale zavisnosti view-ova i paketa | nema | inventar | inventar | rekurzivna provera ALL_DEPENDENCIES i potrebnih prava |

Referentni Go izvori su piMMPreparation.go, piMMPreparationSave.go, piMMPreparationLock.go, piMMPreparationHistory.go, user.go i pgi_authorization.go. Prava čitanja istorije obuhvataju sve komisije, a prava izmena ostaju u postojećoj matrici. PI_DD.ID_PI_PI je nullable izvorna referenca. MONTHLY_REPORT_ANALYSIS.md navodi da istorijski redovi ne moraju biti povezani. GET je prenosi, SAVE i istorija koriste ID_PI_DD. Ne raditi masovno povezivanje postojećih redova na osnovu ID_SEQ, ID_DOG_SMENE ili ID_STAVKE. Arhivirati upoređena tela SLANJE_POGIZV i potvrditi pravilo prenosa, eventualne nulte i višestruke veze pre razmatranja dodatnog backfill-a.

## Uslovi za otvaranje termina

1. Osvežiti read-only inventar pod odgovarajućim vlasnicima na TEST i PROD prema `inventory.sql` i `readonly-{prod,test}-{pgi,ted}.sql`. Proveriti identitet, verziju, NLS, broj redova, postojeće INVALID objekte i prava. Sačuvati originalne definicije, grants i početne rezultate izveštaja za isto stanje podataka.
2. Pribaviti lokalnu izmenu SLANJE_POGIZV, specifikaciju i telo PI_MM_LOCK_PR, odobrene TEST definicije tri pogleda za instalaciju i referentne izvore zavisnosti. U odobrenoj verziji nema njihovih instalacionih izvora. Pregledati ALL_DEPENDENCIES rekurzivno, ALL_SOURCE, ALL_ARGUMENTS, sinonime, dinamički SQL i direktna prava. Utvrditi šta već postoji i odgovara ugovoru. Potvrditi redosled ispod na namenskoj kopiji pre prvog DDL-a. Ako se otkrije druga zavisnost, zaustaviti pripremu i odobriti novi redosled.
3. Proveriti Forms i sve pozivaoce prenosa, uključujući INSERT bez liste kolona. Uporediti 103 para izraza sa konačnim produkcijskim telom. Pribaviti odluke o pravima iz [matrice](STATUS_20261231.md). Ne prenositi TEST fixture ili testne skripte na PROD.
4. DBA priprema i proverava mogućnost povratka konzistentne baze (RMAN/restore point ili dogovoreni ekvivalent), izvoz originalnog DDL-a, grants i definicija zavisnih objekata. Plan oporavka i vreme vraćanja dogovoriti pre početka. Sačuvati broj redova i status objekata. Proceniti UNDO i REDO za dva velika UPDATE-a, prostor za indekse, arhiviranje i standby. Zabeležiti kapacitet i probna trajanja. Potvrditi slobodan prostor i kvote PGITIS i PGITISIND.
5. Zaustaviti PGI saobraćaj i sve upise iz Forms, poslova i prenosa. Potvrditi odsustvo aktivnih pisaca i transakcija sa DBA. Održati pauzu do uspešnog postcheck-a.

### TOAD F5

Dana 31.12. potvrđeno je da WHENEVER SQLERROR zaustavlja F5 skriptu posle namerne ORA-20001. Ostala ponašanja proveriti u istoj verziji klijenta na izolovanoj kopiji sa sopstvenim kontrolisanim identitetom pre termina.

- Namenska sesija, UTF-8, AUTOCOMMIT OFF. Proveriti WHENEVER SQLERROR i WHENEVER OSERROR sa EXIT FAILURE ROLLBACK, prekid pre sledeće naredbe, izlazni status i bezbedan SPOOL ograničenog pristupa bez tokena i podataka korisnika.
- Proveriti SET SQLBLANKLINES ON, SERVEROUTPUT ON, DEFINE ON/OFF, VERIFY OFF, DEFINE i zamenu `&` promenljivih, VARIABLE i bind vrednosti, PROMPT, završetak PL/SQL bloka sa `/` i SHOW ERRORS. Negativnom probom potvrditi blokadu pogrešne baze i korisnika. Pregledati i SP2 greške.
- U repozitorijumu ostaviti svih pet `__UNCONFIRMED__` vrednosti u svakoj od šest skripti. Samo u odobrenim izvršnim kopijama uneti proverene vrednosti iz matrice. Za svaki korak proveriti i korisnika i šemu. Zadržati sve zaštite.
- Pokretati pojedinačno, celu skriptu preko F5. Zabranjeno izdvajanje DDL-a preko F9. Ako klijent ne podržava kontrole, obustaviti i posebno potvrditi SQL*Plus ili SQLcl. Sačuvati zaseban zapis svakog koraka. Greška, upozorenje o kompilaciji ili neusaglašen rezultat zaustavlja sledeći korak do razjašnjenja.

## Redosled instalacije i kriterijumi prolaza

Koraci 1–3 pripadaju istom terminu uz neprekidnu zabranu upisa. Za svaki nov ili izmenjen programski objekat proveriti VALID i USER_ERRORS, za trigere i ENABLED. Posle svakog koraka uporediti novonastale INVALID objekte sa početnim stanjem. Evidentirati očekivanu privremenu invalidaciju zavisnih objekata i potvrditi njihovu revalidaciju pre puštanja.

1. **01_pi_pi.sql** kao PGI. Proveriti nevidljivi ID_PI_PI NUMBER(19), PI_PI_ID_SEQ, PI_PI_BI i PI_PI_PK. Početni broj redova mora biti jednak ukupnom broju posle izmene, broju popunjenih ID i broju različitih ID. PK ENABLED/VALIDATED i indeks VALID.
2. **02_pi_dd.sql** kao PGI. Ponoviti iste kontrole za ID_PI_DD, PI_DD_ID_SEQ, PI_DD_BI i PI_DD_PK. Proveriti osam vidljivih kolona iz matrice Forms prava, oba nevidljiva ID, indeks PI_DD_ID_PI_PI_IND i odsustvo veza bez izvora. ID_PI_PI ostaje nullable. Za eventualnu posebnu dopunu prvo utvrditi poslovni ključ i broj nultih, jednoznačnih i višeznačnih kandidata, uključujući ponovljene prenose.
3. **SLANJE_POGIZV** kao PGI. Kompajlirati samo odobreno izmenjeno produkcijsko telo uz očuvanje specifikacije. Potvrditi mapiranje iz [pregleda stanja](STATUS_20261231.md), odsustvo TEST funkcije i ispravnost zavisnih objekata. Prenos ostaje zaustavljen do kontrolisane probe.
4. **03_existing_table_grants.sql**. Potvrditi postojeće role i prava, posle skripte proveriti kolonske UPDATE grantove za tri Forms role i TED prema matrici.
5. **04_pi_mm_lock.sql**. Proveriti kolizije imena, direktan REFERENCES i roditeljske ključeve. Potvrditi PK (PERIOD, ID_S_KOM), FK ka S_KOM, PGI_KOR i TED.TIS_USERS, PK indeks i tri pomoćna indeksa, praznu tabelu i SELECT za TED.
6. **05_preparation_history.sql**. Proveriti prazne PI_DD_HIST i PI_DDD_HIST, po jedan PK indeks i IND1–IND3 po tabeli, LOB parametre i izraze indeksa.
7. **06_history_sequences_triggers.sql**. Proveriti PI_DD_HIST_SEQ, PI_DDD_HIST_SEQ, PI_DD_HIST_BI i PI_DDD_HIST_BI, MAXVALUE 9999999999999999999 i prava TED.
8. **PI_MM_LOCK_PR**. Na TEST potvrđena su sva četiri direktna SELECT prava PGI. Na PROD je SELECT na TED.TIS_USER_SIFRE već dodeljen. Tek uz odobrenje kao TED dodeliti preostala nedostajuća prava iz [matrice](STATUS_20261231.md) na TIS_USERS, TIS_ROLE_USER i TIS_ROLES. Potvrditi direktne grantove. Vratiti se u proverenu PGI sesiju, instalirati specifikaciju pa telo. Potvrditi ugovor ispod pre zasebnog EXECUTE granta za TED.
9. **Zavisnosti pogleda**. Potvrditi S_MRC, S_VRPD, V_S_OB, TED.TD_NAZIVI i PI_TRAJANJE.VREME_DHM i potrebne privilegije. T4_MRC_ZA_DAN i PI_T4_MM_V su identični na TEST i PROD. Izostaviti obe reinstalacije. Proveriti vezu PI_DD sa S_MRC po izvornoj vremenskoj vrednosti DATIZV i odgovarajućem MRC.
10. **PI_MM_PRIP_V**. Kao PGI primeniti pregledani TEST CREATE OR REPLACE VIEW bez DROP VIEW. Proveriti VALID i svih 85 kolona, dodeliti SELECT korisniku TED i potvrditi čitanje pod TED.
11. **PI_T4_MM_PRIP_V**. Ponoviti isti postupak bez DROP VIEW za 17 kolona, uključujući SELECT grant i proveru pod TED. Pre svakog povratka u PGI sesiju ponovo proveriti identitet.
12. **PI_MM_V**. Pre zamene sačuvati definiciju, javni sinonim i grantove. Potvrditi sa vlasnikom podataka da je PUBLIC pristup svih deset novih kolona prihvatljiv. Bez potvrde zaustaviti korak. Poređenje TEST i PROD potvrđuje ista imena i redosled prvih 117 kolona, nepromenjene spojeve, filtere i sortiranje. Kao PGI primeniti odobreni TEST CREATE OR REPLACE VIEW sa deset dodataka i FUP korekcijom za TRAFO_ID. Bez DROP VIEW i bez ponovnog kreiranja javnog sinonima ili ponavljanja postojećeg granta.
13. **postcheck.sql**. Razdvojiti PGI i TED sekcije prema vlasniku sesije. Ponoviti brojanja, proveru nepostojećih izvora, praznih tabela zaključavanja i istorije pre prvog upisa, statuse, greške i zero-row čitanja. Dodatno proveriti izveštajne kolone i prava paketa koja postcheck ne pokriva.

### Kontrolna lista za prihvatanje

Dopunske kontrole evidentirati odvojeno od rezultata postcheck.sql. Za svaku stavku upisati vreme, izvršioca, dokaz i ishod. Nepotvrđena stavka zadržava blokadu puštanja.

- [ ] Pre 01 potvrđeni svi uslovi termina, uključujući bekap, povratak, pauzu upisa, identitet, klijent i odobrenja.
- [ ] Posle 01–03 sačuvani brojevi redova i svi jedinstveni ID, potvrđene izvorne veze gde postoje, VALID telo prenosa i prava prema matrici.
- [ ] Za PI_MM_LOCK, PI_DD_HIST i PI_DDD_HIST potvrđeni tipovi i BYTE semantika prema TEST, indeksi VALID i odgovarajuća CHECK/FK/PK ograničenja ENABLED/VALIDATED. Izrazi funkcijskih indeksa odgovaraju SYS_EXTRACT_UTC("DATIZM").
- [ ] USER_LOBS za STARA_VREDNOST i NOVA_VREDNOST na obe istorijske tabele vraća četiri očekivana zapisa sa SECUREFILE = NO. Provereni i CHUNK, RETENTION i tablespace prema 05.
- [ ] Obe istorijske sekvence imaju 19 devetki za MAXVALUE. Trigeri VALID i ENABLED. Nema novih INVALID objekata ni grešaka kompilacije. Nove tabele prazne pre probnih upisa.
- [ ] Potvrđena direktna prava PGI prema odobrenju, EXECUTE za TED na paketu i prava TED na zaključavanju i istoriji prema matrici.
- [ ] Upoređeni nazivi, redosled i tipovi kolona pripremnih pogleda sa TEST (85 i 17). Oba SELECT granta TED i zero-row čitanja uspešni.
- [ ] PI_MM_V ima 127 kolona. Prvih 117 zadržava imena i redosled, dodaci 118–127 odgovaraju ugovoru. Proveriti primere sa i bez TRAFO_ID prema odobrenoj FUP logici, broj redova, ključeve, filtere i redosled.
- [ ] Javni sinonim i grant očuvani. Uz DBA proveriti cilj sinonima i PUBLIC grant, zatim pod odobrenim nalogom bez drugih prava na pogled potvrditi zero-row projekciju deset novih kolona preko sinonima. Rezultat mora odgovarati odobrenom obimu pristupa.
- [ ] T4_MRC_ZA_DAN i PI_T4_MM_V ostali VALID i neizmenjeni. T4 rezultati za isti presek odgovaraju početnom stanju.

### Ugovori za pregled izvora

- [Autorizacija](../../AUTHORIZATION_SPECIFICATION.md) i [mesečna priprema](../../MONTHLY_REPORT_SPECIFICATION.md). PI_MM_LOCK_PR treba da koristi AUTHID DEFINER bez internog COMMIT ili ROLLBACK. ACQUIRE_LOCK prima P_PERIOD DATE (prvi dan meseca) i P_ID_USER INTEGER, vraća P_LOCK_TOKEN VARCHAR2. HEARTBEAT, CHECK_LOCK i RELEASE_LOCK primaju isti token kao ulaz. Zaključavanje pokriva sve tačke meseca i komisije, važi pet minuta uz heartbeat na 30 sekundi. Proveriti ponovno određivanje profila pri preuzimanju, obnovi i proveri, vlasnika, token i istek. CHECK_LOCK sa FOR UPDATE WAIT 5 ostaje u transakciji snimanja i istorije. Proveriti idempotentno oslobađanje za vlasnika, period i token i nakon opoziva prava.
- PI_MM_PRIP_V za T1–T3 mora očuvati puni ključ DATIZV, ID_S_TIPD, ID1, fizički i izvorni ID, izbor komisija, originale i korekcije. Proveriti API pravilo vidljivosti T3 za završene događaje i izuzetak poslednjeg dana. PI_T4_MM_PRIP_V koristi PI_DDD za tip 4 sa MRC, TEKST i OPIST4. API nema fizičkih stavki za T4.
- Prema [planu komisijskog prikaza](../../MONTHLY_REPORT_COMMISSION_VIEW_PLAN.md) za PI_MM_V uporediti prvih 117 kolona i dodatke 118–127 redom ID_PI_DD, TRAJ_RAW, parovi ID_S_VRPD i NAZVRPD sa sufiksima _ZAM, _DV, _VNO, zatim TRAJ_DV i TRAJ_VNO. Proveriti FUP, TRAJ, TRAJ_EXCEL, T3, duplikate S_VRPD po ID i ID_S_TIPD bez STATUS filtera i očuvanje redova. ID2 i vreme početka nisu dokaz jedinstvenosti.
- Uporediti pre i posle za komisije 0–8, uključujući poslednji dan, brojače, grupisanje, grafikone, detalje i PDF. Razlikovati fizičke redove i događaje. PDF direktno spaja PI_DDD i PI_DD po punom ključu. Proveriti originalne i efektivne vrednosti, prikaz 00:00, dodatno trajanje VN/DV i izostavljanje napomena komisija.

## Kontrolisano puštanje uz zasebno odobrenje

1. Pre otvaranja saobraćaja izvršiti kontrolisani Forms smoke test prenosa, prikaza, unosa i korekcija prema zasebnom odobrenju operativnog tima. Proveriti ID i izvorne veze, dostupnost i integritet poslovnih podataka. Proveriti nove prazne history/lock tabele i sve referencijalne ključeve.
2. Uz pauziran PGI saobraćaj, objaviti sve backend instance sa identity binding ugovorom pre frontend verzije. Potvrditi login/refresh/logout, CORS preflight, HTTPS cookie ponašanje, identity mismatch i sva GET čitanja T1–T4 i pojedinačne istorije. Kontrolisani SAVE/lock smoke zahteva unapred odobren poslovni postupak. Proveriti reverse proxy kanonizaciju /sheme/, PGI base, SPA fallback i zaštitu poverljivih URL/tela u logovima.
3. Zadržati R01–R07 i PRE-01–PRE-03, odloženi Oracle cancellation, optimističku kontrolu zbog Forms-a. Aktivirati pristup tek nakon odobrenja postcheck-a.

Proveriti na kontrolisanom prenosu izvorni ID i sve tri početne vrednosti vrste događaja. Potvrditi pristup PDF-u i kroz proxy i direktno, odbijanje neprijavljenih korisnika i korisnika bez PGI prava i no-store ponašanje. Proveriti i postojeće kontrole A29.4 i A36.

## Prekid i oporavak

Zadržati zabranu upisa. DDL implicitno potvrđuje promene, a 01 i 02 eksplicitno potvrđuju popunu ID. Klijentski ROLLBACK pokriva samo otvorenu transakciju. Ako je migracija delimična, sačuvati log, uporediti stvarne kolone, sekvence, trigere, indekse, constraints i broj NULL/duplikata. Ne resetovati sekvence ili ponavljati završene korake. Ako je UPDATE već potvrđen, zadržati dodeljene ID; ako nije, proveriti NULL i stanje sekvence. DBA i vlasnik odobravaju tačno ciljanu nastavnu skriptu ili obnovu iz odobrenog bekapa. Pri vraćanju pogleda prethodno obezbediti kompatibilne aplikacione verzije. Ponoviti sve relevantne provere pre vraćanja saobraćaja.

### Oracle reference

SQL*Plus WHENEVER SQLERROR reacts to SQL/PLSQL errors, but not every SQL*Plus command error. Confirm the client recognizes SET/DEFINE/WHENEVER and review its output for SP2 errors before any approved migration. A failed compilation may still have created an invalid object; the explicit VALID/ENABLED check is therefore required.

- [WHENEVER SQLERROR](https://docs.oracle.com/en/database/oracle/oracle-database/21/sqpug/WHENEVER-SQLERROR.html)
- [SQL*Plus SET variables](https://docs.oracle.com/en/database/oracle/oracle-database/26/sqpug/SET-system-variable-summary.html)
- [Oracle invisible columns](https://docs.oracle.com/en/database/oracle/oracle-database/26/admin/managing-tables.html)

Postcheck.sql je read-only završni pregled. Očekuje se total = populated = unique za oba nova fizička identifikatora, bez nedozvoljenih izvornih veza, bez novih INVALID objekata, prazne nove history/lock tabele pre otvaranja saobraćaja i uspešni zero-row SELECT upiti pod TED. Očuvati poređenje sa početnim popisom i metapodacima iz inventory.sql. Efektivni UPDATE/INSERT/EXECUTE potvrditi iz grantova i aktivnih rola, a stvarne mutacije isključivo zasebno odobrenim smoke postupkom.

Preflight 04 sada dodatno zahteva dokaz direktnog REFERENCES granta, na nivou kolone ID ili cele TED.TIS_USERS tabele, i proverava kolizije naziva ograničenja. 05 proverava kolizije naziva istorijskih ograničenja. Ne dodeljuje nova prava automatski. Oracle dokumentacija potvrđuje implicitni commit DDL-a i razlike LOB storage tipova, a stvarni DDL iz oba okruženja ostaje neophodan.
- [COMMIT](https://docs.oracle.com/en/database/oracle/oracle-database/19/sqlrf/COMMIT.html)
- [Oracle LOB storage](https://docs.oracle.com/en/database/oracle/oracle-database/19/adlob/using-oracle-LOBs-storage.html)
