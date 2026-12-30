# Zbirni pregled WEB istorije mesečnog pogonskog izveštaja

Status 30.12.2026. Plan i poslovne odluke su odobreni. Faza 2 obuhvata backend. Dopunjen je odgovor liste izborom komisija i identifikatorom ID2. Izvršna provera dopunjenog SQL-a na Oracle TEST ostaje otvorena.

## Faza 2 – ugovor za pregled

Fizičke stavke se grupišu u dnevnom izveštaju. U mesečnoj pripremi pripadnost je fiksirana. Komisije menjaju izbor i dozvoljene podatke. DDL u docs/oracle/monthly-preparation-production/05_preparation_history.sql i upis u piMMPreparationSave.go potvrđuju da PI_DD_HIST nosi samo ID_PI_DD kao vezu sa stavkom. Puni ključ čuva PI_DDD_HIST za grupu. Pojedinačna istorija zahteva postojanje vidljive stavke u pripremnom pogledu i za nestalu stavku vraća 404. Zbirni pregled izostavlja takve stavke i njihove izmene iz liste i brojača. Ne rekonstruiše ranije grupe.

Implementirane su obe GET rute iz odeljka 3. Za pristup su potrebni autentifikacija, PGI rola, važeći profil pripreme i zaglavlje X-PGI-Preparation-Identity. Brojevi filtera su kanonski decimalni zapisi bez vodećih nula. ID vrednosti ostaju stringovi. Za prvu stranicu izostaviti cursor. Za nastavak poslati nextCursor uz iste filtere. Oba brojača važe za ceo filtrirani skup pre kursora.

- `zaglavlje.izabraneKomisije` je niz svih trenutno izabranih šifara kao stringova u redosledu 1–8. Za isti ključ DATIZV, tačka, ID1 uzimaju se vrednosti KOM1–KOM8 jednake '1' iz PI_MM_PRIP_V ili PI_T4_MM_PRIP_V. Filter komisija bira događaje i ne sužava niz. Na primer za komisija=4 u odgovoru mogu biti ["2","4","8"]. Izvor je trenutni događaj, uključujući događaje bez WEB istorije.
- `stavke[].id2` je izvorni ID2 iz PI_MM_PRIP_V u obliku decimalnog stringa ili JSON null. Broj se ne popunjava rednim brojem prikaza. Za identitet stavke i zahtev za pune vrednosti i dalje se koristi idPiDd. T4 nema stavke.
- Oba polja dolaze iz istog SELECT upita liste. Parametri obe rute, odgovor detalja, brojači i kursor ostaju isti.
- totalGroups broji izabrane vidljive događaje. groupsWithHistory broji one sa bar jednom vidljivom WEB izmenom zaglavlja ili stavke.
- dogadjaji je prazan niz kada stranica nema rezultata. operacije je prazan niz kada događaj nema WEB istoriju. Kod greške ceo zahtev vraća odgovarajući HTTP status iz odeljka 3 bez parcijalnih podataka.
- Stavke su sortirane po ID2, VREPOC i ID_PI_DD. `stavke[].red` donosi poslovna polja iz PI_MM_V za detaljne redove T1–T3. Polja vrepoc, vrezav, trajnje, effective_traj, ob_sif, naz_ob, polje_trafo, effective_vrpd, effective_naziv_vrpd, weather_conditions, uzrok i razlog prate mesečni izveštaj. ResolveMonthlyReportValues primenjuje komisijske korekcije.
- `zaglavlje.opis` sadrži TEKST_EXCEL poslednje vidljive stavke ili TEKST iz PI_T4_MM_V za T4. T4 ima MRC i prazan niz stavki. Isti SELECT povezuje redove stranice po punom ključu događaja i za T1–T3 po ID_PI_DD. Korisnik se prikazuje po imenu bez zamene korisničkim identifikatorom.
- Za dužinu preko 256 Oracle jedinica iz DBMS_LOB.GETLENGTH vraća se ucitano=false i vrednost=null. Za Oracle NULL važi ucitano=true, stanje=null kao string i duzina=null. EMPTY_CLOB ima stanje=empty, duzina=0 i prazan string. Za šifre vrste događaja naziv je opcioni podatak. Detalj vraća kompletan par prethodno i novo prema PreparationHistoryValues.
- Lista koristi jedan SELECT sa zajedničkim skupom vidljivih stavki i grupa. Rang 21 služi samo za kursor. Poseban SELECT za detalj iznova proverava izbor, pun ključ, T3 i fizički ID za stavku. Odeljak 4 je prvobitni nacrt. Merodavni SQL se nalazi u repository/oraclerepo/piMMHistoryReport.go.

Go build i vet prolaze. Pre proširenja projekcije za detaljne redove svih sedam Go paketa prošlo je sa TIS_ORACLE_TEST=0. Za završnu projekciju Windows Application Control (WAC) blokirao je izvršavanje testova cmd/api, internal/testsupport/preparationsave, pdf i repository/oraclerepo. Ponoviti go test ./... na dozvoljenom računaru. Provera izmenjenog SQL-a na EMSDB19CTEST je otvorena. Uporediti T1–T4 sa detaljnim izveštajima, uključujući opis, vrstu, trajanje i jedinstvenost stavki. Dostavljena provera na EMSDB19CTEST odnosi se na verziju pre dopune. Za jul 2099 uporediti niz komisija istog događaja u filterima 0 i 4 sa trenutnim KOM vrednostima, proveriti ID2 prema ID_PI_DD uključujući NULL i potvrditi oba brojača praznog rezultata. Posebno proveriti TIPD, prava na poglede, CLOB granice, rezultate brojača i plan izvršenja.

Polazne verzije (sinhronizovani main): backend `3d0fb07ffa2235795d401be7d183ae9fd6c72f8f`, frontend `d4cfe7eed6243ee3bf708a568d534854a39dc6b7`. Razvoj se planira na lokalnim granama `feature/pgi-monthly-history-report`.

## 1. Obuhvat i postojeće stanje

