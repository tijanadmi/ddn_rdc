# PGI – analiza pripreme mesečnog izveštaja

## Kontekst
Migracija Oracle Forms funkcionalnosti u postojeći Go/Gin backend `ddn_rdc` i React/Vite frontend `tis_frontend` (PGI aplikacija `apps/pogonski-izvestaj`). Postojeći pregledi, Excel i PDF ostaju nepromenjeni u prvoj fazi. Oracle 19c, servisni nalog TED, poslovna šema PGI.

## Poslovni model
PI_DD predstavlja pojedinačne redove događaja; PI_DDD predstavlja grupu sa ključem (DATIZV, ID_S_TIPD, ID1). Veza je 1:N, bez pretpostavke da je ID1 globalno jedinstven. DATIZV je datum izveštaja, ne nužno datum početka događaja. PI_DDD sadrži TEKST, KOM1–KOM8, OPIST4. PI_DD sadrži OPIS i detalje događaja. Izbor grupe je trostanje: 1 izabrano, 0 razmotreno ali nije izabrano, NULL/prazno nerazmotreno. Proveriti postojeće vrednosti razmaka pre normalizacije i sačuvati kompatibilnost sa izveštajima.

Forms učitava sve grupe za period i tačku, sortira DATIZV, ID_S_TIPD, ID1, ID2, VREPOC. RBR je izvedeni redni broj grupe, prikazan na prvom redu. STAV je izbor aktivne komisije za događaj, prikazan na svim stavkama; KOMPOM je privremena vrednost do commit-a. Ostale komisije su vidljive. PREKONTROLIŠI samo broji redove; web automatski prikazuje broj grupa i redova. Dugme TEKST otvara veći editor. T1 ima akciju za pregled tačaka 1–3 po objektu; preciznu semantiku izmene kroz taj ekran još proveriti.

Forms PI_DDD PRE-UPDATE zahteva neprazan TEKST; PI_DD PRE-UPDATE proverava DATIZV, ID_S_TIPD, VREPOC, OB_ID, ID1_S_GRUZR, ID1_S_UZROK i za šifre vrste 1/5 postavlja kraj na početak i trajanje 00:00. Ne prenositi automatski promenu originalnog trajanja u komisijske korekcije. OPIS i TEKST nisu ista kolona; Forms upozorava na usaglašavanje, ne pretpostavljati automatsku sinhronizaciju.

## Obim
T1 ispadi i kvarovi; T3 duži kvarovi; T4 problematika pogona mreže. T2 uključenja/isključenja obuhvaćena su čitanjem mesečne pripreme. Ostale tačke van obima (ID 10 ima šifru A – sopstvena potrošnja). T1/T2 vreme HH:MM, T3 puni datum i vreme, trajanje DD:HH (npr. 1085:13). T2 koristi grupu razloga i razlog umesto uzroka; T4 samo grupu, MRC, TEKST i OPIST4.

## Identifikatori i prenos
PI_PI.ID_PI_PI i PI_DD.ID_PI_DD su novi tehnički identifikatori NUMBER(19) INVISIBLE, sa zasebnim sekvencama, insert triggerima i PK. PI_DD.ID_PI_PI je nullable referenca na izvorni fizički red PI_PI. Istorijski redovi ne moraju imati vezu sa izvorom. ID_SEQ, ID_DOG_SMENE, ID_STAVKE nisu univerzalni jedinstveni ključevi. Događaj može biti prenet na više datuma; tehnički ID nije globalni ID događaja. SLANJE_POGIZV.PRENOS_PI_DD izmenjen radi prenosa izvornog ID; završni test korisnica radi. Ne menjati postojeću logiku dopuna i prenosa.

