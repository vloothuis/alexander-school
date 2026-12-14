# Voortgang per leerling: ontwerp en dreigingsmodel
Status: stap 1 tot en met 4 uit hoofdstuk 8 zijn gebouwd. De app bewaart met login de antwoorden en de
flashcards. Dit document vult [ONTWERP.md](ONTWERP.md)
aan. Verwijzingen naar code: `rela:` is de checkout `rela/school` (commit 2731696), `pratique:` is commit
0d764bf, `halyard:` is commit d1c9140. Punten met **(geprobeerd)** zijn op 13 december 2026 getest met de
huidige `oefentoets` en zelfgemaakte tokens.

Begrippen:
- **Pratique**: de proxy die de leerling laat inloggen. Elk verzoek gaat erdoor.
- **Token**: een ondertekend bericht (JWT) van Pratique dat zegt wie er inlogde. **Principal**: die persoon,
  zoals rela en de app hem kennen.
- **Blok**: een schoolperiode. **Stap**: wat een leerling in een blok oefent. **Eenheid**: wat telt in een
  stap: een onderwerp (met al zijn varianten) of een begrip (flashcard).

## 1. Wat we maken, en wat niet
De app onthoudt per leerling de antwoorden en de flashcards. De leerling ziet de eigen voortgang, kijkt kort
terug (reflectie), en kan de eigen gegevens downloaden en wissen. Een blok met stappen staat klaar in
`toetsen/`. De app rekent uit waar de leerling nu moet zijn.

Niet:
- Geen begeleider. Elke leerling ziet alleen de eigen gegevens. Later kan een aparte tabel zeggen wie met wie
  mag meelezen; de andere tabellen blijven dan gelijk.
- Geen cijferlijst, geen vergelijking met anderen, geen meldingen, geen blok per leerling.
- Een lopende toets overleeft een herstart niet (zie 9.5).
- Nog geen login op iOS en in de terminal (zie 8, "Later").

**Zonder login** werkt de app zoals nu en bewaart hij niets. Dat wordt een apart proces met een eigen adres.
De reden: met JWT-controle weigert rela elk verzoek aan `/api/` zonder geldig token met 401
(`rela:internal/httpapi/jwtgate.go:109`, geprobeerd). Eén proces kan dus niet allebei.

## 2. Gegevens
### Wat we bewaren
| Tabel | Veld | Waarom |
|---|---|---|
| `leerling` | `sub` | Herkent de leerling. Een willekeurig id uit Pratique, geen naam of e-mailadres. |
| | `laatst` (dag) | De dag waarop voor het laatst iets bewaard is. Bepaalt de bewaartermijn. |
| `antwoord` | `vraag` (id) | Bepaalt welke onderwerpen de leerling kent. |
| | `onderdeel` (id) | Houdt de grafiek per onderdeel kloppend als de vraag later verdwijnt. |
| | `dag` | Bepaalt wat het nieuwste antwoord is, en toont de verandering. |
| | `score` (0 tot 100, of leeg) | De score van de eerste poging. Leeg: de vraag was gezien, maar niet gemaakt. |
| `kaart` | `begrip` (id), `bakje` (0 tot 5) | De stand van de flashcard na de sessie. |
| | `gezien` (dag) | Kiest de volgende kaarten. De eerste keuze van een dag telt voor stijgen. |
| `reflectie` | `toets` (id), `dag` | Waar de reflectie over gaat. |
| | `zeker` (1 tot 4), `goed` en `aanpak` (onderdeel-id) | De drie keuzes van de leerling. `aanpak` stuurt de knop "Oefen dit". |

Vier regels houden dit klein:
1. **Eén antwoord per vraag per dag.** De eerste poging van de dag telt. Wie een vraag net met uitleg zag en
   hem opnieuw maakt, laat geen kennis zien. Dezelfde regel maakt een dubbele tik en een tweede apparaat
   onschadelijk. De app bewaart het antwoord na de eerste poging.
2. **Niet ingevuld is niet fout.** "Nakijken" rondt ook vragen af zonder antwoord
   (`paginas/provider.go:506-511`). Is bij de eerste poging geen enkel vakje ingevuld, dan bewaart de app
   "gezien", zonder score. Zo'n rij verlaagt nooit een bekend onderwerp. De uitleg is dan wel in beeld
   geweest, dus de vraag telt die dag niet meer mee. Een half ingevuld antwoord krijgt gewoon een score.
3. **Alleen de dag, geen tijdstip.** Een tijdstip toont wanneer een kind op is. Nergens is dat voor nodig. De
   dag is die in Nederland.
4. **Een bakje stijgt hoogstens één keer per dag**, en alleen bij de eerste keuze van die dag. "Nog niet" zet
   het altijd op 0. Een kaart is gekend vanaf bakje 3 (zoals nu, `sessie.Kaarten.Gekend`), dus na minstens
   drie dagen. In de sessie zelf draait de ronde zoals nu.

**Afgeleid, dus nergens opgeslagen:** de score per onderdeel en per week, de begrippen die de leerling nu nog niet kent, de
stand van een stap en de knop "Ga verder".

### Wat we niet bewaren
| Gegeven | Waarom niet |
|---|---|
| Getypte antwoorden | Een kind kan alles in een tekstvak zetten. Voor de voortgang is de score genoeg. De tekst blijft in het geheugen tot de sessie verloopt. |
| De gekozen optie en de tweede poging | Geen scherm gebruikt ze. |
| Naam, e-mailadres, IP-adres, apparaat | Niet nodig. Naam en e-mailadres staan in Pratique. De app toont het e-mailadres uit het token in het menu en bewaart het niet. |
| Cijfer van een hele toets | Volgt niet uit één antwoord per dag. De uitslag blijft zichtbaar zolang de sessie leeft. |

### Bewaren, downloaden en wissen
- **Aanmaken:** de rij in `leerling` ontstaat pas bij het eerste bewaarde antwoord, de eerste kaart of de
  eerste reflectie. Alleen inloggen of kijken bewaart niets. Een GET schrijft nooit.
- **Termijn:** een jaar na `laatst`. De app wist elke dag de leerlingen waarvan `laatst` ouder is.
- **Downloaden:** "Mijn gegevens" geeft een JSON-bestand met `sub`, `laatst` en alle rijen van de leerling.
  Titels van vragen en onderdelen staan erbij. Rijen waarvan de vraag niet meer bestaat, staan er ook in, met
  alleen het id.
- **Wissen:** met een bevestiging. Alle rijen gaan in één transactie weg, en ook de lopende sessies.
  Daarna maakt `VACUUM` het bestand opnieuw, zonder resten van de gewiste rijen.
- **Back-ups**, ook die van voor een migratie, verdwijnen na 14 dagen. Het scherm zegt dat wissen daar zo lang
  kan duren. Na terugzetten wist de app opnieuw wie intussen gewist was (zie 4, "Wislijst").

**Buiten de app.** Pratique heeft een eigen PostgreSQL-database met e-mailadressen, met eigen back-ups. De
beheerder kiest daarvan de termijn. Het auditlog van Pratique gaat standaard naar het logboek
van de server. In de database blijft het minstens 12 maanden (`pratique:docs/10-operations.md:641-643`). Pratique verwijdert nooit een gebruiker
(`pratique:docs/06-guide.md:351`). "Wissen" in de app raakt dit niet. Het scherm zegt dat (zie 9.6).