Zbirni pregled je read-only stranica mesečnog izveštaja. Prikazuje trenutno izabrane događaje, njihove fizičke stavke za T1–T3 i pripadajuću WEB istoriju. T4 ima samo grupnu istoriju. Period predstavlja DATIZV događaja, nezavisno od DATIZM istorijskog zapisa. Izmene drugih komisija ostaju vidljive za svaki dostupan događaj. Nema lock-a, save operacija, novih Oracle objekata ili promene prava izmena.

| Postojeći backend fajl | Značaj |
| --- | --- |
| models/preparation_history.go | Cilj istorije, kursor operacije, metapodaci vrednosti, puna vrednost, operacija |
| repository/preparation_history.go, repository/repository.go | PreparationHistoryReader i zajednički repository ugovor |
| repository/oraclerepo/piMMPreparationHistory.go | Provera vidljivosti, WEB filter, grupisanje operacija, CLOB stanje, nazivi polja i šifarnici |
| cmd/api/piMMPreparationHistory_handlers.go | GET /mesecni/priprema/istorija i /mesecni/priprema/istorija/vrednosti, validacija i greške |
| cmd/api/piMMPreparationIdentity.go, pgi_authorization.go, pgi_report_authorization.go, authorization.go | Ugovori identiteta i autorizacije pripreme i izveštaja |
| repository/oraclerepo/failure.go | GetPiMMByParams i paginirana varijanta, PI_MM_V, komisijski izbor, fizički ID, puni datum |
| repository/oraclerepo/t4mm.go | PI_T4_MM_V, komisijski izbor i grupni podaci |

Pojedinačna istorija trenutno vraća 20 celih operacija za jednu ciljnu grupu ili jednu stavku, sa kursorom vremena i ID_OPERACIJE. Puni stari i novi CLOB čitaju se naknadno preko LOB lokatora, uz eksplicitna stanja null/empty/content. Postojeće čitanje koristi LEFT JOIN na TED.TIS_USERS i PGI.S_KOM; nedostajući šifarnik ne uklanja istorijski zapis. Nazivi vrsta događaja se razrešavaju preko S_VRPD prema tački i šifri. Poslovni nazivi polja su centralizovani u historyField. Ove mehanizme treba ponovo koristiti.

PI_DDD_HIST sadrži DATIZV, ID_S_TIPD, ID1, dok PI_DD_HIST vezuje istoriju samo za ID_PI_DD. Obe tabele imaju sopstveni ID istorijskog sloga, ID_OPERACIJE, ID_USER, ID_KOR, ID_S_KOM, NAZIV_POLJA, STARA_VREDNOST, NOVA_VREDNOST, TIP_AKCIJE, DATIZM i IZVOR. Prema dokumentovanoj DDL definiciji DATIZM je TIMESTAMP(6) WITH TIME ZONE. ID_PI_DD i ID istorije prenose se kao decimalni stringovi. Tehnički ključevi se ne koriste kao naslovi u interfejsu.

Istorija stavke može se nedvosmisleno povezati sa njenom trenutnom grupom preko fizičkog ID-ja. Iz postojećeg PI_DD_HIST nije moguće rekonstruisati prethodnu grupu premeštene stavke niti pouzdano povezati obrisanu stavku čiji fizički slog više ne postoji. Obuhvat kompletnosti predlaže se za trenutno dostupne stavke i grupu; direktne Oracle Forms izmene nisu evidentirane ovim audit mehanizmom.

## 2. Poslovni skup i autorizacija

1. Izabrani mesec se određuje intervalom [prvi dan, prvi dan narednog meseca), bez TRUNC nad DATIZV.
2. Skup izabranih grupa izvesti iz PI_MM_V (T1–T3) i PI_T4_MM_V (T4) istim KOM kriterijumom kao postojeći mesečni izveštaj. Komisija 0 znači OR osam uslova KOMn = '1'. NULL, razmak i '0' nisu izbor. Pojedinačna komisija koristi samo njen KOMn. Ne koristiti istorijsko stanje KOM polja.
3. Grupni ključ je puni DATIZV do sekunde, tačka i ID1. Grupisanje se vrši po ključu, bez oslanjanja na sadržaj teksta, ID1 samostalno ili redni broj prikaza.
4. Komisijski filter određuje samo skup događaja. Istorija se čita sa IZVOR = 'WEB' svih autora i komisija; nema filtera po DATIZM ili autorovom ID_S_KOM.
5. Za T1–T3 prikazati istoriju zaglavlja i svih trenutno dostupnih fizičkih stavki grupe. Za T4 nema istorije fizičkih stavki, iako u osnovnoj tabeli može postojati tehnički PI_DD slog.
6. Predlog: uključiti i izabrane grupe bez ijedne WEB izmene, uz poruku „Нема евидентираних WEB измена“. Brojanje i paginacija tada predstavljaju broj dostupnih izabranih događaja.

### Razlika između prava izveštaja i postojeće istorije

Mesečni izveštaji zahtevaju aktivnog centralnog korisnika sa PGI rolom. Pojedinačna istorija dodatno koristi authorizeBoundPreparation, odnosno jedinstven važeći profil mesečne pripreme (ID_USER, ID_KOR, ID_S_KOM) i obavezni X-PGI-Preparation-Identity. Ta razlika mora biti očuvana. Predlog je da obe nove rute koriste postojeći stroži mehanizam istorije, bez posebnog prava izmene, lock-a ili ograničenja istorije na aktivnu komisiju.

Postojeća preparationHistorySource proverava pripadnost PI_MM_PRIP_V odnosno PI_T4_MM_PRIP_V. Za T3 dodatno zahteva završen događaj ili DATIZV poslednjeg dana meseca. Izveštaj i priprema zato ne moraju imati identičan skup. Predlog je presek izabranih grupa izveštaja i trenutno dostupnih grupa pripreme. Za detalje stavke ponovo proveriti njen fizički ID i T3 uslov. Time zbirna istorija ne proširuje postojeću vidljivost. Ako se poslovno očekuje uključivanje izabranih, ali nedostupnih grupa, potrebno je posebno dogovoriti prikaz zaglavlja bez istorije ili promenu pravila vidljivosti. Do tada ne čitati njihove istorijske slogove.

