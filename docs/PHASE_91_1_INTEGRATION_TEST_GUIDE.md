# Faza 91.1 – vodič za integraciono testiranje

Vodič pokriva korake 91.1.C.3.3.B do 91.1.C.12. Koristi samo odobrenu testnu Oracle bazu i testne AD naloge. SQL u vodiču služi za čitanje. Za negativne scenarije koristi postojeće fixture ili dogovori pripremu sa administratorom testnog okruženja. Ne unositi lozinke, DSN, JWT ključeve, tokene ili stvarne korisničke podatke u zapisnik.

## 91.1.C.3.3.B – Oracle repository test

Na poslovnom računaru otvori PowerShell u korenu `ddn_rdc`. Proveri `go version` i `Test-Path -LiteralPath .\app.env`. Test i aplikacija očekuju lokalni `app.env`. Za rad koristi odobrenu testnu konfiguraciju. Viper čita datoteku i može da preuzme `DB_DRIVER` i `DB_SOURCE` iz okruženja procesa. `ENVIRONMENT=development` ne potvrđuje identitet baze.

Pre bilo kakvog povezivanja proveri testni host, port i servis prema podacima DBA. Koristi poseban nalog koji može pristupiti samo testnoj bazi i ima potrebna prava čitanja. Ako je moguće, ograniči mrežni pristup na testni Oracle endpoint. `TIS_ORACLE_TEST=1` uključuje integraciju, a sam po sebi ne proverava odredište. Koristi isti odobreni endpoint i servis u Oracle klijentu i u Go DSN-u.

U Oracle klijentu proveri identitet uspostavljene veze i uporedi **sve** vrednosti sa očekivanim testnim okruženjem:

```sql
SELECT SYS_CONTEXT('USERENV', 'DB_UNIQUE_NAME') AS db_unique_name,
       SYS_CONTEXT('USERENV', 'CON_NAME')       AS con_name,
       SYS_CONTEXT('USERENV', 'SERVICE_NAME')   AS service_name,
       SYS_CONTEXT('USERENV', 'SESSION_USER')   AS session_user
FROM dual;

SELECT data_type, data_precision, data_scale, nullable
FROM all_tab_columns
WHERE owner = 'TED' AND table_name = 'TIS_USERS' AND column_name = 'ID';

SELECT COUNT(*) AS invalid_id_count
FROM ted.tis_users
WHERE id IS NULL OR id <= 0 OR id <> TRUNC(id)
   OR id > 9223372036854775807;
```

Očekuj numerički celobrojni ID, bez redova izvan pozitivnog `int64` opsega. Ako tip kolone dopušta veće vrednosti, traži potvrdu ograničenja i budućeg opsega od DBA. Za naredne upite `:ad_username` je bind koji popunjavaš tačnim AD imenom testnog naloga. Lookup koristi postojeće Oracle poređenje bez dodatnog pretvaranja slova ili uklanjanja razmaka.

```sql
SELECT id, ad_username, status
FROM ted.tis_users
WHERE ad_username = :ad_username;

SELECT DISTINCT r.code
FROM ted.tis_users u
JOIN ted.tis_role_user ru ON ru.id_user = u.id
JOIN ted.tis_roles r ON r.id = ru.id_role
WHERE u.ad_username = :ad_username
ORDER BY r.code;

SELECT s.tis_sifra, s.status
FROM ted.tis_users u
JOIN ted.tis_user_sifre s ON s.id_user = u.id
WHERE u.ad_username = :ad_username
ORDER BY s.tis_sifra;
```

Za pozitivan test očekuj tačno jedan centralni red, pozitivan ID i status `A`. Sačuvaj očekivane vrednosti lokalno radi poređenja, uključujući aktivne, neprazne TIS šifre. TIS šifra nije potrebna da bi test prošao. Proveri da nalog može da čita tabele iz upita i da se odgovarajuće poslovne tabele `DDN_KOR`, `TDN_KOR` i `PGI_KOR` razrešavaju pod istim Oracle nalogom.

