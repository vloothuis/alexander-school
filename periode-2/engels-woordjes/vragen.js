"use strict";
/*
 * Engels 2V Purple (New Interface 3V) – Unit 3 Relationships en Unit 4 Advertising: vocabulary.
 * Elke regel: Engels | Nederlands. "(to)" betekent: een werkwoord.
 * Uit elk woord maakt de engine meerkeuzevragen (Engels → Nederlands en andersom) en, als de
 * vertaling uniek is, een invulvraag waarin de leerling het Engelse woord typt.
 */
const LESSEN = [
  { id: "u3l1", titel: "Unit 3 Relationships · Lesson 1", woorden: `
    analytical|analytisch
    bully|pestkop
    bunch|stelletje
    conscientious|plichtsgetrouw
    diagnose|een diagnose stellen
    go along with (to)|meegaan met, meelopen met
    inclined|geneigd
    influence (to)|beïnvloeden
    intensely|intens, diep
    intentional|opzettelijk
    interpret (to)|interpreteren
    loathe (to)|walgen van
    make up for (to)|compenseren, goedmaken
    mutual|wederzijds
    on track|op het juiste spoor
    overnight|van de ene op de andere dag
    rely on (to)|vertrouwen op
    perspective|perspectief, gezichtspunt, standpunt
    prejudice|vooroordeel
    relate to (to)|begrijpen, meevoelen
    reliable|betrouwbaar
    superficial|oppervlakkig
    thoughtless|onnadenkend, achteloos
    unaware|zich niet bewust
    unpredictable|onvoorspelbaar` },
  { id: "u3l2", titel: "Unit 3 Relationships · Lesson 2", woorden: `
    arrangement|afspraak, regeling
    bride|bruid
    ceremony|ceremonie, huwelijksvoltrekking
    disturb (to)|(ver)storen
    forever|voorgoed
    get married (to)|trouwen
    get on my nerves (to)|iemand op de zenuwen werken
    groan (to)|kreunen
    groom|bruidegom
    keep ... company (to)|iemand gezelschap houden
    mingle (to)|met anderen praten (op een feest)
    posh|chic
    pressure|druk
    relative|familielid
    relief|opluchting
    request (to)|verzoeken
    ride (to)|een ritje maken met / in
    severely|ernstig, zwaar
    smart|netjes, chic
    speech|toespraak
    be supposed to (to)|eigenlijk de bedoeling zijn
    upset (to)|boos of verdrietig maken
    wedding|bruiloft, huwelijk` },
  { id: "u3l3", titel: "Unit 3 Relationships · Lesson 3", woorden: `
    activate (to)|activeren, in werking stellen
    alike|evenzeer, zowel ... als
    desire (to)|verlangen
    eventually|uiteindelijk
    excluded|buitengesloten
    fake|nep
    heartbreak|hartzeer
    increase (to)|toenemen
    injury|verwonding, blessure
    instance|voorbeeld, geval
    out of the blue|uit het niets
    overall|algeheel, totaal
    remain (to)|(over)blijven
    randomly|willekeurig
    related to|verband houden met
    rise|opkomst
    scientifically|wetenschappelijk
    species|(dier)soort
    spill (to)|morsen
    stimulate (to)|stimuleren, prikkelen
    suspect (to)|vermoeden
    telltale|veelbetekenend, die je verraadt
    trigger (to)|teweegbrengen, veroorzaken
    typically|gewoonlijk, in de regel
    unsuspecting|nietsvermoedend` },
  { id: "u3l4", titel: "Unit 3 Relationships · Lesson 4", woorden: `
    abandon (to)|in de steek laten
    apologise (to)|zich verontschuldigen
    your fault (to be)|iemands schuld zijn
    convince (to)|overtuigen
    deny (to)|ontkennen
    disloyal|trouweloos
    fairly|vrij, redelijk
    feel ashamed (to)|zich schamen
    feelings|gevoelens
    ignorance|onwetendheid, domheid
    immediate|onmiddellijk
    insensitive|gevoelloos, hardvochtig
    insult (to)|beledigen
    obey (to)|gehoorzamen
    outburst|uitbarsting
    passionately|hartstochtelijk
    pointless|zinloos
    possessive|bezitterig
    preoccupied|in beslag genomen, afwezig
    priority|prioriteit
    respect (to)|respecteren
    row|ruzie
    self-centred|egoïstisch
    talk into (to)|overhalen om` },
  { id: "u3l6", titel: "Unit 3 Relationships · Lesson 6", woorden: `
    chest|borstkas
    despair|wanhoop
    domestic|huis-, huiselijk
    gratification|voldoening
    harmless|ongevaarlijk
    nostril|neusgat
    raft|vlot
    reward|beloning
    tame (to)|temmen
    whip|zweep
    witless|achterlijk` },
  { id: "u3l7", titel: "Unit 3 Relationships · Lesson 7", woorden: `
    brawl (to)|knokken
    compromise (to)|een compromis bereiken, water bij de wijn doen
    cradle|wieg
    emperor|keizer
    equation|(wiskundige) vergelijking
    expectation|verwachting
    fate|het lot
    policy|beleid
    singleton|alleengaande
    spouse|echtgenoot, echtgenote` },
  { id: "u4l1", titel: "Unit 4 Advertising · Lesson 1", woorden: `
    advertise (to)|adverteren
    alarming|alarmerend
    associate (to)|ermee in verband gebracht
    billion|miljard
    calculation|berekening
    consumer|consument
    diminish (to)|verminderen
    episode|aflevering, episode
    excess|overtollig
    gap|gat
    giant|reusachtig
    limit (to)|beperken
    marketer|marketeer
    obesity|obesitas, ziekelijk overgewicht
    pavement|trottoir, stoep
    plastered with (to be)|bepleisterd met, volgehangen met
    privilege|privilege, voorrecht
    prominent|prominent, vooraanstaand
    rate|mate, -cijfer
    revenue|inkomsten
    spending|uitgaven, het uitgeven
    subscriber|abonnee
    substantial|aanzienlijk
    target (to)|zich richten op
    urge (to)|aandringen, aansporen` },
  { id: "u4l2", titel: "Unit 4 Advertising · Lesson 2", woorden: `
    blend|mengeling
    catch someone's eye (to)|de aandacht trekken van
    compelling|meeslepend
    concern|zorg, bezorgdheid
    corpse|lijk
    disappointing|teleurstellend
    exquisite|voortreffelijk
    filthy|smerig
    gain (to)|winnen, bereiken
    get away with (to)|wegkomen met
    gripping|pakkend
    imply (to)|insinueren, beweren
    intriguing|intrigerend, boeiend
    memorable|gedenkwaardig
    misleading|misleidend
    mutter (to)|mompelen
    shortage|tekort
    spoil (to)|bederven
    surroundings|omgeving
    thrilling|spannend
    trust (to)|vertrouwen
    unfold (to)|zich ontvouwen
    victim|slachtoffer
    yawn (to)|gapen` },
  { id: "u4l3", titel: "Unit 4 Advertising · Lesson 3", woorden: `
    appetising|aanlokkelijk, smakelijk
    authority|autoriteit, gezag
    blowtorch|brander
    bun|broodje
    calling|roeping
    celebrate (to)|vieren
    commercial|reclame
    consensus|overeenstemming, consensus
    crooked|krom, scheef
    from scratch|vanaf het begin, opnieuw
    illustrated|geïllustreerd
    imaginable|denkbaar
    occasion|gelegenheid
    pale|bleek
    pickle|augurk
    principle|principe
    reciprocation|wederkerigheid
    retouch (to)|bijwerken, retoucheren
    sample|voorbeeld, monster
    scarce|schaars
    surgeon|chirurg
    syringe|injectiespuit
    VAT|btw
    wedge (to)|vastklemmen` },
  { id: "u4l4", titel: "Unit 4 Advertising · Lesson 4", woorden: `
    aggravating|ergerlijk
    attack|aanval
    attitude|houding
    be absorbed in (to)|opgaan in
    be in two minds about it (to)|twijfelen over, op twee gedachten hinken over
    beforehand|vooraf, voor die tijd
    brake|rem
    complimentary|gratis, extra
    disclose (to)|onthullen
    effectiveness|effectiviteit
    exchange (to)|uitwisselen
    indication|indicatie, schatting
    innovative|vernieuwend, innovatief
    overtake (to)|inhalen
    potential|potentieel, mogelijk
    preconception|vooroordeel
    pushchair|wandelwagen
    spare (to)|overhebben
    specific|specifiek
    steer (to)|(be)sturen
    tickle (to)|kietelen
    vital|van levensbelang
    volunteer (to)|als vrijwilliger werken, zich vrijwillig melden
    voucher|voucher, tegoedbon` },
  { id: "u4l6", titel: "Unit 4 Advertising · Lesson 6", woorden: `
    adorable|schattig
    adjustment|aanpassing
    appeal|verzoek, oproep
    bald|kaal
    detour|omleiding, omweg
    embody (to)|belichamen
    equal|evenaren
    eternal|eeuwig(durend)
    household|huishouden
    oppose (to)|zich verzetten tegen
    presumably|vermoedelijk
    print|uitgedraaid, afgedrukt
    span (to)|omspannen` },
  { id: "u4l7", titel: "Unit 4 Advertising · Lesson 7", woorden: `
    advocate|voorvechter
    capability|vermogen, bekwaamheid
    determine (to)|vaststellen
    distinction|onderscheid
    implication|(onuitgesproken) suggestie
    intrusion|inbreuk
    outrage|verontwaardiging
    pattern|patroon
    pregnant|zwanger, in verwachting
    sneaky|stiekem, achterbaks
    vulnerable|kwetsbaar` }
];

