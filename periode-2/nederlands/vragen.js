"use strict";
/*
 * Nederlands 2V, periode 2: grammatica uit KERN Nederlands (diagnostische toets A2–A5 en B2–B5).
 * Stof: woordsoorten (taalkundig ontleden) en zinsdelen (redekundig ontleden).
 * De zinnen komen uit de oefenbladen A5 en B5, de diagnostische toets "Groep Oranje" en een paar eigen zinnen.
 */

// Een meerkeuzevraag zonder dubbele opties en zonder het juiste antwoord tussen de foute.
const mc = (v, juist, fout, uitleg, bron, extra) =>
  ({ type: "mc", v, juist, fout: [...new Set(fout)].filter(f => f !== juist), uitleg, bron, ...extra });

/* ---------- zinsdelen ---------- */
const ROL = {
  ow: "onderwerp", pv: "persoonsvorm", wg: "rest van het werkwoordelijk gezegde", ng: "naamwoordelijk deel van het gezegde",
  lv: "lijdend voorwerp", mv: "meewerkend voorwerp", vv: "voorzetselvoorwerp", bwb: "bijwoordelijke bepaling", bvg: "bepaling van gesteldheid"
};
const HOE = {
  ow: "Vraag: wie of wat + gezegde?",
  lv: "Vraag: wie of wat + gezegde + onderwerp?",
  mv: "Je kunt er aan of voor voor zetten, of het staat er al: aan wie of voor wie?",
  vv: "Het voorzetsel hoort vast bij het werkwoord. Je kunt het niet zomaar door een ander voorzetsel vervangen.",
  bwb: "Het zegt iets over tijd, plaats, reden, manier of mate. Je kunt het weglaten en het voorzetsel is niet vast.",
  bvg: "Het zegt hoe het onderwerp (of lijdend voorwerp) is tijdens de handeling, niet hoe de handeling gaat.",
  ng: "Het hoort bij een koppelwerkwoord (zijn, worden, blijven, lijken, blijken, schijnen, heten): een zijn-relatie."
};

/*
 * Elke zin is in zinsdelen verdeeld met " / ". Achter elk zinsdeel staat de rol (zie ROL).
 * x = niet gevraagd in het oefenblad (bijvoorbeeld een deel van een vaste uitdrukking); daar komen geen vragen over.
 */
const ZINNEN = [
  // Diagnostische toets, opdracht A
  { bron: "diag", z: "De leerlingen:ow / zoeken:pv / naar de verloren versieringen:vv / in de aula:bwb" },
  { bron: "diag", z: "De docenten:ow / wachten:pv / op de laatste aanmeldingen:vv / voor het schoolfeest:bwb" },
  { bron: "diag", z: "De mentor:ow / geeft:pv / de klas:mv / duidelijke aanwijzingen over het feestprogramma:lv" },
  { bron: "diag", z: "De organisatoren:ow / rekenen:pv / op de hulp van alle leerlingen:vv / bij het ophangen van de slingers:bwb" },
  { bron: "diag", z: "Twee leerlingen:ow / zijn:pv / tijdens het schoolfeest:bwb / de grote ruziemakers:ng" },
  // Oefenblad B5, opdracht 1: voorzetselvoorwerp
  { bron: "b5", z: "Voetballer Jos Hooiveld:ow / gelooft:pv / in de kansen van FC Twente in de Eredivisie:vv" },
  { bron: "b5", z: "De meeste werkgevers:ow / zijn:pv / overtuigd:wg / van een streng ziekteverzuimbeleid:vv" },
  { bron: "b5", z: "Twee Russen op een sneeuwscooter:ow / zijn:pv / ontsnapt:wg / aan de klauwen van een enorme beer:vv" },
  { bron: "b5", z: "De dieven:ow / hadden:pv / het:x / vooral:bwb / gemunt:wg / op airbags en navigatiesystemen:vv" },
  { bron: "b5", z: "Agenten van Team Gouda:ow / hebben:pv / dinsdag:bwb / bij een controle op verkeersgedrag:bwb / opnieuw:bwb / veel automobilisten:lv / betrapt:wg / op het rijden met een mobiele telefoon in de handen:vv" },
  { bron: "b5", z: "Een aantal theatermakers:ow / wil:pv / Mozarts Die Zauberflöte:lv / zuiveren:wg / van seksisme en racisme:vv" },
  // Oefenblad B5, opdracht 2: bijwoordelijke bepaling
  { bron: "b5", z: "Radio-dj Edwin Evers:ow / krijgt:pv / donderdag:bwb / een koninklijke onderscheiding:lv / in zijn eigen gemeente Hardenberg:bwb" },
  { bron: "b5", z: "De ANWB:ow / verwacht:pv / vanwege Koningsdag:bwb / een zeer drukke avondspits:lv" },
  { bron: "b5", z: "Oud-hoofdcoach van Ajax Louis van Gaal:ow / gaat:pv / misschien:bwb / toch:bwb / niet:bwb / met pensioen:wg" },
  { bron: "b5", z: "De Duitse muziekprijs Echo:ow / is:pv / afgeschaft:wg / na een schandaal rond twee Duitse rappers:bwb" },
  { bron: "b5", z: "Archeologen:ow / ontdekken:pv / na 3000 jaar:bwb / een gedecoreerd paardengraf:lv / in Sudan:bwb" },
  { bron: "b5", z: "Zelfs:bwb / kozijnen:ow / kunnen:pv / tijdens een fikse brand:bwb / smelten:wg" },
  // Oefenblad B5, opdracht 3: bepaling van gesteldheid
  { bron: "b5", z: "Afgemat:bvg / gooide:pv / bokslegende Bep van Klaveren:ow / de handdoek:x / in de ring:x" },
  { bron: "b5", z: "Al tollend en draaiend:bvg / stortte:pv / het propellervliegtuig:ow / afgelopen dinsdag:bwb / neer:wg" },
  { bron: "b5", z: "De werknemer van een kantonrechtenfirma:ow / loopt:pv / dagelijks:bwb / uitgeblust:bvg / de vergadering uit:bwb" },
  { bron: "b5", z: "Het gros van de deelnemers:ow / draait:pv / lachend:bvg / zijn hand:x / om:wg / voor de aangereikte opdrachten:x" },
  { bron: "b5", z: "Aan het eind van de actieweek:bwb / scheert:pv / de conrector:ow / zijn hoofd:lv / kaal:bvg" },
  // Oefenblad B5, opdracht 4: alle zinsdelen
  { bron: "b5", z: "Toeristen in een rubberen boot:ow / stuiten:pv / angstig:bvg / op een groep jagende haaien:vv / in Mexico:bwb" },
  { bron: "b5", z: "Sinds 2016:bwb / worden:pv / vrouwen:ow / minder vaak:bwb / geconfronteerd:wg / met straatintimidatie:vv" },
  { bron: "b5", z: "Kanye West:ow / breekt:pv / om onbekende redenen:bwb / met zijn manager:vv / na jarenlange samenwerking:bwb" },
  { bron: "b5", z: "Drie Leidse orchidee-ontdekkers:ow / ontvingen:pv / al juichend:bvg / een eigen Indonesische postzegel:lv" },
  { bron: "b5", z: "Het filmpje 'Netherlands Second' uit het programma Zondag met Lubach:ow / behoort:pv / niet:bwb / tot de winnaars van de Webby Awards:vv" },
  { bron: "b5", z: "Aan het einde van de lessenreeks:bwb / hebben:pv / de kinderen van groep 8:ow / als helden:bvg / kennisgemaakt:wg / met het thema participatie:vv" },
  // Eigen zinnen: meewerkend voorwerp en naamwoordelijk gezegde
  { bron: "zd", z: "De conciërge:ow / geeft:pv / de leerlingen:mv / een nieuwe sleutel:lv" },
  { bron: "zd", z: "Mijn oma:ow / stuurt:pv / mij:mv / elk jaar:bwb / een verjaardagskaart:lv" },
  { bron: "zd", z: "De directeur:ow / heeft:pv / de ouders:mv / gisteren:bwb / een brief:lv / gestuurd:wg" },
  { bron: "zd", z: "Ik:ow / geef:pv / het boek:lv / aan mijn zus:mv" },
  { bron: "zd", z: "Joris:ow / heeft:pv / voor zijn vriend:mv / een cadeau:lv / gekocht:wg" },
  { bron: "zd", z: "Het schoolfeest:ow / was:pv / erg gezellig:ng" },
  { bron: "zd", z: "De aula:ow / blijft:pv / tot middernacht:bwb / open:ng" },
  { bron: "zd", z: "Sanne:ow / wordt:pv / later:bwb / dierenarts:ng" },
  { bron: "zd", z: "Die taart:ow / lijkt:pv / heerlijk:ng" },
  { bron: "zd", z: "De klas:ow / is:pv / na de vakantie:bwb / naar Parijs:bwb / gegaan:wg" },
  { bron: "zd", z: "De dj:ow / draaide:pv / de hele avond:bwb / vrolijke muziek:lv" }
].map(({ bron, z }) => {
  const delen = z.split(" / ").map(d => { const i = d.lastIndexOf(":"); return { t: d.slice(0, i), r: d.slice(i + 1) }; });
  const tekst = delen.map(d => d.t).join(" ") + ".";
  const ww = delen.filter(d => ["pv", "wg", "ng"].includes(d.r));
  const naamw = delen.some(d => d.r === "ng");
  return { bron, delen, tekst, gezegde: ww.map(d => d.t).join(" "), naamw, pv: delen.find(d => d.r === "pv").t, heel: !delen.some(d => d.r === "x") };
});
ZINNEN.forEach(z => { if (!z.delen.every(d => d.r === "x" || ROL[d.r])) throw new Error("onbekende rol in: " + z.tekst); });