## Čitanje
PGI.PI_MM_PRIP_V direktno spaja PI_DD i PI_DDD po ključu grupe, obogaćuje šifarnicima, sadrži tehničke ID, originalne podatke, KOM1–8, OPIS/TEKST i komisijske korekcije. Bez filtera izbora i perioda, bez SYS_CONTEXT; T4 isključena. PGI.PI_T4_MM_PRIP_V čita PI_DDD za ID_S_TIPD=4 i koristi T4_MRC_ZA_DAN. Postojeći PI_DD_V, PI_MM_V, PI_T4_MM_V ostaju netaknuti. Novi view trenutno ne sadrži sve detalje zaštite; po potrebi poseban upit. FUP privremeno koristi PI_DD_V logiku (TRAFO_ID => TR), dok PI_MM_V u određenim slučajevima daje DV; poslovna potvrda potrebna. INNER JOIN proveren za referentni period, proveriti siročad za druge periode.

Repository čitanje za 91.3.B projektuje svih 85 kolona PI_MM_PRIP_V i svih 17 kolona PI_T4_MM_PRIP_V. STATUS_GRUPE, DATPRI_GRUPE i DATIZM_GRUPE su grupni podaci. Kod T4, STATUS, DATPRI i DATIZM pripadaju događaju. Kod T1–T3 istoimeni podaci pripadaju fizičkoj stavci. Pun TEKST CLOB ostaje deo svake Oracle projekcije, a Go ga grupiše jednom po događaju. Na EMSDB19CTEST pod TED nalogom potvrđeno je 12 integracionih slučajeva, uključujući prazan T2, CLOB duži od 4000 karaktera u oba view-a i ćirilični fragment za T1 u oktobru 2010. Najteži izmereni slučaj bio je T2 u maju 1999. sa 2661 stavkom, oko 4,824 s repository čitanja i 3902208 bajtova JSON-a. Zadržava se kompletan mesec za jednu tačku, uz lokalnu React paginaciju po celim grupama. HTTP provera 91.3.D potvrdila je broj grupa i stavki za mart 2020. i četiri velika istorijska slučaja. Najduži posmatrani HTTP zahtev bio je T2 za maj 1999. (5048,3114 ms). Početne performanse su prihvaćene uz zadržavanje postojećih SQL upita. U 91.6 realizovani su lokalno filtriranje i paginacija po grupama, indikator učitavanja i TanStack Query keširanje. Ponovo oceniti performanse sa React formom, uključujući veličinu HTTP odgovora i renderovanje. [Završna merenja i ograničenja](MONTHLY_REPORT_PROGRESS.md#913b7--završni-rezultati)


### Poseban Forms uslov za T3

Za T3 se završene stavke (VREZAV IS NOT NULL) prikazuju za ceo izabrani mesec, a otvorene samo kada njihov DATIZV pripada poslednjem danu tog meseca. Zaglavlja nastaju grupisanjem samo vraćenih stavki. Prethodno mesečno čitanje nije imalo ovaj dodatni uslov, pa je uključivalo otvorene stavke i iz ranijih dana. Direktni kontrolni SELECT-i sa ispravljenim uslovom nad PGI.PI_MM_PRIP_V vratili su 87 grupa/87 stavki za jun 1999, 16/18 za mart 2015. i 14/14 za mart 2020. Direktni SELECT nad PI_DD za mart 2015. potvrdio je 16/18, a broj grupa odgovara Forms prikazu. Repository primenjuje uslov na postojećem view-u. [Zapisnik korekcije](MONTHLY_REPORT_PROGRESS.md#916c0--forms-uslov-za-t3)


### Završeni read-only pregled

Radni pregled T1–T4 potvrđen je na poslovnom računaru u svetloj i tamnoj temi, uključujući promenu teme uz selekciju, splitter, lokalnu pretragu i paginaciju po grupama. Za VN i DV prikaz sadrži originalno i efektivno trajanje. Efektivna vrednost može poticati iz originala. Pre upisa ostaje da se razjasni kako identifikovati stvarno unetu korekciju. Ponovljeni Oracle i HTTP testovi potvrdili su T3 posle backend korekcije. [Rezultati zatvaranja 91.6](MONTHLY_REPORT_PROGRESS.md#916e--zatvaranje-read-only-faze)


## Identitet i prava

[AUTHORIZATION_SPECIFICATION.md](AUTHORIZATION_SPECIFICATION.md) definiše usaglašeni web model. Danas `getUserOptimized` koristi AD ime za legacy profile. Ciljno AD potvrđuje identitet, poslovni profil određuje pristup i pravo za konkretnu operaciju, uz centralnu rolu gde je usaglašena. Aktivni centralni nalog se razrešava po `AD_USERNAME`. Trajni `ID_USER` potiče iz `TED.TIS_USERS.ID`. `ID_KOR` je identifikator poslovnog profila, u PGI-u `PGI_KOR.ID`. Jedan AD nalog može imati više poslovnih šifara, na primer za dnevni i mesečni profil. Backend koristi aktivna mapiranja u `TED.TIS_USER_SIFRE`. Direktno polje `TIS_USERS.TIS_SIFRA` je nasleđeno. Promena `USERNAME` pripada zasebnoj migraciji.

Forms radi u kontekstu nasleđenog poslovnog korisnika i aktivne komisije. Web će za pripremu zahtevati aktivan centralni nalog, rolu `PGI`, aktivno mapiranje i tačno jedan odgovarajući profil iz `PGI_KOR` preko `SIFRA_PI`, sa `TIP_PRIV_PRIP = 'TEH'` i `TIP_IZV_M = '1'`. Komisija se razrešava preko `PGI_KOR.ID_S_KOM → S_KOM.ID`, uz `S_KOM.STATUS = 'A'` i šifru 1–8. Šifra komisije određuje dozvoljena polja. Odsutan ili višeznačan profil ne dozvoljava upis. `PGI_KOR.STATUS` se privremeno izostavlja zbog nekonzistentnih nasleđenih podataka. `TIP_AKC` je informativan, a T1–T10 i MRC nisu filteri pripreme. Ovlašćeni korisnici čitaju ceo izabrani mesec za jednu tačku i vide izbore svih osam komisija i komisijske korekcije.

## Zaključavanje i istorija

`PGI.PI_MM_LOCK` koordinira web sesije po prvom danu meseca i `ID_S_KOM`, nezavisno od tačke. Ista komisija ima jednu aktivnu sesiju čak i za istog korisnika, dok različite komisije mogu raditi paralelno. Lock nosi `ID_USER` vlasnika, `ID_KOR` poslovnog profila i Oracle `LOCK_TOKEN` konkretne sesije. Trajanje je 5 minuta uz heartbeat na 30 sekundi.

Forms nastavlja da radi mimo aplikativnog lock-a. Zato web pri čuvanju u istoj transakciji proverava lock, fizički zaključava poslovne redove, proverava originalne vrednosti polja koja menja i upisuje podatke i istoriju. Izmena nepovezanog komisijskog polja sama po sebi nije konflikt. Provera originala štiti od prepisivanja ranije Forms izmene. Kasniji Forms upisi i dalje slede postojeća Forms pravila.

`PGI.PI_DD_HIST` i `PGI.PI_DDD_HIST` čuvaju po jedan zapis za stvarno promenjeno polje, stare i nove vrednosti, obavezni `ID_USER`, poslovni `ID_KOR` i `ID_S_KOM`, vreme, izvor i zajednički `ID_OPERACIJE` za batch. Forms izmene nisu obuhvaćene ovim web mehanizmom. Obuhvat čitanja istorije ostaje otvoren. Testovi paketa su evidentirani u napretku, a Go transakcija i stvarni DDL/grantovi predmet su integracione provere.

### Otkazivanje Oracle acquire poziva

Na EMSDB19CTEST pod nalogom TED, originalni repository test sa rokom context-a od 1 s vratio je `service_unavailable` posle 6,0063261 s. Dijagnostička sonda je sa rokovima od 1, 2 i 3 s završila za približno 3,007 s, 6,009 s i 6 s. `V$SESSION` je potvrdio da konkurentna sesija čeka necommitovanu transakciju uz `enq: TX - row lock contention` i ostaje blokirana posle isteka context-a. Kašnjenje je u `ExecContext`. Eksplicitni rollback i čekanje na pool nisu glavni uzrok. Potvrđeni su zamenska fizička konekcija, prvi uspešan SQL upit, naknadni acquire/release i odsustvo zaostalih slogova.

Sonda koristi zasebnu testnu putanju sa dodatnim upitom za identitet sesije i završava rollbackom. Uzorkovanje `V$SESSION` pokazuje stanje Oracle sesije u trenucima uzorkovanja. Ne utvrđuje pojedinačne BREAK/RESET mrežne razmene ni tačan uzrok odloženog prekida. Hipoteza o fiksnih dodatnih pet sekundi nije potvrđena. Instalirani `ACQUIRE_LOCK` ne poziva `CHECK_LOCK` i nema eksplicitno čekanje od pet sekundi.

Odloženo otkazivanje se privremeno prihvata jer je u testiranim scenarijima potvrđen oporavak konekcije i čišćenje zaključavanja. Pre produkcije obavezno ponovo proceniti odziv i oporavak pri konkurentnom pristupu i uskladiti ih sa HTTP rokovima. [Kriterijumi testa i smernice za HTTP i frontend](MONTHLY_REPORT_SPECIFICATION.md#otkazivanje-acquire-poziva)

Završno izvršavanje korigovanog testa na EMSDB19CTEST pod nalogom TED potvrdilo je odloženi povratak i uspešan oporavak. Uz rok context-a od 1 s repository se vratio posle 6,0077528 s sa kategorijom `service_unavailable`, bez čekanja na pool. Test je prošao za 6,11 s uz očekivano upozorenje preko 4 s. Završna SQL kontrola nije našla slogove za januar–april 2099. Faza 91.4.B je završena. Sledeća je 91.4.C za HTTP handlere i rute zaključavanja. [Završna verifikacija](MONTHLY_REPORT_PROGRESS.md#završna-verifikacija-i-zatvaranje-914b)

### HTTP zaključavanje mesečne pripreme

Četiri autentifikovana endpointa za status, acquire, heartbeat i release realizovana su u commitu `9a467935ace7b5ce37f03c0fb3e9c040e11e8a39`. Server određuje identitet i komisiju. Release proverava aktivan centralni nalog i ostaje dostupan vlasniku nakon gubitka PGI prava. Token se vraća samo posle uspešnog acquire commita. Aplikativni HTTP sloj pre Gin obrade odbija sumnjive URL varijante i nezavisno proverava naziv query parametra `lockToken`. Dekodiranje služi klasifikaciji i ograničeno je na osam slojeva i 16 KiB za vrednosti kojima je potrebno dodatno dekodiranje.

Faza 91.4.C završena je nakon prolaza svih 75 izolovanih HTTP podtestova i kompletnih Go provera na poslovnom računaru. Provera HTTP endpointa sa stvarnom Oracle testnom bazom završena je u fazi 91.4.D. Pre produkcije ostaju obavezne ponovna procena odloženog Oracle otkazivanja i provera zaštite poverljivih podataka u logovima eventualnog reverse proxy-ja. [HTTP ugovor](MONTHLY_REPORT_SPECIFICATION.md#http-ugovor-za-zaključavanje) · [Rezultati provera](MONTHLY_REPORT_PROGRESS.md#914c--završna-http-verifikacija)

Svih 11 provera faze 91.4.D prošlo je. Manuelne HTTP provere potvrdile su status, acquire, ponovni acquire, heartbeat, odbijanje pogrešnog tokena, release i idempotentnost. Automatizovani test na poslovnom računaru 7.12.2026. potvrdio je da različiti korisnici iste komisije ne mogu istovremeno zaključati isti mesec i da različite komisije mogu držati nezavisna zaključavanja. Nezavisna SQL kontrola za januar–maj 2099. vratila je nula redova. Oracle Forms i dalje radi mimo web zaključavanja, pa faza čuvanja mora proveriti originalne vrednosti polja koja menja.

Faze 91.4.D i 91.4.E su završene, čime je zatvorena faza 91.4. Sledeća je 91.5 – čuvanje izmena i istorija promena, nakon usaglašavanja specifikacije. [Završni rezultati](MONTHLY_REPORT_PROGRESS.md#914d--http-integracija-sa-oracle-testnom-bazom)

## DOC01 — Утврђена правила оригиналног дневног Oracle Forms извештаја

Ово је евиденција до сада прегледаних правила за будући дневни извештај. Тела процедура dat_dog и poc_zav нису анализирана. Потврђено је њихово позивање у наведеним гранама.

| Тачка | Правила оригиналног Forms-а |
|---|---|
| T1 | Позивају се dat_dog и poc_zav. TRAJ користи UZMI_DAT_DEO са CM, TRAJ1 са DC. Кад VREZAV није унет, ZAV_PP, TRAJ и TRAJ1 постављају се на NULL. |
| T2 | ZAV_PP може бити NULL или P. Уз VREZAV користе се dat_dog и poc_zav. TRAJ користи UZMI_DAT_DEO са CM. У прегледаним PRE-INSERT и PRE-UPDATE тригерима није утврђено експлицитно ресетовање трајања без VREZAV. |
| T3 | TRUNC(VREPOC) је пре дана извештаја. Ако постоји VREZAV, крај је најмање дан после почетка и TRAJ се рачуна до VREZAV. За отворен догађај рачуна се до TRUNC(датум извештаја + 1). Користи се UZMI_DAT_DEO са DC. |

PGI.PI_TRAJANJE.UZMI_DAT_DEO користи интервал између timestamp вредности. CM даје укупан број сати и двоцифрене минуте. DC даје укупан број дана и двоцифрене сате. Неисправни улази могу дати NULL. На историјским подацима за новембар 2020. потврђени су отворени догађаји са попуњеним оригиналним трајањем. Месечна припрема приказује ту вредност.

Ручна месечна корекција примењује засебна правила DEF06. Она не мења изворно трајање и не позива прерачун дневног Forms извештаја. Одступање старог T3 fixture-а је питање тестних података.

У 91.7.G.2 будући T3 fixture-и прате описано правило Forms-а. Група 93 траје 01:02, а обе отворене групе 02:00 до поноћи после датума извештаја. Видљиве су групе 93 и 94. CREATE проверава резултат функције пре DML-а. Ово је провера fixture-а. Апликација наставља да приказује постојеће трајање из базе.

## 91.7.G.3 — налази од 14.12.2026.

Радни Oracle циклус је потврдио историјски март 2020. (57/80, 0/0, 14/14, 13/0), као и нови јулски fixture (1/2, 1/1, 2/2, 1/0). CREATE из G.2 одбијен је пре уписа због редоследа аргумената UZMI_DAT_DEO. Локална TOAD исправка је потврдила редослед крај–почетак и оригинална трајања 1:02, 2:00, 2:00. Трајна исправка у fixture SQL-у и Go инвентару покрива оба резервисана периода. Правила продукционог уписа корекција остају засебна.

### 91.7.G.3 — потврда на EMSDB19CTEST, 15.12.2026.

Оригинална T3 трајања `1:02`, `2:00`, `2:00` потврђена су директним позивом `PGI.PI_TRAJANJE.UZMI_DAT_DEO` за свих шест јунских и јулских сценарија. CREATE и VERIFY прошли су из репозиторијумске верзије `fixture.sql`, без локалних корекција имплементације. Видљиви су затворени догађај и отворени догађај последњег дана. Ранији отворени догађај остаје изван T3 приказа.

Read-only CHECK_PURGE је за синтетички UUID вратио тачан разлог `unused history identity exception`. Позитивна провера са четири стварна UUID-а и редовним одобрењем прошла је. Независни TED снимци подударају се у приказаним вредностима. Поређење групних CLOB-ова обухватило је NULL/CLOB стање и дужину. Легитимни нестандардни аутор остаје покривен успешним CLEANUP-ом од 14.12.2026. Тог аутора нисмо поново проверавали у циклусу 15.12.2026. Оба fixture-а су CLEANED AND VERIFIED. [Oracle runbook](oracle/monthly-preparation-save/README.md)