Na dashboardu dugme može biti vidljivo korisnicima sa PGI rolom; na odredišnoj stranici korisnik bez važećeg profila dobija jasnu poruku i mogućnost povratka. Backend ostaje konačni autoritet.

## 3. REST ugovor

Nove read-only autentifikovane rute:

- GET /mesecni/istorija?month=7&year=2099&komisija=0&tipd=0
- GET /mesecni/istorija/vrednosti?month=7&year=2099&komisija=0&tipd=0&datizv=2099-07-05T00:00:00&eventTipd=1&id1=1&obuhvat=stavka&idPiDd=1113002&idIstorije=305

Obe zahtevaju X-PGI-Preparation-Identity prema postojećem ugovoru. Ilustrativni identifikatori nisu referentni podaci testa. Parametri month, year, komisija, tipd obavezni su tačno jednom (tipd 0 = sve tačke, 1–4 pojedinačno; komisija 0–8). Year i period validirati kao u postojećoj pripremi, uključujući granicu decembra 9999. Odbiti nepoznate ili duplirane parametre, nekanonske decimalne ID-jeve, nevalidan puni datum i kursor. Fizički ID je obavezan za stavka, zabranjen za dogadjaj i T4. eventTipd označava stvarnu tačku događaja; mora odgovarati filteru ako je tipd različit od 0. DATIZV mora pripadati periodu.

Lista ima fiksnih 20 celih događaja po stranici, opcioni neprovidni cursor vezan za godinu, mesec, komisiju i tačku. Kursor nosi puni poslednji ključ i validira se pre SQL-a; ne predstavlja dokaz pristupa. Događaji su sortirani DATIZV, tipd, ID1 rastuće. Operacije unutar događaja su od najnovije ka najstarijoj po MAX(SYS_EXTRACT_UTC(DATIZM)), zatim binarnom ID_OPERACIJE; promene unutar operacije po obuhvatu, fizičkom ID-ju i ID-ju istorije. Jedan ID_OPERACIJE može obuhvatiti više događaja; grupiše se unutar svakog događaja. Operacija sa izmenama više stavki iste grupe ima jedno zaglavlje.

Primer predloženog odgovora (sintetički, skraćene kolekcije radi pregleda):

~~~json
{
  "period": {"month": 7, "year": 2099},
  "komisija": 0,
  "tipd": 0,
  "totalGroups": 1,
  "groupsWithHistory": 1,
  "pageSize": 20,
  "nextCursor": null,
  "dogadjaji": [
    {
      "kljuc": {"datizv": "2099-07-05T00:00:00", "tipd": 1, "id1": "1"},
      "zaglavlje": {"datumIzvestaja": "2099-07-05", "mrc": null, "izabraneKomisije": ["2","4","8"]},
      "stavke": [{"idPiDd": "9007199254740993", "id2": "3", "objekat": "DEMO", "pocetak": "08:00", "kraj": "09:00", "vrstaDogadjaja": "Испад"}],
      "operacije": [{
        "idOperacije": "11111111-1111-4111-8111-111111111111",
        "vreme": "2099-07-06T10:15:30.123456Z",
        "korisnik": "Демонстрациони корисник",
        "komisija": {"sifra": "2", "naziv": "ZAM"},
        "izvor": "WEB",
        "izmene": [{
          "obuhvat": "dogadjaj",
          "idIstorije": "31",
          "polje": "izborKomisije",
          "labela": "Избор комисије",
          "komisijaPolja": "2",
          "prethodno": {"stanje": "null", "duzina": null, "ucitano": true, "vrednost": null},
          "novo": {"stanje": "content", "duzina": 1, "ucitano": true, "vrednost": "1"}
        }, {
          "obuhvat": "stavka",
          "idPiDd": "9007199254740993",
          "idIstorije": "31",
          "polje": "napomena",
          "labela": "Напомена",
          "komisijaPolja": "2",
          "prethodno": {"stanje": "content", "duzina": 1, "ucitano": true, "vrednost": " "},
          "novo": {"stanje": "content", "duzina": 5800, "ucitano": false, "vrednost": null}
        }]
      }]
    }
  ]
}
~~~

Zaglavlje i prikaz stavki prilagoditi stvarnim T1–T4 poslovnim kolonama, uz postojeći resolver efektivnih vrednosti tamo gde se reprodukuje prikaz izveštaja. Za T4 koristiti datum i MRC. Zaglavlja predstavljaju trenutne poslovne podatke; audit vrednosti ostaju sirove istorijske vrednosti. Vreme promene je UTC sa šest decimala, prikaz u Europe/Belgrade kao u postojećoj istoriji. Oracle DATE događaja je lokalni datum i vreme bez konverzije vremenske zone.

Prazne kolekcije su [], nextCursor je null na poslednjoj/praznoj stranici. Broj grupa se računa pre granice kursora. Predlog je trenutni, konzistentni SQL snapshot za svaku stranicu; promena izbora događaja između stranica može promeniti ukupni broj, pa osvežavanje resetuje kursore. Kursor stabilnog ključa izbegava duplikate pri nepromenjenim ključevima. Nema garantovanog zamrznutog skupa kroz više HTTP zahteva.

Puni par vrednosti učitava se preko druge rute, sa istim kontekstom filtera i dodatnim identitetom događaja, obuhvatom, fizičkim ID-jem i ID-jem istorije. Server ponavlja sve provere pripadnosti i trenutnog izbora u istoj SQL naredbi kao čitanje. ID istorije može biti isti u različitim tabelama; obuhvat razrešava tabelu. Odgovor koristi postojeći PreparationHistoryValues oblik, npr. JSON null za Oracle NULL, "" za EMPTY_CLOB, " " za razmak, kompletan sadržaj za content, opcioni naziv šifre. Ne skraćivati puni sadržaj. Za zbirnu listu predlaže se inline prikaz kratkih vrednosti do 256 Oracle znakova i stanja/dužine dužih vrednosti, uz eksplicitno ucitano:false. Ako bilo koja vrednost para nije učitana, korisnik može učitati obe. Prazen CLOB se razlikuje od NULL i nije odsutna vrednost.