U namenskoj PowerShell sesiji, iz korena backend repozitorijuma:

```powershell
if (-not (Test-Path -LiteralPath '.\app.env' -PathType Leaf)) {
    throw 'Pokreni iz korena ddn_rdc sa odobrenom testnom konfiguracijom.'
}
$names = 'TIS_ORACLE_TEST','TIS_ORACLE_TEST_USERNAME','DB_DRIVER','DB_SOURCE'
$previous = @{}
foreach ($name in $names) {
    $previous[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
}
try {
    $env:TIS_ORACLE_TEST = '0'
    if ((Read-Host 'Upisi TEST ako je Oracle odrediste provereno') -cne 'TEST') {
        throw 'Oracle odrediste nije potvrdjeno.'
    }
    $env:TIS_ORACLE_TEST_USERNAME = Read-Host 'Tacno AD ime aktivnog testnog naloga'
    $secret = Read-Host 'Odobreni go-ora DSN za testnu bazu' -AsSecureString
    $env:DB_SOURCE = [System.Net.NetworkCredential]::new('', $secret).Password
    if ([string]::IsNullOrWhiteSpace($env:DB_SOURCE) -or
        [string]::IsNullOrWhiteSpace($env:TIS_ORACLE_TEST_USERNAME)) {
        throw 'Nedostaje testni DSN ili AD ime.'
    }
    $env:DB_DRIVER = 'oracle'
    $env:TIS_ORACLE_TEST = '1'
    go test -count=1 -v ./repository/oraclerepo -run '^TestGetUser$'
    if ($LASTEXITCODE -ne 0) { throw "Oracle test nije prosao ($LASTEXITCODE)." }
} finally {
    foreach ($name in $names) {
        [Environment]::SetEnvironmentVariable($name, $previous[$name], 'Process')
    }
    Remove-Variable -Name secret -ErrorAction SilentlyContinue
}
```

Očekuj `=== RUN   TestGetUser`, `--- PASS: TestGetUser`, `PASS` i `ok`. Prazno ili nezadato AD ime uz `TIS_ORACLE_TEST=1` daje poruku `TIS_ORACLE_TEST_USERNAME is required when TIS_ORACLE_TEST=1` pre učitavanja konfiguracije i pokušaja Oracle konekcije. Greška pre `RUN` upućuje na konfiguraciju ili `PingContext`; greška nakon `RUN` na fixture, Oracle grantove, SQL ili sadržaj profila. `SKIP` znači da Oracle provera nije izvršena.

## 91.1.C.4 – Lokalni backend

U zasebnom PowerShell prozoru koristi isti potvrđeni testni Oracle servis i odobrene AD testne postavke. Proveri da lokalni `app.env` sadrži ključeve za Oracle, LDAP, HTTP, trajanje tokena i cookie postavke. Koristi izolovanu lokalnu konfiguraciju sa namenskim JWT ključem, odobrenim LDAP hostovima i posebnim testnim nalozima. Nemoj preuzimati produkcione kredencijale ili JWT ključ.

Primer pokretanja preko HTTP-a isključivo na loopback adresi. Za odobreno testno HTTPS okruženje koristi odgovarajuću baznu adresu i Secure cookie-je. Ovde se `SECURE_COOKIE=false` primenjuje samo na proces pokrenut iz ovog terminala.

```powershell
$secret = Read-Host 'Odobreni go-ora DSN za testnu bazu' -AsSecureString
$env:DB_SOURCE = [System.Net.NetworkCredential]::new('', $secret).Password
Remove-Variable secret
if ([string]::IsNullOrWhiteSpace($env:DB_SOURCE)) { throw 'Testni DSN je prazan.' }
$env:DB_DRIVER = 'oracle'
$env:TIS_ORACLE_TEST = '0'
$env:HTTP_SERVER_ADDRESS = '127.0.0.1:8081'
$env:FRONTEND_DOMAIN = '127.0.0.1'
$env:SECURE_COOKIE = 'false'
go run .
```