const isWW = d => ["pv", "wg", "ng"].includes(d.r);

function kernOnderwerp(z) {
  const ow = z.delen.find(d => d.r === "ow");
  // Het naamwoordelijk deel mag een foute keuze zijn: bij korte zinnen is er anders te weinig.
  const anderen = z.delen.filter(d => !["pv", "wg"].includes(d.r) && d !== ow).map(d => d.t);
  const soort = z.naamw ? "naamwoordelijk" : "werkwoordelijk";
  const kww = z.naamw ? ` ${z.pv} is hier een koppelwerkwoord: het gezegde is ${z.pv} + "${z.delen.find(d => d.r === "ng").t}".` : "";
  const uitleg = `Persoonsvorm: ${z.pv}. Onderwerp: ${ow.t}. Gezegde: ${z.gezegde} (${soort} gezegde).${kww}`;
  const varianten = [
    { type: "vervoeg", v: `Wat is de persoonsvorm in deze zin? ${z.tekst}`, uitleg, bron: "pv",
      hint: "Maak de zin vragend (ja/nee) of verander de tijd: het woord dat verandert, is de persoonsvorm.",
      vakjes: [{ voor: "persoonsvorm:", juist: z.pv }] },
    mc(`Wat is het onderwerp in deze zin? ${z.tekst}`, ow.t, anderen, `${uitleg} ${HOE.ow}`, "pv"),
    mc(`Wat is het gezegde in deze zin? ${z.tekst}`, z.gezegde,
      [z.pv, ...z.delen.filter(d => !isWW(d) && d.r !== "ow").flatMap(d => [`${z.gezegde} ${d.t}`, `${z.pv} ${d.t}`])],
      uitleg, "gez"),
    mc(`Wat voor gezegde heeft deze zin? ${z.tekst}`, `${soort} gezegde`, [`${z.naamw ? "werkwoordelijk" : "naamwoordelijk"} gezegde`],
      z.naamw ? `${uitleg} Er is een zijn-relatie: ${ow.t.toLowerCase()} = ${z.delen.find(d => d.r === "ng").t}.`
              : `${uitleg} Er is geen koppelwerkwoord, dus een doen-relatie: werkwoordelijk gezegde.`, "gez", { aantal: 2 })
  ];
  return { varianten };
}