HTTP 200 za uspeh i prazan skup, 400 za parametre/kursor, 401 za neautentifikovanog/neaktivnog centralnog korisnika, 403 za profil/prava, 409 za nejednoznačan profil ili nepodudarnost identiteta (postojeći stabilni kodovi), 404 za nedostupnu grupu/stavku/istorijski slog, 503 za nedostupnost baze, 500 za neočekivanu grešku. Ponovo koristiti postojeće mapiranje istorije i autorizacije, uključujući otkazan context. Bez parcijalnog uspeha ili izlaganja Oracle grešaka.

Registracija u JWT grupi, obavezno identity binding, Cache-Control: no-store i postojeća zaštita od logovanja/redirect-a i recovery-ja. Proširiti klasifikaciju za nove kanonske putanje i sumnjive varijante, opt-in stabilne autorizacione kodove i stopCanceledPreparationRead. Sačuvati postojeći CORS i ugovore starih ruta. Identity header je potvrda konteksta, ne izvor prava.

## 4. SQL arhitektura

Izbor događaja i provera pristupa moraju biti set-based, pre učitavanja istorije. Predloženi kostur CTE koristi jedan bind po vrednosti (go-ora poziciono vezivanje), period sa ekskluzivnom gornjom granicom i numeričke ključeve unutar Oracle-a. Precizno potvrditi tip TIPD u PI_MM_V iz metapodataka pre konačne implementacije. Ovde je prikazano TO_NUMBER(TIPD) u projekciji; filter u implementaciji prilagoditi stvarnom tipu kolone.

~~~sql
WITH p AS (
    SELECT TO_DATE(:1,'YYYY-MM-DD') AS datum_od,
           TO_DATE(:2,'YYYY-MM-DD') AS datum_do,
           :3 AS komisija, :4 AS tacka
    FROM dual
), report_keys AS (
    SELECT v.datizv, TO_NUMBER(v.tipd) AS tipd, v.id1
    FROM pgi.pi_mm_v v CROSS JOIN p
    WHERE v.datizv >= p.datum_od AND v.datizv < p.datum_do
      AND v.tipd IN ('1','2','3')
      AND (p.tacka = 0 OR v.tipd = TO_CHAR(p.tacka))
      AND ((p.komisija = 0 AND
           (v.kom1='1' OR v.kom2='1' OR v.kom3='1' OR v.kom4='1'
            OR v.kom5='1' OR v.kom6='1' OR v.kom7='1' OR v.kom8='1'))
           OR (p.komisija <> 0 AND DECODE(p.komisija,
             1,v.kom1,2,v.kom2,3,v.kom3,4,v.kom4,
             5,v.kom5,6,v.kom6,7,v.kom7,8,v.kom8)='1'))
    UNION ALL
    SELECT v.datizv, v.id_s_tipd, v.id1
    FROM pgi.pi_t4_mm_v v CROSS JOIN p
    WHERE v.datizv >= p.datum_od AND v.datizv < p.datum_do
      AND v.id_s_tipd = 4 AND p.tacka IN (0,4)
      AND ((p.komisija = 0 AND
           (v.kom1='1' OR v.kom2='1' OR v.kom3='1' OR v.kom4='1'
            OR v.kom5='1' OR v.kom6='1' OR v.kom7='1' OR v.kom8='1'))
           OR (p.komisija <> 0 AND DECODE(p.komisija,
             1,v.kom1,2,v.kom2,3,v.kom3,4,v.kom4,
             5,v.kom5,6,v.kom6,7,v.kom7,8,v.kom8)='1'))
), candidates AS (
    SELECT datizv, tipd, id1 FROM report_keys
    WHERE id1 IS NOT NULL
    GROUP BY datizv, tipd, id1
), eligible AS (
    SELECT c.datizv, c.tipd, c.id1
    FROM candidates c CROSS JOIN p
    WHERE (c.tipd IN (1,2,3) AND EXISTS (
        SELECT 1 FROM pgi.pi_mm_prip_v v
        WHERE v.datizv=c.datizv AND v.id_s_tipd=c.tipd AND v.id1=c.id1
          AND (c.tipd<>3 OR v.vrezav IS NOT NULL OR c.datizv>=p.datum_do-1)
    )) OR (c.tipd=4 AND EXISTS (
        SELECT 1 FROM pgi.pi_t4_mm_prip_v v
        WHERE v.datizv=c.datizv AND v.id_s_tipd=c.tipd AND v.id1=c.id1
    ))
), boundary AS (
    SELECT TO_DATE(:5,'YYYY-MM-DD"T"HH24:MI:SS') AS datizv,
           :6 AS tipd, TO_NUMBER(:7) AS id1 FROM dual
), ranked AS (
    SELECT e.datizv, e.tipd, e.id1,
           ROW_NUMBER() OVER(ORDER BY e.datizv,e.tipd,e.id1) AS rn
    FROM eligible e CROSS JOIN boundary b
    WHERE b.datizv IS NULL OR e.datizv>b.datizv
       OR (e.datizv=b.datizv AND e.tipd>b.tipd)
       OR (e.datizv=b.datizv AND e.tipd=b.tipd AND e.id1>b.id1)
), page_keys AS (
    SELECT datizv, tipd, id1, rn FROM ranked WHERE rn<=20
), allowed_items AS (
    SELECT DISTINCT k.datizv, k.tipd, k.id1, k.rn, v.id_pi_dd
    FROM page_keys k
    JOIN pgi.pi_mm_prip_v v ON v.datizv=k.datizv
      AND v.id_s_tipd=k.tipd AND v.id1=k.id1
    CROSS JOIN p
    WHERE k.tipd IN (1,2,3) AND v.id_pi_dd IS NOT NULL
      AND (k.tipd<>3 OR v.vrezav IS NOT NULL OR k.datizv>=p.datum_do-1)
), audit_metadata AS (
    SELECT k.rn, k.datizv, k.tipd, k.id1, 'dogadjaj' AS obuhvat,
           CAST(NULL AS NUMBER) AS id_pi_dd, h.id AS history_id,
           h.id_operacije, SYS_EXTRACT_UTC(h.datizm) AS stamp,
           h.id_user, h.id_s_kom, h.naziv_polja,
           CASE WHEN h.stara_vrednost IS NULL THEN 'null'
                WHEN DBMS_LOB.GETLENGTH(h.stara_vrednost)=0 THEN 'empty'
                ELSE 'content' END AS old_state,
           DBMS_LOB.GETLENGTH(h.stara_vrednost) AS old_length,
           CASE WHEN DBMS_LOB.GETLENGTH(h.stara_vrednost)<=256
                THEN DBMS_LOB.SUBSTR(h.stara_vrednost,256,1) END AS old_short,
           CASE WHEN h.nova_vrednost IS NULL THEN 'null'
                WHEN DBMS_LOB.GETLENGTH(h.nova_vrednost)=0 THEN 'empty'
                ELSE 'content' END AS new_state,
           DBMS_LOB.GETLENGTH(h.nova_vrednost) AS new_length,
           CASE WHEN DBMS_LOB.GETLENGTH(h.nova_vrednost)<=256
                THEN DBMS_LOB.SUBSTR(h.nova_vrednost,256,1) END AS new_short
    FROM page_keys k JOIN pgi.pi_ddd_hist h
      ON h.datizv=k.datizv AND h.id_s_tipd=k.tipd AND h.id1=k.id1
    WHERE h.izvor='WEB'
    UNION ALL
    SELECT i.rn, i.datizv, i.tipd, i.id1, 'stavka', i.id_pi_dd,
           h.id, h.id_operacije, SYS_EXTRACT_UTC(h.datizm),
           h.id_user, h.id_s_kom, h.naziv_polja,
           CASE WHEN h.stara_vrednost IS NULL THEN 'null'
                WHEN DBMS_LOB.GETLENGTH(h.stara_vrednost)=0 THEN 'empty'
                ELSE 'content' END,
           DBMS_LOB.GETLENGTH(h.stara_vrednost),
           CASE WHEN DBMS_LOB.GETLENGTH(h.stara_vrednost)<=256
                THEN DBMS_LOB.SUBSTR(h.stara_vrednost,256,1) END,
           CASE WHEN h.nova_vrednost IS NULL THEN 'null'
                WHEN DBMS_LOB.GETLENGTH(h.nova_vrednost)=0 THEN 'empty'
                ELSE 'content' END,
           DBMS_LOB.GETLENGTH(h.nova_vrednost),
           CASE WHEN DBMS_LOB.GETLENGTH(h.nova_vrednost)<=256
                THEN DBMS_LOB.SUBSTR(h.nova_vrednost,256,1) END
    FROM allowed_items i JOIN pgi.pi_dd_hist h ON h.id_pi_dd=i.id_pi_dd
    WHERE h.izvor='WEB'
)
SELECT a.rn, TO_CHAR(a.datizv,'YYYY-MM-DD"T"HH24:MI:SS') AS datizv,
       a.tipd, TO_CHAR(a.id1,'TM9') AS id1, a.obuhvat,
       TO_CHAR(a.id_pi_dd,'TM9') AS id_pi_dd,
       TO_CHAR(a.history_id,'TM9') AS history_id, a.id_operacije,
       TO_CHAR(a.stamp,'YYYY-MM-DD"T"HH24:MI:SS.FF6"Z"') AS stamp,
       COALESCE(TRIM(u.full_name),u.username) AS korisnik,
       s.sifra, s.naziv, a.naziv_polja,
       a.old_state, a.old_length, a.old_short,
       a.new_state, a.new_length, a.new_short