Očekuj da backend uspešno uspostavi Oracle vezu i sluša samo na `127.0.0.1:8081`. Zadrži taj terminal otvoren. Ako vidiš `Unable to connect to database`, prekini proveru i ispravi testnu konfiguraciju. Backend koristi postojeći `ldap://` transport bez eksplicitnog StartTLS-a. Koristi samo odobrenu testnu mrežu i testne kredencijale. Za browser regresiju lokalni frontend mora biti usmeren na ovaj backend i koristiti usklađen host, origin i CORS postavke.

## 91.1.C.5 – AD login i cookie-ji

Za HTTP korake koristi **PowerShell 7** u drugom terminalu. Opcija `-SkipHttpErrorCheck` omogućava proveru očekivanih 401/503 odgovora. Komande čuvaju odgovore u memoriji. Prikazuj samo status i konkretne nesenzitivne rezultate, bez ispisa sirovog odgovora na login ili `Set-Cookie` zaglavlja.

```powershell
$apiRoot = [uri]'http://127.0.0.1:8081'
function Invoke-TestApi {
    param([string]$Route, [string]$Method = 'GET', $Session, [string]$Body)
    $p = @{
        Uri = [uri]::new($apiRoot, $Route)
        Method = $Method
        SkipHttpErrorCheck = $true
        MaximumRedirection = 0
    }
    if ($Session) { $p.WebSession = $Session }
    if ($PSBoundParameters.ContainsKey('Body')) {
        $p.ContentType = 'application/json'
        $p.Body = $Body
    }
    Invoke-WebRequest @p
}
function New-TestLogin {
    param([string]$Username, $Session)
    $secret = Read-Host 'Lozinka odobrenog AD testnog naloga' -AsSecureString
    $body = @{
        username = $Username
        password = [System.Net.NetworkCredential]::new('', $secret).Password
    } | ConvertTo-Json -Compress
    Invoke-TestApi '/users/login' -Method POST -Session $Session -Body $body
}
$adName = Read-Host 'AD ime aktivnog testnog naloga'
$session = [Microsoft.PowerShell.Commands.WebRequestSession]::new()
$login = New-TestLogin $adName $session
$login.StatusCode
if ($login.StatusCode -ne 200) { throw 'Login nije prosao.' }
$cookies = $session.Cookies.GetCookies($apiRoot)
$cookies | Select-Object Name, HttpOnly, Secure, Path, Domain
```

Očekuj `200`, `access_token` i `refresh_token` sa `HttpOnly` i `Path=/`. Na loopback HTTP-u iz primera očekuj `Secure=False`; pri odobrenom HTTPS-u očekuj `Secure=True`. U browser DevTools proveri `SameSite=Lax`. Jedan odobren kontrolisani pokušaj sa neispravnim kredencijalima treba da daje `401` ako zahtev ispunjava validaciju forme (lozinka od najmanje šest znakova). Proveri politiku zaključavanja AD naloga pre tog pokušaja.

## 91.1.C.6 – JWT claimovi

Dekodiranje samo prikazuje claimove za proveru strukture. Potpis i namenu proverava server pri prijemu.

```powershell
function Read-TestJwtClaims([string]$Token) {
    $part = $Token.Split('.')[1].Replace('-', '+').Replace('_', '/')
    $part += '=' * ((4 - ($part.Length % 4)) % 4)
    [Text.Encoding]::UTF8.GetString([Convert]::FromBase64String($part)) | ConvertFrom-Json
}
$access = $cookies['access_token'].Value
$refresh = $cookies['refresh_token'].Value
$a = Read-TestJwtClaims $access
$r = Read-TestJwtClaims $refresh
$a.PSObject.Properties.Name
$r.PSObject.Properties.Name
[pscustomobject]@{
    AccessType = $a.token_type
    RefreshType = $r.token_type
    SamePositiveUserId = ($a.user_id -gt 0 -and $a.user_id -eq $r.user_id)
    DistinctTokenIds = ($a.id -ne $r.id)
    AccessLifetimeSeconds = ([datetimeoffset]$a.expired_at - [datetimeoffset]$a.issued_at).TotalSeconds
    RefreshLifetimeSeconds = ([datetimeoffset]$r.expired_at - [datetimeoffset]$r.issued_at).TotalSeconds
}
```