// Vragen over de zinsdelen met een rol uit "rollen" (bijvoorbeeld lv, mv, vv).
function deelOnderwerp(z, rollen, opties) {
  const varianten = [];
  const echte = z.delen.filter(d => d.r !== "x" && !isWW(d));
  z.delen.filter(d => rollen.includes(d.r)).forEach(d => {
    const uitleg = `"${d.t}" is ${d.r === "ow" ? "het" : "een"} ${ROL[d.r]}. ${HOE[d.r]}`;
    varianten.push(mc(`Welk zinsdeel is "${d.t}" in deze zin? ${z.tekst}`, ROL[d.r], opties.map(r => ROL[r]), uitleg, d.r));
  });
  rollen.forEach(r => {
    const met = z.delen.filter(d => d.r === r);
    if (!met.length) return;
    const lw = ["lv", "mv", "vv"].includes(r) ? "het" : "de";
    const v = met.length === 1 ? `Wat is ${lw} ${ROL[r]} in deze zin? ${z.tekst}` : `Welk zinsdeel is een ${ROL[r]} in deze zin? ${z.tekst}`;
    const fout = echte.filter(d => d.r !== r).map(d => d.t);
    if (fout.length) met.forEach(d => varianten.push(mc(v, d.t, fout,
      `${met.map(m => `"${m.t}"`).join(" en ")} ${met.length === 1 ? "is" : "zijn"} ${ROL[r]}. ${HOE[r]}`, r)));
  });
  return { varianten };
}

function heelOnderwerp(z) {
  return { type: "koppel", v: `Benoem de zinsdelen: ${z.tekst}`, bron: z.bron,
    paren: z.delen.map(d => [d.t, ROL[d.r]]),
    uitleg: z.delen.map(d => `${d.t} = ${ROL[d.r]}`).join("; ") + `. Het gezegde is: ${z.gezegde}.` };
}

/* ---------- woordsoorten ---------- */
const WS = {
  zn: "zelfstandig naamwoord", blw: "bepaald lidwoord", olw: "onbepaald lidwoord", bn: "bijvoeglijk naamwoord",
  zww: "zelfstandig werkwoord", hww: "hulpwerkwoord", kww: "koppelwerkwoord", vnw: "voornaamwoord",
  vz: "voorzetsel", bw: "bijwoord", telw: "telwoord", vw: "voegwoord"
};
// Per woordsoort de foute keuzes die het meest voor de hand liggen.
const WS_FOUT = {
  zn: ["bn", "vnw", "bw", "zww"], blw: ["olw", "vnw", "telw"], olw: ["blw", "telw", "vnw"], bn: ["bw", "zn", "vnw", "telw"],
  zww: ["hww", "kww", "zn"], hww: ["zww", "kww", "vnw"], kww: ["zww", "hww", "bn"], vnw: ["zn", "blw", "bw", "telw"],
  vz: ["bw", "vw", "vnw", "bn"], bw: ["bn", "vz", "vw", "vnw"], telw: ["bn", "vnw", "blw", "bw"], vw: ["vz", "bw", "vnw"]
};
// [zin, woord, woordsoort, uitleg]
const WOORDEN = [
  ["De leerlingen zoeken naar de verloren versieringen in de aula.", "verloren", "bn", "Verloren zegt iets over de versieringen (welke versieringen?), dus een bijvoeglijk naamwoord.", "diag"],
  ["De leerlingen zoeken naar de verloren versieringen in de aula.", "De", "blw", "De en het zijn bepaalde lidwoorden; een is het onbepaalde lidwoord.", "diag"],
  ["De mentor geeft de klas duidelijke aanwijzingen over het feestprogramma.", "geeft", "zww", "Geeft is het enige werkwoord in de zin en heeft een eigen betekenis, dus een zelfstandig werkwoord.", "diag"],
  ["De organisatoren rekenen op de hulp van alle leerlingen bij het ophangen van de slingers.", "bij", "vz", "Bij staat voor een woordgroep (bij het ophangen) en geeft een verhouding aan, dus een voorzetsel.", "diag"],
  ["Twee leerlingen zijn tijdens het schoolfeest de grote ruziemakers.", "Twee", "telw", "Twee is een precies aantal: een bepaald hoofdtelwoord.", "diag"],
  ["Twee leerlingen zijn tijdens het schoolfeest de grote ruziemakers.", "zijn", "kww", "Zijn verbindt het onderwerp met de grote ruziemakers (zijn-relatie), dus een koppelwerkwoord.", "diag"],
  ["Twee leerlingen zijn tijdens het schoolfeest de grote ruziemakers.", "tijdens", "vz", "Tijdens staat voor een woordgroep (tijdens het schoolfeest), dus een voorzetsel.", "diag"],
  ["De mentor geeft de klas duidelijke aanwijzingen over het feestprogramma.", "duidelijke", "bn", "Duidelijke zegt iets over de aanwijzingen, dus een bijvoeglijk naamwoord.", "diag"],
  ["De mentor geeft de klas duidelijke aanwijzingen over het feestprogramma.", "aanwijzingen", "zn", "Je kunt er de of het voor zetten en het heeft een meervoud, dus een zelfstandig naamwoord.", "diag"],
  ["De klas is na de vakantie naar Parijs gegaan.", "is", "hww", "Is hoort bij gegaan (is gegaan, voltooide tijd), dus een hulpwerkwoord.", "ws"],
  ["De klas is na de vakantie naar Parijs gegaan.", "gegaan", "zww", "Gegaan is het werkwoord met de betekenis, dus een zelfstandig werkwoord.", "ws"],
  ["Sanne wordt later dierenarts.", "wordt", "kww", "Sanne = dierenarts (zijn-relatie), dus wordt is een koppelwerkwoord.", "ws"],
  ["De brief wordt morgen verstuurd.", "wordt", "hww", "Wordt hoort bij verstuurd (lijdende vorm), dus een hulpwerkwoord.", "ws"],
  ["Sanne wordt later dierenarts.", "later", "bw", "Later zegt iets over wanneer, niet over een zelfstandig naamwoord, dus een bijwoord.", "ws"],
  ["De directeur heeft de ouders gisteren een brief gestuurd.", "heeft", "hww", "Heeft hoort bij gestuurd (heeft gestuurd), dus een hulpwerkwoord.", "ws"],
  ["Wij hebben een hond.", "hebben", "zww", "Hebben is hier het enige werkwoord en betekent 'bezitten', dus een zelfstandig werkwoord.", "ws"],
  ["De directeur heeft de ouders gisteren een brief gestuurd.", "gisteren", "bw", "Gisteren zegt wanneer, dus een bijwoord.", "ws"],
  ["De directeur heeft de ouders gisteren een brief gestuurd.", "een", "olw", "Een (uitgesproken als 'un') is het onbepaalde lidwoord.", "ws"],
  ["Mijn oma stuurt mij elk jaar een verjaardagskaart.", "mij", "vnw", "Mij staat in plaats van een naam: een persoonlijk voornaamwoord.", "ws"],
  ["Mijn oma stuurt mij elk jaar een verjaardagskaart.", "Mijn", "vnw", "Mijn zegt van wie de oma is: een bezittelijk voornaamwoord.", "ws"],
  ["Het schoolfeest was erg gezellig.", "was", "kww", "Het schoolfeest = gezellig (zijn-relatie), dus was is een koppelwerkwoord.", "ws"],
  ["Het schoolfeest was erg gezellig.", "erg", "bw", "Erg zegt iets over gezellig (hoe gezellig?), niet over een zelfstandig naamwoord, dus een bijwoord.", "ws"],
  ["Het schoolfeest was erg gezellig.", "gezellig", "bn", "Gezellig zegt iets over het schoolfeest (het schoolfeest is gezellig), dus een bijvoeglijk naamwoord.", "ws"],
  ["De aula blijft tot middernacht open.", "blijft", "kww", "De aula = open (zijn-relatie), dus blijft is een koppelwerkwoord.", "ws"],
  ["De leerlingen zijn in de aula.", "zijn", "zww", "Zijn betekent hier 'zich bevinden' en er is geen zijn-relatie: een zelfstandig werkwoord.", "ws"],
  ["Hij komt morgen om drie uur.", "drie", "telw", "Drie is een precies aantal: een bepaald hoofdtelwoord.", "ws"],
  ["Ze werd tweede bij de wedstrijd.", "tweede", "telw", "Tweede geeft een plaats in een rij aan: een bepaald rangtelwoord.", "ws"],
  ["Ze werd tweede bij de wedstrijd.", "werd", "kww", "Ze = tweede (zijn-relatie), dus werd is een koppelwerkwoord.", "ws"],
  ["Ik blijf binnen, want het regent.", "want", "vw", "Want verbindt twee zinnen, dus een voegwoord (nevenschikkend).", "a5tv"],
  ["Ik blijf binnen, want het regent.", "het", "vnw", "Het staat hier niet voor een zelfstandig naamwoord (het regent): een voornaamwoord, geen lidwoord.", "ws"],
  ["Het boek ligt op tafel.", "Het", "blw", "Het staat voor het zelfstandig naamwoord boek: een bepaald lidwoord.", "ws"],
  ["Joris heeft voor zijn vriend een cadeau gekocht.", "zijn", "vnw", "Zijn zegt van wie de vriend is: een bezittelijk voornaamwoord.", "ws"]
];
function woordOnderwerp([zin, woord, soort, uitleg, bron]) {
  return mc(`Welke woordsoort is "${woord}" in deze zin? ${zin}`, WS[soort], WS_FOUT[soort].map(s => WS[s]), uitleg, bron);
}