FROM audit_metadata a
LEFT JOIN ted.tis_users u ON u.id=a.id_user
LEFT JOIN pgi.s_kom s ON s.id=a.id_s_kom
ORDER BY a.rn, a.stamp DESC, NLSSORT(a.id_operacije,'NLS_SORT=BINARY'),
         a.obuhvat, a.id_pi_dd, a.history_id;
~~~

Ovo je SQL kostur selekcije i istorijskih metapodataka za statičku proveru, ne finalna izvršna skripta. Konačna projekcija treba da vrati u istoj naredbi i redove metapodataka stranice (COUNT eligible, postoji rn=21), zaglavlje svakog page_key čak i bez istorije, i poslovna zaglavlja stavki kroz tagged UNION ALL (META, GROUP, ITEM, HISTORY, sa eksplicitno tipiziranim NULL kolonama). Time nema kartezijanskog umnožavanja istorije grupe i stavki, svaki red istorije stiže jednom i ista statement konzistentnost važi za sve delove odgovora. Alternativa su najviše četiri set-based upita u jednoj provereno read-only snapshot transakciji, ako je jednostavnije za održavanje i potvrđena podrška drajvera. Ne vršiti poseban SQL poziv za svaki događaj, operaciju, stavku ili naziv polja. U Go-u grupisati operacije po ključu događaja i ID_OPERACIJE, sortirati po maksimalnom vremenu operacije i binarnom ID-u, jer pojedinačno vreme reda nije nužno maksimalno vreme operacije. Eventualne nekonzistentne identitete autora unutar operacije ne prepisivati tihom selekcijom jednog autora.

DBMS_LOB.SUBSTR se iznad koristi samo za provereno kratke vrednosti koje staju cele u skalarni rezultat (potvrditi Unicode i limits u stvarnoj bazi). Nema skraćene verzije duge vrednosti. Za duge vrednosti koristiti zaseban direktan SELECT h.STARA_VREDNOST, h.NOVA_VREDNOST, oba indikatora stanja i dužine, sa ponovnim CTE proverama izabranog događaja, obuhvata i ID istorije. Za CONTENT proveriti uspešno čitanje kompletnog sadržaja prema postojećem decoder-u i ugovoru drajvera. U listi za EMPTY formirati nenulti prazan string na osnovu stanja, bez oslanjanja na SUBSTR. Ne konvertovati vrednosti u brojeve radi prikaza; za polja vrste događaja razrešiti nazive skalarno ili batch join-om na S_VRPD po tipd i kanonskom decimalnom tekstu ID-a, uz jednoznačnost i fallback na sirovu vrednost. Očuvati nepoznata polja/šifre.