// Een woord: wat er op de lijst staat (getoond), of het een werkwoord is, en welke antwoorden goed zijn.
function woord(regel) {
  const [en, nl] = regel.trim().split("|");
  const ww = / \(to( be)?\)$/.test(en), metBe = / \(to be\)$/.test(en);
  const kaal = en.replace(/ \(to( be)?\)$/, "");
  // Goed bij typen: "rely on" en "to rely on"; bij "(to be)": ook met "be" of "to be" ervoor.
  const goed = metBe ? [kaal, `be ${kaal}`, `to be ${kaal}`] : ww ? [kaal, `to ${kaal}`] : [kaal];
  const toon = metBe ? `(to be) ${kaal}` : ww ? `(to) ${kaal}` : kaal;
  return { en: toon, nl, ww, goed, typbaar: !kaal.includes("...") };
}
const lessen = LESSEN.map(l => ({ ...l, woorden: l.woorden.trim().split("\n").map(woord) }));


// Foute antwoorden komen uit dezelfde les, bij voorkeur van dezelfde soort (werkwoord of niet).
// Een woord dat een vertaling deelt ("chic": posh en smart) is geen fout antwoord.
const delen = nl => nl.split(/,\s*/);
const telling = {};
lessen.forEach(l => l.woorden.forEach(w => delen(w.nl).forEach(d => telling[d] = (telling[d] || 0) + 1)));
// Nederlands → Engels typen kan alleen als geen ander woord dezelfde vertaling heeft ("vooroordeel": prejudice én preconception).
const uniek = w => delen(w.nl).every(d => telling[d] === 1);
const lijkt = (a, b) => delen(a.nl).some(d => delen(b.nl).includes(d));
function anderen(w, les) {
  const kan = les.woorden.filter(x => x !== w && !lijkt(x, w));
  const zelfde = kan.filter(x => x.ww === w.ww);
  return zelfde.length >= 3 ? zelfde : kan;
}

function onderwerp(w, les) {
  const uitleg = `${w.en} = ${w.nl}.`;
  const ander = anderen(w, les);
  const varianten = [
    { type: "mc", v: `Wat betekent "${w.en}"?`, juist: w.nl, fout: ander.map(x => x.nl), uitleg },
    { type: "mc", v: `Hoe zeg je "${w.nl}" in het Engels?`, juist: w.en, fout: ander.map(x => x.en), uitleg }
  ];
  if (w.typbaar && uniek(w))
    varianten.push({ type: "vervoeg", v: `Vertaal naar het Engels: "${w.nl}"`, uitleg,
      vakjes: [{ voor: "Engels:", juist: w.goed }] });
  return { varianten };
}

Toets.start({
  titel: "Engels – Unit 3 Relationships en Unit 4 Advertising: vocabulary",
  ondertitel: "New Interface 3V · Checkbook vocabulary, Lessons 1–4, 6 en 7",
  kleur: "#1f5f8b",
  begrippen: lessen.flatMap(l => l.woorden.map(w => ({ term: w.en, uitleg: w.nl, sectie: l.id }))),
  secties: lessen.map(l => ({ id: l.id, titel: l.titel, onderwerpen: l.woorden.map(w => onderwerp(w, l)) }))
});
