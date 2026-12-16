# Oefentoetsen op rela en Halyard: ontwerp

Dit document beschrijft een tweede versie van de oefentoetsen. De vragen
staan in een rela-project. Een Go-server bouwt de pagina's als
Halyard-pagina's. De webclient van Halyard tekent ze. De statische versie in
de hoofdmap blijft bestaan en werkt zoals nu.

## 1. Afweging: rela-sail als basis of een eigen app

rela-sail is een algemene web-UI voor rela. Hij maakt van elk rela-project
lijsten, kanbans, formulieren en dashboards, op basis van `data-entry.yaml`.

Wat rela-sail niet kan:

- **Geen eigen paginatypen.** De routes staan vast in
  `internal/halyardui/pages`. Alles zit onder `internal/`, dus een andere Go-module
  kan er niets van importeren of aan toevoegen. Een toetspagina met
  nakijken, twee pogingen, oefenrondes en flashcards past niet in een
  lijst-, formulier- of dashboardpagina.
- **Geen anonieme leerling.** Met een `acl.yaml` eist rela een ingelogde
  gebruiker. Zonder `acl.yaml` mag iedereen alles lezen en schrijven.
  Leerlingen hebben geen account, en dat moet zo blijven.
- **Antwoorden in de pagina.** rela-sail toont entiteiten zoals ze zijn.
  Een vraag met het goede antwoord zou het antwoord aan de leerling laten
  zien.

Wat rela-sail wel goed doet: het beheer van de vragen. Een docent kan met
rela-sail vragen, onderdelen en begrippen bekijken en aanpassen. Daarvoor is
alleen een `data-entry.yaml` in het rela-project nodig.

**Keuze:** geen fork van rela-sail. We bouwen een eigen, kleine app die
dezelfde bouwstenen gebruikt:

- `pkg/relaserver` en `pkg/uihost` van rela, op dezelfde manier als
  rela-sail (DEC-QN21QLD): de app is een `uihost.UI` binnen `rela-server`.
- `halyard/go/server` voor het protocol.
- De Lit-client van Halyard met de renderers van halyard-components.

rela-sail blijft ongewijzigd en dient als beheer-UI voor docenten, met de
`data-entry.yaml` van dit project. Een fork zou alle CRUD-pagina's meenemen
die de leerling niet nodig heeft, en zou achter gaan lopen op rela-sail.

## 2. Onderdelen

| Map | Inhoud |
|---|---|
| `toetsen/` | Het rela-project: `schema.yaml`, `data-entry.yaml` (voor rela-sail), de entiteiten en relaties, en `custom/` met figuren en sommen-scripts. |
| `sail/` | De Go-module `oefentoets`: de server, het nakijken, de sessies en de webclient. |
| `sail/omzetten/` | Een Node-script dat de bestaande `vragen.js`-bestanden omzet naar het rela-project. |

In halyard-components komen twee nieuwe onderdelen (zie 5).

## 3. Datamodel in rela

| Type | Belangrijkste velden | Relaties |
|---|---|---|
| `toets` | titel, ondertitel, kleur, spelling, periode, `tekens` (knoppen bij invulvragen, zoals `é è ç`), `bronnen` (rows: sleutel, tekst), `script` (naam van een sommen-script) | |
| `onderdeel` | titel, sleutel, volgorde | `in_toets` naar toets |
| `vraag` | soort (mc, open, koppel, volgorde, vervoeg, label, som), onderwerp, volgorde, tekst, en per soort de velden hieronder | `in_onderdeel` naar onderdeel |
| `begrip` | term, uitleg, figuur, bron | `begrip_van` naar toets, optioneel `bij_onderdeel` naar onderdeel |

Velden per soort vraag:

- `mc`: `juist`, `fout` (lijst), `aantal`, `uitleg`.
- `open`: `groepen` (rows: naam, woorden gescheiden door `|`, spelling), `model`.
  Een woord mag geen `|` bevatten. Een woordgrens (de spatie aan het begin
  of eind, zie de README) schrijf je als `_`: `_voor de_`. Zo gaat hij niet
  verloren als een formulier spaties weghaalt.
