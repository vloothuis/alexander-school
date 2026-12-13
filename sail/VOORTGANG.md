# Voortgang per leerling: concept

Status: voorstel. Er is nog niets gebouwd. Het dreigingsmodel wordt
uitgewerkt en beoordeeld voordat er code komt.

## Doel

1. De app onthoudt per leerling wat die kent en waar die was gebleven.
2. De leerling kijkt terug: wat gaat goed, wat niet, wat doe ik nu?
3. Een blok staat klaar in het project. De app laat zien waar de leerling nu
   moet zijn, en of die op schema ligt.

Er is in deze versie geen begeleider. Elke leerling ziet alleen de eigen
gegevens, en niemand anders ziet ze in de app.

## Wie ben je

Pratique regelt het inloggen en zet een ondertekend JWT op elk verzoek. rela
controleert dat (`-jwt-issuer`, `-jwt-audience`, `-jwt-jwks-url`) en weigert
elk verzoek zonder geldig JWT. De principal is de `sub` uit het JWT. De app
verwerkt zelf geen wachtwoorden.

## Wat we bewaren

rela heeft records: rijen met een tijdstip, die bij één entiteit horen. Wie de
entiteit niet mag lezen, ziet ook de rijen niet.

| Soort | Type | Inhoud |
|---|---|---|
| Entiteit | `leerling` | Eén per principal. |
| Record | `antwoord` | Alleen toevoegen: vraag of begrip, onderdeel, modus, poging, score. Niet de getypte tekst. |
| Record | `reflectie` | Aanpasbaar: wat ging goed, wat pak ik aan, hoe zeker voel ik me. |

Een blok is inhoud, net als een toets. Het bevat geen leerlinggegevens en
staat dus in `toetsen/`, in git:

| Type | Inhoud |
|---|---|
| `blok` | Een periode met begin, eind en toetsdatum. |
| `stap` | Wat klaarstaat: toets en onderdelen, modus, startdatum, streefdatum, doel (zoals 80% in één keer goed). |

De bakjes van de flashcards en de score per onderdeel volgen uit de
antwoorden. Een lopende toets wordt ook bewaard, zodat een herstart hem niet
afbreekt.

## Wat de leerling ziet

- **Startpagina "Nu":** de stap van vandaag, wat achterloopt en de knop "Ga
  verder". De andere toetsen staan eronder.
- **Voortgang:** per onderdeel hoe goed het gaat en hoe dat verandert, en de
  begrippen die vaak fout gaan. Eén knop start oefenen met precies die vragen.
- **Reflectie:** na een toets of aan het eind van een week twee korte vragen,
  naast de cijfers.

## Klaarzetten

Wie de toetsen beheert, maakt ook het blok: in git of met rela-sail. Een blok
noemt toetsen of onderdelen met een streefdatum. Iedereen die inlogt, ziet
hetzelfde blok met de eigen voortgang erin. "Waar moet de leerling zijn" is een
berekening uit de streefdatums en de antwoorden. Niemand vinkt iets af. Een oud
blok is te kopiëren naar een nieuw blok.

## Wat er verandert aan de server

- De repo is openbaar. Leerlinggegevens komen daarom nooit in `toetsen/`,
  maar in een SQLite-database op de server, met een back-up. De vragen blijven
  in git en worden bij het uitrollen ingelezen.
- `-read-only` verdwijnt. De toegangsregels (`acl.yaml`) nemen het over: een
  leerling leest toetsen en leest en schrijft alleen zijn eigen rijen.
- iOS en de terminal moeten via Pratique kunnen inloggen.

## Belangrijkste risico's

| Risico | Richting |
|---|---|
| Een leerling ziet gegevens van een ander. | Toegang via de eigen `leerling`, per verzoek gecontroleerd, met tests voor twee leerlingen. |
| Iemand slaat Pratique over. | De server luistert alleen lokaal en weigert elk verzoek zonder geldig JWT. |
| Gegevens van een minderjarige. | Zo min mogelijk bewaren, geen getypte antwoorden, vaste bewaartermijn, wissen en downloaden. |
| De beheerder van de server kan de database lezen. | Dat is niet te voorkomen. De app zegt het bij de reflectie. |
| De rela-API wordt schrijfbaar. | De proxy laat alleen `/api/halyard/` door; de toegangsregels gelden ook daar. |

## Later

- Een begeleider die meeleest: een relatie tussen twee personen. De
  opslag verandert daar niet door.

## Te beslissen

- Hoe lang de gegevens bewaard blijven. Voorstel: tot een jaar na het laatste
  gebruik.
