"use strict";
/*
 * Engels 2V – Irregular verbs: de "extended practice list" van de docent plus de extra werkwoorden
 * uit de Learnbeat-lijst (New Interface 3V, Checkbook Unit 3 en 4).
 * Elke regel: infinitief | past simple | past participle | vertaling.
 * Meerdere goede vormen staan met een komma ertussen ("burned,burnt"). "-" betekent: bestaat niet.
 * De groepen volgen de volgorde van de lijst; werkwoorden in een groep veranderen op dezelfde manier.
 */
const GROEPEN = [
  { id: "zelfde", titel: "1. Drie keer hetzelfde (cut – cut – cut)", ww: `
    bet|bet|bet|wedden
    burst|burst|burst|barsten
    cost|cost|cost|kosten
    cut|cut|cut|snijden
    hit|hit|hit|slaan, raken
    hurt|hurt|hurt|pijn doen
    let|let|let|laten
    put|put|put|zetten, leggen
    read|read|read|lezen
    set|set|set|zetten, instellen
    shut|shut|shut|sluiten
    split|split|split|splijten, splitsen
    spread|spread|spread|spreiden, verspreiden` },
  { id: "iau", titel: "2. i – a – u (sing – sang – sung)", ww: `
    begin|began|begun|beginnen
    drink|drank|drunk|drinken
    ring|rang|rung|bellen, rinkelen
    spring|sprang|sprung|springen
    swim|swam|swum|zwemmen
    sing|sang|sung|zingen` },
  { id: "ought", titel: "3. -ought / -aught (bring – brought – brought)", ww: `
    bring|brought|brought|brengen
    buy|bought|bought|kopen
    think|thought|thought|denken
    fight|fought|fought|vechten
    seek|sought|sought|zoeken
    teach|taught|taught|lesgeven, leren
    catch|caught|caught|vangen` },
  { id: "en", titel: "4. Past participle op -en (take – took – taken)", ww: `
    beat|beat|beaten|slaan, verslaan
    eat|ate|eaten|eten
    steal|stole|stolen|stelen
    speak|spoke|spoken|spreken
    break|broke|broken|breken
    give|gave|given|geven
    forgive|forgave|forgiven|vergeven
    forbid|forbade|forbidden|verbieden
    freeze|froze|frozen|bevriezen
    wake|woke|woken|wakker worden
    choose|chose|chosen|kiezen
    rise|rose|risen|stijgen, opkomen
    ride|rode|ridden|rijden (fiets, paard)
    drive|drove|driven|rijden (auto)
    write|wrote|written|schrijven
    bite|bit|bitten|bijten
    hide|hid|hidden|verbergen
    shake|shook|shaken|schudden
    take|took|taken|nemen
    forget|forgot|forgotten|vergeten
    fall|fell|fallen|vallen` },
  { id: "edt", titel: "5. -ed of -t (burn – burned/burnt)", ww: `
    burn|burned,burnt|burned,burnt|branden
    learn|learned,learnt|learned,learnt|leren
    smell|smelled,smelt|smelled,smelt|ruiken
    spell|spelled,spelt|spelled,spelt|spellen
    spill|spilled,spilt|spilled,spilt|morsen
    spoil|spoiled,spoilt|spoiled,spoilt|bederven, verwennen` },
  { id: "dt", titel: "6. -d wordt -t (send – sent – sent)", ww: `
    build|built|built|bouwen
    lend|lent|lent|uitlenen
    send|sent|sent|sturen
    spend|spent|spent|uitgeven, doorbrengen` },
  { id: "ore", titel: "7. -ore / -orn (wear – wore – worn)", ww: `
    bear|bore|borne,born|dragen, verdragen
    swear|swore|sworn|zweren, vloeken
    tear|tore|torn|scheuren
    wear|wore|worn|dragen (kleding)` },
  { id: "mix", titel: "8. Gemengd (feel – felt – felt)", ww: `
    become|became|become|worden
    come|came|come|komen
    deal|dealt|dealt|handelen, omgaan met
    dream|dreamed,dreamt|dreamed,dreamt|dromen
    dig|dug|dug|graven
    feed|fed|fed|voeren, voeden
    feel|felt|felt|voelen
    find|found|found|vinden
    get|got|got,gotten|krijgen, worden
    have|had|had|hebben
    hear|heard|heard|horen
    hold|held|held|vasthouden
    lay|laid|laid|leggen
    lead|led|led|leiden
    leave|left|left|vertrekken, verlaten
    light|lit,lighted|lit,lighted|aansteken
    lose|lost|lost|verliezen
    make|made|made|maken
    pay|paid|paid|betalen
    say|said|said|zeggen
    meet|met|met|ontmoeten
    mean|meant|meant|betekenen, bedoelen
    sell|sold|sold|verkopen
    tell|told|told|vertellen
    shine|shone|shone|schijnen
    shoot|shot|shot|schieten
    sit|sat|sat|zitten
    stand|stood|stood|staan
    understand|understood|understood|begrijpen
    stick|stuck|stuck|plakken, steken
    sting|stung|stung|steken (insect)
    hang|hung|hung|hangen
    strike|struck|struck|slaan, staken
    sweep|swept|swept|vegen
    sleep|slept|slept|slapen
    keep|kept|kept|houden, bewaren
    win|won|won|winnen` },
  { id: "own", titel: "9. -ew / -own (know – knew – known)", ww: `
    blow|blew|blown|blazen, waaien
    grow|grew|grown|groeien
    know|knew|known|weten, kennen
    throw|threw|thrown|gooien
    fly|flew|flown|vliegen
    draw|drew|drawn|tekenen, trekken
    sow|sowed|sown,sowed|zaaien
    show|showed|shown,showed|laten zien` },
  { id: "apart", titel: "10. Helemaal anders (go – went – gone)", ww: `
    be|was,were|been|zijn
    can|could|-|kunnen
    do|did|done|doen
    go|went|gone|gaan
    lie|lay|lain|liggen
    run|ran|run|rennen
    see|saw|seen|zien` },
  { id: "extra", titel: "11. Extra uit de Learnbeat-lijst", ww: `
    deal with|dealt with|dealt with|omgaan met
    dive|dove,dived|dived|duiken
    fit|fit,fitted|fit,fitted|passen
    prove|proved|proven,proved|bewijzen
    sew|sewed|sewn,sewed|naaien
    strive|strove|striven|streven
    wake up|woke up|woken up|wakker worden` }
];

