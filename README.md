# Oefentoetsen

Oefentoetsen die in de browser werken, zonder server en zonder account.
Live: https://vloothuis.github.io/alexander-school/

Er is ook een versie op rela en Halyard, met een server: zie
[sail/README.md](sail/README.md). De vragen daarvan staan in `toetsen/`.

## Mappen

| Map | Inhoud |
|---|---|
| `engine/` | De toets-engine (`toets.js`, `toets.css`). Gedeeld door alle toetsen. |
| `sjabloon/` | Voorbeeldtoets met elk vraagtype. Kopieer deze map voor een nieuwe toets. |
| `periode-2/bio/` | Biologie H11: voortplanting en erfelijkheid. |
| `periode-2/aardrijkskunde/` | Aardrijkskunde: exogene processen en het landschap van Nederland. |
| `periode-2/wiskunde/` | Wiskunde H3 en H5: verbanden en de stelling van Pythagoras. Bijna alles zijn sommen. |
| `periode-2/engels-woordjes/` | Engels 2V Purple (New Interface 3V), Unit 3 en 4: woordjes. De vragen worden gemaakt uit de woordenlijst. |
| `periode-2/engels-grammatica/` | Engels 2V Purple, Unit 3 en 4: grammatica uit de Checkbooks. |
| `periode-2/engels-werkwoorden/` | Engels: onregelmatige werkwoorden. De vragen worden gemaakt uit een tabel. |
| `periode-2/frans/` | Frans Chapitre 1 (Grandes Lignes): woorden, lidwoorden, voornaamwoorden, avoir, être, donner en de ontkenning. |
| `periode-2/nederlands/` | Nederlands (KERN): woordsoorten en zinsdelen benoemen, met de oefenbladen A5 en B5. |
| `toetsen/` | Dezelfde toetsen als rela-project, voor de versie in `sail/`. |
| `sail/` | De versie op rela en Halyard: server, webclient en omzetscript. |

## Een nieuwe toets maken

1. Kopieer `sjabloon/` naar bijvoorbeeld `periode-3/aardrijkskunde/`.
2. Pas in `index.html` het pad naar de engine aan. Vanuit `periode-3/aardrijkskunde/` is dat `../../engine/`.
3. Schrijf de vragen in `vragen.js`.
4. Zet een link in de `index.html` in de hoofdmap en in die van de periode (bijvoorbeeld `periode-3/index.html`; maak die als hij nog niet bestaat).
5. Hoog na een wijziging aan `engine/` het getal in `?v=` achter de script- en stylesheetlinks op in alle toetspagina's. Anders gebruikt een browser tot 10 minuten de oude versie.
6. Open de toets in de browser. Fouten in het vragenbestand staan in een rood blok bovenaan de pagina.

## Hoe de willekeur werkt

- Elk **onderwerp** levert één vraag op.
- Een onderwerp met `varianten` kiest per toets één variant, bijvoorbeeld een meerkeuzevraag of een open vraag over hetzelfde begrip.
- Bij meerkeuze kiest de engine elke keer andere foute antwoorden uit `fout`, en schudt de volgorde.
- Bij koppelvragen met `aantal` kiest de engine een deel van de paren.
- De leerling kan kiezen hoeveel onderwerpen per onderdeel (alle, 3, 5 of 8).
- Elke toets heeft een **toetscode**. Bij de start zet de engine de code, de gekozen onderdelen en het aantal in de adresbalk, bijvoorbeeld `?code=1234&delen=man,vrouw&max=5`. Wie die link opent, krijgt direct precies dezelfde toets. Zo kan een leerling bij een probleem de exacte toets delen, en kan een docent een vaste versie uitdelen. De knop "Kopieer link naar deze toets" kopieert de link.

## Drie manieren van werken

Op het startscherm kiest de leerling wat er gebeurt. De keuze staat in de link als `modus=oefen` of `modus=kaarten`.

Bij toets en oefenen werkt controleren in twee pogingen:

1. Is het antwoord niet (helemaal) goed, dan ziet de leerling alleen wát er fout is: het gekozen antwoord of de vakjes worden rood. Het juiste antwoord blijft nog verborgen. Goede vakjes worden groen en zijn vast.
2. Na de tweede poging ziet de leerling het juiste antwoord en de uitleg.

Wat de leerling pas bij de tweede poging goed heeft, telt voor de helft. De uitslag toont het cijfer, hoeveel vragen in één keer goed waren, en het cijfer met alleen de eerste pogingen. Enter controleert de vraag; in een tekstvak voor een open vraag is dat Ctrl+Enter of Cmd+Enter. Na het controleren gaat de cursor naar de volgende vraag (toets) of de knop "Volgende" (oefenen).