/* ---------- A5: bijwoord en voorzetsel ---------- */
// [zin, bijwoorden, voorzetsels, voorzetseluitdrukking]
const BW_VZ = [
  ["Rutte kwam toen overal heel soepel mee weg.", ["toen", "heel", "soepel"], [], null],
  ["Real Madrid was op bezoek bij Bayern en won daar ruim.", ["ruim"], [], null],
  ["Als kinderen hun eigen doelen mogen stellen, verandert het onderwijs enorm en in goede zin.", ["enorm"], [], null],
  ["Gijs vindt dat kunstenaars vanaf nu onmiddellijk veel beter moeten worden betaald.", ["nu", "onmiddellijk", "veel", "beter"], [], null],
  ["Asha ten Broeke zegt dat mensen snel hun sociale media-accounts moeten verwijderen.", ["snel"], [], null],
  ["Hoe dat jou nou heeft kunnen ontgaan, is mij werkelijk een mysterie.", ["Hoe", "nou", "werkelijk"], [], null],
  ["Volkswagen heeft minder omzet gemaakt door het fraudeschandaal van vorig jaar.", [], ["door", "van"], null],
  ["Nabij de Sudanese hoofdstad is een bijzonder graf ontdekt: het graf van een paard.", [], ["Nabij"], null],
  ["Tijdens een onderzoek hebben onderzoekers een nieuw duikrecord van de keizerspinguïn gemeten.", [], ["Tijdens", "van"], null],
  ["Sinds begin december zijn vijf meldingen van overlast genoteerd, veroorzaakt door vuurwerk dat dicht bij het spoor werd afgestoken.", [], ["Sinds", "door", "bij"], null],
  ["Het gaat om vuurwerk dat wordt afgestoken in een tunneltje bij het station en vuurwerk dat tegen een trein wordt gegooid.", [], ["om", "in", "bij", "tegen"], null],
  ["In Haarlem gaat men overlast als gevolg van straatverkopers aanpakken.", [], [], "als gevolg van"],
  ["De brandweer heeft jonge eendjes uit bevuild water gered met behulp van schepnetten.", [], [], "met behulp van"],
  ["Een buschauffeur heeft onder invloed van alcohol een bushokje aan gruzelementen gereden.", [], [], "onder invloed van"],
  ["Tijdens de herderstocht wordt het kerstverhaal verteld door middel van live muziek en theater.", [], [], "door middel van"],
  ["Pizzaketen Domino's brengt pizza's zonder dierlijke producten op de markt ten behoeve van veganisten.", [], [], "ten behoeve van"],
  ["Schiphol loopt erg achter op het gebied van milieuvriendelijkheid.", [], [], "op het gebied van"],
  ["Binnenkort is de serie Nailed It! overal op Netflix te zien.", ["Binnenkort", "overal"], ["op"], null],
  ["Waar gaat het in deze kookserie om?", ["Waar"], ["in", "om"], null],
  ["Thuisbakkers moeten zeer gecompliceerde taarten namaken zonder hulp van professionals.", ["zeer"], ["zonder", "van"], null],
  ["Ten aanzien van andere kookprogramma's is de prijs niet erg hoog.", ["niet", "erg"], [], "Ten aanzien van"],
  ["De baksels zijn dikwijls dan ook behoorlijke fiasco's.", ["dikwijls", "dan", "ook"], [], null],
  ["De kandidaten doen hard hun best, maar het eindproduct is telkens een grote mislukking.", ["hard", "telkens"], [], null],
  ["Daarom is Nailed It! het grappigste programma over eten dat hier in Nederland te zien is.", ["Daarom", "hier"], ["over", "in"], null]
];
const BW_UITLEG = "Een bijwoord zegt iets over een werkwoord, een bijvoeglijk naamwoord, een ander bijwoord of de hele zin (wanneer, waar, hoe, hoe erg). Het staat nooit bij een zelfstandig naamwoord.";
const VZ_UITLEG = "Een voorzetsel staat vóór een woordgroep (meestal met een zelfstandig naamwoord) en geeft een verhouding aan, vaak van plaats of tijd.";
function bwvzOnderwerp([zin, bw, vz, vzu]) {
  const varianten = [];
  bw.forEach(w => varianten.push(mc(`Welke woordsoort is "${w}" in deze zin? ${zin}`, "bijwoord",
    ["voorzetsel", "bijvoeglijk naamwoord", "voegwoord", "voornaamwoord"], `"${w}" is een bijwoord. ${BW_UITLEG}`, "a5bv")));
  vz.forEach(w => varianten.push(mc(`Welke woordsoort is "${w}" in deze zin? ${zin}`, "voorzetsel",
    ["bijwoord", "voegwoord", "lidwoord", "voornaamwoord"], `"${w}" is een voorzetsel. ${VZ_UITLEG}`, "a5bv")));
  if (vzu) {
    const uitleg = `"${vzu}" is een voorzetseluitdrukking: een vaste combinatie (voorzetsel + zelfstandig naamwoord + voorzetsel) die samen als één voorzetsel werkt.`;
    varianten.push({ type: "vervoeg", v: `Welke voorzetseluitdrukking staat in deze zin? ${zin}`, uitleg, bron: "a5bv",
      hint: "Typ de drie (of vier) woorden van de uitdrukking.", vakjes: [{ voor: "", juist: vzu.toLowerCase() }] });
  }
  return { varianten };
}