const lijst = s => s === "-" ? [] : s.split(",");
const groepen = GROEPEN.map(g => ({ ...g, ww: g.ww.trim().split("\n").map(r => {
  const [inf, ps, pp, nl] = r.trim().split("|");
  // "can" is een modaal werkwoord: geen "to" ervoor.
  return { inf, naam: inf === "can" ? "can" : `to ${inf}`, ps: lijst(ps), pp: lijst(pp), nl };
}) }));

// Vertalingen die bij meer werkwoorden horen ("zetten": put en set). Dan is Nederlands → Engels dubbelzinnig.
const betekenissen = w => w.nl.split(/,\s*(?![^()]*\))/).map(b => b.trim());
const telling = {};
groepen.forEach(g => g.ww.forEach(w => betekenissen(w).forEach(b => telling[b] = (telling[b] || 0) + 1)));
const eenduidig = w => betekenissen(w).every(b => telling[b] === 1);

const toon = vormen => vormen.length ? vormen.join(" / ") : "bestaat niet";
const rij = w => `${w.naam} – ${toon(w.ps)} – ${toon(w.pp)}`;

// De fout die leerlingen het vaakst maken: het werkwoord regelmatig vervoegen (bringed, swimmed, flied).
function regelmatig(inf) {
  if (/e$/.test(inf)) return inf + "d";
  if (/[^aeiou]y$/.test(inf)) return inf.slice(0, -1) + "ied";
  if (/^[^aeiou]*[aeiou][bdgklmnprt]$/.test(inf) || /^(begin|forget|forbid)$/.test(inf)) return inf + inf.slice(-1) + "ed";
  return inf + "ed";
}
// Foute rijen voor meerkeuze: regelmatig gemaakt, of de twee vormen door elkaar.
function fouteRijen(w) {
  const r = regelmatig(w.inf), ps = w.ps[0], pp = w.pp[0];
  const kandidaten = [[r, r], [ps, r], [r, pp], [pp, ps], [ps, ps], [pp, pp]];
  const juist = `${ps}|${pp}`;
  return [...new Set(kandidaten.map(([a, b]) => `${a}|${b}`))].filter(k => k !== juist)
    .map(k => { const [a, b] = k.split("|"); return `${w.naam} – ${a} – ${b}`; });
}

function onderwerp(w) {
  const uitleg = `${rij(w)} (${w.nl}).`;
  const vakjes = [{ voor: "past simple:", juist: w.ps }];
  if (w.pp.length) vakjes.push({ voor: "past participle:", juist: w.pp });
  const varianten = [{ type: "vervoeg", v: `Vul de vormen in van: ${w.naam} (${w.nl})`, vakjes, uitleg }];
  // Meerkeuze alleen als de regelmatige vorm niet ook goed is (burned, learned) en er een past participle is.
  if (w.pp.length && !w.ps.includes(regelmatig(w.inf)) && w.ps.length === 1 && !w.inf.includes(" ")) {
    const juist = `${w.naam} – ${w.ps[0]} – ${w.pp[0]}`;
    varianten.push({ type: "mc", v: `Welke rij is goed? (${w.nl})`, juist, fout: fouteRijen(w), uitleg });
  }
  if (eenduidig(w)) varianten.push({ type: "vervoeg", v: `Wat is het Engelse werkwoord? Vul alle vormen in.`,
    vakjes: [{ voor: `${w.nl}: ${w.naam === w.inf ? "" : "to"}`, juist: [w.inf] }, ...vakjes], uitleg });
  return { varianten };
}

Toets.start({
  titel: "Engels 2V – Irregular verbs",
  ondertitel: "Infinitive · past simple · past participle · Nederlandse vertaling",
  kleur: "#7a2c5f",
  spelling: "streng",
  begrippen: groepen.flatMap(g => g.ww.map(w => ({
    term: w.naam, uitleg: `${toon(w.ps)} – ${toon(w.pp)} (${w.nl})`, sectie: g.id }))),
  secties: groepen.map(g => ({
    id: g.id, titel: g.titel,
    onderwerpen: [
      ...g.ww.map(onderwerp),
      ...(g.ww.length >= 4 ? [{ type: "koppel", v: "Koppel het Engelse werkwoord aan de vertaling.", aantal: 4,
        paren: g.ww.map(w => [w.naam, w.nl]), uitleg: g.ww.map(w => `${w.naam} = ${w.nl}`).join("; ") + "." }] : [])
    ]
  }))
});