Očekivani claimovi su `id`, `user_id`, `username`, `role`, `token_type`, `issued_at` i `expired_at`. Očekuj `access` i `refresh`, isti centralni ID kao u SQL proveri, različite UUID vrednosti i konfigurisana trajanja. Role u access tokenu treba da odgovaraju aplikativnim rolama. Poslovne šifre i profili su u profilu korisnika.

## 91.1.C.7 – Profil i poređenje sa Oracle podacima

```powershell
$me = Invoke-TestApi '/users/get_user_by_token' -Session $session
$me.StatusCode
if ($me.StatusCode -ne 200) { throw 'Profil nije ucitan.' }
$profile = $me.Content | ConvertFrom-Json
$loginProfile = ($login.Content | ConvertFrom-Json).user
[pscustomobject]@{
    SameId = ($profile.user_id -eq $loginProfile.user_id -and $profile.user_id -eq $a.user_id)
    ProfileMatchesLogin = (($profile | ConvertTo-Json -Depth 10 -Compress) -ceq
                           ($loginProfile | ConvertTo-Json -Depth 10 -Compress))
}
```

Očekuj `200`, identičan profil iz login i profilnog odgovora i isti ID kao u SQL-u. Uporedi `user_role` i `tis_sifre` sa SQL rezultatima. Nalog bez aktivnog mapiranja treba da dobije `tis_sifre: []`. Ako postoje fixtures sa više aktivnih šifara, proveri da aplikativna rola ostaje prisutna, dok se višeznačni poslovni objekat izostavlja. Primer DDN provere po tačnom AD imenu:

```sql
SELECT COUNT(*) AS matching_rows
FROM ted.tis_users u
JOIN ted.tis_user_sifre s ON s.id_user = u.id AND s.status = 'A'
JOIN ddn_kor k ON UPPER(TRIM(k.sifra_dd)) = s.tis_sifra
WHERE u.ad_username = :ad_username;
```

Za TDN zameni tabelu sa `tdn_kor` i zadrži kolonu `sifra_dd`. Za PGI koristi `pgi_kor` i `sifra_pi`. Proveri upit uz odgovarajuću aplikativnu rolu. Tačno jedan red daje poslovni objekat, a nula ili više od jednog izostavlja ga. Ovi upiti služe poređenju profilnog odgovora.

## 91.1.C.8 – Refresh i aktuelne role

```powershell
$renew = Invoke-TestApi '/tokens/renew_access' -Method POST -Session $session
$renew.StatusCode
if ($renew.StatusCode -ne 200) { throw 'Refresh nije prosao.' }
$newCookies = $session.Cookies.GetCookies($apiRoot)
$newAccess = Read-TestJwtClaims $newCookies['access_token'].Value
$newRefresh = Read-TestJwtClaims $newCookies['refresh_token'].Value
[pscustomobject]@{
    SameUser = ($newAccess.user_id -eq $a.user_id -and $newRefresh.user_id -eq $a.user_id)
    NewIds = ($newAccess.id -ne $a.id -and $newRefresh.id -ne $r.id)
    ProfileStatus = (Invoke-TestApi '/users/get_user_by_token' -Session $session).StatusCode
}
```

