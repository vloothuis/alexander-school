# Oefentoetsen op rela en Halyard

Deze map is een tweede versie van de oefentoetsen. De vragen staan in een
rela-project (`../toetsen/`). Een eigen Go-server toont ze met Halyard. Het
ontwerp, de afweging over rela-sail en het dreigingsmodel staan in
[ONTWERP.md](ONTWERP.md).

De statische versie in de hoofdmap blijft werken. Beide versies lezen niet
elkaars bestanden: het omzetscript zet de statische toetsen één keer om naar
rela.

## Mappen

| Map | Inhoud |
|---|---|
| `cmd/oefentoets/` | De server: rela-server met onze UI. |
| `ui/` | De UI voor rela (`uihost.UI`): de cache van de toetsen, de figuren en de webclient. |
| `ui/web/` | De webclient: Halyard met halyard-components. |
| `paginas/` | De Halyard-pagina's en de submits. |
| `toets/` | Het model, het samenstellen van een toets en het nakijken van een vraag. |
| `nakijken/` | Tekst en getallen nakijken, en de toevalsgenerator van de toetscode. |
| `sommen/` | Voert de sommen-scripts (JavaScript) uit in goja, met grenzen. |
| `sessie/` | De sessies van leerlingen, alleen in het geheugen. |
| `leerdata/` | Bewaart de antwoorden en flashcards per leerling in SQLite, alleen met login. Ook back-up, termijn en wissen. |
| `voortgang/` | Rekent uit welke onderwerpen en flashcards een leerling kent. |
| `leerling/` | Draagt wie het verzoek doet in de context. |
| `voordeur/` | De kleine HTTP-server tussen Pratique en rela, alleen met login. |
| `bron/` | Leest de toetsen uit de API van rela. |
| `omzetten/` | Zet de statische toetsen om naar `../toetsen/`. |

## Bouwen

Nodig: Go 1.26 en Node 22.

`go.mod` en `ui/web/package.json` pinnen rela, Halyard en
halyard-components op een commit. Bouw de webclient en de server:

```bash
(cd ui/web && npm ci && npm run build) && go build -o bin/oefentoets ./cmd/oefentoets
```

Een debug-build zet de inspector van Halyard altijd aan. Bouw daarvoor de
webclient met `npm run build:debug` en bouw dan de server. In een gewone build
staat de inspector uit, tenzij `?inspect` in het adres staat. Zet een
debug-build niet publiek.

Wil je tegen lokale checkouts bouwen, kopieer dan `go.work.example`
naar `go.work` en pas de paden aan.

De webclient komt in `ui/web/dist/` en zit daarna in het programma.

## Draaien

```bash
bin/oefentoets --project="$PWD/../toetsen" --port=8080 --read-only
```

Open http://localhost:8080. Zet de server publiek altijd achter een reverse
proxy (zie ONTWERP.md, hoofdstuk 6).

Schrijf vlaggen altijd als `--naam=waarde`. De server weigert andere vormen en
vlaggen die hij niet kent.

### Met login

Met login staat [Pratique](VOORTGANG.md#3-wie-ben-je) voor de app. Elke toets
hoort dan bij één leerling. De app bewaart per vraag de score van de eerste
poging van een dag, en per flashcard hoe goed de leerling hem kent. De hele installatie staat in [INSTALLEREN.md](INSTALLEREN.md).

```bash
OEFENTOETS_VOORDEUR=127.0.0.1:8090 OEFENTOETS_LEERDATA=/var/lib/oefentoets/leerdata.db bin/oefentoets \
  --project="$PWD/../toetsen" --port=8081 --read-only \
  --allowed-origin=https://oefen.example.org \
  --jwt-issuer=https://oefen.example.org --jwt-audience=app://oefentoets \
  --jwt-jwks-url=https://oefen.example.org/.well-known/pratique/jwks.json \
  --jwt-header=Authorization
```

Pratique stuurt alles naar het adres in `OEFENTOETS_VOORDEUR`, niet naar
`--port`. De uitgever is `signing.issuer` en het doel is `upstream.audience` in
de configuratie van Pratique. `OEFENTOETS_LEERDATA` is het bestand met de voortgang. Het staat in een
map met rechten 0700, buiten `toetsen/` en buiten git.

Docenten bewerken de vragen met rela-sail of rela-deck op hetzelfde project.
`../toetsen/data-entry.yaml` beschrijft de formulieren. De server leest
wijzigingen binnen een minuut.

## Testen

```bash
go test github.com/vloothuis/alexander-school/sail/...
```

De webclient heeft een eigen test: `npm test` in `ui/web/`.

Gebruik het volledige pad: met `go.work` test `./...` ook rela en Halyard.

## Omzetten

Vanuit de hoofdmap van de repo:

```bash
node sail/omzetten/omzetten.js
```

Het script zet alleen toetsen om die nog niet in `toetsen/` staan. Een toets
die er al staat, onderhoud je in `toetsen/` zelf. Verwijder hem niet om hem
opnieuw om te zetten: elke vraag krijgt dan een nieuw id. Een nieuwe toets zet
je eerst in de lijst `TOETSEN` boven in het script.

Een vraag houdt haar id als je de tekst verbetert of haar verplaatst. Maak een
nieuwe vraag als de betekenis verandert.

Elke som in een sommen-script heeft een eigen `sleutel`, zoals `"lin.5"`. Een
vraag verwijst daarnaar met `generator`. Verander een sleutel niet. Een som
zonder sleutel, of met een dubbele, doet niet mee; de server meldt dat in het
logboek.

Controleer het resultaat met `rela analyze all` in `toetsen/`, en test het
script met `node --test sail/omzetten/`.

## Licenties

De server bevat rela, dat onder de AGPL-3.0 valt. Wie de server aan
anderen aanbiedt, moet hun de broncode aanbieden; deze repo is openbaar.
Halyard en halyard-components vallen onder de MIT-licentie.