### Privacy: voorstel voor de eigenaar
Dit is geen juridisch advies. De eigenaar stelt het vast.

| Onderwerp | Voorstel |
|---|---|
| Doel | De leerling helpen zelf te zien wat nog geoefend moet worden. Niet beoordelen, niet delen. |
| Betrokkenen | De leerlingen met een account. Zij zijn minderjarig. |
| Grondslag | Binnen het eigen gezin: waarschijnlijk huishoudelijk gebruik, waarvoor de AVG niet geldt. Voor anderen: toestemming. Onder de 16 geeft een ouder die. |
| Classificatie | Vertrouwelijk. Geen bijzondere persoonsgegevens, maar leerresultaten van een kind zeggen veel. |
| Ontvangers | De beheerder, de hostingpartij, de plek van de back-ups en de mailprovider die de inlogcodes verstuurt. Verder niemand. |
| DPIA (onderzoek naar privacyrisico's) | Voor het eigen gezin niet nodig. Voor een school of andere gezinnen eerst beoordelen: het gaat om kinderen en om het volgen van hun resultaten. |

## 3. Wie ben je
1. De browser stuurt een cookie naar Pratique. Pratique zoekt de sessie op en eist een actief lidmaatschap van
   een organisatie (`pratique:internal/app/app.go:587-615`).
2. Pratique haalt elke `Authorization`-header van de client weg en zet er een eigen token in
   (`pratique:internal/proxy/proxy.go:599-600`). Dat is 9 minuten geldig
   (`pratique:internal/signer/signer.go:21`). Een token voor de browser bestaat niet; de leerling heeft alleen
   het cookie.
3. rela controleert de handtekening (alleen ES256), de uitgever, het doel (`aud`) en de verloopdatum
   (`rela:internal/jwtauth/verifier.go:109-117`). De `sub` uit het token wordt de gebruiker van het verzoek.
4. De app vraagt via `Host.API` in hetzelfde proces `GET /api/v1/_me` op. `user` is de `sub`, omdat
   `-read-only` een `acl.yaml` uitschakelt (`rela:pkg/relaserver/main.go:227`). Eén functie in de app doet dit.
   Is `user` leeg of `unknown`, dan volgt een fout, nooit "anoniem".

**De sleutel is `sub`.** Pratique maakt hem willekeurig (`usr_…`) en zet hem in elk token
(`pratique:internal/app/adapters.go:115-118`). Het e-mailadres kan wijzigen en is daarom geen sleutel. Een
andere Pratique-installatie geeft andere id's: de database hoort bij één installatie.

### Instellingen
- De app krijgt een eigen Pratique. Een installatie bedient één app
  (`pratique:internal/config/config.go:565-568`) en heeft PostgreSQL nodig.
- `signup.self_serve_orgs: false`. De beheerder nodigt leerlingen uit. Wie met een e-mailcode inlogt zonder
  lidmaatschap, komt niet in de app.
- Pratique doet zelf TLS. Anders krijgt het cookie geen `Secure` (`pratique:internal/app/app.go:221`).
- `security_posture: strict`: opnieuw inloggen na 8 uur zonder gebruik of na 24 uur. Dat past bij een gedeelde
  computer. De standaard is 12 uur en 7 dagen.
- `anonymous_paths: ["/api/halyard/*"]`. De naam klinkt als een gat, maar rela eist hier nog steeds een token.
  Zonder deze regel stuurt Pratique een verlopen verzoek door naar een inlogpagina, en de Halyard-webclient
  volgt geen redirect (`halyard:ts/lit/src/fetch.ts:46`). Nu krijgt hij een nette 401.
- `oefentoets` draait met `-read-only`, `-jwt-issuer`, `-jwt-audience`, `-jwt-jwks-url`,
  `-jwt-header=Authorization` en `-allowed-origin`.

### De voordeur
Pratique stuurt twee dingen door die de app niet moet krijgen. Het eerste is de publieke hostnaam. Een app op
`127.0.0.1` weigert die (`rela:internal/httpapi/middleware_security.go:102-108`, geprobeerd). Het tweede is
het login-cookie `pratique_sid`: Pratique haalt alleen `Authorization` en `X-Pratique-Anonymous` weg
(`pratique:internal/proxy/proxy.go:234-242`). Wie dat cookie heeft, is de leerling.

`oefentoets` krijgt daarom een eigen kleine HTTP-server, de voordeur, in hetzelfde proces. Pratique stuurt
alles daarheen. De voordeur:
- zet `Host` op het adres van rela en haalt `Cookie` weg;
- laat van `/api` alleen `/api/halyard/` door, en weigert vreemde paden (zie "Stap 2 precies");
- laat buiten `/api` alleen GET en HEAD door, dus geen webhooks van rela;
- logt geen headers, geen pad en geen query.

rela heeft geen plek om deze code in te haken. `relaserver.Main` start zelf een server en geeft de handler
niet uit (`rela:pkg/relaserver/main.go:559`, `:631-640`). `UI.Mount` komt pas na de controle op `Host`
(`rela:internal/httpapi/router.go:164-168`). De voordeur stuurt daarom door naar rela op een tweede
loopback-poort. `Main` neemt een `context`, dus beide servers stoppen samen. In een proefversie kwamen
verzoeken aan zonder cookie en gaf `/api/v1` 404 (geprobeerd). Een los proxyprogramma is niet nodig.

### Stap 2 precies
**Aanzetten.** De omgevingsvariabele `OEFENTOETS_VOORDEUR` noemt het adres van de voordeur, zoals
`127.0.0.1:8090`. Is hij gezet, dan draait de app **met login**; anders zonder. Gezet maar leeg is een fout.
`-port` blijft de poort van rela. Een half ingestelde login is gevaarlijk, want sessies zouden dan geen
eigenaar hebben. Eén functie leest daarom alle vlaggen, voor beide vormen:
- Alleen `-naam=waarde` mag, en `-read-only`, `-quiet` en `-verbose` zonder waarde. Al het andere weigert hij,
  ook `-naam waarde`, want dat is dubbelzinnig. Alleen `-allowed-origin` mag vaker voorkomen.
- **Zonder login** mogen `project`, `port`, `bind`, `read-only`, `quiet`, `verbose`, `allowed-origin`,
  `access-log` en `query-ceiling`. Een gezette `RELA_JWT_*` is een fout.
- **Met login** mogen `project`, `port`, `read-only`, `quiet`, `allowed-origin` en de vier `jwt-*`. `bind` valt
  weg: rela luistert dan op `127.0.0.1`. Van de variabelen die met `RELA_` beginnen, mag alleen `RELA_JWT_*`.
- **Met login verplicht**, gerekend met de waarde die rela echt gebruikt: uitgever, doel en sleuteladres;
  `jwt-header` is `Authorization`; minstens één `allowed-origin`; `port` van 1 tot 65535. De voordeur is
  `127.0.0.1` of `::1`, op een andere poort.

**Start en stop.** De voordeur opent zijn poort eerst, en geeft 502 tot rela zich bewezen heeft. Het bewijs: de
UI geeft op één vast pad een willekeurige waarde die bij de start gemaakt is. De voordeur vergelijkt die, en
stuurt dat pad nooit door. Zo komt een token nooit bij een ander programma op die poort. Bij het stoppen sluit
de voordeur eerst. Een lopend verzoek krijgt dan nog 4 seconden. Valt de voordeur uit, dan stopt rela ook en
eindigt het programma met een foutcode.

**Paden.** De voordeur kijkt naar het gedecodeerde pad. Hij weigert elk pad dat `path.Clean` verandert (een `/` aan
het eind mag), en elke gecodeerde `/` of `\`.

**Wie.** Eén laag in `ui` zit voor de binding en de figuren. Hij vraagt `_me` op en zet de leerling in de context
van het verzoek. Een 401 van `_me`, een lege gebruiker of `unknown` geeft 401. Elke andere fout geeft 500. Wie
de context zonder leerling gebruikt, krijgt een fout. Zonder login zet dezelfde laag een lege leerling neer.

**Limiet, alleen met login.** De voordeur ziet alleen het adres van Pratique en kan leerlingen niet uit elkaar
houden zonder het token te controleren. De limiet zit daarom in de laag hierboven: per leerling 300 verzoeken
per minuut, met 100 ineens. Daarboven volgt 429. Een verzoek zonder geldig token komt niet voorbij rela.

**Eigenaar.** `Opslag.Bewaar(s, eigenaar)` en `Opslag.Haal(id, eigenaar)` vragen allebei een eigenaar. Een andere
eigenaar krijgt `nil`, net als bij een onbekend id, en de sessie telt dan niet als gebruikt. Een leerling
heeft hoogstens 20 sessies en 6 MB. Komt er een bij, dan vervallen zo nodig de eigen sessies die het langst niet
gebruikt zijn. Een grote oefenronde telt voor ruim 1 MB, dus zonder grens in MB zouden drie leerlingen de
opslag vullen. `Bewaar` rekent eerst uit of er dan plaats is, en gooit pas daarna weg. Met login mag alles samen
256 MB zijn. Zonder login blijven de oude grenzen.

**Tekst.** Met login zegt het eerste scherm wat de app bewaart. De webclient staat met login
op `no-store`.

**Logboek.** Faalt een token, dan logt rela zelf het pad, en dat kan het id van een sessie bevatten. Door de
controle op de eigenaar geeft dat id geen toegang.

### Inloggen, uitloggen en fouten
| Situatie | Wat er gebeurt |
|---|---|
| Niet ingelogd, pagina openen | Pratique stuurt naar het inlogscherm en daarna terug naar dezelfde pagina. |
| Login verlopen tijdens een toets | De app geeft 401. De webclient herlaadt de pagina één keer, en Pratique laat inloggen. Komt er daarna weer een 401, dan toont hij een foutmelding en herlaadt hij niet meer. De sessie staat nog op de server, met de bewaarde antwoorden. Alleen een net getypt antwoord gaat verloren. |
| Token ontbreekt, is verlopen of heeft een ander doel | 401, zonder uitleg (alle drie geprobeerd). |
| Token nog niet geldig doordat klokken verschillen | 401. rela staat geen verschil toe (`verifier.go:104`, geprobeerd met 30 seconden). Pratique en de app staan daarom op één machine, of gebruiken allebei NTP. |
| De sleutels van Pratique zijn onbereikbaar | De app start niet. Een draaiende app houdt de bekende sleutels. |
| Uitloggen | Een link in het menu naar `/__pratique/auth/logout`. Pratique vraagt een bevestiging en wist de sessie (`pratique:internal/web/auth_handlers.go:236-289`). |

**Iemand bereikt de poort van de app zelf.** Een zelfgemaakte header werkt niet, want de handtekening klopt
niet. rela weigert te starten als naast JWT ook `-principal-header` of `$RELA_DATAENTRY_USER` aanstaat
(`rela:pkg/relaserver/main.go:329-364`). `X-Pratique-Anonymous` geeft geen toegang (geprobeerd). De app voegt
eigen controles bij de start toe, zie 4.

## 4. Opslag
| | rela-records in dit project | Tweede rela-server met SQLite | Eigen SQLite-bestand |
|---|---|---|---|
| Plek van de gegevens | Bestandsbuild: `records/` in de projectmap (`rela:internal/appbuild/records.go:62`). Dat is `toetsen/`, dus verboden. SQLite-build: in één bestand met de vragen. | Los van de vragen. | Los van de vragen. |
| Vragen uit git verversen | In de SQLite-build lastig: de import weigert een database met entiteiten (`rela:docs/sqlite-backend.md:235`). | Geen probleem. | Geen probleem. |
| `-read-only` | Moet weg. `acl.yaml` wordt de enige grens, ook voor `/api/v1`. | Moet weg op de tweede server. | **Blijft.** rela bevat geen leerlinggegevens. |
| Wissen | Het auditlog houdt per rij de gebruiker en de eigenaar bij. | Idem. | Alles in één transactie weg. |
| Eén antwoord per vraag per dag | Records hebben geen unieke sleutel per eigenaar. | Idem. | Primaire sleutel. |

**Keuze: een eigen SQLite-bestand.** De belangrijkste reden: rela blijft alleen-lezen, dus een fout in een
toegangsregel kan geen leerling tonen. De prijs is dat de app zelf de toegang controleert. Dat houden we
klein: het pakket `leerdata` geeft alleen een `Leerling` uit, gemaakt met de principal van het verzoek. Elke
functie hangt aan die `Leerling`. Geen pagina of formulier geeft een leerling-id door. `modernc.org/sqlite` zit
al in het programma via rela.

### Plek en start
De omgevingsvariabele `OEFENTOETS_LEERDATA` noemt het bestand, zoals `/var/lib/oefentoets/leerdata.db`. Een
eigen vlag kan niet zonder meer, want rela weigert onbekende vlaggen. De app start niet als:
- de variabele er is zonder de drie `-jwt-*`-instellingen (vlag of `RELA_JWT_*`), of andersom;
- `-read-only` ontbreekt, of `-bind` of de voordeur geen loopback is;
- het bestand in het rela-project of in een git-map ligt (een map met `.git` erboven);
- de map voor anderen leesbaar is. De map krijgt 0700, de bestanden 0600.

### Schema
```sql
CREATE TABLE leerling (id INTEGER PRIMARY KEY,  -- willekeurig, 63 bits
  sub TEXT NOT NULL UNIQUE, laatst TEXT NOT NULL) STRICT;
CREATE TABLE antwoord (leerling INTEGER NOT NULL REFERENCES leerling(id) ON DELETE CASCADE,
  vraag TEXT NOT NULL, dag TEXT NOT NULL, onderdeel TEXT NOT NULL,
  score INTEGER CHECK (score BETWEEN 0 AND 100),  -- NULL: gezien, niet gemaakt
  PRIMARY KEY (leerling, vraag, dag)) STRICT, WITHOUT ROWID;
CREATE TABLE kaart (leerling INTEGER NOT NULL REFERENCES leerling(id) ON DELETE CASCADE,
  begrip TEXT NOT NULL, bakje INTEGER NOT NULL CHECK (bakje BETWEEN 0 AND 5), gezien TEXT NOT NULL,
  PRIMARY KEY (leerling, begrip)) STRICT, WITHOUT ROWID;
CREATE TABLE reflectie (leerling INTEGER NOT NULL REFERENCES leerling(id) ON DELETE CASCADE,
  toets TEXT NOT NULL, dag TEXT NOT NULL,
  zeker INTEGER CHECK (zeker BETWEEN 1 AND 4), goed TEXT, aanpak TEXT,
  PRIMARY KEY (leerling, toets, dag)) STRICT, WITHOUT ROWID;
```

- **Migratie:** `PRAGMA user_version` en genummerde stappen in de code. Elke stap is een transactie. Voor een
  stap maakt de app een back-up. Een nieuwere versie dan het programma kent: niet starten.
- **Instellingen per verbinding**, in de DSN: `journal_mode=DELETE`, `busy_timeout`, `foreign_keys`,
  `secure_delete` en `BEGIN IMMEDIATE`. rela beschrijft waarom een losse `PRAGMA` niet genoeg is (`rela:internal/sqlitedb/sqlitedb.go`).
- **Back-up:** elke nacht `VACUUM INTO` naar een map ernaast. Alle back-ups, ook die van voor een migratie,
  verdwijnen na 14 dagen. De beheerder kopieert ze versleuteld naar een andere plek, met dezelfde termijn.
- **Wislijst:** een los bestand `gewist.jsonl` naast de database, met de id's van gewiste leerlingen. Zo komt
  niemand terug met een oude back-up. De beheerder bewaart buiten de server alleen de nieuwste kopie. Zie "Stap
  3 precies".

### Stap 3 precies
**Aanzetten.** Met login is `OEFENTOETS_LEERDATA` verplicht; zonder login is hij verboden. `main` opent de
database voordat rela start, dus ook voordat de voordeur opengaat. Lukt dat niet, dan stopt het programma met
een foutcode. `main` sluit de database pas als rela en het onderhoud gestopt zijn.

**Pakket `leerdata`.** `Open` geeft een `Opslag`. `Opslag.Voor(sub)` geeft een `Leerling` en weigert een lege
`sub`. Alleen de laag die het token leest, levert die `sub`. Alleen een `Leerling` kan antwoorden bewaren, lezen of
wissen. Het schema heeft in deze stap `leerling` en `antwoord`. `kaart` en `reflectie` komen met een migratie in
stap 4 en 6.

**Eén verbinding, geen WAL.** De app gebruikt één verbinding met `journal_mode=DELETE` en één slot voor lezen en
schrijven. Voor een paar leerlingen is dat snel genoeg. Een WAL-bestand kan na een crash oude rijen terugbrengen
in een teruggezette back-up, en een mislukt checkpoint geeft geen fout (allebei geprobeerd). Wachten op het slot
en de actie zelf duren samen hoogstens 3 seconden. Wie het slot heeft, neemt nooit het slot van een sessie.

**Openen.**
1. Los symbolische links in het pad op, en controleer de map: 0700, niet in het project, geen `.git` erboven.
   Een map die niet bestaat, maakt de app zelf. Het bestand ontstaat met 0600.
2. Neem een slot (`flock`) op `leerdata.db.slot`. Een tweede proces op dezelfde database start niet.
3. Staat er een `leerdata.db.terug`, controleer die dan: `PRAGMA quick_check`, de versie en de tabellen. Gooi daarna de oude database
   met `-wal`, `-shm` en `-journal` weg, en geef de back-up de gewone naam. De beheerder zet dus nooit zelf
   bestanden over elkaar.
4. Maak een nieuwe database met een lege wislijst. Bestaat de database al en de wislijst niet, dan start de app
   niet. De beheerder legt dan de kopie terug, of een leeg bestand als hij het risico aanvaardt. Is de
   database weg terwijl er back-ups zijn, dan start de app ook niet.
5. Wis iedereen die op de wislijst staat.

**Bewaren.** `Poging` legt bij de eerste poging meteen de score en "leeg" vast, want daarna wist hij een foute
keuze. De sessie onthoudt erbij de dag en of het antwoord al bewaard is. Na elke submit bewaart de app in één
transactie alle eerste pogingen die nog niet bewaard zijn. Mislukt dat, dan gaat de toets door, staat de
melding op de pagina, en probeert de volgende submit het opnieuw. "Alleen foute vragen opnieuw" neemt over wat
nog niet bewaard is, en ook de telling, zodat een tweede poging niet de eerste wordt. Bewaren gaat door als de browser weggaat.
Een herhaling in een oefenronde telt niet. De score wordt naar beneden afgerond, dus alleen een helemaal goed
antwoord geeft 100. `laatst` gaat nooit terug. Wie net na middernacht een vraag opnieuw maakt, begint een nieuwe
dag; dat aanvaarden we. Dat geldt ook voor wie na een databasefout een heel nieuwe toets begint.

**Wissen.** Per leerling telt de app in het geheugen hoe vaak er gewist is, de **telling**. Een sessie onthoudt de
telling van haar begin. Is die verouderd, dan weigert `leerdata` het antwoord. Zo kan een lopend verzoek niets
terugzetten. De volgorde onder het slot: regel in de wislijst (met `fsync`), rijen weg, telling omhoog, `VACUUM`.
Daarna verdwijnen de lopende sessies. `VACUUM` is nodig: met alleen `secure_delete` bleef soms een rest van een rij
in het bestand staan (geprobeerd). Mislukt de wislijst of de transactie, dan gaat de regel weer weg, is er niets
gewist, en zegt het scherm dat. Is er niets te wissen, dan komt er ook geen regel. Wissen gaat door als de
browser weggaat, en vraagt een submit met een bevestiging.

**Wislijst.** `leerling.id` is een willekeurig getal van 63 bits. Een regel in `gewist.jsonl` bevat alleen dat id en
de dag: `{"dag": …, "id": …}`. Bij **elke** start wist de app deze id's. Wie na het wissen terugkomt, heeft een
nieuw id en blijft dus staan. Dit werkt voor elke back-up, ook voor een snapshot van de hostingpartij. Regels
blijven 13 maanden; een nog oudere back-up valt onder de termijn van een jaar. Een halve laatste regel (door een
crash) knipt de app af. Elke andere onleesbare regel houdt de start tegen.

**Onderhoud.** Bij de start en daarna elke nacht vanaf 3 uur, elk onderdeel los van de andere: oude back-ups
weg, oude regels van de wislijst weg, de termijn toepassen, `VACUUM`, en een back-up als die er van die dag nog
niet is. Mislukt er iets, dan volgt een regel in het logboek en een uur later een nieuwe poging. De termijn wordt
bij de start toegepast voordat de voordeur opengaat.

**Back-up.** `VACUUM INTO` naar een leeg tijdelijk bestand met 0600 in `backup/`. Daarna `quick_check`, `fsync` op
bestand en map, en pas dan de naam `leerdata-2026-12-14.db`. De datum in de naam bepaalt wanneer een back-up weg
mag. Achtergebleven tijdelijke bestanden verdwijnen bij elk onderhoud.

**Routes.** `paginas` krijgt een tabel met alle routes in plaats van een `switch`. De test met twee leerlingen
heeft een eigen lijst en vergelijkt die met de tabel. De app kent de nieuwe routes alleen met login:

| Route | Wat |
|---|---|
| `/voortgang` | Per toets: per onderdeel hoeveel onderwerpen bekend zijn. |
| `/voortgang/{toets}` | De onderwerpen per onderdeel, met "bekend", "nog niet" met score en dag, "gezien, niet gemaakt" of "nog niet gemaakt". |
| `/gegevens` | Wat de app bewaart, hoelang, wie erbij kan, downloaden en wissen. |
| `/_menu` | De schermen, het e-mailadres en "Uitloggen". |
| `/api/halyard/gegevens.json` | De download. Alleen GET, `no-store`, als bijlage. |

Een onderwerp zonder tekst (een som of een figuur) heet "Som 3" of "Figuur 2", naar de plaats in het
onderdeel. De download bevat `sub`, `laatst`, en per antwoord de id's, de titels, de dag en de score.

**Webclient.** Bij een 401 herlaadt hij de pagina, behalve als hij dat in de laatste minuut al deed. Het tijdstip
staat in `sessionStorage`. Een markering die een geslaagd verzoek wist, kan een lus geven als het ene adres
200 geeft en het andere 401. Kan hij niets in `sessionStorage` zetten, dan herlaadt hij niet.

**Logboek.** De app logt bij onderhoud en fouten alleen aantallen en de fout, nooit een `sub` of het id van een
vraag.

| Extra dreiging in deze stap | Maatregel |
|---|---|
| Een lopend verzoek zet gewiste gegevens terug. | De telling per leerling, gecontroleerd onder hetzelfde slot als het wissen. |
| Een teruggezette back-up of snapshot brengt een leerling terug. | De wislijst met willekeurige id's, toegepast bij elke start, voordat de voordeur opengaat. |
| Oude hulpbestanden van SQLite mengen zich met een back-up. | De app zet zelf terug en gooit ze eerst weg. Geen WAL. |
| Een half geschreven back-up lijkt een goede. | Tijdelijke naam, `quick_check`, `fsync`, dan hernoemen. |
| Een andere gebruiker van de server leest de database of een back-up. | Map 0700, bestanden 0600, gecontroleerd bij elke start. |
| Een andere website start de download of het wissen. | rela eist een bekende `Origin` of `Referer`. Wissen is een POST met JSON. |
| De download blijft achter op een gedeelde computer. | De tekst bij de knop waarschuwt daarvoor. |
| Een tekst uit een vraag wordt opmaak of een script op het scherm. | Tekst gaat door `md`, en de download is JSON met `nosniff` als bijlage. |
| Een trage of volle schijf legt de toets stil. | Hoogstens 3 seconden wachten, en de toets gaat door. |

Restrisico's van deze stap:
- Verwijderde bestanden kunnen op de schijf leesbaar blijven. Advies: een versleutelde schijf.
- Een klok die ver vooruit staat, wist leerlingen en back-ups. Advies: NTP, en back-ups ook buiten de server.
- Is de kopie van de wislijst ouder dan de laatste wisactie, dan merkt niemand dat bij het terugzetten.

### Stap 4 precies
**Wat we bewaren.** Per leerling en per begrip één rij in `kaart`: het begrip, het bakje en de dag. Meer niet: geen
geschiedenis, geen tijdstip, en niet hoe vaak de leerling een kaart zag.

**Eén regel voor het bakje**, als functie in `leerdata`. De database en de sessie gebruiken dezelfde functie. Een
keuze heeft een begrip, een dag en "wist ik" of "nog niet":

| Keuze | De dag is later dan `gezien` | Dezelfde dag | Een eerdere dag |
|---|---|---|---|
| Wist ik | bakje + 1, hoogstens 5 | blijft gelijk | telt niet |
| Nog niet | 0 | 0 | hoogstens 1 |

Een eerdere dag komt alleen voor als een keuze van gisteren pas vandaag bewaard wordt. Na "Nog niet" gisteren kan
het bakje vandaag hoogstens 1 zijn. Bij een eerdere dag verandert `gezien` niet.

Een nieuwe kaart heeft bakje 0 en geen dag. Verder is `gezien` na een keuze de dag van die keuze. Zonder login
is er geen dag, en stijgt het bakje bij elke "Wist ik", zoals nu.

**Bewaren.** Na elke keuze leest, berekent en schrijft `BewaarKaarten` in één transactie onder het slot. Twee
apparaten tegelijk laten een kaart dus niet twee keer stijgen. De functie controleert dezelfde telling als
`Bewaar`, en geeft de stand van alle kaarten van de leerling terug. De sessie neemt die over. Bij elke bewaarde
keuze gaat `laatst` mee, ook als het bakje gelijk blijft.

**Na een fout.** De sessie houdt de keuzes die nog niet bewaard zijn, hoogstens één per begrip per dag: "Nog niet"
wint van "Wist ik". De volgende submit probeert het opnieuw, de oudste dag eerst, in één transactie. Nog een keer dezelfde keuze bewaren verandert niets,
ook als de eerste keer toch gelukt was. Een sessie duurt hoogstens 12 uur, dus de lijst blijft klein.

**Beginnen.** Een nieuwe sessie leest eerst de telling, dan de bewaarde kaarten, en schudt daarna. De telling
verandert niet meer, ook niet bij "Nog een ronde". Lukt het lezen niet, dan begint de ronde leeg, met de melding dat
de eerdere voortgang niet geladen is. Na de eerste keuze die wel bewaard is, klopt de stand weer. Kaarten die vandaag nog niet geweest zijn komen eerst, en
daarbinnen de laagste bakjes. "Wis voortgang" bestaat met login niet; de server weigert die actie dan ook.

**Schermen.** De flashcards leggen met login uit: "Een kaart is goed gekend als je hem op 3 dagen meteen wist. Na
'Nog niet' begin je opnieuw, en telt pas een volgende dag weer." Voortgang toont per onderdeel hoeveel flashcards goed gekend zijn, zonder lijst: een
toets heeft tot 239 begrippen. "Mijn gegevens" en de download noemen de flashcards ook. De positie van deze
pagina's hangt ook af van de kaarten (een hash), want een bakje kan veranderen zonder nieuwe rij. Wie alleen flashcards doet, ziet
die ook bij Voortgang en "Mijn gegevens".

**Migratie.** Het schema is een lijst van stappen. Een database met versie 1 krijgt bij de start, voordat de
voordeur opengaat:
1. oude back-ups weg, en de wislijst en de termijn, zodat een gewiste of verlopen leerling niet in de nieuwe
   back-up komt;
2. een back-up met de naam `leerdata-2026-12-15.v1.db`, of `.v1.2.db` als die naam al bestaat;
3. de stap en het nieuwe versienummer, in één transactie. Mislukt die, dan gaat de back-up van punt 2 weer weg;
4. het gewone onderhoud.

Mislukt punt 1, 2 of 3, dan start de app niet en blijft het schema zoals het was. Een nieuwe database krijgt meteen
alle stappen, zonder back-up.

Ook deze back-up verdwijnt na 14 dagen. De controle van een back-up eist de tabellen die bij zijn versie horen. Het
oude programma weigert een nieuwe database. Terug naar het oude programma kan met de back-up van voor de migratie;
wat daarna bewaard is, gaat dan verloren.

| Extra dreiging in deze stap | Maatregel |
|---|---|
| De client stuurt een begrip of bakje dat niet klopt. | De client stuurt alleen "Wist ik" of "Nog niet" bij de kaart van nu. Het begrip komt uit de sessie, het bakje uit de database. |
| Een dubbele tik of een tweede apparaat laat een kaart te snel stijgen. | De regel hierboven, in één transactie. |
| Een lopende ronde zet gewiste kaarten terug. | Dezelfde telling als bij antwoorden. |
| Een migratie maakt de database stuk, of stopt halverwege. | Eerst een gecontroleerde back-up, dan één transactie. |
| De back-up van voor de migratie bewaart gewiste leerlingen langer. | Eerst wissen, dan de back-up. Dezelfde 14 dagen. |
| Een leerling vult de schijf. | Hoogstens één rij per begrip. |

Restrisico's van deze stap:
- Wie steeds "Wist ik" kiest zonder na te denken, krijgt een te mooie stand. Dat raakt alleen die leerling.
- Mislukt het bewaren van de laatste kaart en stopt de leerling, dan gaat die keuze verloren. De melding stond er wel.
- Valt de server uit tussen de back-up en de migratie, dan blijft die back-up staan, hoogstens 14 dagen.
- Stond de klok vooruit, dan stijgen de kaarten van toen pas weer na die dag. Advies: NTP.

### Gelijktijdig gebruik
| Geval | Gedrag |
|---|---|
| Twee apparaten | Elk heeft een eigen sessie. Voor een vraag telt het eerste antwoord van de dag. Bij een kaart kan alleen de eerste keuze van de dag het bakje laten stijgen; "Nog niet" zet het altijd op 0. |
| Dubbele tik | De sessie houdt hem nu al tegen. De primaire sleutel doet dat nog eens. |
| Lange sessie | Elk verzoek draagt een vers token. De sessie blijft 4 uur zonder gebruik, hoogstens 12 uur. Na middernacht telt de nieuwe dag. |
| Wissen tijdens een toets | Opslaan en wissen delen één slot. Een sessie van voor het wissen bewaart niets meer, dus de leerling komt niet ongemerkt terug. |
| De database is vol of kapot | De toets gaat door. De pagina meldt: "Je voortgang wordt nu niet bewaard." |

### Sessies krijgen een eigenaar
`sessie.Sessie` krijgt een veld met de `sub`. `Page`, `Submit` en de route voor figuren van sommen
(`ui.figuren.som`) vergelijken hem met het verzoek. Een verschil geeft hetzelfde antwoord als een sessie die
niet bestaat. Een leerling heeft hoogstens 20 sessies tegelijk. `toets.Item` krijgt de id's van de vraag en
het onderdeel, want een sessie kent die nu niet. Flashcards gaan van term naar id.

**"Wis voortgang" bij flashcards** (`paginas/provider.go:401-404`) verdwijnt met login. Wissen kan dan alleen
via "Mijn gegevens". Zo is er één plek die wist. Zonder login blijft de knop.

## 5. Blokken en stappen
| Type | Velden | Relaties |
|---|---|---|
| `blok` | `titel`, `begin`, `eind` (datum) | |
| `stap` | `titel` (optioneel), `soort` (vragen of kaarten), `begin`, `streefdatum`, `toetsdatum` (optioneel), `doel` (procent, standaard 80), `volgorde` | `stap_in` naar één blok; `stap_toets` naar één toets; `stap_onderdeel` naar onderdelen (geen: alle) |

De server controleert een stap bij het laden: begin ≤ streefdatum ≤ toetsdatum, de onderdelen horen bij de
toets, en een stap met kaarten duurt minstens drie dagen. Een foute stap doet niet mee en komt in het logboek,
zoals nu bij sommen. Klaarzetten gaat in git of met rela-sail.

### Eerst de id's vastzetten
`omzetten.js` maakt het id van een vraag uit haar **plaats** in de lijst (regel 165 en 170), en dat van een
begrip uit plaats en term (regel 177). Komt er een vraag tussen, dan krijgen latere vragen het id van een
andere vraag. Oude antwoorden horen dan bij de verkeerde vraag. Voor sommen geldt hetzelfde: `generator` is de
plaats (regel 133), en `sommen.go:51-53` telt die plaats opnieuw in het script. Dit moet opgelost zijn voordat
er iets bewaard wordt:
- Het script slaat een toets over die al in `toetsen/` staat (zie 9.4).
- Elke som krijgt in het script een eigen `sleutel`, die `sommen.go` leest. De 26 sommen van nu houden hun naam,
  zoals `lin.5`. Een dubbele of ontbrekende sleutel geeft een melding.
- `sail/README.md:74` zegt nu om eerst `entities`, `relations` en `custom` met `rm -rf` te wissen. Die regel
  verdwijnt, en ook de zin dat opnieuw omzetten dezelfde bestanden geeft.
- Een vraag met een andere betekenis krijgt voortaan een nieuw id, en begint dus zonder antwoorden.

### Waar moet ik nu zijn
Alles is rekenen met hele getallen op de inhoud van nu. Een eenheid is **vandaag geweest** als er vandaag een
antwoord, een "gezien" of een kaartkeuze bij is bewaard. Bij een onderwerp telt elke variant.

```text
eenheden  = onderwerpen (vragen) of begrippen (kaarten) van de stap
per stuk  = 1 punt bij vragen, 3 punten bij kaarten
nodig     = naar boven afgerond: doel% × aantal eenheden × per stuk
stand     = vragen:  aantal onderwerpen dat de leerling kent
            kaarten: som van min(bakje, 3)
dagen     = streefdatum − begin + 1;  d = vandaag − begin
verwacht(d) = naar beneden afgerond: nodig × d / dagen, met d van 0 tot dagen
haalbaar  = vragen:  onbekende onderwerpen die vandaag nog niet geweest zijn
            kaarten: kaarten onder bakje 3 die vandaag nog niet geweest zijn
vandaag te doen = min(haalbaar, max(0, verwacht(d + 1) − stand))
```

Een onderwerp is bekend als het gemiddelde op de laatste dag **met een score** minstens 80 is, over alle
varianten met een score van die dag. Een later fout antwoord haalt het onderwerp dus weer weg; een leeg
antwoord niet. Een onderwerp zonder score telt als 0.

| Toestand | Voorwaarde, van boven naar beneden |
|---|---|
| voorbij | vandaag is na de toetsdatum, of na het eind van het blok |
| klaar | stand ≥ nodig |
| straks | vandaag is voor het begin |
| te laat | vandaag is na de streefdatum |
| achter | stand < verwacht(d) |
| op schema | anders |

"Ga verder" kiest de eerste stap die te laat is, dan achter, dan op schema. Bij gelijke stand telt de vroegste
streefdatum. De knop start hoogstens 20 eenheden die haalbaar zijn. Een stap zonder haalbare eenheden valt af.
Blijft er niets over, dan staat er: "Genoeg voor vandaag." Vragen starten in de toetsmodus, want de oefenmodus
slaat open vragen over (`toets/maak.go`, `Oefenlijst`).

**Voorbeeld 1, vragen.** 20 onderwerpen, doel 80%, van maandag 11 tot en met woensdag 20 januari 2027. Nodig:
16. Dagen: 10. Het is vrijdag 15 januari, dus d = 4. Verwacht: 16 × 4 / 10 = 6. Aan het eind van vandaag: 16 ×
5 / 10 = 8.
- Anna kent 9 onderwerpen: **op schema**, vandaag 0 te doen. Ze maakt een toets over alles en laat 3 bekende
  onderwerpen leeg. Die blijven bekend.
- Bram kent er 5: **achter**, en hij komt 8 − 5 = 3 tekort. Van zijn 15 onbekende onderwerpen zijn er vandaag
  al 13 geweest: 10 fout en 3 leeg. Haalbaar is dus 2. Vandaag te doen: 2, niet 3.

**Voorbeeld 2, kaarten die veranderen.** 30 begrippen, doel 90%, van maandag 4 tot en met vrijdag 15 januari.
Het is woensdag 13 januari, dus d = 9 van 12.
- Voor de wijziging: nodig 81 van 90 punten, verwacht 60. De leerling heeft 22 kaarten in bakje 3 of hoger (66
  punten) en 4 punten op de andere 8. Stand 70: **op schema**.
- Dan wijzigt de inhoud. Drie gekende kaarten verdwijnen. Twee gekende kaarten krijgen een nieuw id. Er komt
  één nieuwe kaart bij.
- Na de wijziging: 28 begrippen, nodig 76 van 84, verwacht 57. Stand 70 − 9 − 6 = 55: **achter**. Aan het eind
  van vandaag is 63 verwacht, dus 8 punten tekort. Er zijn 17 kaarten gekend en 11 niet. Was geen van die 11
  vandaag al geweest, dan is vandaag te doen: 8.
- Waren er vandaag al 6 van de 11 geweest, dan is haalbaar 5. Vandaag te doen: 5.

Wat verdwijnt, telt nergens meer mee, ook niet in "nodig". De oude rijen blijven staan tot de termijn om is.

## 6. Schermen
| Scherm | Inhoud | Bestaande onderdelen |
|---|---|---|
| Nu (`/`) | Wat vandaag moet, "Ga verder", de stappen, daaronder alle toetsen. | `entry@1` met `tone@1`, `steps@1` met een link per stap, secties |
| Voortgang | Per onderdeel de score en de lijn per week. De begrippen die de leerling nu nog niet kent, met "Oefen deze". | `dashboard@1`, `metric@1`, `chart@1` met `trend`, `record@1` |
| Reflectie | Na een toets: hoe zeker ben je, wat ging goed, wat pak je aan. Naast de cijfers. | formulier met `radio` en `choice` |
| Mijn gegevens | Wat de app bewaart, wie erbij kan, downloaden en wissen. | `entry@1`, `download@1`, submit met `confirm` |
| Menu | De schermen, het e-mailadres van wie is ingelogd, uitloggen. | `nav@1`, `record@1` met `href` |

"Achter" staat er ook als tekst, niet alleen als kleur. Zonder login blijven de schermen zoals nu. De tekst
"er wordt niets over jou bewaard" staat alleen daar. Met login staat op het eerste scherm wat de app wel
bewaart.

Halyard mist op het web één ding: opnieuw inloggen na een 401. Dat lossen we op in `ui/web/src/main.ts`, die
de client al een eigen `fetch` geeft. Een tijdstip in `sessionStorage` zorgt dat hij hoogstens één keer per
minuut herlaadt (zie "Stap 3 precies"). Wat iOS en de terminal missen, staat in 8 onder "Later".

## 7. Dreigingsmodel
**Bezittingen.** De voortgang en reflectie van minderjarigen. De koppeling tussen `sub` en e-mailadres (in
Pratique). De login-cookies. De vragen zijn openbaar.  
**Actoren.** Een leerling die bij een ander wil kijken. Iemand op internet. Een andere website in de browser
van de leerling. De volgende gebruiker van een gedeelde computer. De beheerder van de server. Wie aan de
vragen meeschrijft.  
**Grenzen.** Browser naar Pratique (TLS, cookie). Pratique via de voordeur naar rela (ondertekend token). De
app naar de database (bestandsrechten). Git naar de app (inhoud, geen leerlingen). De server naar de back-up.

| Dreiging | Maatregel |
|---|---|
| Een leerling leest of wijzigt gegevens van een ander. | De leerling komt alleen uit het token van het verzoek. Geen pad, formulier of query bevat een leerling-id. Elke functie van `leerdata` hangt aan die leerling. Test met twee leerlingen door de router. |
| Een leerling opent de sessie van een ander via een gedeeld of geraden adres. | 128 bits, en een controle op de eigenaar bij pagina, submit en figuur. Hetzelfde antwoord als bij een onbekende sessie. |
| Id's aflopen. | Er is geen adres per leerling. Id's van vragen zijn openbaar. `/api/v1` gaat niet door de voordeur en bevat geen voortgang. |
| Een nagemaakte header, een gestolen token, of de poort van de app direct bereiken. | Loopback, handtekening per verzoek, geen andere identiteitsbron, controles bij de start. Een token is hoogstens 9 minuten geldig, alleen voor deze app, en komt niet in de browser of in logboeken. |
| Het login-cookie van Pratique lekt via de app. Het geldt voor het hele account, tot 24 uur. | De voordeur haalt `Cookie` weg voor rela en de UI. Niets logt headers. Een test stuurt een cookie mee en controleert dat de UI het niet krijgt en dat het in geen enkel logboek staat. |
| Een andere website stuurt een submit (CSRF). | rela eist een bekende `Origin` of `Referer` op heel `/api/`, ook bij lezen. Het cookie is `SameSite=Lax`. Halyard accepteert alleen JSON. Een GET schrijft nooit. |
| Iemand laat een leerling ongemerkt in een ander account werken. | Pratique controleert het inlogformulier op CSRF. Het menu toont wie is ingelogd. |
| Een vreemde maakt een account. | Iedereen kan bij Pratique een inlogcode vragen, en dan ontstaat een account. Zonder lidmaatschap geeft dat geen token, dus geen toegang. Alleen de beheerder voegt leden toe. |
| **Leden van één organisatie zien elkaars e-mailadres** in `/__pratique/admin/`. Dat geldt ook voor een gewoon lid. | De handleiding waarschuwt. Mag het niet, geef dan elke leerling een eigen organisatie. De voortgang is nooit zichtbaar. |
| Gedeelde computer thuis of op school. | `strict`, uitloggen in het menu, e-mailadres in beeld. Pagina's staan op `no-store`, ook de webclient met login. "Overal uitloggen" bestaat in Pratique. |
| Leerlinggegevens komen in git. | Start weigert een bestand in een git-map. De server draait op een kopie van `toetsen/`, niet op een clone. Geen echte gegevens in tests. |
| **rela schrijft zelf een e-mailadres in `toetsen/`.** Een geweigerde schrijfactie op `/api/v1` komt met `sub` en e-mailadres in `toetsen/.rela/audit/` (geprobeerd). Git negeert die map. | De voordeur laat `/api/v1` niet door, dus dit kan alleen vanaf de server zelf. Een test leest na een volledige ronde of `.rela/audit` geen principal bevat. |
| Logboeken verraden leerlingen. | De app logt geen `sub`, e-mailadres of antwoord, alleen aantallen. Geen `--verbose`. De voordeur logt geen headers en geen query. |
| Een back-up of de wislijst lekt, of een back-up brengt gewiste gegevens terug. | Alleen versleuteld van de server af, zonder namen, 14 dagen. De app past na terugzetten de wislijst en de termijn toe, voordat iemand kan inloggen. |
| Vullen van schijf of geheugen. | Alleen id's uit de catalogus, één rij per vraag per dag. Per leerling hoogstens 20 sessies, 6 MB en 300 verzoeken per minuut. |
| Een foute instelling zet de login half aan. | Eén schakelaar, een vaste lijst van vlaggen en variabelen, en weigeren bij twijfel (zie "Stap 2 precies"). |
| Een wijziging in de vragen koppelt oude antwoorden verkeerd. | Vaste id's, ook voor sommen, en een controle op dubbele sleutels bij het laden. |

**Restrisico's.**
- De beheerder kan de database lezen, en via Pratique zien wie wie is. Dat is niet te voorkomen. "Mijn
  gegevens" zegt het in gewone taal.
- Wie achter een ingelogde computer gaat zitten, ziet alles van die leerling en kan het wissen.
- Pratique bewaart e-mailadressen, en een auditlog. Ook de back-ups van Pratique vallen buiten
  "Wissen".
- Gaan de server en de kopie van de wislijst samen verloren, dan kan een back-up gewiste gegevens
  terugbrengen. De leerling moet dan opnieuw wissen.

## 8. Bouwvolgorde
Elke stap is een eigen PR en werkt op zichzelf.

| Stap | Wat | Tests |
|---|---|---|
| 1 | Vaste id's: `omzetten.js` slaat bestaande toetsen over; een `sleutel` per som; README aanpassen; id's in `toets.Item`; kaarten op id. | Opnieuw omzetten wijzigt niets. Een vraag of som ertussen verandert geen ander id. Een dubbele of ontbrekende sleutel geeft een melding. Elke som van nu geeft met dezelfde code dezelfde opgave als eerst. |
| 2 | Identiteit, voordeur, startcontroles, eigenaar van een sessie. Nog niets bewaren. | De negatieve test hieronder. Het cookie komt niet in de UI en niet in een logboek. Alleen `/api/halyard/` gaat door. |
| 3 | `leerdata` met `antwoord`; "Mijn gegevens" met wissen en downloaden; back-up, wislijst en termijn; een eenvoudig scherm Voortgang; menu; 401 in de webclient. Tegelijk Pratique op de server, met handleiding. | Eerste poging telt, tweede niet. Leeg geeft geen score en verlaagt niets. Kijken maakt geen rij. Twee gelijktijdige antwoorden geven één rij. Na wissen staat geen rest van de leerling in de map, behalve in back-ups. Terugzetten brengt een gewiste leerling niet terug. De export bevat vervallen vragen. Een kapotte database stopt de toets niet. Twee keer 401 geeft één herlaadbeurt. Met de hand: in- en uitloggen, terugknop. |
| 4 | Kaarten bewaren. "Wis voortgang" weg met login. | Een bakje stijgt één keer per dag, ook met twee apparaten. "Nog niet" en daarna "Wist ik" geeft 0. Migratie met een back-up ervoor. |
| 5 | `blok` en `stap`, de berekening, het scherm Nu. | Beide voorbeelden uit 5. Randen: eerste dag, streefdatum, dag erna, middernacht, zomertijd, 0 eenheden, weggehaalde toets, niets haalbaar. |
| 6 | Reflectie, en de grafiek en "Oefen deze" op Voortgang. | Pagina's zijn geldig met alle caps en met alleen de basis. Een onderdeel van een andere toets wordt geweigerd. |

Voortgang toont in stap 3 per onderdeel hoeveel onderwerpen bekend zijn, zoals "9 van 20", met de onderwerpen
eronder. Een onderwerp heeft geen titel (`toetsen/schema.yaml:52`), dus de app toont de eerste vraag.

**Later, niet in deze versie:**
- `oefentoets stappen`: een opdracht die per onderdeel een stap schrijft en de dagen verdeelt.
- Login op iOS en in de terminal. RelaApp kan alleen een geplakt token gebruiken; een inlogscherm ontbreekt. De
  terminal stuurt geen `Origin` (`halyard:go/client/client.go:145-158`), en rela weigert hem dan met 403
  (geprobeerd).
- `vervangt`: antwoorden van een oud id laten meetellen voor een nieuw id. Met vaste id's is dat zelden nodig,
  en het vraagt een regel voor twee rijen op één dag.

**De negatieve test door de router (stap 2).** De test start `relaserver.Main` met onze UI en de voordeur op
vrije poorten, met `-read-only`, de `-jwt-*`-vlaggen en een eigen sleutelserver op loopback. Dat werkt: zo
zijn de punten met "geprobeerd" getest. De test maakt tokens voor leerling A en B en controleert:
- B krijgt de pagina, submit en figuur van een sessie van A niet, met precies hetzelfde antwoord als bij een
  verzonnen sessie-id. De stand van A wijzigt niet.
- Vanaf stap 3: "Mijn gegevens" en de export van B bevatten niets van A. Wissen door B laat A heel.
- Geen token, verlopen, ander doel, andere uitgever, andere sleutel, `alg: none`, nog niet geldig: 401. Vanaf
  stap 3 ook: geen rij in de database.
- Een geldig token zonder `Origin` of met een vreemde `Origin`: 403.
- Vanaf stap 3 draait de test ook met echte rijen. Een route die niet in de testlijst staat, laat de test falen.

## 9. Te beslissen
1. **Wie gaat dit gebruiken, en klopt het privacyvoorstel in 2?** Advies: eerst alleen het eigen gezin, op
   uitnodiging. Komen er andere kinderen bij, laat doel, grondslag en DPIA dan eerst nakijken en schrijf een
   privacyverklaring.
2. **Telt de eerste of de laatste poging van een dag?** Advies: de eerste. De laatste voelt aardiger, maar
   telt ook een antwoord dat net in beeld stond.
3. **Mag de leerling bij de reflectie zelf iets typen?** Nog open. Advies: nee, alleen kiezen. Een tekstvak
   nodigt uit tot persoonlijke dingen die de beheerder kan lezen. Een kort tekstveld is later toe te voegen.
4. **Waar onderhoud je de vragen voortaan?** Advies: in `toetsen/`. De statische versie loopt dan op den duur
   achter. Wil je beide gelijk houden, dan moet elke vraag in `vragen.js` een vast id krijgen.
5. **Moet een lopende toets een herstart overleven?** Advies: nee. Dan moeten ook getypte antwoorden op
   schijf. Nagekeken vragen zijn al bewaard. Rol nieuwe versies uit als niemand oefent.
6. **Wat gebeurt er met het account in Pratique?** Advies: de beheerder verwijdert het lidmaatschap als de
   leerling stopt (zie [INSTALLEREN.md](INSTALLEREN.md)), en haalt het e-mailadres met de hand uit de database. Pratique heeft daar geen functie
   voor. Dat geldt ook na de termijn van een jaar.
