"use strict";
/* Voorbeeld van elk vraagtype. Kopieer deze map en vervang de inhoud. */

// Een figuur is een functie die SVG teruggeeft. Toets.marker(n, x, y, lx, ly) tekent
// een lijntje van punt (x,y) naar een genummerd rondje op (lx,ly).
Toets.figuur("vierkant", () => `<svg viewBox="0 0 200 160" width="300">
  <rect x="50" y="30" width="100" height="100" fill="#cde"/>
  ${Toets.marker(1, 50, 30, 20, 15)} ${Toets.marker(2, 150, 30, 180, 15)}
  ${Toets.marker(3, 150, 130, 180, 148)} ${Toets.marker(4, 50, 130, 20, 148)}
</svg>`);

Toets.start({
  titel: "Voorbeeldtoets",
  ondertitel: "Laat zien welke vraagtypen de engine kent",
  kleur: "#2c5f7a",
  bronnen: {
    p1: "Hoofdstuk 1, paragraaf 1 (blz. 12–13)"
  },
  secties: [
    { id: "demo", titel: "Alle vraagtypen", onderwerpen: [
      // Meerkeuze. "fout" mag langer zijn dan nodig: de engine kiest er per toets 3 uit.
      { type: "mc", v: "Wat is de hoofdstad van Nederland?", juist: "Amsterdam",
        fout: ["Den Haag", "Rotterdam", "Utrecht", "Brussel"], bron: "p1",
        uitleg: "Amsterdam is de hoofdstad. De regering zit in Den Haag." },

      // Onderwerp met varianten: per toets wordt er één gekozen.
      { varianten: [
        { type: "mc", v: "Hoeveel provincies heeft Nederland?", juist: "12", fout: ["10", "11", "13"], bron: "p1",
          uitleg: "Nederland heeft 12 provincies." },
        // Open vraag. Kleine tikfouten mogen; zet spelling: "precies" of "streng" op de vraag,
        // een groep of de hele toets om dat uit te zetten (zie README).
        { type: "open", v: "Noem de provincie waarin Amsterdam ligt en de provincie waarin Den Haag ligt.", bron: "p1",
          groepen: [ { naam: "Noord-Holland", woorden: ["noord-holland", "noord holland"] },
                     { naam: "Zuid-Holland", woorden: ["zuid-holland", "zuid holland"] } ],
          model: "Amsterdam ligt in Noord-Holland en Den Haag in Zuid-Holland." }
      ] },

      // Koppelen. Met "aantal" kiest de engine een willekeurige deelverzameling paren.
      { type: "koppel", v: "Koppel de stad aan de provincie.", aantal: 3, bron: "p1",
        paren: [["Haarlem", "Noord-Holland"], ["Leiden", "Zuid-Holland"], ["Arnhem", "Gelderland"], ["Zwolle", "Overijssel"]],
        uitleg: "Haarlem: Noord-Holland. Leiden: Zuid-Holland. Arnhem: Gelderland. Zwolle: Overijssel." },

      // Volgorde: geef de stappen in de juiste volgorde; de engine schudt ze.
      { type: "volgorde", v: "Zet deze rivieren van noord naar zuid.", stappen: ["IJssel", "Rijn", "Maas"], bron: "p1",
        uitleg: "Van noord naar zuid: IJssel, Rijn, Maas." },

      // Invullen: tekstvakjes met een of meer goede antwoorden. Spelling telt, hoofdletters niet.
      { type: "vervoeg", v: "Vul de vormen in van: to bring (brengen)", uitleg: "to bring – brought – brought.",
        vakjes: [{ voor: "past simple:", juist: "brought" }, { voor: "past participle:", juist: "brought" }] },

      // Label: vragen bij een genummerde figuur. De engine kiest een nummer en vraagt
      // óf "welk deel is nummer N?" óf "welk nummer is de X?". Minstens 4 labels.
      { type: "label", fig: "vierkant", wat: "hoek", bron: "p1",
        labels: { 1: "linkerbovenhoek", 2: "rechterbovenhoek", 3: "rechteronderhoek", 4: "linkeronderhoek" } }
    ] }
  ]
});