/* ---------- A5: telwoorden ---------- */
const TW = { bh: "bepaald hoofdtelwoord", oh: "onbepaald hoofdtelwoord", br: "bepaald rangtelwoord", or: "onbepaald rangtelwoord" };
const TW_UITLEG = { bh: "een precies aantal", oh: "een aantal dat niet precies is", br: "een precieze plaats in een rij", or: "een plaats in een rij die niet precies is" };
const TELWOORDEN = [
  ["Terry heeft als dagtaak het aaien van verscheidene asielkatten.", "verscheidene", "oh"],
  ["Dat bericht werd vorige week tienduizend keer gedeeld op internet.", "tienduizend", "bh"],
  ["De Amerikaan is de eerste die deze taak op zich heeft genomen.", "eerste", "br"],
  ["Het asiel vraagt om donaties van 1, 2 of 5 euro.", "5", "bh"],
  ["Inmiddels hebben ze voldoende donaties om het asiel draaiende te houden.", "voldoende", "oh"],
  ["Terry benadrukt dat de vele andere vrijwilligers net zoveel eer toekomt als hem.", "vele", "oh"],
  ["Tweede Kerstdag kwam Louis weer als laatste.", "Tweede", "br"],
  ["Tweede Kerstdag kwam Louis weer als laatste.", "laatste", "or"],
  ["Hij beloofde meerdere keren op tijd te zijn.", "meerdere", "oh"],
  ["De Brit heeft een duik van 40 meter gemaakt.", "40", "bh"],
  ["Met deze duik heeft hij zijn eerdere eigen records verbroken.", "eerdere", "or"],
  ["De man bleef ruim drie kwartier onder water.", "drie", "bh"],
  ["De Brit hoopt in de komende jaren nog menig record te verbreken.", "menig", "oh"],
  ["Zijn beide kinderen zijn ontzettend trots op hun vader.", "beide", "bh"],
  ["De Amerikaan is een 75-jarige man.", "75", "bh"],
  ["Ze kwam als honderdste binnen.", "honderdste", "br"],
  ["Er stonden weinig mensen bij de bushalte.", "weinig", "oh"],
  ["Dat is al de zoveelste keer dat je te laat komt.", "zoveelste", "or"]
];
function telOnderwerp([zin, woord, soort]) {
  const extra = woord === "beide" ? " Beide = precies twee." : "";
  return mc(`Wat voor telwoord is "${woord}" in deze zin? ${zin}`, TW[soort], Object.values(TW),
    `"${woord}" geeft ${TW_UITLEG[soort]} aan: ${TW[soort]}.${extra} Hoofdtelwoord = hoeveel; rangtelwoord = de hoeveelste.`, "a5tv");
}