- **Toets:** alle vragen op één pagina. Elke vraag heeft een eigen knop "Controleer". "Nakijken" geeft het cijfer; vragen die de leerling nog niet controleerde, tellen dan als één poging.
- **Oefenen:** één vraag per scherm. Na "Controleer" ziet de leerling direct of het goed is en gaat dan naar de volgende vraag. Een vraag die niet helemaal goed was, komt aan het eind van de ronde nog een keer terug (maximaal twee keer). In de oefenmodus:
  - komen alle varianten van een onderwerp aan bod, niet één;
  - staan geen open vragen; die zitten alleen in de toets;
  - wordt een `label`-vraag een plaat: zet bij elk nummer het juiste begrip;
  - wordt een `volgorde`-vraag een tijdlijn: tik de stappen aan in de goede volgorde;
- **Flashcards:** een kaart met een begrip; de leerling bedenkt de uitleg en draait de kaart om. Daarna kiest de leerling "Wist ik" of "Nog niet". Kaarten die de leerling nog niet wist, komen in dezelfde ronde terug en staan in de volgende ronde vooraan. Kan ook andersom: eerst de uitleg, dan het begrip. De kaarten staan in `begrippen` in het vragenbestand:

```js
begrippen: [
  { term: "erosie", uitleg: "Afschuren en meenemen van gesteente door bewegend water, ijs of wind.", sectie: "verw", bron: "eros" }
]
```

`sectie`, `bron` en `svg` zijn optioneel. Met `sectie` volgt de kaart de gekozen onderdelen. `svg` is een figuur die op de achterkant van de kaart verschijnt, bijvoorbeeld een driehoek met de schuine zijde gemarkeerd (zie `periode-2/wiskunde/vragen.js`). Met `sectie` volgt de kaart de gekozen onderdelen.

## Vraagtypen

Velden die elk type kan hebben: `fig` (naam van een figuur) en `bron` (sleutel uit `bronnen`, of letterlijke tekst).

| Type | Verplichte velden | Uitleg |
|---|---|---|
| `mc` | `v`, `juist`, `fout`, `uitleg` | Meerkeuze. `aantal` (standaard 4) is het aantal getoonde opties. |
| `open` | `v`, `groepen`, `model` | Vrij antwoord. Elke groep is een begrip: `{ naam, woorden: [...] }`. Het begrip telt als gevonden als één van de woorden in het antwoord staat. Zie "Hoe open vragen worden nagekeken". |
| `koppel` | `v`, `paren`, `uitleg` | Paren `[links, rechts]`. Optioneel `aantal`. |
| `volgorde` | `v`, `stappen`, `uitleg` | Stappen in de juiste volgorde. |
| `som` | `maak` | Een som met getallen die elke keer anders zijn. Zie hieronder. |
| `vervoeg` | `v`, `vakjes` | Invullen van woordvormen, bijvoorbeeld vervoegingen. Zie "Invulvragen". |
| `label` | `fig`, `labels` | Vragen bij een genummerde figuur. `labels` is `{ nummer: naam }`, minstens 4. Begint een naam met `het `, dan gebruikt de vraag dat lidwoord (standaard `de`). Optioneel: `wat` ("orgaan", "deel"), `vraag` (welke nummers gevraagd mogen worden) en `uitleg` per naam. |

### Sommen

Een `som` is een functie `maak(h)` die een vraag teruggeeft. De engine geeft `h` mee:

- `h.getal(a, b)`: een geheel getal van a tot en met b;
- `h.kies(lijst)` en `h.schud(lijst)`;
- `h.oefen`: `true` in de oefenmodus.

Gebruik alleen deze functies voor willekeur, dan geeft dezelfde toetscode dezelfde getallen. De functie geeft een van twee dingen terug:

- een invulsom: `{ v, vakjes: [{ voor, na, juist, marge, toon }], uitwerking: [regels], svg, hint }`. De leerling typt in elk vakje een getal; een komma, min of breuk zoals `5/2` of `12½` mag. `marge` is de toegestane afwijking (standaard 0), `toon` hoe het juiste antwoord wordt geschreven;
- een meerkeuzevraag: `{ type: "mc", v, juist, fout, uitleg, uitwerking }`. Dubbele foute antwoorden haalt de engine weg.

Geef elke som een eigen `sleutel` naast `type`, zoals `sleutel: "lin.5"`. De versie in `sail/` vindt de som daarmee.

In `v`, de vakjes en de uitwerking wordt `x_top` geschreven als x met `top` eronder. `svg` is een figuur die de som zelf tekent. Bij het laden probeert de engine elke som 40 keer; fouten staan in het rode blok. De wiskundetoets geeft in de toets invulsommen en in de oefenmodus de helft als meerkeuze. `periode-2/wiskunde/hulp.js` bevat hulpfuncties om getallen en formules te schrijven en figuren te tekenen.

### Invulvragen

Een `vervoeg`-vraag heeft tekstvakjes. Met `tekens` naast `titel` krijgt elke invulvraag knoppen voor tekens die lastig te typen zijn, zoals `tekens: ["é", "è", "ç"]`. Een knop zet het teken in het vakje waar de cursor staat. Elk vakje is `{ voor, juist, na }`. `juist` is één goed antwoord of een lijst met alle goede antwoorden; het eerste wordt getoond. Optioneel: `uitleg` en `hint`.

