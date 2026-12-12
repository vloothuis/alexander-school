"use strict";
/*
 * Frans 1,2V VIA – Grandes Lignes, toets "C'est moi !" (periode 2).
 * Stof volgens de studiewijzer: On y va (Frans in de klas), woorden Chapitre 1, lidwoorden,
 * persoonlijk voornaamwoord, avoir, être, donner (en andere werkwoorden op -er) en de ontkenning.
 *
 * Woordenlijsten: elke regel is Frans | Nederlands. Een geslacht staat tussen haken achter het Franse woord
 * ("l'hôtel [m]"). Andere goede spellingen staan achter een derde | met ; ertussen ("la sœur|de zus|la soeur").
 * On y va hoeft alleen Frans → Nederlands; Chapitre 1 beide kanten op (zie het boek).
 */
const LIJSTEN = [
  { id: "oyv", titel: "On y va · Frans in de klas (A en B)", bron: "oyv", beide: false, woorden: `
    le français|het Frans
    le prof|de docent
    l'exercice [m]|de opdracht
    oui|ja
    non|nee
    bonjour|hallo, goedendag
    au revoir|tot ziens
    très bien|heel goed
    merci|bedankt
    c'est|het is
    écoute|luister
    regarde|kijk naar
    lis|lees
    écris|schrijf
    parle|spreek
    prends|pak, neem
    ouvre|open
    ferme|sluit
    cherche|zoek
    choisis|kies
    répète|herhaal
    réponds|geef antwoord
    le livre|het boek
    l'ordinateur [m]|de computer
    le stylo|de pen
    l'école [v]|de school`, zinnen: `
    Comment tu t'appelles?|Hoe heet jij?
    Je m'appelle Léo.|Ik heet Léo.
    Je ne sais pas.|Ik weet het niet.
    C'est quoi?|Wat is het?
    Je ne comprends pas.|Ik begrijp het niet.
    Prends le livre.|Pak het boek.` },
  { id: "oyvd", titel: "On y va · Dagen en huiswerk (D)", bron: "oyv", beide: false, woorden: `
    lundi|maandag
    mardi|dinsdag
    mercredi|woensdag
    jeudi|donderdag
    vendredi|vrijdag
    samedi|zaterdag
    dimanche|zondag
    aujourd'hui|vandaag
    apprends|leer
    fais|doe, maak
    travaille|werk
    complète|vul in, vul aan
    les devoirs|het huiswerk
    le garçon|de jongen
    la fille|het meisje
    la page|de bladzijde
    le mot|het woord`, zinnen: `
    On a des devoirs?|Hebben we huiswerk?` },
  { id: "ch1a", titel: "Chapitre 1 · Woorden A", bron: "ch1", beide: true, woorden: `
    les vacances [v mv]|de vakantie
    le camping|de camping
    il est|hij is
    je cherche|ik zoek
    voilà|alsjeblieft (iets geven)
    je parle|ik spreek, ik praat
    un peu|een beetje
    français|Frans
    je suis|ik ben
    hollandais(e)|Nederlands(e)
    et|en
    oui|ja
    non|nee
    ici|hier
    alors|dus
    pardon|sorry
    merci|dankjewel
    de rien|geen dank
    bonjour|hallo
    au revoir|tot ziens`, zinnen: `
    Comment tu t'appelles?|Hoe heet jij?
    Je m'appelle Max.|Ik heet Max.
    Tu habites où?|Waar woon jij?
    J'habite à Breda, aux Pays-Bas.|Ik woon in Breda, in Nederland.` },
  { id: "ch1b", titel: "Chapitre 1 · Woorden B", bron: "ch1", beide: true, woorden: `
    l'hôtel [m]|het hotel
    la piscine|het zwembad
    la fille|het meisje
    le garçon|de jongen
    génial(e)|geweldig
    s'il vous plaît|alstublieft (iets vragen)|s'il vous plait
    avec|met
    aussi|ook
    toujours|altijd
    dans|in
    la famille|de familie
    les parents [m mv]|de ouders
    il y a|er is, er zijn
    la sœur|de zus|la soeur
    le frère|de broer
    j'aime|ik vind leuk, ik houd van
    je préfère|ik heb liever
    c'est|dat is, het is
    petit(e)|klein
    grand(e)|groot`, zinnen: `
    Bonjour, ça va?|Hallo / Hoi, hoe gaat het?
    Ça va bien, et toi?|Het gaat goed, en met jou?
    C'est quoi, Breda?|Wat is dat, Breda?
    C'est une ville.|Dat is een stad.` },
  { id: "ch1e", titel: "Chapitre 1 · Woorden E", bron: "ch1", beide: true, woorden: `
    la plage|het strand
    la mer|de zee
    le problème|het probleem
    le message|de boodschap
    pourquoi|waarom
    regarde|kijk (naar)
    aider|helpen
    on adore|we zijn gek op
    très|erg
    trop|te, te veel
    aujourd'hui|vandaag
    demain|morgen
    peut-être|misschien
    d'accord|oké
    presque|bijna
    beaucoup|veel
    quelque chose|iets
    beau|mooi
    super|super
    bizarre|vreemd`, zinnen: `
    Et toi, tu as quel âge?|En jij, hoe oud ben jij?
    Moi, j'ai 12 ans.|Ik ben 12 jaar.
    Quel est ton numéro de téléphone?|Wat is jouw telefoonnummer?
    Mon numéro, c'est le 06-12 20 09.|Mijn telefoonnummer is 06-12 20 09.
    Au revoir!|Tot ziens!
    À plus!|Tot later!` },
  { id: "ch1f", titel: "Chapitre 1 · Woorden F", bron: "ch1", beide: true, woorden: `
    la France|Frankrijk
    la ville|de stad
    la maison|het huis
    le père|de vader
    la mère|de moeder
    les grands-parents [m mv]|de grootouders
    la photo|de foto
    aller|gaan
    visiter|bezoeken
    dangereux|gevaarlijk
    sportif|sportief
    elle déteste|ze heeft een hekel aan
    le sport|de sport
    on fait|we doen
    voir|zien
    on mange|we eten
    le fromage|de kaas
    la crêpe|de pannenkoek
    autre|ander(e)
    moi|ik (losstaand)`, zinnen: `
    Tu as un frère?|Heb jij een broer?
    Oui, j'ai un frère. Il s'appelle Romain.|Ja, ik heb een broer. Hij heet Romain.
    Il a quel âge?|Hoe oud is hij?
    Il a 15 ans.|Hij is 15 jaar.` }
];

