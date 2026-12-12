"use strict";
/*
 * Toets-engine: maakt van een vragenbestand een oefentoets die semi-willekeurig is.
 * Zie README.md in de hoofdmap voor het formaat van een vragenbestand.
 *
 * Willekeur:
 *  - per onderwerp kiest de engine één variant (bijv. meerkeuze óf open vraag);
 *  - per onderdeel kan een maximum aantal onderwerpen worden gekozen;
 *  - antwoordopties, afleiders, koppelparen en volgorde worden geschud.
 * Alles hangt af van één toetscode. Dezelfde code + dezelfde keuzes = dezelfde toets.
 */
const Toets = (() => {
  const figuren = {};
  let def = null, rng = Math.random, actief = [], resultaat = null, oefenModus = false;

  /* ---------- hulpfuncties ---------- */
  const $ = (s, el = document) => el.querySelector(s);
  const esc = s => String(s).replace(/[&<>"]/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
  const norm = s => String(s).toLowerCase().normalize("NFD").replace(/[̀-ͯ]/g, "").replace(/\s+/g, " ");
  /* ---------- open vragen: tolerant zoeken ---------- */
  // Hoe streng de spelling van een begrip telt. In te stellen per toets, per vraag en per groep
  // (de meest specifieke wint):
  //  - "tolerant" (standaard): kleine tikfouten, accenten, losse of aaneengeschreven woorden en een andere
  //    woordvolgorde mogen;
  //  - "precies": geen tikfouten, de rest mag nog wel;
  //  - "streng": het hele woord moet letterlijk zo in het antwoord staan, accenten tellen mee,
  //    geen langere vormen (voor talen). Hoofdletters en leestekens tellen nooit mee.
  const SPELLING = ["tolerant", "precies", "streng"];
  // Kleine letters; leestekens en streepjes worden spaties. Accenten verdwijnen, behalve bij "streng".
  const kaalTekst = (s, accenten) => accenten
    ? String(s).toLowerCase().normalize("NFC").replace(/[^\p{L}\p{N}]+/gu, " ").trim()
    : norm(s).replace(/[^a-z0-9]+/g, " ").trim();
  // Kleinste aantal tikfouten (letter erbij, eraf, anders of twee omgewisseld)
  // tussen w en een willekeurig stuk van t. Zo telt "zaatcellen" als "zaadcel".
  function afstandIn(w, t) {
    let p2 = null, p = new Array(t.length + 1).fill(0), min = w.length;
    for (let i = 1; i <= w.length; i++) {
      const r = [i];
      for (let j = 1; j <= t.length; j++) {
        const k = w[i - 1] === t[j - 1] ? 0 : 1;
        r[j] = Math.min(p[j] + 1, r[j - 1] + 1, p[j - 1] + k);
        if (p2 && i > 1 && j > 1 && w[i - 1] === t[j - 2] && w[i - 2] === t[j - 1]) r[j] = Math.min(r[j], p2[j - 2] + 1);
      }
      p2 = p; p = r;
    }
    for (let j = 0; j <= t.length; j++) min = Math.min(min, p[j]);
    return min;
  }
  const marge = w => w.length >= 9 ? 2 : w.length >= 5 ? 1 : 0; // korte woorden moeten precies kloppen
  // Zoekt een vakterm in het antwoord (ruwe tekst). Geeft "goed", "spelling" (gevonden met een tikfout) of null.
  function vind(ruw, woord, niveau = "tolerant") {
    const streng = niveau === "streng";
    const tekst = kaalTekst(ruw, streng), w = kaalTekst(woord, streng);
    if (!w || !tekst) return null;
    // Een spatie aan het begin of eind van een vakterm betekent: daar moet het woord ophouden.
    // Bij "streng" moet het hele woord kloppen: "la portes" telt niet voor "la porte".
    const zoek = (streng || /^\s/.test(woord) ? " " : "") + w + (streng || /\s$/.test(woord) ? " " : "");
    if ((" " + tekst + " ").includes(zoek)) return "goed";
    if (streng) return null;
    // Losser zoeken alleen als elk woord van de term lang genoeg is
    // ("bevruchte eicel" ja, "voor de" nee: "de" staat in bijna elk antwoord).
    const delen = w.split(" "), tokens = tekst.split(" ");
    if (delen.some(d => d.length < 4)) return null;
    // "zaad cel" en "noordholland" tellen ook.
    const zonder = w.replace(/ /g, "");
    if (zonder.length >= 5 && tekst.replace(/ /g, "").includes(zonder)) return "goed";
    // De woorden van een woordgroep mogen in een andere volgorde staan.
    let spelling = false;
    for (const d of delen) {
      if (tokens.some(t => t.includes(d))) continue;
      const m = niveau === "tolerant" ? marge(d) : 0;
      if (m && tokens.some(t => afstandIn(d, t) <= m)) { spelling = true; continue; }
      return null;
    }
    return spelling ? "spelling" : "goed";
  }
  const spellingVan = (q, g) => g.spelling || q.spelling || def.spelling || "tolerant";
  function vindGroep(ruw, q, g) {
    let uit = null;
    for (const w of g.woorden) { const r = vind(ruw, w, spellingVan(q, g)); if (r === "goed") return { ok: true }; if (r) uit = { ok: true, spelling: w }; }
    return uit || { ok: false };
  }

  /* ---------- invulvragen (vervoeg): letterlijk vergelijken ---------- */
  // Hoofdletters, dubbele spaties, soorten apostrof en een punt aan het eind tellen niet mee. Spelling wel.
  const vormKaal = s => String(s).normalize("NFC").toLowerCase().replace(/[\u2018\u2019`\u00b4\u2032]/g, "'")
    .replace(/\s+/g, " ").trim().replace(/[.!?]+$/, "").trim();
  // Goed als het antwoord één goede vorm is, of meerdere goede vormen met / , "or" of "of" ertussen ("burned/burnt").
  function vormGoed(k, waarde) {
    const goed = new Set(k.juist.map(vormKaal)), w = vormKaal(waarde);
    if (!w) return false;
    if (goed.has(w)) return true;
    const delen = w.split(/\s*(?:\/|,|\bor\b|\bof\b)\s*/).filter(Boolean);
    return delen.length > 1 && delen.every(d => goed.has(d));
  }

  function zaai(a) { // mulberry32: kleine voorspelbare toevalsgenerator
    return () => { a |= 0; a = a + 0x6D2B79F5 | 0; let t = Math.imul(a ^ a >>> 15, 1 | a); t = t + Math.imul(t ^ t >>> 7, 61 | t) ^ t; return ((t ^ t >>> 14) >>> 0) / 4294967296; };
  }
  function schud(a) { a = a.slice(); for (let i = a.length - 1; i > 0; i--) { const j = Math.floor(rng() * (i + 1)); [a[i], a[j]] = [a[j], a[i]]; } return a; }
  const kies = a => a[Math.floor(rng() * a.length)];
  const bronTekst = b => (def.bronnen && def.bronnen[b]) || b || "";

  /* ---------- publieke helpers voor figuren ---------- */
  function figuur(naam, functie) { figuren[naam] = functie; }
  function marker(n, x, y, lx, ly) {
    // lijntje van punt (x,y) in de tekening naar een genummerd rondje (lx,ly)
    return `<line x1="${x}" y1="${y}" x2="${lx}" y2="${ly}" stroke="#222" stroke-width="1.2"/>
      <circle cx="${x}" cy="${y}" r="2.5" fill="#222"/>
      <circle cx="${lx}" cy="${ly}" r="11" fill="#fff" stroke="#222" stroke-width="1.5"/>
      <text x="${lx}" y="${ly + 4.5}" font-size="13" font-weight="bold" text-anchor="middle" font-family="sans-serif">${n}</text>`;
  }

  /* ---------- controle van het vragenbestand ---------- */
  const VERPLICHT = {
    mc: ["v", "juist", "fout", "uitleg"], open: ["v", "groepen", "model"], koppel: ["v", "paren", "uitleg"],
    volgorde: ["v", "stappen", "uitleg"], label: ["fig", "labels"], som: ["maak"], vervoeg: ["v", "vakjes"]
  };
  // Een som is een functie die getallen kiest. We proberen hem een paar keer, zodat fouten direct opvallen.
  function controleerSom(q, waar, fouten) {
    const oud = rng, oudModus = oefenModus;
    try {
      for (let i = 1; i <= 40; i++) {
        rng = zaai(i); oefenModus = i % 2 === 0;
        const r = maak(q);
        if (!r.v) throw new Error("tekst van de vraag (v) ontbreekt");
        if (r.type === "mc") { if (!r.opties || r.opties.length < 2) throw new Error("te weinig verschillende antwoorden"); continue; }
        if (!r.vakjes || !r.vakjes.length) throw new Error("vakjes ontbreken");
        r.vakjes.forEach(k => { if (!Number.isFinite(k.juist)) throw new Error(`vakje "${k.voor || ""}" heeft geen getal als antwoord`); });
      }
    } catch (e) { fouten.push(`${waar}: som gaat mis: ${e.message}`); }
    rng = oud; oefenModus = oudModus;
  }
  // Elk vakje van een invulvraag heeft minstens één goed antwoord van redelijke lengte.
  function controleerVervoeg(q, waar, fouten) {
    if (!Array.isArray(q.vakjes) || !q.vakjes.length) return fouten.push(`${waar}: vakjes ontbreken`);
    q.vakjes.forEach((k, i) => {
      const juist = [].concat(k.juist ?? []), kaal = juist.map(vormKaal);
      if (!kaal.length || kaal.some(j => !j)) fouten.push(`${waar}: vakje ${i + 1} heeft geen goed antwoord`);
      if (kaal.some(j => j.length > 60)) fouten.push(`${waar}: vakje ${i + 1} heeft een antwoord van meer dan 60 tekens`);
      if (new Set(kaal).size < kaal.length) fouten.push(`${waar}: vakje ${i + 1} heeft een dubbel antwoord`);
    });
  }
  function controleer() {
    const fouten = [];
    if (!def.titel) fouten.push("titel ontbreekt");
    if (def.spelling != null && !SPELLING.includes(def.spelling)) fouten.push(`spelling moet tolerant, precies of streng zijn`);
    if (def.tekens != null && !(Array.isArray(def.tekens) && def.tekens.every(t => typeof t === "string" && t.length >= 1 && t.length <= 2)))
      fouten.push(`tekens moet een lijst met losse tekens zijn, zoals ["é", "è"]`);
    (def.secties || []).forEach(s => {
      if (!s.id || !s.titel) fouten.push(`onderdeel zonder id of titel`);
      (s.onderwerpen || []).forEach((o, i) => {
        const varianten = o.varianten || [o];
        varianten.forEach((q, j) => {
          const waar = `${s.id} onderwerp ${i + 1}${o.varianten ? ` variant ${j + 1}` : ""}`;
          if (!VERPLICHT[q.type]) { fouten.push(`${waar}: onbekend type "${q.type}"`); return; }
          VERPLICHT[q.type].forEach(k => { if (q[k] == null) fouten.push(`${waar}: "${k}" ontbreekt`); });
          if (q.type === "som" && typeof q.maak === "function") controleerSom(q, waar, fouten);
          if (q.type === "vervoeg") controleerVervoeg(q, waar, fouten);
          if (q.fig && !figuren[q.fig]) fouten.push(`${waar}: figuur "${q.fig}" bestaat niet`);
          if (q.type === "mc" && q.fout && q.fout.length < 1) fouten.push(`${waar}: minstens één fout antwoord nodig`);
          if (q.spelling != null && !SPELLING.includes(q.spelling)) fouten.push(`${waar}: spelling moet tolerant, precies of streng zijn`);
          (q.type === "open" && q.groepen || []).forEach(g => { if (g.spelling != null && !SPELLING.includes(g.spelling)) fouten.push(`${waar}: spelling van "${g.naam}" moet tolerant, precies of streng zijn`); });
          if (q.type === "label" && Object.keys(q.labels || {}).length < 4) fouten.push(`${waar}: minstens 4 labels nodig`);
          if (q.bron && def.bronnen && !def.bronnen[q.bron] && /^[a-z0-9_-]+$/i.test(q.bron)) fouten.push(`${waar}: bron "${q.bron}" staat niet in bronnen`);
        });
      });
    });
    (def.begrippen || []).forEach((b, i) => { if (!b.term || !b.uitleg) fouten.push(`begrip ${i + 1}: term of uitleg ontbreekt`); if (b.svg != null && typeof b.svg !== "string") fouten.push(`begrip ${i + 1}: svg moet tekst zijn`); });
    return fouten;
  }

  /* ---------- van definitie naar concrete vraag ---------- */
  // Een "instantie" bevat alles wat nodig is om te tonen en na te kijken, zodat
  // "foute vragen opnieuw" precies dezelfde vraag kan laten zien.
  // Een label mag met "het " beginnen; standaard is het lidwoord "de".
  const kaal = v => v.replace(/^(de|het) /, "");
  const metLidwoord = v => /^(de|het) /.test(v) ? v : "de " + v;

  // Oefenmodus: een labelvraag wordt een plaat waarbij elk nummer een begrip krijgt.
  function plaat(q) {
    const e = Object.entries(q.labels);
    return { type: "koppel", fig: q.fig, bron: q.bron, v: "Zet bij elk nummer in de figuur het juiste begrip.",
      paren: e.map(([n, v]) => [`Nummer ${n}`, kaal(v)]), keuzes: schud(e.map(([, v]) => kaal(v))),
      uitleg: e.map(([n, v]) => `${n} = ${kaal(v)}`).join(", ") + "." };
  }

  function maak(q) {
    if (q.type === "label") {
      const nummers = (q.vraag || Object.keys(q.labels)).map(String);
      const n = kies(nummers), vol = metLidwoord(q.labels[n]), naam = kaal(q.labels[n]);
      const anderen = Object.entries(q.labels).filter(([k]) => k !== n).map(([k, v]) => [k, kaal(v)]);
      const omgekeerd = rng() < 0.5;
      const afl = schud(anderen).slice(0, 3);
      const wat = q.wat || "orgaan";
      return omgekeerd
        ? { ...q, type: "mc", v: `Welk nummer is ${vol}?`, juist: n, opties: schud([n, ...afl.map(([k]) => k)]).sort((a, b) => a - b),
            uitleg: (q.uitleg && q.uitleg[naam]) || `${vol[0].toUpperCase() + vol.slice(1)} is nummer ${n}.` }
        : { ...q, type: "mc", v: `Welk ${wat} is nummer ${n} in de tekening?`, juist: naam, opties: schud([naam, ...afl.map(([, v]) => v)]),
            uitleg: (q.uitleg && q.uitleg[naam]) || `Nummer ${n} is ${vol}.` };
    }
    if (q.type === "mc") {
      const aantal = Math.min(q.aantal || 4, q.fout.length + 1);
      return { ...q, opties: schud([q.juist, ...schud(q.fout).slice(0, aantal - 1)]) };
    }
    if (q.type === "koppel") {
      const paren = q.aantal ? schud(q.paren).slice(0, q.aantal) : schud(q.paren);
      let keuzes = [...new Set(paren.map(p => p[1]))];
      keuzes = keuzes.every(k => /^\d+$/.test(k)) ? keuzes.sort((a, b) => a - b) : schud(keuzes);
      return { ...q, paren, keuzes };
    }
    if (q.type === "volgorde") return { ...q, getoond: schud(q.stappen) };
    if (q.type === "vervoeg") return { ...q, vakjes: q.vakjes.map(k => ({ ...k, juist: [].concat(k.juist) })) };
    if (q.type === "som") {
      const r = q.maak({ getal: (a, b) => a + Math.floor(rng() * (b - a + 1)), kies, schud, oefen: oefenModus });
      if (r.type === "mc") {
        const juist = String(r.juist);
        const fout = [...new Set(r.fout.map(String))].filter(f => f !== juist);
        return maak({ bron: q.bron, ...r, juist, fout, som: true });
      }
      return { bron: q.bron, ...r, type: "som" };
    }
    return { ...q };
  }

  /* ---------- tonen ---------- */
  const TYPENAAM = { som: "bereken", mc: "meerkeuze", open: "open vraag – gebruik vaktermen", koppel: "koppelen", volgorde: "volgorde", vervoeg: "invullen – spelling telt" };
  // In sommen mag x_top: na het escapen wordt _woord een subscript.
  const wis = s => esc(s).replace(/_([a-z]+)/gi, "<sub>$1</sub>");
  const toonGetal = x => String(Math.round(x * 1e6) / 1e6).replace(".", ",").replace("-", "−");
  // Leest een getal zoals de leerling het typt: -1,5  12½  12 1/2  25/2. Geen eval; alles wat niet past is NaN.
  function leesGetal(s) {
    s = String(s).trim().replace(/[−–]/g, "-").replace(/,/g, ".").replace(/½/g, " 1/2").replace(/\s+/g, " ").trim();
    let m;
    if ((m = s.match(/^(-?)\s?(\d+(?:\.\d+)?|\.\d+)$/))) return (m[1] ? -1 : 1) * Number(m[2]);
    if ((m = s.match(/^(-?)\s?(?:(\d+) )?(\d+)\/(\d+)$/)) && Number(m[4]) > 0)
      return (m[1] ? -1 : 1) * (Number(m[2] || 0) + Number(m[3]) / Number(m[4]));
    return NaN;
  }
  // Knoppen voor tekens die lastig te typen zijn (é, ç, ê). Ze zetten het teken in het vakje waar de cursor staat.
  const tekenknoppen = () => def.tekens ? `<div class="tekens">` + def.tekens.map(t =>
    `<button type="button" class="teken" tabindex="-1" data-teken="${esc(t)}">${esc(t)}</button>`).join("") + `</div>` : "";
  function invoer(q, id) {
    if (q.type === "som") return `<div class="vakjes">` + q.vakjes.map((k, i) =>
      `<label>${wis(k.voor || "")} <input type="text" autocomplete="off" maxlength="30" name="${id}_${i}" size="7"> ${wis(k.na || "")}</label>`).join("") +
      `</div>` + (q.hint ? `<div class="hint">${wis(q.hint)}</div>` : `<div class="hint">Een komma of een breuk zoals 5/2 mag ook.</div>`);
    if (q.type === "vervoeg") return `<div class="vakjes">` + q.vakjes.map((k, i) =>
      `<label>${esc(k.voor || "")} <input type="text" class="tekst" autocomplete="off" autocorrect="off" autocapitalize="off" spellcheck="false" maxlength="60" name="${id}_${i}"> ${esc(k.na || "")}</label>`).join("") +
      `</div>` + tekenknoppen() + `<div class="hint">${esc(q.hint || "Hoofdletters tellen niet, spelling wel.")}</div>`;
    if (q.type === "mc") return `<div class="opties">` + q.opties.map(o =>
      `<label><input type="radio" name="${id}" value="${esc(o)}">${esc(o)}</label>`).join("") + `</div>`;
    if (q.type === "open") return `<textarea name="${id}" maxlength="2000" placeholder="Typ hier je antwoord in hele zinnen…"></textarea>`;
    if (q.type === "koppel") return `<table class="koppel">` + q.paren.map((p, i) =>
      `<tr><td><strong>${esc(p[0])}</strong></td><td><select name="${id}_${i}"><option value="">– kies –</option>` +
      q.keuzes.map(k => `<option value="${esc(k)}">${esc(k)}</option>`).join("") + `</select></td></tr>`).join("") + `</table>`;
    if (q.type === "volgorde" && q.tijdlijn) return `<div class="tijdlijn">
      <p class="hint">Tik de stappen aan in de goede volgorde (eerste of oudste eerst). Tik in de tijdlijn op een stap om hem terug te zetten.</p>
      <ol class="tl-rij"></ol><div class="tl-pool">` +
      q.getoond.map(st => `<button type="button" class="tl-item" data-stap="${esc(st)}">${esc(st)}</button>`).join("") + `</div></div>`;
    if (q.type === "volgorde") return `<p style="margin:4px 0;font-size:.9rem">Geef elke stap een nummer (1 = eerst).</p><table class="koppel">` +
      q.getoond.map(st => `<tr><td><select data-stap="${esc(st)}" name="${id}_v"><option value="">–</option>` +
        q.stappen.map((_, i) => `<option value="${i + 1}">${i + 1}</option>`).join("") + `</select></td><td>${esc(st)}</td></tr>`).join("") + `</table>`;
  }

  function vraagHtml(q, id, nr, knop) {
    return `<div class="vraag" id="${id}"><h3><span class="nr">${nr}</span>${q.type === "som" || q.som ? wis(q.v) : esc(q.v)}<span class="type">${q.tijdlijn ? "tijdlijn" : TYPENAAM[q.type]}${q.type === "open" && (q.spelling || def.spelling || "tolerant") !== "tolerant" ? " – spelling telt" : ""}</span></h3>` +
      (q.svg ? `<div class="figuur">${q.svg}</div>` : "") + (q.fig ? `<div class="figuur">${figuren[q.fig]()}</div>` : "") + invoer(q, id) +
      (knop ? `<button type="button" class="klein vraagknop" data-id="${id}">Controleer</button>` : "") + `<div class="fb"></div></div>`;
  }

  function toon(lijst) {
    actief = []; let html = "", nr = 0;
    for (const s of def.secties) {
      const vragen = lijst.filter(x => x.sectie === s.id);
      if (!vragen.length) continue;
      html += `<h2 class="sectie">${esc(s.titel)}</h2>`;
      for (const item of vragen) {
        const q = item.q, id = "q" + (++nr);
        actief.push({ q, sectie: item.sectie, id, pogingen: 0, eerste: null, klaar: false });
        html += vraagHtml(q, id, nr, true);
      }
    }
    $("#toets").innerHTML = html;
    $("#uitslag").classList.add("verborgen");
    $("#knoppen").classList.remove("verborgen");
    $("#nakijken").disabled = false;
    $("#foutOpnieuw").disabled = true;
    window.scrollTo(0, 0);
  }

  /* ---------- nakijken ---------- */
  function kijkNa({ q, id }) {
    const el = $("#" + id); let score = 0, html = "";
    if (q.type === "mc") {
      const gekozen = $(`input[name="${id}"]:checked`, el);
      el.querySelectorAll(".opties label").forEach(l => {
        const inp = $("input", l);
        if (inp.value === q.juist) l.classList.add("juist"); else if (inp.checked) l.classList.add("gekozenfout");
      });
      score = gekozen && gekozen.value === q.juist ? 1 : 0;
      html = score ? `<div class="kop ok">✔ Goed!</div>` :
        `<div class="kop nok">✘ ${gekozen ? "Fout." : "Niet beantwoord."}</div>` +
        (gekozen ? `<div>Jij koos: <em>${esc(gekozen.value)}</em></div>` : "") +
        `<div>Juiste antwoord: <strong>${esc(q.juist)}</strong></div>`;
      html += `<div><strong>Waarom:</strong> ${esc(q.uitleg)}</div>`;
    }
    if (q.type === "open") {
      const ruw = $("textarea", el).value, tekst = ruw.trim();
      const res = q.groepen.map(g => ({ g, ...vindGroep(ruw, q, g) }));
      const n = res.filter(r => r.ok).length;
      score = n / q.groepen.length;
      html = `<div class="kop ${score === 1 ? "ok" : "nok"}">${score === 1 ? "✔ Alle begrippen gevonden!" : tekst ? `${n} van ${q.groepen.length} begrippen gevonden` : "✘ Niet beantwoord."}</div>
        <div>Deze begrippen moeten in je antwoord terugkomen:</div><ul>` +
        res.map(r => `<li class="${r.ok ? "ok" : "nok"}">${r.ok ? "✔" : "✘"} ${esc(r.g.naam)}${r.spelling ? ` <em>(let op de spelling: ${esc(r.spelling)})</em>` : ""}</li>`).join("") + `</ul>
        <div><strong>Voorbeeldantwoord:</strong> ${esc(q.model)}</div>
        <div style="font-size:.85rem;color:#555;margin-top:4px">Let op: de computer controleert alleen of de begrippen erin staan. Lees het voorbeeldantwoord en kijk of jouw uitleg ook klopt.</div>`;
    }
    if (q.type === "koppel") {
      const res = q.paren.map((p, i) => ({ p, gekozen: $(`select[name="${id}_${i}"]`, el).value }));
      const n = res.filter(r => r.gekozen === r.p[1]).length;
      score = n / q.paren.length;
      html = `<div class="kop ${score === 1 ? "ok" : "nok"}">${n} van ${q.paren.length} goed gekoppeld</div><ul>` +
        res.map(r => r.gekozen === r.p[1]
          ? `<li class="ok">✔ ${esc(r.p[0])} → ${esc(r.p[1])}</li>`
          : `<li class="nok">✘ ${esc(r.p[0])}: jij koos <em>${esc(r.gekozen || "niets")}</em>, juist is <strong>${esc(r.p[1])}</strong></li>`).join("") +
        `</ul><div><strong>Uitleg:</strong> ${esc(q.uitleg)}</div>`;
    }
    if (q.type === "volgorde") {
      let n = 0;
      const keuze = volgordeKeuze(el, id);
      const regels = Object.entries(keuze).map(([st, gekozen]) => {
        const juist = q.stappen.indexOf(st) + 1, ok = Number(gekozen) === juist;
        if (ok) n++;
        return { st, juist, gekozen, ok };
      }).sort((a, b) => a.juist - b.juist);
      score = n / q.stappen.length;
      html = `<div class="kop ${score === 1 ? "ok" : "nok"}">${n} van ${q.stappen.length} stappen op de juiste plek</div><ol>` +
        regels.map(r => `<li class="${r.ok ? "ok" : "nok"}">${esc(r.st)} ${r.ok ? "✔" : `✘ (jij: ${esc(r.gekozen || "–")})`}</li>`).join("") +
        `</ol><div><strong>Uitleg:</strong> ${esc(q.uitleg)}</div>`;
    }
    if (q.type === "som") {
      const res = q.vakjes.map((k, i) => {
        const tekst = $(`input[name="${id}_${i}"]`, el).value, x = leesGetal(tekst);
        return { k, tekst, ok: Math.abs(x - k.juist) <= (k.marge ?? 1e-6) };
      });
      const n = res.filter(r => r.ok).length;
      score = n / res.length;
      html = `<div class="kop ${score === 1 ? "ok" : "nok"}">${score === 1 ? "✔ Goed!" : res.length > 1 ? `${n} van ${res.length} goed` : "✘ Fout."}</div><ul>` +
        res.map(r => `<li class="${r.ok ? "ok" : "nok"}">${r.ok ? "✔" : "✘"} ${wis(r.k.voor || "")} <strong>${esc(r.k.toon ?? toonGetal(r.k.juist))}</strong> ${wis(r.k.na || "")}` +
          (r.ok ? "" : ` <em>(jij: ${esc(r.tekst.trim() || "niets")})</em>`) + `</li>`).join("") + `</ul>`;
    }
    if (q.type === "vervoeg") {
      const res = q.vakjes.map((k, i) => { const tekst = $(`input[name="${id}_${i}"]`, el).value; return { k, tekst, ok: vormGoed(k, tekst) }; });
      const n = res.filter(r => r.ok).length;
      score = n / res.length;
      html = `<div class="kop ${score === 1 ? "ok" : "nok"}">${score === 1 ? "✔ Goed!" : res.length > 1 ? `${n} van ${res.length} goed` : "✘ Fout."}</div><ul>` +
        res.map(r => `<li class="${r.ok ? "ok" : "nok"}">${r.ok ? "✔" : "✘"} ${esc(r.k.voor || "")} <strong>${esc(r.k.juist.join(" / "))}</strong> ${esc(r.k.na || "")}` +
          (r.ok ? "" : ` <em>(jij: ${esc(r.tekst.trim() || "niets")})</em>`) + `</li>`).join("") + `</ul>` +
        (q.uitleg ? `<div><strong>Uitleg:</strong> ${esc(q.uitleg)}</div>` : "");
    }
    if (q.uitwerking) html += `<div class="uitwerking"><strong>Uitwerking:</strong><br>${q.uitwerking.map(wis).join("<br>")}</div>`;
    if (q.bron) html += `<div class="bron">📖 Hier vind je de uitleg: ${esc(bronTekst(q.bron))}</div>`;
    $(".fb", el).innerHTML = `<div class="feedback ${score === 1 ? "goed" : score === 0 ? "fout" : "half"}">${html}</div>`;
    el.querySelectorAll("input,textarea,select,button").forEach(x => x.disabled = true);
    return score;
  }

  // Geeft per stap de gekozen plaats ("" als die nog niet gekozen is).
  function volgordeKeuze(el, id) {
    const uit = {};
    if ($(".tijdlijn", el)) {
      el.querySelectorAll(".tl-pool .tl-item").forEach(b => uit[b.dataset.stap] = "");
      el.querySelectorAll(".tl-rij .tl-item").forEach((b, i) => uit[b.dataset.stap] = String(i + 1));
    } else el.querySelectorAll(`select[name="${id}_v"]`).forEach(s => uit[s.dataset.stap] = s.value);
    return uit;
  }

  function beantwoord({ q, id }) {
    const el = $("#" + id);
    if ($(".tijdlijn", el)) return !$(".tl-pool .tl-item", el);
    if (q.type === "mc") return !!$(`input[name="${id}"]:checked`, el);
    if (q.type === "open") return $("textarea", el).value.trim() !== "";
    if (q.type === "som" || q.type === "vervoeg") return [...el.querySelectorAll("input")].every(i => i.value.trim());
    return [...el.querySelectorAll("select")].every(s => s.value);
  }

  /* ---------- herkansing ---------- */
  // Score van de huidige invoer, plus per onderdeel van de vraag of het goed is (om te markeren).
  function scoreVan(q, el, id) {
    if (q.type === "mc") { const g = $(`input[name="${id}"]:checked`, el); return { score: g && g.value === q.juist ? 1 : 0, delen: [] }; }
    if (q.type === "open") {
      const ruw = $("textarea", el).value;
      const n = q.groepen.filter(g => vindGroep(ruw, q, g).ok).length;
      return { score: n / q.groepen.length, delen: [], n, m: q.groepen.length };
    }
    let delen = [];
    if (q.type === "koppel") delen = q.paren.map((p, i) => { const s = $(`select[name="${id}_${i}"]`, el); return { el: s, ok: s.value === p[1] }; });
    if (q.type === "som") delen = q.vakjes.map((k, i) => { const s = $(`input[name="${id}_${i}"]`, el); return { el: s, ok: Math.abs(leesGetal(s.value) - k.juist) <= (k.marge ?? 1e-6) }; });
    if (q.type === "vervoeg") delen = q.vakjes.map((k, i) => { const s = $(`input[name="${id}_${i}"]`, el); return { el: s, ok: vormGoed(k, s.value) }; });
    if (q.type === "volgorde") {
      if ($(".tijdlijn", el)) delen = [...el.querySelectorAll(".tl-rij .tl-item")].map((b, i) => ({ el: b, ok: q.stappen.indexOf(b.dataset.stap) === i, los: true }))
        .concat([...el.querySelectorAll(".tl-pool .tl-item")].map(b => ({ el: b, ok: false, los: true })));
      else delen = [...el.querySelectorAll(`select[name="${id}_v"]`)].map(s => ({ el: s, ok: Number(s.value) === q.stappen.indexOf(s.dataset.stap) + 1 }));
    }
    const n = delen.filter(d => d.ok).length;
    return { score: n / delen.length, delen, n, m: delen.length };
  }

  // Eerste poging niet goed: laat zien wát er fout is, maar nog niet het juiste antwoord.
  function markeer(it, r) {
    const el = $("#" + it.id); let tekst;
    if (it.q.type === "mc") {
      const g = $(`input[name="${it.id}"]:checked`, el);
      if (g) { g.closest("label").classList.add("gekozenfout"); g.checked = false; g.disabled = true; }
      tekst = g ? "✘ Dat is niet goed. Kies een ander antwoord." : "✘ Je hebt nog niets gekozen.";
    } else if (it.q.type === "open") tekst = `✘ Er ${r.m - r.n === 1 ? "ontbreekt" : "ontbreken"} nog ${r.m - r.n} van de ${r.m} begrippen. Vul je antwoord aan.`;
    else {
      r.delen.forEach(d => { d.el.classList.toggle("mis", !d.ok); d.el.classList.toggle("raak", d.ok); if (d.ok && !d.los) d.el.disabled = true; });
      tekst = r.m === 1 ? "✘ Dat is niet goed. Probeer het nog een keer." : `✘ ${r.n} van de ${r.m} goed. Verbeter wat rood is.`;
    }
    $(".fb", el).innerHTML = `<div class="feedback half"><div class="kop">${tekst}</div><div>Je krijgt nog één kans. Wat je nu nog verbetert, telt voor de helft.</div></div>`;
    const knop = $(".vraagknop", el); if (knop) knop.textContent = "Controleer opnieuw";
    const eerst = $(".mis:not(:disabled)", el) || $("input:not(:disabled),textarea,select:not(:disabled)", el);
    if (eerst) eerst.focus();
  }

  // Eén poging. Geeft "herkans" terug als de leerling het nog een keer mag proberen.
  function poging(it, laatste) {
    const el = $("#" + it.id);
    if (!it.pogingen && !laatste) {
      const r = scoreVan(it.q, el, it.id);
      if (r.score < 1) { it.pogingen = 1; it.eerste = r.score; markeer(it, r); return "herkans"; }
    }
    $(".fb", el).innerHTML = "";
    const s = kijkNa(it);
    it.klaar = true; it.score = s;
    if (it.eerste == null) it.eerste = s;
    it.punten = it.pogingen ? it.eerste + Math.max(0, s - it.eerste) / 2 : s;
    if (it.pogingen) $(".feedback", el).insertAdjacentHTML("afterbegin",
      `<div class="hint">Tweede poging: je krijgt ${komma(it.punten)} van 1 punt.</div>`);
    return "klaar";
  }
  const komma = x => String(Math.round(x * 100) / 100).replace(".", ",");

  function nakijken() {
    const leeg = actief.filter(a => !a.klaar && !beantwoord(a)).length;
    if (leeg && !confirm(`Je hebt ${leeg} vraag/vragen nog niet beantwoord. Toch nakijken?`)) return;
    let totaal = 0, eerste = 0; const per = {};
    resultaat = actief.map(a => {
      if (!a.klaar) poging(a, true);
      totaal += a.punten; eerste += a.eerste;
      (per[a.sectie] ??= { s: 0, n: 0 }); per[a.sectie].s += a.punten; per[a.sectie].n++;
      return { q: a.q, sectie: a.sectie, score: a.punten };
    });
    const n = actief.length;
    const pct = Math.round(totaal / n * 100);
    const cijfer = x => (Math.round((1 + 9 * x / n) * 10) / 10).toFixed(1).replace(".", ",");
    const inEen = actief.filter(a => a.eerste === 1).length;
    const herkanst = actief.filter(a => a.pogingen && a.score === 1).length;
    $("#uitslag").innerHTML = `<div class="score">${pct}% · cijfer ${cijfer(totaal)}</div>
      <div>${komma(totaal)} van ${n} punten. Open, koppel-, volgorde- en invulvragen tellen per onderdeel.</div>
      <div><strong>In één keer goed: ${inEen} van ${n} vragen.</strong> Met alleen je eerste pogingen was je cijfer ${cijfer(eerste)}.</div>
      ${herkanst ? `<div>Bij de tweede poging goed: ${herkanst} ${herkanst === 1 ? "vraag" : "vragen"}. Wat je pas bij de tweede poging goed had, telt voor de helft.</div>` : ""}
      <ul>${def.secties.filter(s => per[s.id]).map(s => {
        const r = Math.round(per[s.id].s / per[s.id].n * 100);
        return `<li class="${r >= 70 ? "ok" : "nok"}">${esc(s.titel)}: ${r}%${r < 70 ? " – lees dit deel nog eens door" : ""}</li>`;
      }).join("")}</ul><div>Scroll naar beneden voor de uitleg bij elke vraag.</div>`;
    $("#uitslag").classList.remove("verborgen");
    $("#nakijken").disabled = true;
    $("#foutOpnieuw").disabled = !resultaat.some(r => r.score < 1);
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  /* ---------- toets samenstellen ---------- */
  function stelSamen(code, sectieIds, max) {
    rng = zaai(code); oefenModus = false;
    const lijst = [];
    for (const s of def.secties) {
      if (!sectieIds.includes(s.id)) continue;
      let ow = schud(s.onderwerpen);
      if (max) ow = ow.slice(0, max);
      ow.forEach(o => lijst.push({ q: maak(o.varianten ? kies(o.varianten) : o), sectie: s.id }));
    }
    return lijst;
  }

  /* ---------- oefenmodus: één vraag per scherm ---------- */
  let oefen = null;
  function oefenLijst(code, sectieIds, max) {
    rng = zaai(code); oefenModus = true;
    const lijst = [];
    for (const s of def.secties) {
      if (!sectieIds.includes(s.id)) continue;
      let ow = schud(s.onderwerpen);
      if (max) ow = ow.slice(0, max);
      const deel = [];
      ow.forEach(o => (o.varianten || [o]).forEach(q => {
        if (q.type === "open") return; // open vragen alleen in de toets
        deel.push(q.type === "label" ? plaat(q) : { ...maak(q), tijdlijn: q.type === "volgorde" });
      }));
      schud(deel).forEach(q => lijst.push({ q, sectie: s.id, keer: 0 }));
    }
    return lijst;
  }

  function oefenStart(code, ids, max) {
    oefen = { rij: oefenLijst(code, ids, max), i: 0, inEen: 0, tweede: 0, uniek: 0 };
    oefen.uniek = oefen.rij.length;
    $("#oefenbalk").classList.remove("verborgen");
    oefenToon();
  }

  function oefenToon() {
    const it = oefen.rij[oefen.i];
    if (!it) { $("#oefenvoortgang").innerHTML = `<div class="balk"><span style="width:100%"></span></div>`; return oefenKlaar(); }
    $("#oefenvoortgang").innerHTML = `<div class="balk"><span style="width:${Math.round(oefen.i / oefen.rij.length * 100)}%"></span></div>
      <div class="tel">Vraag ${oefen.i + 1} van ${oefen.rij.length} · ${oefen.inEen} in één keer goed${it.keer ? " · <strong>herhaling</strong>" : ""}</div>`;
    if (it.q.type === "mc") it.q = { ...it.q, opties: schud(it.q.opties) };
    if (it.q.type === "volgorde") it.q = { ...it.q, getoond: schud(it.q.stappen) };
    oefen.nu = { q: it.q, id: "q1", pogingen: 0, eerste: null, klaar: false };
    $("#toets").innerHTML = vraagHtml(it.q, "q1", oefen.i + 1);
    $("#controleer").classList.remove("verborgen");
    $("#volgende").classList.add("verborgen");
    const veld = $("#toets textarea, #toets input[type=text]"); if (veld) veld.focus();
  }

  function oefenControleer() {
    const it = oefen.rij[oefen.i], nu = oefen.nu;
    if (!beantwoord(nu) && !confirm("Je hebt nog niet alles beantwoord. Toch controleren?")) return;
    if (poging(nu) === "herkans") return;
    const score = nu.score;
    if (score === 1 && !it.keer) nu.pogingen ? oefen.tweede++ : oefen.inEen++;
    if (score < 1 && it.keer < 2) oefen.rij.push({ ...it, keer: it.keer + 1 });
    if (score < 1 && it.keer < 2) $(".fb", $("#q1")).insertAdjacentHTML("beforeend", `<div class="hint">Deze vraag komt later in deze ronde nog een keer terug.</div>`);
    $("#controleer").classList.add("verborgen");
    $("#volgende").classList.remove("verborgen");
    $("#volgende").focus();
  }

  function oefenKlaar() {
    $("#toets").innerHTML = `<div class="blok"><div class="score">Klaar!</div>
      <p><strong>${oefen.inEen} van de ${oefen.uniek} vragen had je in één keer goed.</strong></p>
      ${oefen.tweede ? `<p>${oefen.tweede} ${oefen.tweede === 1 ? "vraag had" : "vragen had"} je goed bij de tweede poging.</p>` : ""}
      <p>Kies "Stoppen" om terug te gaan naar het startscherm. Daar kun je opnieuw oefenen of de toets of flashcards kiezen.</p></div>`;
    $("#controleer").classList.add("verborgen");
    $("#volgende").classList.add("verborgen");
  }

  /* ---------- flashcards ---------- */
  // Per begrip bewaren we alleen een bakjenummer (0-5) in localStorage. Zie het dreigingsmodel in README.md.
  const opslag = () => "toets-kaarten:" + location.pathname;
  function laadBakjes() {
    try {
      const d = JSON.parse(localStorage.getItem(opslag()) || "{}");
      return d && typeof d === "object" && !Array.isArray(d) ? d : {};
    } catch (e) { return {}; }
  }
  function bewaarBakjes(d) { try { localStorage.setItem(opslag(), JSON.stringify(d)); } catch (e) { /* privémodus: niet bewaren */ } }
  const bakje = (d, t) => { const n = Number(d[t]); return Number.isInteger(n) && n >= 0 && n <= 5 ? n : 0; };

  let kaart = null;
  function kaartenStart(ids) {
    const bakjes = laadBakjes();
    const alle = (def.begrippen || []).filter(b => !b.sectie || ids.includes(b.sectie));
    rng = Math.random;
    // Kaarten in een laag bakje (nog niet gekend) eerst.
    const stapel = schud(alle).sort((a, b) => bakje(bakjes, a.term) - bakje(bakjes, b.term));
    kaart = { alle, stapel, bakjes, om: false, gedaan: 0, andersom: kaart ? kaart.andersom : false };
    kaartToon();
  }
  function kaartToon() {
    const k = kaart, b = k.stapel[0];
    const gekend = k.alle.filter(x => bakje(k.bakjes, x.term) >= 3).length;
    let html = `<div class="kaartbalk"><span>Nog ${k.stapel.length} kaarten in deze ronde · ${gekend} van ${k.alle.length} begrippen goed gekend</span>
      <label><input type="checkbox" id="andersom" ${k.andersom ? "checked" : ""}> Andersom (eerst de uitleg)</label></div>`;
    if (!k.alle.length) html += `<div class="blok">Voor deze onderdelen zijn nog geen flashcards.</div>`;
    else if (!b) html += `<div class="blok"><div class="score">Ronde klaar!</div><p>Je hebt ${k.gedaan} kaarten bekeken.</p>
      <button id="kaartRonde">Nog een ronde</button></div>`;
    else {
      const voor = k.andersom ? b.uitleg : b.term, achter = k.andersom ? b.term : b.uitleg;
      html += `<div class="kaart ${k.om ? "om" : ""}" id="kaart" tabindex="0">
        <div class="voor">${esc(voor)}</div>
        ${k.om ? `<div class="achter">${esc(achter)}${b.svg ? `<div class="figuur">${b.svg}</div>` : ""}${b.bron ? `<div class="bron">📖 ${esc(bronTekst(b.bron))}</div>` : ""}</div>` :
          `<div class="hint">Bedenk eerst zelf ${k.andersom ? "welk begrip dit is" : "wat dit betekent"}. Tik dan op de kaart.</div>`}
      </div>
      <div class="kaartknoppen">${k.om
        ? `<button id="kaartNiet" class="secundair">✘ Nog niet</button><button id="kaartWel">✔ Wist ik</button>`
        : `<button id="kaartOm">Draai om</button>`}</div>`;
    }
    html += `<p style="display:flex;justify-content:space-between"><button class="secundair klein" id="kaartStop">← Terug naar start</button><button class="secundair klein" id="kaartWis">Wis voortgang</button></p>`;
    $("#toets").innerHTML = html;
    const klik = (s, f) => { const e = $(s); if (e) e.onclick = f; };
    const draai = () => { if (!k.om) { k.om = true; kaartToon(); } };
    klik("#kaart", draai); klik("#kaartOm", draai);
    klik("#kaartWel", () => { k.bakjes[b.term] = Math.min(5, bakje(k.bakjes, b.term) + 1); volgende(false); });
    klik("#kaartNiet", () => { k.bakjes[b.term] = 0; volgende(true); });
    klik("#kaartStop", () => $("#opnieuw").click());
    klik("#kaartRonde", () => kaartenStart(gekozenIds()));
    klik("#kaartWis", () => { if (confirm("Alle voortgang van de flashcards wissen?")) { try { localStorage.removeItem(opslag()); } catch (e) {} kaartenStart(gekozenIds()); } });
    const a = $("#andersom"); if (a) a.onchange = () => { k.andersom = a.checked; k.om = false; kaartToon(); };
    function volgende(terug) {
      bewaarBakjes(k.bakjes);
      const kaartje = k.stapel.shift(); k.gedaan++;
      if (terug) k.stapel.splice(Math.min(3, k.stapel.length), 0, kaartje);
      k.om = false; kaartToon();
    }
  }
  const gekozenIds = () => [...document.querySelectorAll('input[name="sectie"]:checked')].map(i => i.value);

  function start(definitie) {
    def = definitie;
    document.title = def.titel;
    if (def.kleur) document.documentElement.style.setProperty("--kleur", def.kleur);
    const fouten = controleer();
    const params = new URLSearchParams(location.search);
    const totaalOnderwerpen = def.secties.reduce((n, s) => n + s.onderwerpen.length, 0);
    document.body.innerHTML = `
      <header><button class="secundair klein verborgen" id="volscherm" title="Volledig scherm aan of uit">⛶ Volledig scherm</button>
        <h1>${esc(def.titel)}</h1>${def.ondertitel ? `<p>${esc(def.ondertitel)}</p>` : ""}</header>
      <main>
        ${fouten.length ? `<div class="blok fouten"><strong>Fouten in het vragenbestand:</strong><ul>${fouten.map(f => `<li>${esc(f)}</li>`).join("")}</ul></div>` : ""}
        <div class="blok" id="setup">
          <fieldset><legend>Wat wil je doen?</legend>
            <label><input type="radio" name="modus" value="toets" checked> <strong>Toets</strong>: alle vragen op één pagina, nakijken aan het eind</label>
            <label><input type="radio" name="modus" value="oefen"> <strong>Oefenen</strong>: één vraag per keer, direct uitleg, foute vragen komen terug</label>
            ${def.begrippen ? `<label><input type="radio" name="modus" value="kaarten"> <strong>Flashcards</strong>: begrippen leren</label>` : ""}
          </fieldset>
          <fieldset><legend>Onderdelen</legend>
            ${def.secties.map(s => `<label><input type="checkbox" name="sectie" value="${s.id}" checked> ${esc(s.titel)} (${s.onderwerpen.length} onderwerpen)</label>`).join("")}
          </fieldset>
          <fieldset><legend>Aantal vragen per onderdeel</legend>
            <select id="max"><option value="0">alle onderwerpen (${totaalOnderwerpen} vragen)</option><option value="3">3 per onderdeel</option><option value="5">5 per onderdeel</option><option value="8">8 per onderdeel</option></select>
          </fieldset>
          <fieldset><legend>Toetscode (optioneel)</legend>
            <input type="text" id="code" inputmode="numeric" size="12" placeholder="leeg = nieuw" value="${esc(params.get("code") || "")}">
            <div style="font-size:.85rem;color:#555">Met dezelfde code en dezelfde keuzes krijg je precies dezelfde toets.</div>
          </fieldset>
          <button id="start">Start</button>
        </div>
        <div class="blok verborgen" id="info"></div>
        <div class="blok verborgen" id="uitslag"></div>
        <div id="oefenbalk" class="verborgen"><div id="oefenvoortgang"></div></div>
        <div id="toets"></div>
        <div class="sticky verborgen" id="oefenknoppen">
          <button id="controleer">Controleer</button>
          <button id="volgende" class="verborgen">Volgende →</button>
          <button class="secundair" id="stop">Stoppen</button>
        </div>
        <div class="sticky verborgen" id="knoppen">
          <button id="nakijken">Nakijken</button>
          <button class="secundair" id="foutOpnieuw" disabled>Alleen foute vragen opnieuw</button>
          <button class="secundair" id="opnieuw">Nieuwe toets</button>
        </div>
      </main>`;
    if (fouten.length) console.error("Fouten in het vragenbestand:", fouten);

    // Instellingen uit de link overnemen: ?code=1234&delen=man,vrouw&max=5
    const alleIds = def.secties.map(s => s.id);
    if (params.has("delen")) {
      const gekozen = params.get("delen").split(",");
      document.querySelectorAll('input[name="sectie"]').forEach(i => i.checked = gekozen.includes(i.value));
    }
    if (["oefen", "kaarten"].includes(params.get("modus")) && $(`input[name="modus"][value="${params.get("modus")}"]`))
      $(`input[name="modus"][value="${params.get("modus")}"]`).checked = true;
    if ([...$("#max").options].some(o => o.value === params.get("max"))) $("#max").value = params.get("max");

    $("#start").onclick = () => {
      const ids = [...document.querySelectorAll('input[name="sectie"]:checked')].map(i => i.value);
      if (!ids.length) { alert("Kies minstens één onderdeel."); return; }
      let code = parseInt($("#code").value, 10);
      if (!(code > 0)) code = 1000 + Math.floor(Math.random() * 90000);
      const max = Number($("#max").value);
      // Zet alles wat de toets bepaalt in de adresbalk, zodat de link precies deze toets geeft.
      const p = new URLSearchParams({ code });
      if (ids.length < alleIds.length) p.set("delen", ids.join(","));
      if (max) p.set("max", max);
      const modus = $('input[name="modus"]:checked').value;
      if (modus !== "toets") p.set("modus", modus);
      history.replaceState(null, "", "?" + p);
      $("#setup").classList.add("verborgen");
      $("#info").innerHTML = `Toetscode: <span class="code">${code}</span>
        <button class="secundair" id="kopieer" style="padding:4px 10px;margin-left:10px">Kopieer link naar deze toets</button>
        <div style="font-size:.85rem;color:#555">Probleem met een vraag? Stuur deze link naar je docent. Wie hem opent, krijgt precies dezelfde toets.</div>`;
      $("#kopieer").onclick = () => navigator.clipboard.writeText(location.href).then(
        () => { $("#kopieer").textContent = "Link gekopieerd ✔"; },
        () => prompt("Kopieer deze link:", location.href));
      $("#info").classList.remove("verborgen");
      if (modus === "kaarten") { $("#info").classList.add("verborgen"); kaartenStart(ids); }
      else if (modus === "oefen") { $("#oefenknoppen").classList.remove("verborgen"); oefenStart(code, ids, max); }
      else toon(stelSamen(code, ids, max));
    };
    // Volledig scherm: minder afleiding. Niet elke browser kan dit (bijv. Safari op iPhone); dan blijft de knop weg.
    const vs = document.documentElement, vsAan = () => document.fullscreenElement || document.webkitFullscreenElement;
    if (vs.requestFullscreen || vs.webkitRequestFullscreen) {
      $("#volscherm").classList.remove("verborgen");
      $("#volscherm").onclick = () => vsAan()
        ? (document.exitFullscreen || document.webkitExitFullscreen).call(document)
        : Promise.resolve((vs.requestFullscreen || vs.webkitRequestFullscreen).call(vs)).catch(() => alert("Volledig scherm werkt niet in deze browser."));
      const wissel = () => {
        document.body.classList.toggle("volscherm", !!vsAan());
        $("#volscherm").textContent = vsAan() ? "✕ Sluit volledig scherm" : "⛶ Volledig scherm";
      };
      document.addEventListener("fullscreenchange", wissel);
      document.addEventListener("webkitfullscreenchange", wissel);
    }
    $("#nakijken").onclick = nakijken;
    $("#controleer").onclick = oefenControleer;
    $("#volgende").onclick = () => { oefen.i++; oefenToon(); window.scrollTo(0, 0); };
    $("#stop").onclick = () => $("#opnieuw").click();
    // Tijdlijn: tik een stap aan om hem achteraan de tijdlijn te zetten, tik nog eens om hem terug te zetten.
    $("#toets").addEventListener("click", e => {
      const k = e.target.closest(".vraagknop");
      if (k) {
        const it = actief.find(a => a.id === k.dataset.id);
        if (!it || it.klaar) return;
        if (!beantwoord(it)) { $(".fb", $("#" + it.id)).innerHTML = `<div class="hint">Vul eerst je antwoord in.</div>`; return; }
        if (poging(it) === "klaar") {
          // Door naar het eerste vakje van de volgende vraag die nog open staat.
          const volgende = actief.slice(actief.indexOf(it) + 1).find(a => !a.klaar);
          const veld = volgende && $("input:not(:disabled), textarea, select", $("#" + volgende.id));
          if (veld) { veld.focus({ preventScroll: true }); veld.closest(".vraag").scrollIntoView({ behavior: "smooth", block: "center" }); }
        }
        return;
      }
      const tk = e.target.closest(".teken");
      if (tk) {
        const v = tk.closest(".vraag"), act = document.activeElement;
        const inp = act && v.contains(act) && act.matches(".vakjes input:not(:disabled)") ? act
          : $(".vakjes input:not(:disabled)", v);
        if (!inp || inp.value.length >= inp.maxLength) return;
        inp.setRangeText(tk.dataset.teken, inp.selectionStart ?? inp.value.length, inp.selectionEnd ?? inp.value.length, "end");
        inp.dispatchEvent(new Event("input", { bubbles: true }));
        inp.focus();
        return;
      }
      const b = e.target.closest(".tl-item"); if (!b || b.disabled) return;
      b.classList.remove("mis", "raak");
      const tl = b.closest(".tijdlijn");
      if (b.parentElement.classList.contains("tl-pool")) { const li = document.createElement("li"); li.appendChild(b); $(".tl-rij", tl).appendChild(li); }
      else { const li = b.parentElement; $(".tl-pool", tl).appendChild(b); li.remove(); }
    });
    // Een tekenknop neemt de focus niet over, zodat de cursor in het vakje blijft.
    $("#toets").addEventListener("mousedown", e => { if (e.target.closest(".teken")) e.preventDefault(); });
    // Een rood gemarkeerd vakje is niet meer rood zodra de leerling het aanpast.
    ["input", "change"].forEach(t => $("#toets").addEventListener(t, e => e.target.classList.remove("mis")));
    // Enter controleert de vraag; in de oefenmodus gaat een tweede Enter naar de volgende vraag.
    // In een tekstvak voor een open vraag maakt Enter een nieuwe regel; Ctrl/Cmd+Enter controleert.
    $("#toets").addEventListener("keydown", e => {
      if (e.key !== "Enter" || e.isComposing || e.shiftKey) return;
      const t = e.target, v = t.closest(".vraag");
      if (!v || !t.matches("input, textarea, select")) return;
      if (t.tagName === "TEXTAREA" && !(e.ctrlKey || e.metaKey)) return;
      e.preventDefault();
      // Bij vragen met meerdere vakjes gaat Enter eerst naar het volgende lege vakje.
      if (t.closest(".vakjes")) {
        const vakjes = [...v.querySelectorAll(".vakjes input:not(:disabled)")];
        const leeg = vakjes.slice(vakjes.indexOf(t) + 1).find(x => !x.value.trim());
        if (leeg) return leeg.focus();
      }
      if (oefen) { if (!$("#controleer").classList.contains("verborgen")) $("#controleer").click(); }
      else { const k = $(".vraagknop", v); if (k && !k.disabled) k.click(); }
    });
    $("#foutOpnieuw").onclick =() => toon(resultaat.filter(r => r.score < 1).map(r => ({ q: r.q, sectie: r.sectie })));
    $("#opnieuw").onclick = () => {
      $("#toets").innerHTML = ""; $("#code").value = "";
      history.replaceState(null, "", location.pathname);
      oefen = null;
      ["#uitslag", "#knoppen", "#info", "#oefenknoppen", "#oefenbalk"].forEach(s => $(s).classList.add("verborgen"));
      $("#setup").classList.remove("verborgen");
    };
    // Een gedeelde link start direct dezelfde toets.
    if (parseInt(params.get("code"), 10) > 0) $("#start").click();
  }

  return { start, figuur, marker, _leesGetal: leesGetal, _vind: vind, _stelSamen: stelSamen, _controleer: () => controleer(), _oefen: () => oefen };
})();