/* ---------- A5: voegwoorden ---------- */
// [zin, voegwoord (en andere goede schrijfwijzen), n = nevenschikkend / o = onderschikkend]
const VOEGWOORDEN = [
  ["In Düsseldorf zijn twee mannen veroordeeld, omdat ze mobiele toiletten hadden gestolen.", ["omdat"], "o"],
  ["Veel mensen willen geen lid worden van een sportvereniging of ze hebben er geen geld voor.", ["of"], "n"],
  ["Tania vindt het fijn dat ze de zaterdag met haar neefjes en nichtjes kan doorbrengen.", ["dat"], "o"],
  ["Er is vaak onduidelijkheid over de vraag of de eigenaar aansprakelijk moet worden gesteld.", ["of"], "o"],
  ["Indien de overvaller zich niet zelf meldt, zullen de beveiligingsbeelden openbaar worden gemaakt.", ["indien"], "o"],
  ["Er staat een monstertruck op de kerstmarkt in Rijssen, maar hij gaat niet rijden.", ["maar"], "n"],
  ["De man was op de terugweg van zijn rijexamen, toen de politie hem verplichtte te stoppen.", ["toen"], "o"],
  ["De overtreding was ernstig genoeg om het rijbewijs van de Duitser in te nemen.", ["om te", "om ... te", "om...te"], "o"],
  ["Bij de McDonald's kun je aan de balie bestellen, maar je kunt je bestelling ook intypen op een scherm.", ["maar"], "n"],
  ["Hoewel het bestellen aan de balie soms sneller gaat, maken veel mensen gebruik van deze schermen.", ["hoewel"], "o"],
  ["Britse onderzoekers tonen echter aan dat het met de hygiëne van de schermen slecht gesteld is.", ["dat"], "o"],
  ["Toen ze de schermen onderzochten, vonden ze op alle touchscreens gevaarlijke bacteriën.", ["toen"], "o"],
  ["De onderzoekers waren verrast, want sommige bacteriën komen normaal alleen voor in ontlasting.", ["want"], "n"],
  ["Wanneer iemand met een wondje in contact komt met zo'n bacterie, kan dat voor infecties zorgen.", ["wanneer"], "o"],
  ["Vooral zwangere vrouwen lopen gevaar, omdat sommige bacteriën tot miskramen kunnen leiden.", ["omdat"], "o"],
  ["Het is nog de vraag of het met de hygiëne van de schermen in Nederland ook zo ernstig is gesteld.", ["of"], "o"]
];
function voegOnderwerp([zin, vw, soort]) {
  const n = soort === "n";
  const uitleg = n
    ? `"${vw[0]}" is nevenschikkend: het verbindt twee hoofdzinnen. Na ${vw[0]} komt de persoonsvorm niet achteraan. Nevenschikkend zijn en, maar, of, want en dus.`
    : `"${vw[0]}" is onderschikkend: het begint een bijzin. In een bijzin staat de persoonsvorm (bijna) achteraan.`;
  return { varianten: [
    { type: "vervoeg", v: `Welk woord is het voegwoord in deze zin? ${zin}`, uitleg, bron: "a5tv",
      hint: "Een voegwoord verbindt twee zinnen of zinsdelen.", vakjes: [{ voor: "voegwoord:", juist: vw }] },
    mc(`Is het voegwoord "${vw[0]}" nevenschikkend of onderschikkend? ${zin}`, n ? "nevenschikkend" : "onderschikkend",
      [n ? "onderschikkend" : "nevenschikkend"], uitleg, "a5tv", { aantal: 2 })
  ] };
}

/* ---------- toets ---------- */
const zinnenMet = rollen => ZINNEN.filter(z => z.delen.some(d => rollen.includes(d.r)));