## 5. Indeksi i performanse

Dokumentovana DDL skripta docs/oracle/monthly-preparation-production/05_preparation_history.sql predviđa:

| Tabela | Predviđeni indeks | Primena |
| --- | --- | --- |
| PI_DDD_HIST | (DATIZV, ID_S_TIPD, ID1, SYS_EXTRACT_UTC(DATIZM)) | join punog ključa |
| PI_DD_HIST | (ID_PI_DD, SYS_EXTRACT_UTC(DATIZM)) | join fizičkog ID-ja |
| Obe | PK(ID), ID_OPERACIJE, (ID_USER, SYS_EXTRACT_UTC(DATIZM)) | detalj, operacija i korisnik |

Stvarno instalirane indekse i plan izvršavanja treba potvrditi na TEST-u. Ne predlagati novi indeks dok merenja ne pokažu potrebu. Za listu ne prenositi duge CLOB sadržaje. Paginacija ograničava broj događaja, ali jedan događaj može imati veoma mnogo istorijskih redova; meriti broj redova, JSON bajtove, vreme SQL i serijalizacije, memoriju i UI. Bez tihog ograničavanja istorije unutar događaja. Ako bude potrebno dodatno učitavanje istorije velikog događaja, dogovoriti poseban ugovor koji čuva kompletnost i cele operacije.

Read-only provere na EMSDB19CTEST pod TED (uz postojeću proveru identiteta šest Oracle parametara):

~~~sql
SELECT owner, table_name, column_name, data_type, data_length, data_precision, data_scale
FROM all_tab_columns
WHERE owner='PGI' AND table_name IN
 ('PI_DD_HIST','PI_DDD_HIST','PI_MM_V','PI_T4_MM_V','PI_MM_PRIP_V','PI_T4_MM_PRIP_V')
ORDER BY table_name,column_id;

SELECT i.table_name,i.index_name,i.status,i.uniqueness,
       c.column_position,c.column_name,e.column_expression
FROM all_indexes i JOIN all_ind_columns c
 ON c.index_owner=i.owner AND c.index_name=i.index_name
LEFT JOIN all_ind_expressions e
 ON e.index_owner=c.index_owner AND e.index_name=c.index_name
 AND e.column_position=c.column_position
WHERE i.table_owner='PGI' AND i.table_name IN ('PI_DD_HIST','PI_DDD_HIST','PI_DD','PI_DDD')
ORDER BY i.table_name,i.index_name,c.column_position;

SELECT owner, table_name, grantee, privilege
FROM all_tab_privs
WHERE owner IN ('PGI','TED') AND table_name IN
 ('PI_DD_HIST','PI_DDD_HIST','PI_MM_V','PI_T4_MM_V','PI_MM_PRIP_V',
  'PI_T4_MM_PRIP_V','S_KOM','S_VRPD','TIS_USERS')
 AND privilege='SELECT'
ORDER BY owner,table_name,grantee;
~~~

Ponovo koristiti postojeći read-only history-read-precheck.sql za proveru SELECT pristupa i identiteta. ALL_TAB_PRIVS sam po sebi nije dokaz efektivnog pristupa preko svih rola; izvršiti ciljane SELECT sa WHERE 1=0. Koristiti DBMS_XPLAN.DISPLAY_CURSOR ako postojeće privilegije dopuštaju; ne izvršavati EXPLAIN PLAN koji upisuje PLAN_TABLE. Meriti period mart 2020, velike istorijske mesece 1999. i postojeći namenski jul 2099, bez menjanja fixture-a. Porediti broj izabranih grupa sa nezavisnim GROUP BY nad finalnim view-ovima, presek sa pripremom i broj WEB istorijskih redova po grupi. Posebno proveriti višestruke stavke, identitet fizičkih stavki (isti ID ne sme pripadati različitim ključevima), nedostajuće šifarnike, T3 granicu i velike CLOB-ove. Broj SQL naredbi za listu mora biti konstantan po stranici, nezavisno od broja događaja i istorijskih redova.

## 6. Frontend

Postojeći relevantni fajlovi u apps/pogonski-izvestaj/src:

- App.jsx (data router, basename /pogonski-izvestaj, Workspace i guard).
- pages/Dashboard.jsx, features/dashboard/DashboardOperation.jsx (kontrole perioda i komisije).
- features/monthlyReport/MonthlyReportLayout.jsx, MonthlyReportBack.jsx, reportPeriod.js (odobreni stil, povratak, period).
- PreparationAccessBoundary.jsx, services/apiMMPreparation.js, features/monthlyPreparation/useMonthlyPreparation.js (verifikovani identitet, čitanje i prekid zastarelih zahteva).
- features/monthlyPreparation/MonthlyPreparationHistory.jsx (HistoryIcon, akcija istorije, prikaz operacija i poređenje vrednosti).

Dodati rutu /mesecni/istorija uz postojeći basename, i akciju „Историја измена“ sa postojećom ikonom neposredno desno od naslova mesečnog dashboarda. Naslovna akcija je opcioni ulaz postojećeg MonthlyReportLayout. URL nosi mesec, godinu i komisiju iz dashboarda, dodatni filter tipd počinje sa 0 („Све тачке“). Povratak „← Назад“ koristi isti dashboard URL i aktuelne vrednosti perioda/komisije. Podržati Back/Forward i direktan URL. Zadržati produkciono ograničenje godine i postojeći lokalni testni režim za 2099.