Očekuj `200`, novi par sa novim UUID vrednostima, isti centralni ID i `200` na profilu. Za dokaz ponovnog učitavanja rola koristi dogovoreni fixture. Posle login-a administrator može u okviru odobrene pripreme testa promeniti rolu testnog naloga. Ponovi refresh i uporedi novi access claim `role` sa aktuelnim SQL rezultatom. Vodič ne izvršava nikakvu promenu podataka. Bez raspoloživog fixture taj scenario označi kao neizvršen.

## 91.1.C.9 – Neaktivan ili odsutan centralni nalog

- Za postojeći AD testni nalog sa ispravnim kredencijalima i lokalnim statusom `P` ili `NULL` koristi `New-TestLogin` sa novom praznom sesijom. Očekuj `401` i da odgovor ne postavi autentifikacione cookie-je. Isto očekuj za AD nalog koji postoji u AD-u, a nema centralni Oracle red.
  ```powershell
  $deniedName = Read-Host 'AD ime odobrenog pasivnog ili lokalno odsutnog naloga'
  $deniedSession = [Microsoft.PowerShell.Commands.WebRequestSession]::new()
  (New-TestLogin $deniedName $deniedSession).StatusCode
  @($deniedSession.Cookies.GetCookies($apiRoot) |
      Where-Object Name -in 'access_token','refresh_token').Count
  ```

  Očekuj redom `401` i `0`.

- Za proveru deaktivacije posle prijave koristi namenski fixture. Prijavi se dok je aktivan. Kada administrator potvrdi da je fixture deaktiviran, prvo pozovi profil sa još važećim access cookie-jem i očekuj `401`, zatim pozovi obnovu i očekuj `401` uz brisanje autentifikacionih cookie-ja. Postojeće rute koje proveravaju samo access JWT mogu prihvatati prethodno izdati token do isteka.
- Višeznačan centralni nalog potvrdi postojećim odobrenim fixture-om, ako ga ima. Očekuj `401` i ako je jedan od dva reda aktivan. Ako testna ograničenja sprečavaju takav fixture, zabeleži da je scenario pokriven izolovanim testom i da nije potvrđen na Oracle-u.
- Za odobrenu proveru privremenog Oracle prekida koristi izolovan testni backend i kontrolisani prekid koji ne utiče na druge korisnike. Uz još važeće tokene profil i refresh treba da daju `503`; refresh ne treba da obriše cookie-je. Bez odobrenog načina simulacije ostavi scenario neizvršen.

## 91.1.C.10 – Neispravni i istekli tokeni

Koristi nove, odvojene cookie sesije za negativne probe. Tako odgovor koji briše cookie-je ne utiče na osnovnu sesiju. Sledeći primer koristi stvarne vrednosti iz C.6 samo u memoriji testnog procesa.

```powershell
function New-TestCookieSession([string]$Name, [string]$Value) {
    $s = [Microsoft.PowerShell.Commands.WebRequestSession]::new()
    $s.Cookies.Add($apiRoot, [System.Net.Cookie]::new($Name, $Value, '/'))
    $s
}
(Invoke-TestApi '/users/get_user_by_token').StatusCode
(Invoke-TestApi '/users/get_user_by_token' -Session (New-TestCookieSession 'access_token' 'neispravan-token')).StatusCode
(Invoke-TestApi '/users/get_user_by_token' -Session (New-TestCookieSession 'access_token' $refresh)).StatusCode
(Invoke-TestApi '/tokens/renew_access' -Method POST -Session (New-TestCookieSession 'refresh_token' $access)).StatusCode
```

Očekuj četiri odgovora `401`. Za istek access tokena sačuvaj kopiju u memoriji i sačekaj do njegovog `expired_at`, pa je pošalji u odvojenoj sesiji kao `access_token`. Očekuj `401`. Ako je refresh još važeći, pošalji njega iz iste prijave kao `refresh_token` u drugoj sesiji i očekuj `200`. Za prethodno izdati legacy token koristi isključivo sačuvanu sesiju iz odobrenog testnog okruženja. Očekuj odbijanje starog para, povratak na login i uspešan ulaz posle nove prijave. Ako takva sesija nije dostupna, označi browser migracioni test kao neizvršen; validacija nedostajućih claimova već je pokrivena testovima paketa `token`.