```js
{ type: "vervoeg", v: "Vul de vormen in van: to burn", uitleg: "to burn – burned/burnt – burned/burnt",
  vakjes: [ { voor: "past simple:", juist: ["burned", "burnt"] },
            { voor: "past participle:", juist: ["burned", "burnt"] } ] }
```

Voor een zin met een gat zet je de zin om het vakje heen: `{ voor: "She", juist: ["has lived", "'s lived"], na: "(live) here since 2020." }`. Zet elke goede vorm in `juist`, ook samentrekkingen.

Het nakijken is streng: de spelling moet precies kloppen. Hoofdletters, extra spaties, het soort apostrof en een punt aan het eind tellen niet mee. Meerdere goede vormen mogen samen, gescheiden door `/`, een komma, "or" of "of" ("burnt/burned"). Alle vakjes zijn even breed, zodat de breedte het antwoord niet verraadt. Enter springt naar het volgende lege vakje en controleert pas bij het laatste. Invulvragen staan ook in de oefenmodus.

### Hoe open vragen worden nagekeken

De engine zoekt per begrip of één van de `woorden` in het antwoord staat. De volgorde van de begrippen maakt niet uit. De engine is tolerant:

- hoofdletters, accenten, leestekens en streepjes tellen niet mee ("Noord Holland" = "noord-holland");
- een woord mag langer zijn: "zaadcel" vindt ook "zaadcellen", dus een stam zoals "beweg" werkt goed;
- een term mag aan elkaar of los: "zaad cel" telt voor "zaadcel";
- een woordgroep mag in een andere volgorde: "eicel die bevrucht is" telt voor "bevruchte eicel";
- kleine tikfouten mogen: 1 fout bij woorden van 5 tot 8 letters, 2 bij langere woorden. Een fout is een letter erbij, eraf, anders, of twee letters omgewisseld. De leerling ziet dan "let op de spelling" met het goede woord.

Met `spelling` stel je in hoe streng dit is. Dat kan voor de hele toets (naast `titel`), per vraag of per groep; de meest specifieke instelling wint.

| `spelling` | Wat mag er |
|---|---|
| `"tolerant"` (standaard) | Alles hierboven, ook kleine tikfouten. |
| `"precies"` | Geen tikfouten. Accenten, losse of aaneengeschreven woorden en een andere woordvolgorde mogen nog wel. |
| `"streng"` | Het hele woord moet letterlijk zo in het antwoord staan, met de goede accenten. Een langere vorm telt niet: "la portes" is fout voor "la porte". Alleen hoofdletters en leestekens tellen niet mee. Bedoeld voor talen zoals Frans of Duits. Zet elke goede vorm in `woorden`. |

Bij `precies` en `streng` op toets- of vraagniveau staat bij de vraag "spelling telt". Een voorbeeld: een vraag in het Nederlands waarbij alleen het Franse woord precies goed moet zijn:

```js
{ type: "open", v: "Wat betekent 'la fenêtre' en hoe schrijf je 'de deur' in het Frans?", model: "Een raam. De deur is la porte.",
  groepen: [
    { naam: "raam", woorden: ["raam"] },
    { naam: "la porte", woorden: ["la porte"], spelling: "streng" }
  ] }
```

Woorden korter dan 5 letters moeten precies kloppen ("kern", "ijs", "xy"). Bestaat een woordgroep uit een kort woord, zoals "voor de ", dan moet hij precies zo in het antwoord staan. Een spatie aan het begin of eind van een term betekent dat daar het woord moet ophouden. Een antwoord mag maximaal 2000 tekens zijn.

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
- **Antwoorden bij invulvragen** worden alleen vergeleken met de goede antwoorden en altijd ge-escapet getoond. Een vakje neemt maximaal 60 tekens.
- **Tekenknoppen** (`tekens`) zetten alleen vaste tekens uit het vragenbestand in een vakje. Ze worden ge-escapet getoond en houden zich aan de maximale lengte.
- **Antwoorden bij sommen** worden alleen met vaste patronen als getal gelezen, nooit uitgevoerd als code Een vakje neemt maximaal 30 tekens; alles wat geen getal is, telt als fout.
- **Figuren bij sommen** (`svg`) zet de engine zonder escaping in de pagina. De som bouwt ze zelf uit getallen en letters; er komt geen invoer van de leerling in.
- **Vragenbestanden** zijn code. Alleen mensen met schrijfrecht op de repo kunnen ze aanpassen.
- **Spieken:** de juiste antwoorden staan in `vragen.js` en zijn dus te lezen. Dat is acceptabel voor een oefentoets, maar maakt de engine ongeschikt voor een echte, beoordeelde toets.
- **Privacy:** er worden geen gegevens van leerlingen verzameld. Er zijn geen cookies en geen externe scripts.
- **Opslag in de browser:** de flashcards bewaren per begrip alleen een bakjenummer (0 tot 5) in `localStorage` van de leerling, per toets. Er gaat niets naar een server. Kapotte of aangepaste opslag wordt genegeerd en levert geen fout op. De knop "Wis voortgang" maakt de opslag leeg. Op een gedeelde computer kan een volgende gebruiker de voortgang zien; die bevat geen naam of antwoorden.