Predloženi raspored: fiksiran kompaktan naslov/komande, filter tačke, broj događaja i navigacija stranica; sadržaj skroluje nezavisno. Grupni blok prikazuje datum/tačku i poslovne identifikatore, a za T1–T3 stavke sa objektom, početkom/krajem, vrstom događaja i relevantnim podacima. T4 prikazuje MRC. Operacije su lokalno proširive, bez dodatnog zahteva pri otvaranju. Zaglavlje operacije ima vreme, korisnika, komisiju i broj izmena; promene obuhvataju jasno označenu grupu ili stavku. Poređenje prethodne i nove vrednosti koristi odobrene crveno/zelene naglaske obe teme, vidljiv tekstualni opis NULL, razmaka i prazne vrednosti, prelom redova i plain-text renderovanje. Dugme za puni par CLOB vrednosti izvršava poseban autorizovani zahtev. Napomena: „Приказ обухвата WEB измене. Измене непосредно из Oracle Forms апликације нису евидентиране.“ Prikaz greške i praznog skupa mora biti različit.

Koristiti postojeći preparation identity lifecycle i autentifikovani transport (readAuthorized), uključujući abort i proveru identiteta posle odgovora. Posebna history ruta treba da aktivira iste zaštite čitanja kao priprema, bez uvođenja edit session-a i navigation blocker-a za novu stranicu. Prilagoditi postojeći PreparationAccessBoundary opcionim tekstom i povratkom na dashboard, uz očuvanje ponašanja pripreme. Query namespace unutar postojećeg ["pgi","mesecni","priprema", identity, generation, "zbirnaIstorija", ...filteri, cursor], tako da postojeće uklanjanje/cancel pri promeni identiteta obuhvati sve istorijske podatke. Za detalj uključiti kompletan kontekst i identitet istorijskog reda. Bez retry-a, gcTime 0, ne prikazivati podatke prethodnog filtera ili identiteta. Očuvati zaštitu izlaska iz pripreme pri prelasku na novu rutu. Promena teme, filter, povratak ili otvaranje istorije nemaju mutation operacije.

Predloženi novi fajlovi u src:

- pages/MonthlyHistoryReport.jsx
- features/monthlyHistoryReport/MonthlyHistoryControls.jsx
- features/monthlyHistoryReport/MonthlyHistoryEvent.jsx
- features/monthlyHistoryReport/useMonthlyHistoryReport.js
- features/monthlyHistoryReport/monthlyHistoryReportParams.js
- features/monthlyPreparation/HistoryValueComparison.jsx (izdvajanje postojeće komponente ako omogućava istovetno ponašanje)
- Node i browser regresioni testovi u postojećoj testnoj strukturi.

Izmeniti App.jsx, PreparationAccessBoundary.jsx, pages/Dashboard.jsx, MonthlyReportLayout.jsx, apiMMPreparation.js i MonthlyPreparationHistory.jsx samo u obimu ponovne upotrebe i registracije.

## 7. Backend organizacija

Predloženi novi fajlovi: models/monthly_history_report.go, repository/monthly_history_report.go, repository/oraclerepo/piMMHistoryReport.go, repository/oraclerepo/piMMHistoryReport_test.go, cmd/api/piMMHistoryReport_handlers.go, cmd/api/piMMHistoryReport_handlers_test.go. Proširiti repository/repository.go i postojeće testne stubove, server.go, klasifikaciju zaštićenih URL-ova i opt-in autorizacione kodove, stopCanceledPreparationRead. Zajedničke historyField, CLOB decode, mapiranje grešaka, identitet i SQL bezbedne fragmente koristiti iz postojećeg sloja; ne menjati ugovor pojedinačne istorije. Repository metode ListMonthlyHistoryReport i GetMonthlyHistoryReportValues primaju validirani kontekst i filter, ne identitet/komisiju kao dokaz prava.

## 8. Plan verifikacije

| Sloj | Scenariji i očekivanja |
| --- | --- |
| Go unit | Granice meseca, prestupna godina, puni sekundni ključ, ID iznad JS safe integer, striktni query/kursor i filteri, T3 granica, T4 bez stavki, SQL bindovi i konstantan broj upita, 20/21 događaj, operacija preko grupa i više stavki, prazna istorija, determinističko sortiranje, NULL/EMPTY/razmak/Unicode/dugi CLOB, nepoznat šifarnik |
| Go HTTP | JWT, PGI rola, profil i obavezni identity binding obe rute; 400/401/403/409/404/503/500, no-store, log redakcija, bez DML i lock-a, promenjen izbor između liste i detalja, neusaglašen obuhvat/ID, otkazani context, CORS i regresija starih ruta |
| Node | Prenos perioda/komisije/tačke, stabilni ključevi, kursor reset, formatiranje vrednosti i vremena, fallback naziva, bez Number konverzije ID, filteri i povratak |
| Browser | Dugme desno od naslova, direktna ruta/basename i Back/Forward, povratak sa očuvanim filterima, T1–T4, više stavki, kompletna operacija, paginacija celih događaja, prazan rezultat, CLOB na zahtev, svetla/tamna tema i veličine ekrana, tastatura/fokus, promena identiteta i zakašneli odgovori, bez lock/save zahteva, regresija postojeće pripreme i logout-a |
| Oracle TEST read-only | Uporediti skup događaja i WEB istoriju nezavisnim SQL-om, svih 8 komisija i uniju 0, druge komisije u istoriji, granice DATIZV naspram DATIZM, T3 i T4, nedostajuće autore ako postoje, CLOB sadržaj, kardinalnost i merenja. Koristiti postojeći fixture samo za čitanje; ne izmišljati očekivane brojeve. Za odsutne scenarije evidentirati NOT CONFIRMED. |

Kompletna regresija: Go test sa TIS_ORACLE_TEST=0, build, vet; postojeći Node, interceptor i browser testovi, produkcijski build pet aplikacija, git diff --check. Oracle integracionu proveru izvršiti samo na potvrđenoj TEST bazi, uz read-only opt-in, bez LDAP testnih promena, DML, fixture cleanup-a ili produkcionog pristupa. Blokirane WAC testove ponoviti na poslovnom računaru.

## 9. Redosled realizacije i kriterijumi