## 91.1.C.11 – Regresija aplikacija i odjava

Sa svežom prijavom proveri postojeće rute i korisničke tokove na testnim podacima.

```powershell
(Invoke-TestApi '/mrc' -Session $session).StatusCode
(Invoke-TestApi '/mesecnit4?start_date=01.03.2020&end_date=31.03.2020' -Session $session).StatusCode
(Invoke-TestApi '/reports/pi-mm/pdf?start_date=01.03.2020&end_date=31.03.2020&tipd=1&komisija=0').StatusCode
```

Očekuj `200` za postojeće liste sa validnim parametrima i testnim grantovima. Za PDF očekuj `200` sa PDF sadržajem kada su testni podaci i zavisnosti raspoloživi. Ta ruta je trenutno javno registrovana. Poredi sadržaj sa postojećim testnim rezultatima, uz korekciju perioda ako testna baza nema navedene podatke.

**Za granu `fix/pgi-pdf-authorization`:** prethodna PDF provera predstavlja istorijski ugovor. Koristi odobreni PGI testni nalog i sledeći postupak umesto prethodnog PDF poziva:

```powershell
$pdfRoute = '/reports/pi-mm/pdf?start_date=01.03.2020&end_date=31.03.2020&tipd=1&komisija=0'
$me = Invoke-TestApi '/users/get_user_by_token' -Session $session
if ($me.StatusCode -ne 200) { throw 'Provera prijave nije uspela.' }
$profile = $me.Content | ConvertFrom-Json
if ($profile.user_id -le 0 -or 'PGI' -notin $profile.user_role) { throw 'Potreban je PGI testni nalog.' }
(Invoke-TestApi $pdfRoute).StatusCode
(Invoke-TestApi $pdfRoute -Session $session).StatusCode
$pdf = Invoke-WebRequest -Uri ([uri]::new($apiRoot, $pdfRoute)) -WebSession $session -Headers @{ 'X-PGI-Report-Identity' = [string]$profile.user_id } -SkipHttpErrorCheck -MaximumRedirection 0
$pdf.StatusCode
$pdf.Headers['Content-Type']
$pdf.Headers['Cache-Control']
```

Očekivano: anonimni zahtev 401, autentifikovani korisnik bez PGI role 403, prijavljeni PGI bez zaglavlja i vezani zahtev 200 sa `application/pdf` i `no-store` kada su testni podaci dostupni. Direktan URL u drugoj kartici istog browsera mora raditi sa važećim access cookie-jem. Ne ispisivati kolačiće ni sadržaj PDF-a. Proveriti i neispravno zaglavlje (400) i kanonski ID drugog korisnika (409), bez izmene prava ili podataka.

U testnom frontendu proveri portal, povratak na prvobitnu stranicu posle login-a, avatar, postojeće PGI prikaze, DDN listovne/Excel prikaze i BI kontrole za odgovarajući testni nalog. Proveri istek access tokena uz važeći refresh, automatsku obnovu, odjavu i ponašanje u dva taba. Zabeleži ako zakašnjeli odgovor neuspelog refresh-a obriše cookie-je novije prijave. DDN upis i autorstvo ostavi za odobren testni fixture i zasebnu proveru. Regresija iz ovog vodiča ne zahteva upis poslovnih podataka.

Na kraju pozovi odjavu sa sesijom koja ima važeće cookie-je:

```powershell
(Invoke-TestApi '/users/logout' -Method POST -Session $session).StatusCode
(Invoke-TestApi '/users/get_user_by_token' -Session $session).StatusCode
(Invoke-TestApi '/tokens/renew_access' -Method POST -Session $session).StatusCode
```