- `koppel`: `paren` (rows: links, rechts), `aantal`, `uitleg`.
- `volgorde`: `stappen` (lijst, in de goede volgorde), `uitleg`.
- `vervoeg`: `vakjes` (rows: voor, juist gescheiden door `|`, na), `uitleg`, `hint`.
- `label`: `figuur`, `labels` (rows: nummer, naam, uitleg), `wat`, `vraagnummers`.
- `som`: `generator`: de naam van een som in het sommen-script van de toets.

Vragen met hetzelfde `onderwerp` binnen een onderdeel zijn varianten van
één onderwerp. Zonder `onderwerp` is een vraag een eigen onderwerp. De
server sorteert op onderdeel.volgorde, vraag.volgorde en dan id, zodat een
toetscode dezelfde toets blijft geven. De ids zelf zijn willekeurig. De
server meldt bij het laden een onderwerp met maar één vraag als dat
onderwerp in een ander onderdeel ook voorkomt (waarschijnlijk een tikfout).

**Figuren** zijn SVG-bestanden in `toetsen/custom/figuren/`. Het
omzetscript tekent de figuur-functies van nu één keer naar een bestand.

**Sommen** blijven JavaScript. Een som kiest getallen en bouwt tekst en een
figuur; dat is code, geen gegevens. Het sommen-script staat in
`toetsen/custom/sommen/`. Het bevat de hulpfuncties (nu `hulp.js`) en
registreert elke som onder zijn eigen `sleutel`. De server voert het uit met
[goja](https://github.com/dop251/goja), een JavaScript-interpreter in Go,
zonder toegang tot bestanden of netwerk. Zo hoeft geen enkele som
herschreven te worden.

- De server compileert elk script één keer, bij het laden. Dan draait hij
  ook elke som 40 keer, zoals `toets.js` doet. Een som met een fout wordt
  bij het laden gemeld en niet gebruikt.
- `h.getal`, `h.kies` en `h.schud` komen uit Go en gebruiken de
  toevalsgenerator van de sessie. `Math.random` gebruikt dezelfde
  generator; `Date` bestaat niet.
- Eén som mag hoogstens 200 ms duren. Er draaien hoogstens 4 sommen
  tegelijk.

## 4. De app

### Pagina's

| Pad | Inhoud |
|---|---|
| `/` | Alle toetsen, per periode. |
| `/toets/{id}` | Startscherm: modus, onderdelen, aantal, toetscode. Leest `?code=&delen=&max=&modus=` uit een gedeelde link en vult het formulier daarmee. |
| `/sessie/{sid}` | De toets (alle vragen), de oefenvraag van nu, of de flashcard van nu. |
| `/sessie/{sid}/uitslag` | Het cijfer en de score per onderdeel. |

### Sessies

Een sessie is één toets, oefenronde of flashcardronde van één leerling. De
server bewaart hem in het geheugen. Een sessie bevat de vragen zoals ze
getoond worden: de tekst, de geschudde opties, de getallen van de sommen
en de goede antwoorden. Geen verwijzingen naar rela. Past een docent een
vraag aan tijdens een toets, dan verandert er niets voor de leerling. Verder
bevat een sessie de antwoorden, het aantal pogingen en de bakjes van de
flashcards. Het sessie-id is 128 bits uit `crypto/rand`.

Elke getoonde flashcard heeft een eigen blok-id (`kaart-<beurt>`). Een
tweede tik op een oude kaart krijgt daardoor `unknown_action` en verandert
niets. De volgende kaart begint altijd op de voorkant, ook als het dezelfde
kaart is.

Elke sessie heeft een slot (mutex). Een poging telt alleen als de teller
nog klopt, dus een dubbele klik of twee tabbladen geven geen derde poging.

Het sessie-id staat in het pad. Wie dat pad heeft, kan verder in die
sessie. De link om te delen is daarom het startscherm met de toetscode
(`/toets/{id}?code=…`), niet het sessiepad.

Die link staat niet als tekst op de pagina. Onderaan een toets, ook na het
nakijken, staat het blok "Probleem met een vraag?" met de toetscode. Het
blok heeft de actie "Kopieer", van de soort `halyard-components.copy@1`.
De webclient kopieert het webadres van `path`; een client zonder webadres
kopieert `text`. De app stuurt de actie alleen als de caps de soort bevatten.
Anders noemt het blok alleen de code. Een docent vult die in op het
startscherm, bij "Toetscode". De code geeft alleen met dezelfde onderdelen
en hetzelfde aantal dezelfde toets. Week de leerling daarvan af, dan vraagt
het blok om die keuzes erbij te noemen. De link vult ze zelf in.

### Teruggaan

Een actie die teruggaat, zet geen nieuw scherm op de stapel van de client.
Ze is van kind `dismiss` met `until`, als de caps `nav@1` bevatten (core
10.1). De client haalt dan alle schermen boven `until` weg. Zonder `nav@1`
is het een gewone `open`, zoals de terugval van core 10.1.

| Actie | Gaat terug naar |
|---|---|
| "Stoppen" en "Nieuwe toets" op een sessie | het startscherm van de toets |
| "Alle toetsen" op het startscherm en op een verlopen sessie | `/` |

Na "Stoppen" komt "terug" dus niet opnieuw in de toets. Staat het
startscherm niet op de stapel, bijvoorbeeld na een gedeelde link met een
code, dan vervangt de client de sessie door het startscherm. Een toets
starten en "Alleen foute vragen opnieuw" openen wel een nieuw scherm. Vanuit
de nieuwe ronde gaat "terug" naar de uitslag van de vorige; "Stoppen" haalt
beide weg.

De samenstelling hangt af van de toetscode, net als nu. Dezelfde code en
keuzes geven dezelfde toets. De schudlogica is een port van `toets.js` naar
Go, met dezelfde toevalsgenerator (mulberry32). Een code geeft daardoor niet
noodzakelijk exact dezelfde vragen als in de statische versie: de volgorde
waarin rela de vragen teruggeeft, kan anders zijn. Binnen deze versie is het
wel reproduceerbaar: de server sorteert de vragen op id.

### Nakijken

Het nakijken gebeurt op de server, met een port van `toets.js` naar Go:
tolerant zoeken bij open vragen, de spellingniveaus, invulvragen, getallen
lezen bij sommen, en de twee pogingen. De tests nemen de gevallen over
uit de README.

Per vraag is er een Halyard-formulier. De titel van het formulier is de
vraag. Heeft een vraag één vakje zonder eigen naam (meerkeuze, open vraag,
tijdlijn), dan is de vraag ook het label van dat vakje. De client verbergt
een label dat gelijk is aan de titel van het formulier (core 6.5). Een
schermlezer leest het als naam van het vakje. De soort
vraag staat er niet bij. Alleen wat de leerling moet weten, staat als hulp
bij het vakje: "Gebruik vaktermen." bij een open vraag, en of de spelling
telt.

Het formulier heeft deze acties:

- een autosave-actie (`commit: change`). Die bewaart elk antwoord in de
  sessie zodra de leerling een vakje verlaat. Zo telt "Nakijken" ook de
  antwoorden die niet gecontroleerd zijn; Halyard stuurt waarden immers
  alleen mee met het eigen formulier;
- de knop "Controleer". Een meerkeuzevraag heeft die knop niet, ook niet in
  de oefenmodus. Daar kijkt de autosave-actie het gekozen antwoord meteen
  na, op dezelfde manier als "Controleer". Een leeg antwoord telt niet.

Bij meerkeuze geldt ook de regel van twee pogingen:

- Na een eerste fout antwoord blijven alle opties in beeld. Het geprobeerde
  antwoord krijgt het oordeel fout. Nog een keer kiezen wordt geweigerd met
  `invalid` en kost geen poging.
- De sessie onthoudt bij de vraag de positie van de pagina vlak na de eerste
  poging. Een submit met een oudere positie komt van een pagina waarop de
  uitslag nog niet stond: een tweede snelle klik, een ander tabblad, of
  dezelfde submit opnieuw na een verloren antwoord. De server weigert hem
  met `stale`, voordat er iets verandert. De client gooit zijn keuze dan weg
  en haalt de pagina op. Een positie die geen getal is, telt als oud.
  Een token per veld (`preconditions`) helpt hier niet: bij een wachtende
  submit neemt de client het nieuwe token uit zijn eigen vorige antwoord
  (core 7.3, regel 10).
- Een goed antwoord of een tweede fout antwoord is definitief, ook in een
  toets. Een submit daarna krijgt `unknown_action`.
- "Nakijken" na één foute keuze maakt de vraag af. De feedback noemt dan die
  keuze.

De server kijkt na wat in de sessie staat, nooit een waarde van een
alleen-lezen vakje uit het verzoek. Hij stuurt antwoorden altijd terug als
`value`, zodat een vakje na het controleren niet leeg is. Na de laatste
poging verdwijnen de acties; een late klik krijgt `unknown_action`.

De server antwoordt met de pagina waarin die vraag is bijgewerkt:

- eerste poging niet goed: foute vakjes krijgen de hulptekst "✘ Niet
  goed."; goede vakjes worden alleen-lezen;
- tweede poging of goed: het juiste antwoord, de uitleg en de bron.

De feedback staat in een gekleurd vlak (`surface@1`, `well`, met de toon),
met ✔ of ✘ in de titel. Een decoratie mag een client negeren. Daarom staat
goed of fout ook altijd als tekst in de feedback, met het gekozen antwoord
("Jij koos: …").

Bij meerkeuze staat het oordeel ook op de rondjes (`verdict@1`), als de caps
dat bevatten: fout op elk geprobeerd antwoord, en goed op het juiste. Goed
gaat pas mee als de vraag klaar is. Na de eerste foute poging staat alleen
fout op het geprobeerde antwoord. Paragraaf 8.3 van de vocabulary staat een
oordeel pas toe als het antwoord definitief is. Daar wijken we van af: dat
dit ene antwoord fout is, staat al vast en is al gezegd in de feedback.

## 5. Nieuwe onderdelen in halyard-components

Bestaande onderdelen dekken het meeste: koppelen met `choice`, open vragen met `longtext`, invulvragen en sommen met `text`,
feedback met `text@1` en `tone@1`, figuren als Markdown-plaatje.

Vier dingen ontbreken:

1. **Invoertype `halyard-components.order`**: zet keuzes in volgorde. Dit
   is de tijdlijn uit de oefenmodus: tik de stappen aan in de goede
   volgorde. Het gebruikt `choices` voor de stappen. De waarde is één
   typbare tekst: de waarden van de keuzes in de gekozen volgorde,
   gescheiden door komma's (`c,a,b`). Een client zonder dit invoertype
   toont een tekstvak; onze drie clients kennen het. De server weigert een waarde
   die geen volgorde van alle keuzes is (dubbel, onbekend) met `invalid`.
   In de toetsmodus gebruikt de app geen `order`, maar per stap een
   `choice` met het nummer, zoals nu.
2. **Blok `flashcard@1`**: een kaart met een voorkant en een achterkant
   (Markdown), en optioneel een plaatje op de achterkant. Omdraaien gebeurt
   in de client, zonder verzoek aan de server. "Wist ik" en "Nog niet" zijn
   gewone acties op het blok. Ze staan er pas na het omdraaien. De webclient,
   de iOS-app en de terminal tekenen de kaart. Een plaatje volgt de regels van `thumb@1`:
   alleen een pad op de server. Terugval: `halyard.entry@1` met de
   voorkant als label en de achterkant als veld. Een client zonder dit
   blok toont de achterkant dus direct; dat is acceptabel voor oefenen.

3. **Invoertype `halyard-components.radio`**: één keuze, met alle keuzes
   tegelijk in beeld, zoals de meerkeuzevragen in de statische versie.
   De waarden zijn letters (`a`, `b`, …) naar de plek van de optie in de
   vraag. Na een fout antwoord blijven alle opties staan. De server
   accepteert alleen een letter van een optie (`vocab.ParseRadio`) die nog
   niet geprobeerd is; een andere waarde krijgt `invalid`. Een klik wordt
   meteen bewaard en nagekeken. Met de pijltjestoetsen gebeurt dat pas bij
   spatie, of als de focus de keuzes verlaat. De
   app zet de letters niet in `help`: alleen de webclient komt langs de
   Origin-controle (hoofdstuk 6).

4. **Invoertype `halyard-components.keys`**: een tekstvak met een knop per
   teken, zoals é en ç. De app gebruikt het bij invulvragen van een toets met
   `tekens`. Een knop zet het teken bij de cursor en bewaart niets. iOS en de
   terminal tonen een gewoon tekstvak: hun toetsenborden hebben die tekens.

De review stelde voor om de flashcard te maken met een ingeklapte
`group@1`. Dat kan, maar dan ontbreken het omdraaien als één kaart, de
toetsen (spatie draait om) en "Wist ik"/"Nog niet" pas na het omdraaien.
Daarom wel een eigen blok.

Elk onderdeel krijgt een manifest, een stuk in `spec/vocabulary.md`, een
fixture met terugval, een Lit-renderer en tests. De flashcard en de
tijdlijn hebben ook een renderer voor SwiftUI en voor de terminal.

## 6. Dreigingsmodel

Dit hoofdstuk gaat over de versie zonder login. Voor login, zie
[VOORTGANG.md](VOORTGANG.md), hoofdstuk 3 en 7.

**Wat er is.** Een Go-server (rela-server met deze UI) die een rela-project
leest. Hij draait altijd achter een reverse proxy:

- de server luistert op `127.0.0.1`, met `-read-only` en
  `-allowed-origin` voor het publieke adres;
- de proxy laat van `/api/` alleen `/api/halyard/` door, zodat de
  rest van de rela-API dicht blijft; andere paden zijn de webclient;
- de proxy heeft een limiet per IP-adres en logt geen querystrings.

De proxy hoort bij de beheerder van de server; zijn configuratie staat niet
in deze repo. De app zelf stuurt niets door: hij hangt alleen zijn routes
onder `/api/halyard/`. De app stuurt `Referrer-Policy: same-origin`.

Buiten loopback weigert rela verzoeken aan `/api/halyard/` zonder
`Origin` of `Referer`. Alleen de webclient werkt dus; de TUI- en
Swift-clients niet. Leerlingen gebruiken hem zonder account. Docenten beheren de vragen
in git of met rela-sail op hun eigen computer.

**Bezittingen.** De vragen en antwoorden (niet geheim, wel liever niet
direct zichtbaar), de beschikbaarheid van de server, de integriteit van het
rela-project.

| Dreiging | Maatregel |
|---|---|
| Een leerling past vragen aan via `/api/v1`. | `oefentoets` start niet zonder `-read-only` (getest in `cmd/oefentoets`). rela weigert dan elke schrijfactie. De app schrijft zelf nooit naar rela. |
| Een leerling leest de antwoorden via `/api/v1`. | De proxy laat `/api/v1` niet door. De Halyard-pagina's bevatten het goede antwoord pas na de laatste poging. Wie de repo leest, ziet de antwoorden wel; het is een oefentoets. |
| Veel sessies maken om het geheugen te vullen. | Hoogstens 5000 sessies en 64 MB. De grootte van een sessie wordt bij de start berekend met elk vakje op zijn maximum en elke oefenvraag met al zijn herhalingen, zodat een sessie daarna niet boven zijn deel groeit. Is het vol, dan weigert de server een nieuwe sessie; lopende sessies blijven. Wegdrukken van oude sessies zou een aanvaller lopende leerlingen laten weggooien. Een sessie verloopt na 4 uur zonder gebruik en hoe dan ook na 12 uur. De proxy begrenst per IP-adres. Getest in `sessie`. |
| Veel sessies starten om de CPU te belasten met sommen. | Scripts zijn vooraf gecompileerd; hoogstens 4 sommen tegelijk, 200 ms per som. |
| Een poging te veel door gelijktijdige verzoeken. | Een slot per sessie; de teller wordt onder het slot gecontroleerd. |
| Twee snelle klikken, of een herhaald verzoek na een verloren antwoord, gebruiken bij meerkeuze beide pogingen. | Een submit met een positie van voor de eerste poging wordt geweigerd met `stale` en verandert niets (`TestMeerkeuzeVerouderd`). Wie de positie vervalst, gebruikt alleen zijn eigen tweede poging. |
| Het juiste antwoord lekt na de eerste foute poging. | Het oordeel goed, de uitleg en het juiste antwoord gaan pas mee als de vraag klaar is (`TestMeerkeuzeVerklaptNiets`). |
| Een leerling past een alleen-lezen waarde aan in het verzoek. | De server kijkt na uit de sessie en negeert waarden van alleen-lezen vakjes. |
| Een dubbele tik handelt twee flashcards af. | Elke beurt heeft een eigen blok-id; de oude actie bestaat niet meer (`TestDubbeleTikOpKaart`). |
| `tekens` in een toets bevatten onzichtbare of heel veel tekens. | Hoogstens 30, elk één of twee zichtbare tekens. Anders krijgt de toets geen knoppen en meldt de server het (`TestTekens`). |
| Grote invoer. | Halyard begrenst de body. De app begrenst per veld: open 2000 tekens, invulvak 60, som 30, volgorde 200. |
| Een meerkeuzeoptie kiezen die al geprobeerd is, of een onbekende waarde sturen. | De optie staat nog in beeld, dus de server weigert haar zelf. `mcTekst` leest alleen een letter van een optie die nog niet geprobeerd is (getest). Elke andere waarde, ook de tekst van een optie, krijgt `invalid` en kost geen poging. |
| De sessie van een ander raden of overnemen. | Sessie-id van 128 bits. Een sessie bevat geen naam of andere persoonsgegevens, alleen antwoorden. |
| Script-injectie via antwoorden. | Halyard-clients tonen tekst altijd als tekst; Markdown toont geen ruwe HTML. Waar de app een antwoord in Markdown terugtoont ("Jij koos: …"), gaat het eerst door `md()`: die maakt van elk regeleinde (ook `\r`, U+0085, U+2028, U+2029) een gewone regel en zet een backslash voor elk teken dat opmaak, een link of een HTML-commentaar kan beginnen. Getest in `paginas` (`TestMd`). |
| Een sommen-script hangt of crasht. | goja draait met een tijdslimiet van 200 ms per som en zonder `require`, bestanden of netwerk. Een fout geeft een melding bij die vraag, niet een kapotte server. Scripts zijn code van docenten met schrijfrecht op de repo, net als nu. |
| Figuren met scripts erin. | Figuren worden alleen als `<img>` geladen; een SVG in een `<img>` voert geen scripts uit. Ze komen uit de repo en staan via `MountAPI` op `/api/halyard/figuren/`; de figuur van een som staat op `/api/halyard/sessie/<id>/figuur/q<n>.svg`. Een Markdown-plaatje is een serverpad, dat de client onder `/api/halyard` laadt. De server stuurt ze met `Content-Type: image/svg+xml`, `X-Content-Type-Options: nosniff` en `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'`. |
| Figuren van sommen. | Die horen bij een sessie. Ze staan op een sessieroute onder `/api/halyard/`, met dezelfde headers. Ze bevatten alleen getallen en letters uit het script. |
| Padtraversal bij figuren. | Namen alleen `[a-z0-9_-]+`; bestanden via `uihost.Host.Files`, dat paden buiten `custom/` weigert. |
| Privacy. | Geen accounts, geen namen, geen cookies, geen opslag op schijf. Sessies verdwijnen bij een herstart. Geen externe scripts of lettertypen. Een sessie bevat wel vrije tekst die een leerling typt (hoogstens 2000 tekens per vraag), tot hij verloopt. De Halyard-client bewaart drie voorkeuren in `localStorage`: `halyard-theme` (licht of donker), `halyard.sidebarWidth` en `halyard.sidebarHidden`. Die zijn nodig voor de weergave en gaan niet naar de server. |

**Bekend en geaccepteerd.** Wie de API leest, ziet de antwoorden. De
server is niet geschikt voor echte, beoordeelde toetsen.

## 7. Wat niet in deze versie zit

- Sessies overleven geen herstart. Een herstart of nieuwe versie stopt
  alle lopende toetsen.
- Flashcard-voortgang over sessies heen. In de statische versie
  (`engine/`) staat die in `localStorage`; in deze versie alleen binnen een
  sessie.
- Volledig scherm.