1. Odobrenje obuhvata i API ugovora, potvrda otvorenih pitanja. Potvrditi metapodatke i postojeće indekse read-only.
2. Backend modeli, set-based repository SQL, mapiranje i izolovane provere. Kriterijum: jedna grupa po punom ključu, potpuna WEB istorija dostupnih stavki, 20 celih događaja, konstantan broj SQL naredbi.
3. HTTP autorizacija, identity binding, validacija i regresije. Kriterijum: nijedan novi put ne proširuje vidljivost pojedinačne istorije.
4. Frontend navigacija, grupni prikaz, CLOB, identitet i regresije. Kriterijum: odobreni PGI izgled, stabilan kontekst i nijedna izmena postojećeg rada pri čitanju.
5. Praktična Oracle i UI verifikacija, merenja i završna dokumentacija. Tek posle odobrenja planirati spajanje grana.

### Odluke iz faze 1 (odobrene)

- Potvrditi presek trenutnog izbora u finalnom izveštaju sa postojećom vidljivošću pojedinačne istorije, posebno T3. Predlog zadržava stroži profil pripreme i prikazuje samo dostupne izabrane događaje.
- Potvrditi da se prikazuju i događaji bez WEB istorije, uz praznu poruku.
- Potvrditi da kompletna istorija stavki znači istoriju trenutno dostupnih fizičkih stavki. Za obrisane/premestene stavke nema dovoljnog grupnog ključa u PI_DD_HIST za pouzdanu istorijsku rekonstrukciju.
- Potvrditi predloženu stranicu od 20 događaja, kratke vrednosti inline i duge na zahtev. Merenja mogu zahtevati kasniju, posebno usaglašenu optimizaciju.

U fazi 1 izvršen je samo statički pregled. Oracle metapodaci, SQL planovi i performanse novog upita nisu izvršno verifikovani. Funkcionalni kod, postojeća prava, Oracle objekti, fixture i main grane ostaju u postojećem stanju.

## 10. Primeri odgovora i praktična provera

Sledeći primeri su sintetički. Ne predstavljaju rezultate iz EMSDB19CTEST. Parametri su obavezni po jednom, bez praznih, dupliranih ili nepoznatih parametara.

- Obe rute primaju year (1–9999), month (1–12, osim decembra 9999), komisija (0–8) i tipd (0–4). Nula označava uniju komisija odnosno sve tačke.
- Lista dodatno prima opcioni cursor do 1024 znaka za isti skup filtera.
- Detalj prima datizv u obliku YYYY-MM-DDTHH:mm:ss iz perioda, eventTipd (1–4, usklađen sa tipd), id1, obuhvat (dogadjaj ili stavka) i idIstorije. Samo stavka zahteva i dozvoljava idPiDd i moguća je za T1–T3. ID su kanonski decimalni celi brojevi bez znaka plus, vodećih nula i negativne nule. id1 i idPiDd imaju do 19 cifara, idIstorije do 38.

Lista sa događajem sa istorijom, dugom vrednošću i događajem bez istorije

~~~json
{"period":{"year":2099,"month":7},"komisija":0,"tipd":0,"totalGroups":2,"groupsWithHistory":1,"pageSize":20,"nextCursor":null,
 "dogadjaji":[
  {"kljuc":{"datizv":"2099-07-05T00:00:00","tipd":1,"id1":"1"},
   "zaglavlje":{"datumIzvestaja":"2099-07-05","mrc":null,"izabraneKomisije":["2","4"]},
   "stavke":[{"idPiDd":"1113002","id2":null,"objekat":"DEMO","pocetak":"08:00","kraj":"09:00","vrstaDogadjaja":"Испад"}],
   "operacije":[{"idOperacije":"op-1","vreme":"2099-08-01T10:00:00.000000Z","korisnik":"Demo","komisija":{"sifra":"2","naziv":"ZAM"},"izvor":"WEB",
    "izmene":[{"obuhvat":"stavka","idPiDd":"1113002","idIstorije":"305","polje":"napomena","labela":"Напомена","komisijaPolja":"2",
     "prethodno":{"stanje":"null","duzina":null,"ucitano":true,"vrednost":null},
     "novo":{"stanje":"content","duzina":260,"ucitano":false,"vrednost":null}}]}]},
  {"kljuc":{"datizv":"2099-07-06T00:00:00","tipd":4,"id1":"2"},
   "zaglavlje":{"datumIzvestaja":"2099-07-06","mrc":"DEMO","izabraneKomisije":["1","4"]},"stavke":[],"operacije":[]}
 ]}
~~~

Puni odgovor za idIstorije=305 iz primera zahteva u odeljku 3

~~~json
{"idIstorije":"305","prethodno":{"stanje":"null","vrednost":null},"novo":{"stanje":"content","vrednost":"01234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789"}}
~~~

Prazan rezultat

~~~json
{"period":{"year":2099,"month":7},"komisija":8,"tipd":4,"totalGroups":0,"groupsWithHistory":0,"pageSize":20,"nextCursor":null,"dogadjaji":[]}
~~~

### EMSDB19CTEST, jul 2099 – plan bez upisa

1. Potvrditi identitet TEST baze i odredište API-ja. Koristiti postojeće podatke i samo SELECT i GET, bez zaključavanja, izmena i čišćenja.
2. Za DATIZV od 2099-07-01 uključivo do 2099-08-01 isključivo nezavisnim SQL-om uporediti izabrane i vidljive ključeve za komisije 0–8 i tačke 0–4. Uporediti oba brojača i redosled svih stranica. T3 proveriti po stavci, uključujući otvorene 31. jula. Za T4 proveriti samo zaglavlje.
3. Uporediti WEB izmene sa obe istorijske tabele bez ograničenja DATIZM ili komisije autora. Proveriti učitavanje punog para, dužinu i sadržaj, NULL, prazan CLOB i razmak.
4. Proveriti odbijanje pogrešnog identiteta, nedostupne stavke i neodgovarajućeg ključa. Zabeležiti rezultate i trajanja. Scenarije bez podataka označiti kao nepotvrđene.