Očekuj redom `200`, `401` i `401`. Logout briše cookie-je te sesije. Prethodno kopirani tokeni mogu ostati važeći do isteka.

## 91.1.C.12 – Zapisnik i završetak

Za svaki korak upiši `PASS`, `FAIL` ili `NIJE IZVRŠEN`, uz očekivani i stvarni status ili bezbedno redigovanu grešku. Zabeleži testnu verziju backenda, Go verziju, potvrdu testnog odredišta i koji su fixtures bili dostupni. Sačuvaj razliku između rezultata automatizovanih testova, stvarnog Oracle pristupa i browser integracije. U zapisnik ne uključuj poverljive vrednosti ili sadržaj cookie-ja.

Zaustavi lokalni backend sa `Ctrl+C` i zatvori namenske terminale da se uklone procesne promenljive i vrednosti koje su ostale u memoriji PowerShell sesije. Faza 91.1 ostaje otvorena dok obavezne integracione provere ne budu završene i pregledane.

### Evidencija izvršenog kruga od 03.12.2026.

[Rezultati C.1–C.12](PHASE_91_1_INTEGRATION_TEST_RESULTS.md) navode koje provere su stvarno izvršene, uslovne i neizvršene. Značajan deo ručnih provera izveden je kroz Chrome DevTools (Network, Application i profilni odgovori), umesto predloženih PowerShell skripti. Skripte ostaju ponovljiv postupak za kontrolisane sesije. Za uslovnu proveru tipa ili isteka zabeleži da je odgovarajući cookie zaista poslat i da je rok potvrđen, bez kopiranja poverljive vrednosti u zapisnik. Za konkretne regresione korake vidi [REG-01 i REG-02](PHASE_91_1_REGRESSION_ANALYSIS.md).

## Dodatni integracioni test – GetAuthUserByID

Datum implementacije i verifikacije: 04.12.2026.

U okviru verifikacije faze 91.2.B dodat je parametrizovani integracioni test `TestGetAuthUserByID` u fajlu `repository/oraclerepo/user_test.go`.

Test proverava centralni identitet, AD korisničko ime i aktuelne role korisnika direktno iz Oracle baze.

### Environment varijable

| Varijabla | Namena |
|---|---|
| TIS_ORACLE_TEST | Vrednost 1 aktivira Oracle integracione testove |
| TIS_ORACLE_TEST_USERNAME | Očekivano AD korisničko ime |
| TIS_ORACLE_TEST_USER_ID | Očekivani pozitivni centralni ID korisnika |
| TIS_ORACLE_TEST_ROLES | Očekivane role, razdvojene zarezom |

Redosled rola nije bitan. Eksplicitno definisana prazna vrednost TIS_ORACLE_TEST_ROLES predstavlja korisnika bez rola.

Komanda za izvršavanje testa:

`go test -count=1 -v ./repository/oraclerepo -run '^TestGetAuthUserByID$'`

Pre izvršavanja obavezno potvrditi da konfiguracija konekcije vodi na testnu Oracle bazu. Nakon izvršavanja isključiti Oracle integracione testove i ukloniti privremene environment varijable.

Test ne menja podatke u bazi i ne koristi AD autentifikaciju.

### Rezultati verifikacije

- Testiranje tri različita centralna korisnika: PASS.
- Testiranje korisnika sa više rola: PASS.
- Testiranje korisnika sa jednom rolom: PASS.
- Negativni test sa namerno pogrešnim očekivanim rolama: očekivani FAIL, potvrđena ispravnost provere.
- Preskakanje integracionog testa kada je TIS_ORACLE_TEST=0: PASS.
- go test -count=1 ./...: PASS.
- go build ./...: PASS.
- go vet ./...: PASS.
- git diff --check: PASS.

Sve provere izvršene su na poslovnom računaru, uz Go 1.27.3. Poslovni kod, Oracle objekti i korisnička prava nisu menjani tokom implementacije i testiranja ove funkcije.