/* ---------- woorden en zinnen ---------- */
// "génial(e)" is goed als génial(e), génial of géniale.
const metE = fr => fr.includes("(e)") ? [fr, fr.replace("(e)", ""), fr.replace("(e)", "e")] : [fr];
function regel(r, zin) {
  const [links, nl, alt] = r.trim().split("|");
  const noot = (links.match(/\[(.+)\]/) || [])[1];
  const fr = links.replace(/\s*\[.+\]/, "");
  const toon = noot ? `${fr} (${noot})` : fr;
  const goed = [...new Set([...metE(fr), ...(alt ? alt.split(";").map(a => a.trim()) : [])])];
  // Een zin met een telefoonnummer is niet goed te typen; die komt alleen als meerkeuze.
  return { fr, toon, nl, goed, zin, lidwoord: /^(le|la|les) |^l'/.test(fr), typbaar: !/\d{2}-/.test(fr) };
}
const lijsten = LIJSTEN.map(l => ({ ...l,
  woorden: l.woorden.trim().split("\n").map(r => regel(r, false)),
  zinnen: l.zinnen.trim().split("\n").map(r => regel(r, true)) }));

// Nederlands → Frans typen kan alleen als geen ander woord in Chapitre 1 dezelfde betekenis heeft.
const delen = nl => nl.split(/,\s*|\s*\/\s*/);
const telling = {};
lijsten.filter(l => l.beide).forEach(l => [...l.woorden, ...l.zinnen].forEach(w => delen(w.nl).forEach(d => telling[d] = (telling[d] || 0) + 1)));
const uniek = w => delen(w.nl).every(d => telling[d] === 1);
const lijkt = (a, b) => a.fr === b.fr || delen(a.nl).some(d => delen(b.nl).includes(d));

function woordOnderwerp(w, l) {
  const pool = (w.zin ? l.zinnen : l.woorden).filter(x => x !== w && !lijkt(x, w));
  // Te weinig zinnen in een lijst: vul aan met zinnen uit de andere lijsten.
  const extra = w.zin && pool.length < 3 ? lijsten.flatMap(x => x.zinnen).filter(x => x !== w && !lijkt(x, w) && !pool.includes(x)) : [];
  const ander = [...pool, ...extra];
  const uitleg = `${w.toon} = ${w.nl}.`;
  const varianten = [
    { type: "mc", v: `Wat betekent "${w.toon}"?`, juist: w.nl, fout: ander.map(x => x.nl), uitleg, bron: l.bron }
  ];
  if (l.beide) {
    varianten.push({ type: "mc", v: `Hoe zeg je "${w.nl}" in het Frans?`, juist: w.toon, fout: ander.map(x => x.toon), uitleg, bron: l.bron });
    if (w.typbaar && uniek(w))
      varianten.push({ type: "vervoeg", v: `Vertaal naar het Frans: "${w.nl}"`, uitleg, bron: l.bron,
        hint: w.lidwoord ? "Zet het lidwoord erbij. Accenten tellen mee, hoofdletters niet." : "Accenten tellen mee, hoofdletters niet.",
        vakjes: [{ voor: "Frans:", juist: w.goed }] });
  }
  return { varianten };
}

/* ---------- getallen ---------- */
const GETALLEN = ["zéro", "un", "deux", "trois", "quatre", "cinq", "six", "sept", "huit", "neuf", "dix",
  "onze", "douze", "treize", "quatorze", "quinze", "seize", "dix-sept", "dix-huit", "dix-neuf", "vingt"];
// Getallen die leerlingen vaak verwarren: dezelfde klank of hetzelfde begin.
const LIJKT_OP = { 2: [12, 10], 3: [13, 30], 4: [14, 40], 5: [15, 6], 6: [16, 10], 7: [17, 6], 8: [18, 9], 9: [19, 11],
  10: [6, 2], 11: [12, 1], 12: [2, 11], 13: [3, 16], 14: [4, 15], 15: [5, 14], 16: [6, 13], 17: [7, 19], 18: [8, 17], 19: [9, 18], 20: [2, 12] };
const getalOnderwerp = n => {
  const woord = GETALLEN[n], uitleg = `${n} = ${woord}.`;
  const verwar = (LIJKT_OP[n] || [n + 1, n + 2]).filter(x => x <= 20);
  const fout = [...new Set([...verwar, n === 0 ? 1 : n - 1, n === 20 ? 19 : n + 1])].filter(x => x !== n);
  return { varianten: [
    { type: "mc", v: `Welk getal is "${woord}"?`, juist: String(n), fout: fout.map(String), uitleg, bron: "ch1" },
    { type: "vervoeg", v: `Schrijf het getal ${n} in het Frans.`, uitleg, bron: "ch1",
      hint: "Let op streepjes en accenten.", vakjes: [{ voor: `${n} =`, juist: woord }] }
  ] };
};

/* ---------- lidwoorden ---------- */
// zelfstandig naamwoord | geslacht (m/v) | Nederlands
const NAAMWOORDEN = `
  camping|m|de camping
  piscine|v|het zwembad
  hôtel|m|het hotel
  fille|v|het meisje
  garçon|m|de jongen
  famille|v|de familie
  frère|m|de broer
  plage|v|het strand
  mer|v|de zee
  problème|m|het probleem
  message|m|de boodschap
  ville|v|de stad
  maison|v|het huis
  père|m|de vader
  mère|v|de moeder
  photo|v|de foto
  sport|m|de sport
  fromage|m|de kaas
  crêpe|v|de pannenkoek
  livre|m|het boek
  ordinateur|m|de computer
  stylo|m|de pen
  école|v|de school
  exercice|m|de opdracht
  ami|m|de vriend
  tente|v|de tent`.trim().split("\n").map(r => {
  const [w, g, nl] = r.trim().split("|");
  const klinker = /^[aeiouhéèêâîôû]/i.test(w);
  return { w, m: g === "m", nl, klinker, de: klinker ? `l'${w}` : `${g === "m" ? "le" : "la"} ${w}`, een: `${g === "m" ? "un" : "une"} ${w}` };
});

function naamwoordOnderwerp(n) {
  const lw = n.klinker ? "l'" : n.m ? "le" : "la", geslacht = n.m ? "mannelijk" : "vrouwelijk";
  const waarom = n.klinker ? `${n.w} begint met een klinker of stomme h, dus l'.` : `${n.w} is ${geslacht}, dus ${lw}.`;
  return { varianten: [
    { type: "vervoeg", v: `Vul in: le, la of l'. (${n.nl})`, bron: "lw", uitleg: `${n.de} = ${n.nl}. ${waarom}`,
      hint: "Typ alleen het lidwoord.", vakjes: [{ voor: "", juist: lw, na: n.w }] },
    { type: "vervoeg", v: `Vul in: un of une. (${n.nl.replace(/^(de|het) /, "een ")})`, bron: "lw",
      uitleg: `${n.w} is ${geslacht}: ${n.een}. Bij mannelijke woorden un, bij vrouwelijke une.`,
      hint: "Typ alleen het lidwoord.", vakjes: [{ voor: "", juist: n.m ? "un" : "une", na: n.w }] },
    { type: "mc", v: `Wat is het meervoud van "${n.de}"?`, juist: `les ${n.w}s`, bron: "lw",
      fout: [`les ${n.w}`, `${n.klinker ? "l'" : n.m ? "le " : "la "}${n.w}s`, `des ${n.w}`, `les ${n.w}es`.replace(/ees$/, "es")].filter(f => f !== `les ${n.w}s`),
      uitleg: `Meervoud: les + zelfstandig naamwoord met een s (die je niet uitspreekt): les ${n.w}s.` }
  ] };
}

const mc = (v, juist, fout, uitleg, bron) => ({ type: "mc", v, juist, fout, uitleg, bron });
function gat(zin, juist, uitleg, v, bron, hint) {
  const stukken = zin.split("___");
  const lijst = stukken.length > 2 ? juist : [juist];
  return { type: "vervoeg", v, uitleg, bron, hint,
    vakjes: lijst.map((j, i) => ({ voor: i === 0 ? stukken[0].trim() : "", juist: j, na: stukken[i + 1].trim() })) };
}

/* ---------- werkwoorden ---------- */
// Per persoon: [voornaamwoord zoals het in de tabel staat, vorm, Nederlands].
const WW = {
  avoir: { nl: "hebben", vormen: [["j'", "ai", "ik heb"], ["tu", "as", "jij hebt"], ["il/elle", "a", "hij/zij heeft"], ["on", "a", "wij hebben (on)"],
    ["nous", "avons", "wij hebben (nous)"], ["vous", "avez", "jullie hebben / u heeft"], ["ils/elles", "ont", "zij hebben"]] },
  etre: { naam: "être", nl: "zijn", vormen: [["je", "suis", "ik ben"], ["tu", "es", "jij bent"], ["il/elle", "est", "hij/zij is"], ["on", "est", "wij zijn (on)"],
    ["nous", "sommes", "wij zijn (nous)"], ["vous", "êtes", "jullie zijn / u bent"], ["ils/elles", "sont", "zij zijn"]] },
  donner: { nl: "geven", vormen: [["je", "donne", "ik geef"], ["tu", "donnes", "jij geeft"], ["il/elle", "donne", "hij/zij geeft"], ["on", "donne", "wij geven (on)"],
    ["nous", "donnons", "wij geven (nous)"], ["vous", "donnez", "jullie geven / u geeft"], ["ils/elles", "donnent", "zij geven"]] }
};
const naam = inf => WW[inf].naam || inf;
const rijtje = inf => WW[inf].vormen.map(([p, f]) => p === "j'" ? `j'${f}` : `${p} ${f}`).join(", ");
const zinMetVorm = (p, f) => p === "j'" ? `j'${f}` : `${p.split("/")[0]} ${f}`;

function tabelOnderwerp(inf) {
  const w = WW[inf], uitleg = `${naam(inf)} (${w.nl}): ${rijtje(inf)}.`;
  return { varianten: [
    { type: "vervoeg", v: `Vervoeg ${naam(inf)} (${w.nl}) in de tegenwoordige tijd.`, uitleg, bron: inf,
      vakjes: w.vormen.map(([p, f]) => ({ voor: p, juist: f })) },
    { type: "vervoeg", v: `Vertaal naar het Frans, met het voornaamwoord. (${naam(inf)})`, uitleg, bron: inf,
      hint: "Bijvoorbeeld: ik heb = j'ai. Bij wij hebben: on of nous, zoals erachter staat.",
      vakjes: w.vormen.map(([p, f, nl]) => ({ voor: `${nl}:`,
        juist: p.includes("/") ? [...p.split("/").map(x => `${x} ${f}`), `${p} ${f}`] : [zinMetVorm(p, f)] })) }
  ] };
}

// Een zin met een gat voor een vorm van een werkwoord. Foute keuzes: andere vormen van hetzelfde werkwoord,
// en de vorm van avoir of être voor dezelfde persoon (die worden vaak verwisseld).
function zinOnderwerp(inf, zin, juist, nl) {
  const vormen = [...new Set(WW[inf].vormen.map(v => v[1]))].filter(f => f !== juist);
  const persoon = WW[inf].vormen.findIndex(v => v[1] === juist);
  const tegen = inf === "avoir" ? WW.etre.vormen[persoon][1] : inf === "etre" ? WW.avoir.vormen[persoon][1] : null;
  const uitleg = `${zin.replace("___", juist)} = ${nl} ${naam(inf)}: ${rijtje(inf)}.`;
  return { varianten: [
    gat(zin, juist, uitleg, `Vul de juiste vorm van ${naam(inf)} in.`, inf),
    mc(`Wat past op de puntjes? ${zin.replace("___", "...")}`, juist, [...(tegen && tegen !== juist ? [tegen] : []), ...vormen], uitleg, inf)
  ] };
}

const AVOIR_ZINNEN = [
  ["J'___ un chien.", "ai", "Ik heb een hond."],
  ["Tu ___ un frère?", "as", "Heb jij een broer?"],
  ["Romain ___ 15 ans.", "a", "Romain is 15 jaar."],
  ["Elle ___ une sœur.", "a", "Zij heeft een zus."],
  ["On ___ des devoirs?", "a", "Hebben we huiswerk?"],
  ["Nous ___ une maison à Breda.", "avons", "Wij hebben een huis in Breda."],
  ["Vous ___ un ordinateur?", "avez", "Hebben jullie een computer? / Heeft u een computer?"],
  ["Hugo et Adam ___ 13 ans.", "ont", "Hugo en Adam zijn 13 jaar."],
  ["Sophie et Céline ___ une piscine.", "ont", "Sophie en Céline hebben een zwembad."]
];
const ETRE_ZINNEN = [
  ["Je ___ hollandais.", "suis", "Ik ben Nederlands."],
  ["Tu ___ sportif?", "es", "Ben jij sportief?"],
  ["Le camping ___ génial.", "est", "De camping is geweldig."],
  ["Elle ___ petite.", "est", "Zij is klein."],
  ["On ___ à la plage.", "est", "We zijn op het strand."],
  ["Nous ___ à Paris.", "sommes", "Wij zijn in Parijs."],
  ["Vous ___ hollandais?", "êtes", "Zijn jullie Nederlands? / Bent u Nederlands?"],
  ["Hugo et Céline ___ au camping.", "sont", "Hugo en Céline zijn op de camping."],
  ["Marine et Sophie ___ à la piscine.", "sont", "Marine en Sophie zijn in het zwembad."]
];
const DONNER_ZINNEN = [
  ["Je ___ le livre à Max.", "donne", "Ik geef het boek aan Max."],
  ["Tu ___ ton numéro à Léo?", "donnes", "Geef jij je nummer aan Léo?"],
  ["Il ___ une crêpe à Marine.", "donne", "Hij geeft een pannenkoek aan Marine."],
  ["On ___ le message à Léo.", "donne", "We geven de boodschap aan Léo."],
  ["Nous ___ le stylo à Sophie.", "donnons", "Wij geven de pen aan Sophie."],
  ["Vous ___ les livres à Max?", "donnez", "Geven jullie de boeken aan Max? / Geeft u de boeken aan Max?"],
  ["Hugo et Adam ___ le fromage à Céline.", "donnent", "Hugo en Adam geven de kaas aan Céline."],
  ["Sophie et Céline ___ une photo à Romain.", "donnent", "Sophie en Céline geven een foto aan Romain."]
];

// Andere werkwoorden op -er volgen hetzelfde patroon als donner.
const ER = [
  ["Nous ___ français.", "parlons", "parler", "Wij spreken Frans."],
  ["Tu ___ où?", "habites", "habiter", "Waar woon jij?"],
  ["Ils ___ la ville.", "visitent", "visiter", "Zij bezoeken de stad."],
  ["Vous ___ le livre?", "cherchez", "chercher", "Zoeken jullie het boek?"],
  ["Elle ___ le sport.", "déteste", "détester", "Zij heeft een hekel aan sport."],
  ["J'___ la plage.", "adore", "adorer", "Ik ben gek op het strand."],
  ["Elles ___ la photo.", "regardent", "regarder", "Zij kijken naar de foto."],
  ["Tu ___ Max?", "aides", "aider", "Help jij Max?"]
];
const UITGANG = { je: "-e", j: "-e", tu: "-es", il: "-e", elle: "-e", on: "-e", nous: "-ons", vous: "-ez", ils: "-ent", elles: "-ent" };
function erOnderwerp([zin, juist, inf, nl]) {
  const stam = inf.slice(0, -2);
  const pers = zin.toLowerCase().match(/^(j'|\w+)/)[1].replace("'", "");
  const fout = [stam + "e", stam + "es", stam + "ons", stam + "ez", stam + "ent", inf].filter(f => f !== juist);
  const uitleg = `${zin.replace("___", juist)} = ${nl} Stam ${stam} + uitgang ${UITGANG[pers]}.`;
  return { varianten: [
    gat(zin, juist, uitleg, `Vul de juiste vorm in van ${inf}. Het gaat net als donner.`, "er"),
    mc(`Wat past op de puntjes? ${zin.replace("___", "...")} (${inf})`, juist, fout, uitleg, "er")
  ] };
}

/* ---------- ontkenning ---------- */
// [bevestigende zin, onderwerp, werkwoord, rest, Nederlands van de ontkenning]
const ONTKEN = [
  ["Je parle français.", "Je", "parle", "français.", "Ik spreek geen Frans. / Ik spreek niet Frans."],
  ["J'aime le fromage.", "Je", "aime", "le fromage.", "Ik vind kaas niet lekker."],
  ["J'habite à Paris.", "Je", "habite", "à Paris.", "Ik woon niet in Parijs."],
  ["C'est bon.", "Ce", "est", "bon.", "Het is niet lekker."],
  ["Il est sportif.", "Il", "est", "sportif.", "Hij is niet sportief."],
  ["Tu comprends.", "Tu", "comprends", "", "Jij begrijpt het niet."],
  ["Elle a 12 ans.", "Elle", "a", "12 ans.", "Zij is niet 12 jaar."],
  ["On visite la ville.", "On", "visite", "la ville.", "We bezoeken de stad niet."],
  ["Je suis hollandais.", "Je", "suis", "hollandais.", "Ik ben niet Nederlands."],
  ["Ils donnent le livre à Max.", "Ils", "donnent", "le livre à Max.", "Zij geven het boek niet aan Max."],
  ["C'est génial.", "Ce", "est", "génial.", "Het is niet geweldig."],
  ["Nous aimons la mer.", "Nous", "aimons", "la mer.", "Wij houden niet van de zee."]
];
const klinkerBegin = w => /^[aeiouhéèêâîôû]/i.test(w);
const zin = (...d) => d.filter(Boolean).join(" ").replace(/' /g, "'").replace(/ \./, ".");
function ontkenOnderwerp([bev, ond, ww, rest, nl]) {
  const ne = klinkerBegin(ww) ? "n'" : "ne", ander = ne === "n'" ? "ne" : "n'";
  const juist = zin(ond, ne, ww, "pas", rest) + (rest ? "" : ".");
  const fout = [zin(ond, ww, "pas", rest), zin(ond, ne, "pas", ww, rest), zin(ond, ander, ww, "pas", rest)]
    .map(f => /[.]$/.test(f) ? f : f + ".").filter(f => f !== juist);
  const uitleg = `${juist} = ${nl} Ne staat vóór de persoonsvorm (${ww}), pas direct erna.` +
    (ne === "n'" ? ` ${ww} begint met een klinker of stomme h, dus n'.` : "");
  return { varianten: [
    { type: "vervoeg", v: `Maak de zin ontkennend: "${bev}"`, uitleg, bron: "ont",
      hint: "Typ de hele zin.", vakjes: [{ voor: "", juist }] },
    { type: "vervoeg", v: `Maak de zin ontkennend. Vul de twee woorden in: "${bev}"`, uitleg, bron: "ont",
      vakjes: [{ voor: ond, juist: ne, na: ww }, { voor: "", juist: "pas", na: rest }] },
    mc(`Welke zin is de ontkenning van "${bev}"?`, juist, fout, uitleg, "ont")
  ] };
}

/* ---------- toets ---------- */
Toets.start({
  titel: "Frans – Chapitre 1: C'est moi !",
  ondertitel: "Grandes Lignes · On y va, woorden Chapitre 1, lidwoorden, voornaamwoorden, avoir, être, donner en de ontkenning",
  kleur: "#1d4e9e",
  spelling: "streng",
  tekens: ["é", "è", "ê", "à", "â", "ç", "ô", "î", "û", "ë", "ï", "œ"],
  bronnen: {
    oyv: "On y va, Apprendre: Vocabulaire & phrases-clés (blz. 16–17)",
    ch1: "Chapitre 1, Apprendre: Vocabulaire & phrases-clés (blz. 52–54)",
    lw: "Chapitre 1, Grammaire: de lidwoorden de en het (blz. 32) en het lidwoord een; samenvatting D",
    pv: "Chapitre 1, Grammaire: het persoonlijk voornaamwoord; samenvatting H",
    avoir: "Chapitre 1, Grammaire: het werkwoord avoir; samenvatting H",
    etre: "Chapitre 2, Grammaire: het werkwoord être (aantekeningen)",
    donner: "Chapitre 2, Grammaire: het regelmatige werkwoord op -er (donner)",
    er: "Chapitre 2, Grammaire: het regelmatige werkwoord op -er",
    ont: "Chapitre 2, Grammaire: de ontkenning"
  },
  begrippen: [
    ...lijsten.flatMap(l => [...l.woorden, ...l.zinnen].map(w => ({ term: w.toon, uitleg: w.nl, sectie: l.id, bron: l.bron }))),
    ...GETALLEN.map((g, n) => ({ term: g, uitleg: String(n), sectie: "getal" })),
    { term: "le / la / l' / les", uitleg: "de / het. le = mannelijk, la = vrouwelijk, l' voor een klinker of stomme h, les = meervoud (m en v).", sectie: "lw", bron: "lw" },
    { term: "un / une", uitleg: "een. un bij mannelijke woorden, une bij vrouwelijke. In de woordenlijst: le → un, la → une.", sectie: "lw", bron: "lw" },
    { term: "meervoud", uitleg: "les + zelfstandig naamwoord met een s. Die s spreek je niet uit: les tentes.", sectie: "lw", bron: "lw" },
    { term: "je, tu, il, elle, on", uitleg: "ik, jij, hij, zij (enkelvoud), wij (spreektaal) of men.", sectie: "pv", bron: "pv" },
    { term: "nous, vous, ils, elles", uitleg: "wij, jullie of u, zij (mannen of gemengd), zij (alleen vrouwen).", sectie: "pv", bron: "pv" },
    { term: "j'", uitleg: "je wordt j' voor een klinker of stomme h: j'ai, j'habite.", sectie: "pv", bron: "pv" },
    ...["avoir", "etre", "donner"].map(inf => ({ term: `${naam(inf)} (${WW[inf].nl})`, uitleg: rijtje(inf), sectie: inf, bron: inf })),
    { term: "uitgangen -er", uitleg: "stam + je -e, tu -es, il/elle/on -e, nous -ons, vous -ez, ils/elles -ent.", sectie: "donner", bron: "er" },
    { term: "ne ... pas", uitleg: "niet / geen. ne vóór de persoonsvorm, pas direct erna: Je ne comprends pas.", sectie: "ont", bron: "ont" },
    { term: "n' ... pas", uitleg: "ne wordt n' voor een klinker of stomme h: Je n'aime pas la glace.", sectie: "ont", bron: "ont" },
    { term: "ce n'est pas", uitleg: "De ontkenning van c'est: Ce n'est pas bon.", sectie: "ont", bron: "ont" }
  ],
  secties: [
    ...lijsten.filter(l => !l.beide).map(l => ({ id: l.id, titel: l.titel,
      onderwerpen: [...l.woorden, ...l.zinnen].map(w => woordOnderwerp(w, l)) })),
    { id: "getal", titel: "Les nombres 0–20", onderwerpen: [
      ...GETALLEN.map((_, n) => getalOnderwerp(n)),
      { type: "koppel", v: "Koppel het Franse getal aan het cijfer.", aantal: 6, bron: "ch1",
        paren: GETALLEN.map((g, n) => [g, String(n)]), uitleg: GETALLEN.map((g, n) => `${n} = ${g}`).join(", ") + "." }
    ] },
    ...lijsten.filter(l => l.beide).map(l => ({ id: l.id, titel: l.titel,
      onderwerpen: [...l.woorden, ...l.zinnen].map(w => woordOnderwerp(w, l)) })),

    { id: "lw", titel: "Grammaire · Lidwoorden: le, la, l', les, un, une", onderwerpen: [
      mc("Waarmee vertaal je de en het in het Frans?", "le, la, l' of les", ["un of une", "le of les, nooit la", "alleen le"],
        "De / het = le (mannelijk), la (vrouwelijk), l' (voor een klinker of stomme h) of les (meervoud).", "lw"),
      { varianten: [
        mc("Wanneer worden le en la allebei l'?", "Voor een klinker of een stomme h", ["Voor een medeklinker", "In het meervoud", "Alleen bij mannelijke woorden"],
          "Voor een klinker (a, e, i, o, u) of een h die je niet hoort, worden le en la l': l'ami, l'hôtel.", "lw"),
        mc("Wat is goed?", "l'hôtel", ["le hôtel", "la hôtel", "les hôtel"], "Hôtel begint met een stomme h, dus l'hôtel.", "lw") ] },
      { varianten: [
        mc("Welk lidwoord gebruik je in het meervoud?", "les, bij mannelijke én vrouwelijke woorden", ["le bij mannelijke, la bij vrouwelijke woorden", "l'", "las bij vrouwelijke woorden"],
          "In het meervoud is het altijd les: les campings, les filles.", "lw"),
        mc("Hoor je de s aan het eind van les filles?", "Nee, die spreek je niet uit", ["Ja, altijd", "Alleen bij mannelijke woorden", "Alleen na l'"],
          "Zelfstandige naamwoorden krijgen in het meervoud een s, maar die s spreek je niet uit.", "lw") ] },
      { varianten: [
        mc("Hoe vertaal je het lidwoord een?", "un bij mannelijke woorden, une bij vrouwelijke", ["un bij vrouwelijke woorden, une bij mannelijke", "altijd un", "le of la"],
          "Een = un (mannelijk) of une (vrouwelijk). In de woordenlijst kun je le vervangen door un en la door une.", "lw"),
        mc("In de woordenlijst staat la ville (de stad). Hoe zeg je een stad?", "une ville", ["un ville", "la ville", "une villes"],
          "La ville is vrouwelijk, dus een stad = une ville.", "lw") ] },
      ...NAAMWOORDEN.map(naamwoordOnderwerp)
    ] },

    { id: "pv", titel: "Grammaire · Persoonlijk voornaamwoord", onderwerpen: [
      { type: "koppel", v: "Koppel het Franse voornaamwoord aan de vertaling.", aantal: 6, bron: "pv",
        paren: [["je", "ik"], ["tu", "jij"], ["il", "hij"], ["elle", "zij (één vrouw of meisje)"], ["on", "wij (spreektaal) of men"],
          ["nous", "wij"], ["vous", "jullie of u"], ["ils", "zij (mannen of een gemengde groep)"], ["elles", "zij (alleen vrouwen)"]],
        uitleg: "je = ik, tu = jij, il = hij, elle = zij, on = wij/men, nous = wij, vous = jullie/u, ils = zij (m of gemengd), elles = zij (alleen v)." },
      { varianten: [
        mc("Wat betekent vous?", "jullie of u", ["wij", "jij", "zij (meervoud)"], "Vous betekent zowel jullie als u.", "pv"),
        gat("___ avez un chien? (jullie)", "vous", "Jullie = vous. Vous kan ook u betekenen.", "Vul het voornaamwoord in.", "pv") ] },
      { varianten: [
        mc("Welk woord gebruik je in spreektaal meestal voor wij?", "on", ["nous", "vous", "ils"], "Wij is nous of on. In spreektaal gebruik je meestal on. On kan ook men betekenen.", "pv"),
        mc("Wat kan on betekenen?", "wij of men", ["jullie of u", "hij of zij", "zij (meervoud)"], "On = wij (spreektaal) en kan ook men betekenen.", "pv") ] },
      { varianten: [
        mc("Sophie et Céline ont une piscine. Welk voornaamwoord vervangt Sophie et Céline?", "elles", ["ils", "elle", "on"],
          "Twee vrouwen of meisjes: elles. Elles ont une piscine.", "pv"),
        gat("Sophie et Céline ont une piscine. → ___ ont une piscine.", "elles", "Alleen vrouwen of meisjes: elles.", "Vervang de namen door een voornaamwoord.", "pv") ] },
      { varianten: [
        mc("Hugo et Céline ont un chien. Welk voornaamwoord vervangt Hugo et Céline?", "ils", ["elles", "il", "on"],
          "Een gemengde groep (jongen en meisje): ils. Ils ont un chien.", "pv"),
        gat("Hugo et Céline ont un chien. → ___ ont un chien.", "ils", "Een gemengde groep: ils. Alleen bij alleen vrouwen gebruik je elles.", "Vervang de namen door een voornaamwoord.", "pv") ] },
      { varianten: [
        mc("Adam a 13 ans. Welk voornaamwoord vervangt Adam?", "il", ["elle", "ils", "on"], "Eén jongen of man: il. Il a 13 ans.", "pv"),
        gat("Marine a 9 ans. → ___ a 9 ans.", "elle", "Eén meisje of vrouw: elle.", "Vervang de naam door een voornaamwoord.", "pv") ] },
      { varianten: [
        mc("Wanneer schrijf je j' in plaats van je?", "Voor een klinker of een stomme h", ["Voor een medeklinker", "Aan het begin van een vraag", "Altijd bij avoir en être"],
          "Je wordt j' voor een klinker of stomme h: j'ai, j'habite. Maar: je suis.", "pv"),
        gat("___ habite à Breda. (ik)", ["j'"], "Habite begint met een stomme h, dus je wordt j': j'habite.", "Vul je of j' in.", "pv"),
        gat("___ suis hollandais. (ik)", "je", "Suis begint met een medeklinker, dus gewoon je: je suis.", "Vul je of j' in.", "pv") ] }
    ] },

    { id: "avoir", titel: "Grammaire · avoir (hebben)", onderwerpen: [
      tabelOnderwerp("avoir"),
      ...AVOIR_ZINNEN.map(([z, j, nl]) => zinOnderwerp("avoir", z, j, nl)),
      { varianten: [
        mc("Hoe zeg je: Ik ben 12 jaar?", "J'ai 12 ans.", ["Je suis 12 ans.", "Je suis 12 jaar.", "J'ai 12 jaar."],
          "Leeftijd zeg je in het Frans met avoir (hebben): J'ai 12 ans = ik heb 12 jaren.", "avoir"),
        { type: "vervoeg", v: "Vertaal naar het Frans: Hij is 15 jaar.", bron: "avoir", hint: "Typ de hele zin.",
          uitleg: "Il a 15 ans. Leeftijd zeg je met avoir.", vakjes: [{ voor: "", juist: ["Il a 15 ans.", "Il a quinze ans."] }] } ] },
      { varianten: [
        { type: "vervoeg", v: "Vertaal naar het Frans: Heb jij een broer?", bron: "avoir", hint: "Typ de hele zin.",
          uitleg: "Tu as un frère? (avoir: tu as)", vakjes: [{ voor: "", juist: ["Tu as un frère?"] }] },
        { type: "vervoeg", v: "Vertaal naar het Frans: Ik heb een broer en een zus.", bron: "avoir", hint: "Typ de hele zin.",
          uitleg: "J'ai un frère et une sœur. (avoir: j'ai)", vakjes: [{ voor: "", juist: ["J'ai un frère et une sœur.", "J'ai un frère et une soeur."] }] },
        { type: "vervoeg", v: "Vertaal naar het Frans: Wij hebben een hond. (chien)", bron: "avoir", hint: "Typ de hele zin. Nous en on zijn allebei goed.",
          uitleg: "Nous avons un chien. Of in spreektaal: On a un chien.", vakjes: [{ voor: "", juist: ["Nous avons un chien.", "On a un chien."] }] } ] }
    ] },

    { id: "etre", titel: "Grammaire · être (zijn)", onderwerpen: [
      tabelOnderwerp("etre"),
      ...ETRE_ZINNEN.map(([z, j, nl]) => zinOnderwerp("etre", z, j, nl)),
      { varianten: [
        { type: "vervoeg", v: "Vertaal naar het Frans: Zij is klein. (één meisje)", bron: "etre", hint: "Typ de hele zin.",
          uitleg: "Elle est petite. Petit krijgt een e, want het gaat over een meisje.", vakjes: [{ voor: "", juist: ["Elle est petite."] }] },
        { type: "vervoeg", v: "Vertaal naar het Frans: Ik ben Nederlands. (jongen)", bron: "etre", hint: "Typ de hele zin.",
          uitleg: "Je suis hollandais. (être: je suis)", vakjes: [{ voor: "", juist: ["Je suis hollandais."] }] },
        { type: "vervoeg", v: "Vertaal naar het Frans: Ben jij sportief? (jongen)", bron: "etre", hint: "Typ de hele zin.",
          uitleg: "Tu es sportif? (être: tu es)", vakjes: [{ voor: "", juist: ["Tu es sportif?"] }] } ] }
    ] },

    { id: "donner", titel: "Grammaire · donner (geven) en andere werkwoorden op -er", onderwerpen: [
      tabelOnderwerp("donner"),
      ...DONNER_ZINNEN.map(([z, j, nl]) => zinOnderwerp("donner", z, j, nl)),
      { varianten: [
        { type: "koppel", v: "Koppel het voornaamwoord aan de uitgang van een werkwoord op -er.", bron: "er",
          paren: [["je", "-e"], ["tu", "-es"], ["il/elle/on", "-e"], ["nous", "-ons"], ["vous", "-ez"], ["ils/elles", "-ent"]],
          uitleg: "je -e, tu -es, il/elle/on -e, nous -ons, vous -ez, ils/elles -ent." },
        mc("Hoe maak je de stam van een werkwoord op -er?", "Haal -er van het hele werkwoord af: donner → donn", ["Haal -r eraf: donner → donne", "Haal -ner eraf: donner → don", "Zet er -e achter: donner → donnere"],
          "De stam is het werkwoord zonder -er. Achter de stam komt de uitgang.", "er") ] },
      { varianten: [
        mc("Welke vormen van donner klinken precies hetzelfde?", "je donne, tu donnes, il donne, ils donnent", ["nous donnons, vous donnez", "je donne, nous donnons", "tu donnes, vous donnez"],
          "Je hoort de uitgangen -e, -es en -ent niet. Alleen -ons en -ez hoor je.", "er"),
        mc("Welke letters hoor je níet in ils donnent?", "-ent aan het eind", ["de d", "-onn-", "ils"],
          "De uitgang -ent spreek je niet uit: ils donnent klinkt als il donne.", "er") ] },
      ...ER.map(erOnderwerp)
    ] },

    { id: "ont", titel: "Grammaire · De ontkenning: ne ... pas", onderwerpen: [
      { varianten: [
        mc("Hoe zeg je niet of geen in het Frans?", "ne ... pas", ["non ... pas", "pas ... ne", "alleen pas"],
          "Niet en geen bestaan in het Frans uit twee woorden: ne ... pas.", "ont"),
        mc("Waar staan ne en pas in de zin?", "ne vóór de persoonsvorm, pas direct erna", ["ne direct na de persoonsvorm, pas aan het eind", "allebei vóór de persoonsvorm", "ne aan het begin van de zin, pas aan het eind"],
          "Ne staat vóór de persoonsvorm en pas direct erna: Je ne comprends pas.", "ont") ] },
      { varianten: [
        mc("Wanneer wordt ne n'?", "Voor een werkwoord dat begint met een klinker of stomme h", ["Voor een medeklinker", "In een vraag", "Na je"],
          "Je n'aime pas la glace. Je n'habite pas à Paris.", "ont"),
        mc("Wat is de ontkenning van c'est?", "ce n'est pas", ["c'est ne pas", "ce ne est pas", "c'est pas ne"],
          "C'est wordt ce n'est pas: Ce n'est pas bon.", "ont") ] },
      { varianten: [
        mc("Wat betekent: Je ne comprends pas.", "Ik begrijp het niet.", ["Ik weet het niet.", "Ik spreek geen Frans.", "Ik heet niet zo."], "Je ne comprends pas = ik begrijp het niet.", "ont"),
        { type: "vervoeg", v: "Vertaal naar het Frans: Ik begrijp het niet.", bron: "ont", hint: "Typ de hele zin.",
          uitleg: "Je ne comprends pas.", vakjes: [{ voor: "", juist: ["Je ne comprends pas."] }] },
        { type: "vervoeg", v: "Vertaal naar het Frans: Ik weet het niet.", bron: "ont", hint: "Typ de hele zin.",
          uitleg: "Je ne sais pas.", vakjes: [{ voor: "", juist: ["Je ne sais pas."] }] } ] },
      ...ONTKEN.map(ontkenOnderwerp)
    ] }
  ]
});
