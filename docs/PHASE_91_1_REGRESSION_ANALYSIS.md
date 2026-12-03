
# Faza 91.1.C.12 – analiza REG-01 i REG-02

## REG-01 – HTTP 500 za pogonski pregled

Prijavljeno 03.12.2026. iz PGI aplikacije na localhost:5102 prema backendu localhost:8081 i Oracle testnoj bazi.

```text
GET /pogonskip?datizv=02.03.2020&tipd=3&page_size=5&page_id=1&fup=all&id_s_mrc=6
```

- Registracija je u [server.go:175](../cmd/api/server.go#L175), handler [listPiPIByPage:67](../cmd/api/piPI_handlers.go#L67), ugovor [listPiDDByPageRequest:17](../cmd/api/piDD_handlers.go#L17). Gin obavezno vezuje datum, FUP i MRC kao stringove bez validacije datuma ili skupa šifara, tip kao int ≥1, stranicu kao int32 ≥1 i veličinu kao int32 5–100. Konkretni parametri ispunjavaju validaciju. T3 frontend servis formira isti skup parametara u apps/pogonski-izvestaj/src/services/apiPI.js:343. Neuspešno vezivanje daje 400. Offset je (1 − 1) × 5 = 0. Veoma veliki page_id može prepuniti int32 pri množenju, što ovde nije slučaj.
- [GetPiPIByParamsByPage:260](../repository/oraclerepo/piPI.go#L260) mapira all na %, ostale FUP/MRC vrednosti pretvara u velika slova. [SQL i bindovi:374](../repository/oraclerepo/piPI.go#L374) čitaju PGI.PI_PI_V. Redosled bindova je string 02.03.2020, int 3, string %, string 6, int32 0, int32 5. TO_DATE(:1,'dd.mm.yyyy') odgovara zahtevu. Jednakost znači tačno ponoć. Ako view čuva vreme, proveriti dnevni raspon kao dijagnostiku, uz zasebnu potvrdu poslovne semantike pre izmene. TIPD LIKE UPPER(:2) i ID_S_MRC LIKE (:4) zavise od tipova i implicitne Oracle konverzije. FUP LIKE '%' izostavlja NULL.
- Projekcija uključuje COUNT(*) OVER () pre paginacije. Redosled je DATIZV, ID1, ID2, VREPOC. Proveriti jedinstvenost tog ključa ako se pokaže nestabilna paginacija. Broj se preuzima iz pročitanog reda. Ako nema redova ili je offset izvan rezultata, uspešan prazan iterator vraća HTTP 200 sa total=0 i dogadjaji=null. Stranica izvan opsega time gubi stvarni ukupan broj. Trenutni kod na kraju ne proverava rows.Err(), pa naknadna Oracle/driver greška može izgledati kao uspešan prazan ili delimičan rezultat.
- [ScanSafe:10](../repository/oraclerepo/helper.go#L10) koristi sql.NullString za sva string polja u PiDD. Oracle tretira prazan string kao NULL, pa COALESCE(expr, '') ne garantuje neprazan SQL rezultat. NULL se u Go string poljima normalizuje u prazan string. ROWNUM i COUNT(*) skeniraju se u int. Statički pregled nalazi 101 izraz u projekciji i 101 Scan destinaciju. Proveriti redosled i Oracle tipove prema stvarnoj poruci Scan greške. Prijavljeni 500 može doći iz QueryContext, Scan ili oporavka od panike. Sam nedostatak redova ne objašnjava 500.
- [Middleware](../cmd/api/middleware.go#L20) koristi access JWT i na odbijanje vraća 401. Handler ne čita JWT payload, role, centralni ID ni legacy profil. Repository poziv ne prima korisnički kontekst kao SQL parametar. Upoređeni su 3fbaaeb (pre faze), 58349af i 5560d5c (početni HEAD). Ruta, vezivanje zahteva, handler, upit i ScanSafe su isti. Izmene u models.go i repository.go ne menjaju ugovor ovog čitanja. Nema dokaza direktne veze sa 91.1. Istorijski HTTP ishod i moguća posredna razlika okruženja ostaju nepoznati.

### Provera na poslovnom računaru

1. Potvrditi testni servis i efektivne privilegije naloga backenda prema C.3.3.B vodiča. U DevTools → Network sačuvati vreme, status i redigovano polje error iz Response za isti zahtev. U terminalu backenda naći odgovarajući Gin zapis za GET /pogonskip i eventualni Recovery stack. Poruka „Pogresan upit ili nema rezultata upita” označava granu QueryContext greške i sama nema detalje uzroka. U slučaju Scan greške tražiti sql: Scan error sa indeksom i nazivom kolone. Evidentirati ORA broj ili tip greške bez cookie-ja, tokena i kredencijala.
2. Pod istim odobrenim testnim Oracle servisnim nalogom izvršiti sledeće read-only provere.

```sql
SELECT object_name, status
FROM all_objects
WHERE owner='PGI' AND object_name='PI_PI_V' AND object_type='VIEW';

SELECT line, position, text
FROM all_errors
WHERE owner='PGI' AND name='PI_PI_V' AND type='VIEW'
ORDER BY sequence;

SELECT column_id, column_name, data_type, nullable
FROM all_tab_columns
WHERE owner='PGI' AND table_name='PI_PI_V'
ORDER BY column_id;

SELECT COUNT(*) AS exact_matches
FROM pgi.pi_pi_v
WHERE datizv = TO_DATE('02.03.2020','dd.mm.yyyy')
  AND tipd LIKE UPPER(3) AND fup LIKE UPPER('%') AND id_s_mrc LIKE '6';

SELECT COUNT(*) AS day_matches,
       COUNT(CASE WHEN fup IS NULL THEN 1 END) AS null_fup,
       COUNT(CASE WHEN datizv = DATE '2020-03-02' THEN 1 END) AS at_midnight
FROM pgi.pi_pi_v
WHERE datizv >= DATE '2020-03-02' AND datizv < DATE '2020-03-03'
  AND tipd LIKE UPPER(3) AND id_s_mrc LIKE '6';

SELECT id1, id2, vrepoc, vrepoc_excel, vrezav_excel, traj_excel,
       fup, COUNT(*) OVER () AS total_count
FROM pgi.pi_pi_v
WHERE datizv = TO_DATE('02.03.2020','dd.mm.yyyy')
  AND tipd LIKE UPPER(3) AND fup LIKE UPPER('%') AND id_s_mrc LIKE '6'
ORDER BY datizv, id1, id2, vrepoc
OFFSET 0 ROWS FETCH NEXT 5 ROWS ONLY;
```

3. Očekivati VALID view i čitljivu projekciju. Ako count prolazi, izvršiti i kompletan SELECT iz Go metode sa svih šest bindova navedenih iznad, uz iste tipove u klijentu, i dohvatiti svih do pet redova. Count može izbeći evaluaciju izraza iz projekcije. ORA-00904 upućuje na kolonu/projekciju, ORA-00942 na objekat ili vidljivost, ORA-04063 na invalidan view, ORA-01722 na konverziju. Ako kompletan SQL prolazi, a API daje 500, uporediti nalog, bind tipove, driver i tačan Scan indeks ili Recovery zapis. Potvrditi i /pogonski sa istim filterima bez paginacije. Nula tačnih redova uz uspešan upit očekuje 200. Razlika između dnevnog i tačnog preseka pomaže da se objasne izostavljeni redovi.
4. Za istorijsko poređenje ponoviti isti GET na 3fbaaeb iz odvojenog checkout-a, sa istom testnom bazom i kompatibilnom sesijom iz sopstvene verzije backenda, pa uporediti sa 5560d5c. U oba slučaja zabeležiti app verziju, ORA/Scan grešku i rezultat profila. Bez tog poređenja starost simptoma ostaje otvorena.

Minimalna izmena zavisi od dokaza. Ispraviti potvrđenu kolonu, bind ili Scan destinaciju na mestu greške. Ako je problem view/grant, dogovoriti korekciju sa DBA u zasebnom koraku. Pokriti uspešan prazan odgovor, Scan i grešku iteratora. Ugovor za dogadjaji=[] i total na stranici izvan opsega potvrditi sa frontend potrošačem pre promene.

## REG-02 – osvežavanje Šema

[apps/sheme/vite.config.js:2](../../../react_workspace/tis_frontend/apps/sheme/vite.config.js#L2) daje Vite base /sheme/. [App.jsx:6](../../../react_workspace/tis_frontend/apps/sheme/src/App.jsx#L6) koristi BrowserRouter basename /sheme, indeksnu rutu i navigaciju na /. Wildcard vodi na / i može ispustiti query. [Portal.jsx:24](../../../react_workspace/tis_frontend/apps/portal/src/pages/Portal.jsx#L24) uz [urls.js:5](../../../react_workspace/tis_frontend/packages/config/src/urls.js#L5) lokalno linkuje na koren porta 5104, a van localhost na /sheme/. [OrgSelect.jsx:12](../../../react_workspace/tis_frontend/apps/sheme/src/features/lovs/OrgSelect.jsx#L12) dodaje orgId=1 kad nedostaje, pri izboru menja orgId i resetuje postojeću page na 1. Hook useJSDSSheme koristi isti parametar u ključu i pozivu servisa. Interni link je NavLink iz WorkspaceLayout, pa cilj / bez search može skinuti filter.

Lokalna HTTP proba Vite 6.4.3 na loopback portu 55104 dala je ove rezultate:

| Putanja | Rezultat |
| --- | --- |
| / | 302 → /sheme/ |
| /sheme | 404 uz predlog /sheme/ |
| /sheme?orgId=1 | 404 uz predlog /sheme/sheme?orgId=1 |
| /sheme/?orgId=1 | 200 |
| /sheme/sheme?orgId=1 | 200 za HTML shell |

Poruka je reprodukovana bez Go backenda. URL bez završne kose crte ima oblik koji Router prihvata pri klijentskoj navigaciji, ali Vite HTTP zahtev sa query-jem vidi izvan base prefiksa. Dupli segment je Vite predlog, dok React vidi podputanju /sheme i koristi wildcard. HTTP 200 za shell sam po sebi ne potvrđuje orgId posle React redirecta. Tačan prvi događaj koji u browseru uklanja završnu kosu crtu proveriti uz Preserve log tokom direktnog ulaza, inicijalnog orgId, promene izbora i klika na internu navigaciju.

Git poređenje b8e2f66 → c090bf2 ne pokazuje izmenu Šema, portala ili deljenih paketa. Isti Vite base, Router basename, URL generator i indeks/wildcard postoje od a382337, uz kasnije izmene ikone i konfiguracije envDir bez promene base. Uzrok HTTP simptoma je frontend rutiranje u lokalnom Vite-u, nezavisno od JWT-a.

Predlog za odobrenje je da samo Šeme koriste Router basename izveden iz import.meta.env.BASE_URL sa očuvanom završnom kosom crtom, uz kanonski /sheme/ i eksplicitno očuvanje search pri povratku na indeks. Lokalni portal po potrebi može direktno ciljati /sheme/ samo za tu aplikaciju. Za postojeće lokalne linkove /sheme?… proveriti treba li usko preusmerenje na /sheme/?… u Vite konfiguraciji te aplikacije. Produkcijski build zadržava base /sheme/. Efektivna reverse-proxy pravila nisu dostupna u repozitorijumima. Pre odobrenja izmene proveriti testni proxy za direktan ulaz, F5, URL bez kose crte, kompletan query i statičke resurse ispod /sheme/. Browser matrica treba da pokrije portal, orgId različit od 1, dodatne query parametre, F5, interni link i povratak iz prijave na lokalnom i testnom produkcijskom serviranju.
