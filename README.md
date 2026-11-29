# Oefentoetsen

Oefentoetsen die in de browser werken, zonder server en zonder account.
Live: https://vloothuis.github.io/alexander-school/

## Mappen

| Map | Inhoud |
|---|---|
| `engine/` | De toets-engine (`toets.js`, `toets.css`). Gedeeld door alle toetsen. |
| `sjabloon/` | Voorbeeldtoets met elk vraagtype. Kopieer deze map voor een nieuwe toets. |
| `periode-2/bio/` | Biologie H11: voortplanting en erfelijkheid. |
| `periode-2/aardrijkskunde/` | Aardrijkskunde: exogene processen en het landschap van Nederland. |

## Een nieuwe toets maken

1. Kopieer `sjabloon/` naar bijvoorbeeld `periode-3/aardrijkskunde/`.
2. Pas in `index.html` het pad naar de engine aan. Vanuit `periode-3/aardrijkskunde/` is dat `../../engine/`.
3. Schrijf de vragen in `vragen.js`.
4. Zet een link in de `index.html` in de hoofdmap.
5. Open de toets in de browser. Fouten in het vragenbestand staan in een rood blok bovenaan de pagina.

## Hoe de willekeur werkt

- Elk **onderwerp** levert één vraag op.
- Een onderwerp met `varianten` kiest per toets één variant, bijvoorbeeld een meerkeuzevraag of een open vraag over hetzelfde begrip.
- Bij meerkeuze kiest de engine elke keer andere foute antwoorden uit `fout`, en schudt de volgorde.
- Bij koppelvragen met `aantal` kiest de engine een deel van de paren.
- De leerling kan kiezen hoeveel onderwerpen per onderdeel (alle, 3, 5 of 8).
- Elke toets heeft een **toetscode**. Bij de start zet de engine de code, de gekozen onderdelen en het aantal in de adresbalk, bijvoorbeeld `?code=1234&delen=man,vrouw&max=5`. Wie die link opent, krijgt direct precies dezelfde toets. Zo kan een leerling bij een probleem de exacte toets delen, en kan een docent een vaste versie uitdelen. De knop "Kopieer link naar deze toets" kopieert de link.

## Drie manieren van werken

Op het startscherm kiest de leerling wat er gebeurt. De keuze staat in de link als `modus=oefen` of `modus=kaarten`.

- **Toets:** alle vragen op één pagina, nakijken aan het eind, met cijfer.
- **Oefenen:** één vraag per scherm. Na "Controleer" ziet de leerling direct de uitleg en gaat dan naar de volgende vraag. Een vraag die niet helemaal goed was, komt aan het eind van de ronde nog een keer terug (maximaal twee keer). In de oefenmodus:
  - komen alle varianten van een onderwerp aan bod, niet één;
  - wordt een `label`-vraag een plaat: zet bij elk nummer het juiste begrip;
  - wordt een `volgorde`-vraag een tijdlijn: tik de stappen aan in de goede volgorde;
  - volgt na een `volgorde`-vraag met `uitleggen` een open vraag waarin de leerling de tijdlijn in eigen woorden uitlegt.
- **Flashcards:** een kaart met een begrip; de leerling bedenkt de uitleg en draait de kaart om. Daarna kiest de leerling "Wist ik" of "Nog niet". Kaarten die de leerling nog niet wist, komen in dezelfde ronde terug en staan in de volgende ronde vooraan. Kan ook andersom: eerst de uitleg, dan het begrip. De kaarten staan in `begrippen` in het vragenbestand:

```js
begrippen: [
  { term: "erosie", uitleg: "Afschuren en meenemen van gesteente door bewegend water, ijs of wind.", sectie: "verw", bron: "eros" }
]
```

`sectie` en `bron` zijn optioneel. Met `sectie` volgt de kaart de gekozen onderdelen.

## Vraagtypen

Velden die elk type kan hebben: `fig` (naam van een figuur) en `bron` (sleutel uit `bronnen`, of letterlijke tekst).

| Type | Verplichte velden | Uitleg |
|---|---|---|
| `mc` | `v`, `juist`, `fout`, `uitleg` | Meerkeuze. `aantal` (standaard 4) is het aantal getoonde opties. |
| `open` | `v`, `groepen`, `model` | Vrij antwoord. Elke groep is een begrip: `{ naam, woorden: [...] }`. Het begrip telt als gevonden als één van de woorden in het antwoord staat. Hoofdletters en accenten tellen niet mee. |
| `koppel` | `v`, `paren`, `uitleg` | Paren `[links, rechts]`. Optioneel `aantal`. |
| `volgorde` | `v`, `stappen`, `uitleg` | Stappen in de juiste volgorde. Optioneel `uitleggen: { v, groepen, model }`: een open vervolgvraag in de oefenmodus. |
| `label` | `fig`, `labels` | Vragen bij een genummerde figuur. `labels` is `{ nummer: naam }`, minstens 4. Begint een naam met `het `, dan gebruikt de vraag dat lidwoord (standaard `de`). Optioneel: `wat` ("orgaan", "deel"), `vraag` (welke nummers gevraagd mogen worden) en `uitleg` per naam. |

### Wanneer een open variant zinvol is

Voeg alleen een open variant toe als het antwoord uit een paar vaste vaktermen bestaat. Voorbeelden: "wat is bevruchting" (kern, zaadcel, eicel, versmelten) of "wat is sperma". Bij vragen met getallen of één woord als antwoord voegt een open variant niets toe. De engine controleert alleen of de begrippen erin staan, niet of de redenering klopt. Daarom ziet de leerling altijd een voorbeeldantwoord.

### Figuren

Een figuur is een functie die SVG teruggeeft. Registreer hem vóór `Toets.start` met `Toets.figuur("naam", () => "<svg …>")`. `Toets.marker(n, x, y, lx, ly)` tekent een genummerd label. Zie `periode-2/bio/figuren.js`.

## Lokaal testen

Start een webserver in de hoofdmap, bijvoorbeeld:

```bash
python3 -m http.server 8000
```

Open daarna http://localhost:8000/.

## Dreigingsmodel

- **Wat er is:** statische bestanden op GitHub Pages. Er is geen server-code, geen login, en er worden geen antwoorden opgeslagen of verstuurd.
- **Invoer:** antwoorden van leerlingen en de parameter `?code=`. De engine toont alle tekst via escaping, zodat invoer geen HTML of scripts kan toevoegen.
- **Vragenbestanden** zijn code. Alleen mensen met schrijfrecht op de repo kunnen ze aanpassen.
- **Spieken:** de juiste antwoorden staan in `vragen.js` en zijn dus te lezen. Dat is acceptabel voor een oefentoets, maar maakt de engine ongeschikt voor een echte, beoordeelde toets.
- **Privacy:** er worden geen gegevens van leerlingen verzameld. Er zijn geen cookies en geen externe scripts.
- **Opslag in de browser:** de flashcards bewaren per begrip alleen een bakjenummer (0 tot 5) in `localStorage` van de leerling, per toets. Er gaat niets naar een server. Kapotte of aangepaste opslag wordt genegeerd en levert geen fout op. De knop "Wis voortgang" maakt de opslag leeg. Op een gedeelde computer kan een volgende gebruiker de voortgang zien; die bevat geen naam of antwoorden.