Toets.start({
  titel: "Nederlands – Grammatica: woordsoorten en zinsdelen",
  ondertitel: "KERN Nederlands · A5 bijwoord, voorzetsel, telwoord en voegwoord · B5 voorzetselvoorwerp, bijwoordelijke bepaling en bepaling van gesteldheid · redekundig en taalkundig ontleden",
  kleur: "#b5541c",
  bronnen: {
    diag: "Diagnostische toets Groep Oranje (A2–A5, B2–B5)",
    ws: "Grammatica module A: woordsoorten (A2–A5)",
    a5bv: "Oefenblad A5: bijwoord en voorzetsel",
    a5tv: "Oefenblad A5: telwoorden en voegwoorden",
    b5: "Oefenblad B5: voorzetselvoorwerp, bijwoordelijke bepaling en bepaling van gesteldheid",
    zd: "Grammatica module B: zinsdelen (B2–B5)",
    pv: "Grammatica module B: persoonsvorm en onderwerp",
    gez: "Grammatica module B: werkwoordelijk en naamwoordelijk gezegde",
    lv: "Grammatica module B: lijdend voorwerp",
    mv: "Grammatica module B: meewerkend voorwerp",
    vv: "Oefenblad B5: voorzetselvoorwerp",
    bwb: "Oefenblad B5: bijwoordelijke bepaling",
    bvg: "Oefenblad B5: bepaling van gesteldheid",
    ng: "Grammatica module B: werkwoordelijk en naamwoordelijk gezegde"
  },
  begrippen: [
    { term: "persoonsvorm (pv)", uitleg: "Het werkwoord dat verandert als je de tijd of het getal verandert. Maak een ja/nee-vraag: de pv komt vooraan.", sectie: "kern", bron: "pv" },
    { term: "onderwerp (ow)", uitleg: "Wie of wat + gezegde? Het onderwerp past bij de persoonsvorm (enkelvoud of meervoud).", sectie: "kern", bron: "pv" },
    { term: "werkwoordelijk gezegde (wg)", uitleg: "Alle werkwoorden in de zin (en vaste delen zoals 'met pensioen'). Doen-relatie: er is geen koppelwerkwoord.", sectie: "kern", bron: "gez" },
    { term: "naamwoordelijk gezegde (ng)", uitleg: "Koppelwerkwoord + naamwoordelijk deel. Zijn-relatie: Sanne wordt dierenarts → Sanne = dierenarts.", sectie: "kern", bron: "gez" },
    { term: "koppelwerkwoorden", uitleg: "zijn, worden, blijven, lijken, blijken, schijnen, heten (en dunken, voorkomen). Alleen een koppelwerkwoord als er een zijn-relatie is.", sectie: "kern", bron: "gez" },
    { term: "lijdend voorwerp (lv)", uitleg: "Wie of wat + gezegde + onderwerp? De mentor geeft aanwijzingen → wat geeft de mentor? aanwijzingen.", sectie: "vw", bron: "lv" },
    { term: "meewerkend voorwerp (mv)", uitleg: "Aan wie of voor wie? Je kunt er aan of voor voor zetten: De mentor geeft (aan) de klas aanwijzingen.", sectie: "vw", bron: "mv" },
    { term: "voorzetselvoorwerp (vv)", uitleg: "Zinsdeel met een voorzetsel dat vast bij het werkwoord hoort: wachten op, rekenen op, geloven in, zoeken naar.", sectie: "vw", bron: "vv" },
    { term: "bijwoordelijke bepaling (bwb)", uitleg: "Zegt iets over tijd, plaats, reden, manier of mate. Je kunt het weglaten; een voorzetsel erin is niet vast.", sectie: "bep", bron: "bwb" },
    { term: "bepaling van gesteldheid (bvg)", uitleg: "Zegt hoe het onderwerp (of lv) is tijdens de handeling: Afgemat gooide hij de handdoek in de ring.", sectie: "bep", bron: "bvg" },
    { term: "zelfstandig naamwoord", uitleg: "Woord voor een mens, dier, ding of begrip. Je kunt er de, het of een voor zetten.", sectie: "ws", bron: "ws" },
    { term: "lidwoord", uitleg: "Bepaald: de, het. Onbepaald: een.", sectie: "ws", bron: "ws" },
    { term: "bijvoeglijk naamwoord", uitleg: "Zegt iets over een zelfstandig naamwoord: de verloren versieringen, het feest is gezellig.", sectie: "ws", bron: "ws" },
    { term: "zelfstandig werkwoord", uitleg: "Het werkwoord met de betekenis. Ook als het alleen staat: wij hebben een hond.", sectie: "ws", bron: "ws" },
    { term: "hulpwerkwoord", uitleg: "Helpt een ander werkwoord: hebben, zijn, worden, zullen, kunnen, moeten, willen, mogen. De klas is gegaan.", sectie: "ws", bron: "ws" },
    { term: "voornaamwoord", uitleg: "Staat in plaats van of bij een zelfstandig naamwoord: ik, mij, hij, mijn, zijn, die, dat, wie.", sectie: "ws", bron: "ws" },
    { term: "bijwoord", uitleg: BW_UITLEG, sectie: "a5bv", bron: "a5bv" },
    { term: "voorzetsel", uitleg: VZ_UITLEG, sectie: "a5bv", bron: "a5bv" },
    { term: "achterzetsel", uitleg: "Een voorzetsel dat achter de woordgroep staat: de trap op, het bos in, de vergadering uit.", sectie: "a5bv", bron: "a5bv" },
    { term: "voorzetseluitdrukking", uitleg: "Vaste combinatie die als één voorzetsel werkt: als gevolg van, met behulp van, door middel van, ten behoeve van.", sectie: "a5bv", bron: "a5bv" },
    { term: "hoofdtelwoord", uitleg: "Zegt hoeveel. Bepaald: drie, 40, beide. Onbepaald: veel, weinig, enkele, verscheidene, menig.", sectie: "a5t", bron: "a5tv" },
    { term: "rangtelwoord", uitleg: "Zegt de hoeveelste. Bepaald: eerste, tweede. Onbepaald: laatste, zoveelste, eerdere.", sectie: "a5t", bron: "a5tv" },
    { term: "nevenschikkend voegwoord", uitleg: "Verbindt twee hoofdzinnen: en, maar, of, want, dus.", sectie: "a5v", bron: "a5tv" },
    { term: "onderschikkend voegwoord", uitleg: "Begint een bijzin; de pv staat dan achteraan: omdat, dat, of, toen, als, hoewel, indien, wanneer, om ... te.", sectie: "a5v", bron: "a5tv" }
  ],
  secties: [
    { id: "kern", titel: "Zinsdelen · Persoonsvorm, onderwerp en gezegde", onderwerpen: [
      { varianten: [
        mc("Hoe vind je de persoonsvorm?", "Verander de tijd of maak een ja/nee-vraag: het werkwoord dat verandert of vooraan komt",
          ["Zoek het laatste werkwoord in de zin", "Vraag: wie of wat + gezegde?", "Zoek het werkwoord met een voorzetsel"],
          "De persoonsvorm verandert als je de zin in een andere tijd zet, en komt vooraan in een ja/nee-vraag.", "pv"),
        mc("Hoe vind je het onderwerp?", "Vraag: wie of wat + gezegde?", ["Vraag: wie of wat + gezegde + onderwerp?", "Vraag: aan wie of voor wie?", "Het is altijd het eerste woord van de zin"],
          "Wie of wat + gezegde? geeft het onderwerp. Het onderwerp staat niet altijd vooraan.", "pv") ] },
      { varianten: [
        mc("Welke werkwoorden kunnen een koppelwerkwoord zijn?", "zijn, worden, blijven, lijken, blijken, schijnen, heten",
          ["hebben, zijn, worden, zullen", "kunnen, moeten, willen, mogen", "gaan, komen, staan, liggen"],
          "Koppelwerkwoorden: zijn, worden, blijven, lijken, blijken, schijnen, heten. Ze verbinden het onderwerp met een naamwoordelijk deel.", "gez"),
        mc("Wanneer heeft een zin een naamwoordelijk gezegde?", "Als er een koppelwerkwoord is met een zijn-relatie (ow = naamwoordelijk deel)",
          ["Als er een zelfstandig naamwoord in de zin staat", "Als er een hulpwerkwoord in de zin staat", "Als er geen persoonsvorm is"],
          "Naamwoordelijk gezegde = koppelwerkwoord + naamwoordelijk deel: Het feest was gezellig → het feest = gezellig.", "gez") ] },
      ...ZINNEN.map(kernOnderwerp)
    ] },
    { id: "vw", titel: "Zinsdelen · Lijdend, meewerkend en voorzetselvoorwerp", onderwerpen: [
      { varianten: [
        mc("Hoe vind je het lijdend voorwerp?", "Vraag: wie of wat + gezegde + onderwerp?", ["Vraag: wie of wat + gezegde?", "Vraag: aan wie of voor wie?", "Zoek het zinsdeel met een vast voorzetsel"],
          HOE.lv, "lv"),
        mc("Hoe herken je een meewerkend voorwerp?", "Je kunt er aan of voor voor zetten (of het staat er al)", ["Het voorzetsel hoort vast bij het werkwoord", "Het zegt iets over tijd of plaats", "Het staat altijd vooraan"],
          HOE.mv, "mv"),
        mc("Wat is het verschil tussen een voorzetselvoorwerp en een bijwoordelijke bepaling met een voorzetsel?",
          "Bij een voorzetselvoorwerp hoort het voorzetsel vast bij het werkwoord (wachten op)",
          ["Een voorzetselvoorwerp staat altijd achteraan", "Een bijwoordelijke bepaling heeft nooit een voorzetsel", "Er is geen verschil"],
          "Wachten op, rekenen op, geloven in: het voorzetsel hoort vast bij het werkwoord, dus voorzetselvoorwerp. In de aula: het voorzetsel kan ook 'naast' of 'bij' zijn, dus bijwoordelijke bepaling.", "vv") ] },
      ...zinnenMet(["lv", "mv", "vv"]).map(z => deelOnderwerp(z, ["lv", "mv", "vv"], ["lv", "mv", "vv", "bwb", "ow"]))
    ] },
    { id: "bep", titel: "Zinsdelen · Bijwoordelijke bepaling en bepaling van gesteldheid", onderwerpen: [
      { varianten: [
        mc("Wat zegt een bepaling van gesteldheid?", "Hoe het onderwerp (of lijdend voorwerp) is tijdens de handeling", ["Wanneer of waar de handeling gebeurt", "Aan wie iets gegeven wordt", "Wat er gedaan wordt"],
          HOE.bvg, "bvg"),
        mc("Wat zegt een bijwoordelijke bepaling?", "Iets over tijd, plaats, reden, manier of mate", ["Hoe het onderwerp zich voelt", "Wie de handeling doet", "Aan wie iets gegeven wordt"],
          HOE.bwb, "bwb") ] },
      ...zinnenMet(["bwb", "bvg"]).map(z => deelOnderwerp(z, ["bwb", "bvg"], ["bwb", "bvg", "vv", "lv", "mv"]))
    ] },
    { id: "heel", titel: "Zinsdelen · Hele zin ontleden", onderwerpen: ZINNEN.filter(z => z.heel).map(heelOnderwerp) },
    { id: "ws", titel: "Woordsoorten benoemen", onderwerpen: [
      { varianten: [
        mc("Wanneer is zijn een koppelwerkwoord?", "Als er een zijn-relatie is: Het feest is gezellig", ["Als er nog een werkwoord in de zin staat: De klas is gegaan", "Altijd", "Nooit"],
          "In 'De klas is gegaan' is is een hulpwerkwoord. In 'Het feest is gezellig' is is een koppelwerkwoord (feest = gezellig).", "ws"),
        mc("Wat is het verschil tussen het als lidwoord en het als voornaamwoord?", "Een lidwoord staat voor een zelfstandig naamwoord (het boek); anders is het een voornaamwoord (het regent)",
          ["Het is altijd een lidwoord", "Het is altijd een voornaamwoord", "Aan het begin van de zin is het een voornaamwoord"],
          "Het boek: lidwoord. Het regent, ik zie het: voornaamwoord.", "ws") ] },
      ...WOORDEN.map(woordOnderwerp)
    ] },
    { id: "a5bv", titel: "A5 · Bijwoord en voorzetsel", onderwerpen: [
      { varianten: [
        mc("Wat is een achterzetsel?", "Een voorzetsel dat achter de woordgroep staat: de trap op", ["Een bijwoord aan het eind van de zin", "Een voorzetsel aan het begin van de zin", "Het laatste woord van een voorzetseluitdrukking"],
          "Een achterzetsel is een voorzetsel achter de woordgroep: de trap op, het bos in, de vergadering uit.", "a5bv"),
        mc("Welke van deze is een voorzetseluitdrukking?", "met behulp van", ["met de fiets", "op de markt", "van straatverkopers"],
          "Een voorzetseluitdrukking is een vaste combinatie die als één voorzetsel werkt: met behulp van, als gevolg van, door middel van.", "a5bv"),
        mc("Waar zegt een bijwoord nooit iets over?", "Een zelfstandig naamwoord", ["Een werkwoord", "Een bijvoeglijk naamwoord", "De hele zin"],
          BW_UITLEG + " Zegt het woord iets over een zelfstandig naamwoord, dan is het een bijvoeglijk naamwoord.", "a5bv") ] },
      ...BW_VZ.map(bwvzOnderwerp)
    ] },
    { id: "a5t", titel: "A5 · Telwoorden", onderwerpen: [
      mc("Wat is het verschil tussen een hoofdtelwoord en een rangtelwoord?", "Een hoofdtelwoord zegt hoeveel, een rangtelwoord de hoeveelste",
        ["Een hoofdtelwoord is een getal, een rangtelwoord een woord", "Een rangtelwoord is altijd onbepaald", "Er is geen verschil"],
        "Hoofdtelwoord: hoeveel (drie, veel). Rangtelwoord: de hoeveelste (derde, laatste).", "a5tv"),
      ...TELWOORDEN.map(telOnderwerp)
    ] },
    { id: "a5v", titel: "A5 · Voegwoorden", onderwerpen: [
      mc("Welke voegwoorden zijn nevenschikkend?", "en, maar, of, want, dus", ["omdat, dat, toen, als", "hoewel, indien, wanneer", "om ... te, zodat, nadat"],
        "Nevenschikkend: en, maar, of, want, dus. Ze verbinden twee hoofdzinnen. Alle andere voegwoorden zijn onderschikkend.", "a5tv"),
      { type: "koppel", v: "Is het voegwoord nevenschikkend of onderschikkend?", aantal: 6, bron: "a5tv",
        paren: [["en", "nevenschikkend"], ["maar", "nevenschikkend"], ["want", "nevenschikkend"], ["dus", "nevenschikkend"],
          ["omdat", "onderschikkend"], ["dat", "onderschikkend"], ["toen", "onderschikkend"], ["hoewel", "onderschikkend"], ["indien", "onderschikkend"], ["wanneer", "onderschikkend"]],
        uitleg: "Nevenschikkend: en, maar, of, want, dus. Onderschikkend: omdat, dat, toen, hoewel, indien, wanneer en andere. Of kan allebei zijn." },
      ...VOEGWOORDEN.map(voegOnderwerp)
    ] }
  ]
});
