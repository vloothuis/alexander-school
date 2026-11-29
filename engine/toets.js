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
  let def = null, rng = Math.random, actief = [], resultaat = null;

  /* ---------- hulpfuncties ---------- */
  const $ = (s, el = document) => el.querySelector(s);
  const esc = s => String(s).replace(/[&<>"]/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
  const norm = s => String(s).toLowerCase().normalize("NFD").replace(/[̀-ͯ]/g, "").replace(/\s+/g, " ");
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
    volgorde: ["v", "stappen", "uitleg"], label: ["fig", "labels"]
  };
  function controleer() {
    const fouten = [];
    if (!def.titel) fouten.push("titel ontbreekt");
    (def.secties || []).forEach(s => {
      if (!s.id || !s.titel) fouten.push(`onderdeel zonder id of titel`);
      (s.onderwerpen || []).forEach((o, i) => {
        const varianten = o.varianten || [o];
        varianten.forEach((q, j) => {
          const waar = `${s.id} onderwerp ${i + 1}${o.varianten ? ` variant ${j + 1}` : ""}`;
          if (!VERPLICHT[q.type]) { fouten.push(`${waar}: onbekend type "${q.type}"`); return; }
          VERPLICHT[q.type].forEach(k => { if (q[k] == null) fouten.push(`${waar}: "${k}" ontbreekt`); });
          if (q.fig && !figuren[q.fig]) fouten.push(`${waar}: figuur "${q.fig}" bestaat niet`);
          if (q.type === "mc" && q.fout && q.fout.length < 1) fouten.push(`${waar}: minstens één fout antwoord nodig`);
          if (q.type === "label" && Object.keys(q.labels || {}).length < 4) fouten.push(`${waar}: minstens 4 labels nodig`);
          if (q.bron && def.bronnen && !def.bronnen[q.bron] && /^[a-z0-9_-]+$/i.test(q.bron)) fouten.push(`${waar}: bron "${q.bron}" staat niet in bronnen`);
        });
      });
    });
    return fouten;
  }

  /* ---------- van definitie naar concrete vraag ---------- */
  // Een "instantie" bevat alles wat nodig is om te tonen en na te kijken, zodat
  // "foute vragen opnieuw" precies dezelfde vraag kan laten zien.
  function maak(q) {
    if (q.type === "label") {
      const nummers = (q.vraag || Object.keys(q.labels)).map(String);
      // Een label mag met "het " beginnen; standaard is het lidwoord "de".
      const kaal = v => v.replace(/^(de|het) /, "");
      const metLidwoord = v => /^(de|het) /.test(v) ? v : "de " + v;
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
    return { ...q };
  }

  /* ---------- tonen ---------- */
  const TYPENAAM = { mc: "meerkeuze", open: "open vraag – gebruik vaktermen", koppel: "koppelen", volgorde: "volgorde" };
  function invoer(q, id) {
    if (q.type === "mc") return `<div class="opties">` + q.opties.map(o =>
      `<label><input type="radio" name="${id}" value="${esc(o)}">${esc(o)}</label>`).join("") + `</div>`;
    if (q.type === "open") return `<textarea name="${id}" placeholder="Typ hier je antwoord in hele zinnen…"></textarea>`;
    if (q.type === "koppel") return `<table class="koppel">` + q.paren.map((p, i) =>
      `<tr><td><strong>${esc(p[0])}</strong></td><td><select name="${id}_${i}"><option value="">– kies –</option>` +
      q.keuzes.map(k => `<option value="${esc(k)}">${esc(k)}</option>`).join("") + `</select></td></tr>`).join("") + `</table>`;
    if (q.type === "volgorde") return `<p style="margin:4px 0;font-size:.9rem">Geef elke stap een nummer (1 = eerst).</p><table class="koppel">` +
      q.getoond.map(st => `<tr><td><select data-stap="${esc(st)}" name="${id}_v"><option value="">–</option>` +
        q.stappen.map((_, i) => `<option value="${i + 1}">${i + 1}</option>`).join("") + `</select></td><td>${esc(st)}</td></tr>`).join("") + `</table>`;
  }

  function toon(lijst) {
    actief = []; let html = "", nr = 0;
    for (const s of def.secties) {
      const vragen = lijst.filter(x => x.sectie === s.id);
      if (!vragen.length) continue;
      html += `<h2 class="sectie">${esc(s.titel)}</h2>`;
      for (const item of vragen) {
        const q = item.q, id = "q" + (++nr);
        actief.push({ ...item, id });
        html += `<div class="vraag" id="${id}"><h3><span class="nr">${nr}</span>${esc(q.v)}<span class="type">${TYPENAAM[q.type]}</span></h3>`;
        if (q.fig) html += `<div class="figuur">${figuren[q.fig]()}</div>`;
        html += invoer(q, id) + `<div class="fb"></div></div>`;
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
      const tekst = norm($("textarea", el).value);
      const res = q.groepen.map(g => ({ g, ok: tekst.length > 0 && g.woorden.some(w => tekst.includes(norm(w))) }));
      const n = res.filter(r => r.ok).length;
      score = n / q.groepen.length;
      html = `<div class="kop ${score === 1 ? "ok" : "nok"}">${score === 1 ? "✔ Alle begrippen gevonden!" : tekst ? `${n} van ${q.groepen.length} begrippen gevonden` : "✘ Niet beantwoord."}</div>
        <div>Deze begrippen moeten in je antwoord terugkomen:</div><ul>` +
        res.map(r => `<li class="${r.ok ? "ok" : "nok"}">${r.ok ? "✔" : "✘"} ${esc(r.g.naam)}</li>`).join("") + `</ul>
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
      const regels = [...el.querySelectorAll(`select[name="${id}_v"]`)].map(s => {
        const st = s.dataset.stap, juist = q.stappen.indexOf(st) + 1, ok = Number(s.value) === juist;
        if (ok) n++;
        return { st, juist, gekozen: s.value, ok };
      }).sort((a, b) => a.juist - b.juist);
      score = n / q.stappen.length;
      html = `<div class="kop ${score === 1 ? "ok" : "nok"}">${n} van ${q.stappen.length} stappen op de juiste plek</div><ol>` +
        regels.map(r => `<li class="${r.ok ? "ok" : "nok"}">${esc(r.st)} ${r.ok ? "✔" : `✘ (jij: ${esc(r.gekozen || "–")})`}</li>`).join("") +
        `</ol><div><strong>Uitleg:</strong> ${esc(q.uitleg)}</div>`;
    }
    if (q.bron) html += `<div class="bron">📖 Hier vind je de uitleg: ${esc(bronTekst(q.bron))}</div>`;
    $(".fb", el).innerHTML = `<div class="feedback ${score === 1 ? "goed" : score === 0 ? "fout" : "half"}">${html}</div>`;
    el.querySelectorAll("input,textarea,select").forEach(x => x.disabled = true);
    return score;
  }

  function beantwoord({ q, id }) {
    const el = $("#" + id);
    if (q.type === "mc") return !!$(`input[name="${id}"]:checked`, el);
    if (q.type === "open") return $("textarea", el).value.trim() !== "";
    return [...el.querySelectorAll("select")].every(s => s.value);
  }

  function nakijken() {
    const leeg = actief.filter(a => !beantwoord(a)).length;
    if (leeg && !confirm(`Je hebt ${leeg} vraag/vragen nog niet beantwoord. Toch nakijken?`)) return;
    let totaal = 0; const per = {};
    resultaat = actief.map(a => {
      const s = kijkNa(a); totaal += s;
      (per[a.sectie] ??= { s: 0, n: 0 }); per[a.sectie].s += s; per[a.sectie].n++;
      return { ...a, score: s };
    });
    const pct = Math.round(totaal / actief.length * 100);
    const cijfer = Math.round((1 + 9 * totaal / actief.length) * 10) / 10;
    const komma = x => String(Math.round(x * 10) / 10).replace(".", ",");
    $("#uitslag").innerHTML = `<div class="score">${pct}% · cijfer ${cijfer.toFixed(1).replace(".", ",")}</div>
      <div>${komma(totaal)} van ${actief.length} punten. Open, koppel- en volgordevragen tellen per onderdeel.</div>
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
    rng = zaai(code);
    const lijst = [];
    for (const s of def.secties) {
      if (!sectieIds.includes(s.id)) continue;
      let ow = schud(s.onderwerpen);
      if (max) ow = ow.slice(0, max);
      ow.forEach(o => lijst.push({ q: maak(o.varianten ? kies(o.varianten) : o), sectie: s.id }));
    }
    return lijst;
  }

  function start(definitie) {
    def = definitie;
    document.title = def.titel;
    if (def.kleur) document.documentElement.style.setProperty("--kleur", def.kleur);
    const fouten = controleer();
    const params = new URLSearchParams(location.search);
    const totaalOnderwerpen = def.secties.reduce((n, s) => n + s.onderwerpen.length, 0);
    document.body.innerHTML = `
      <header><h1>${esc(def.titel)}</h1>${def.ondertitel ? `<p>${esc(def.ondertitel)}</p>` : ""}</header>
      <main>
        ${fouten.length ? `<div class="blok fouten"><strong>Fouten in het vragenbestand:</strong><ul>${fouten.map(f => `<li>${esc(f)}</li>`).join("")}</ul></div>` : ""}
        <div class="blok" id="setup">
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
          <button id="start">Start de toets</button>
        </div>
        <div class="blok verborgen" id="info"></div>
        <div class="blok verborgen" id="uitslag"></div>
        <div id="toets"></div>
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
      history.replaceState(null, "", "?" + p);
      $("#setup").classList.add("verborgen");
      $("#info").innerHTML = `Toetscode: <span class="code">${code}</span>
        <button class="secundair" id="kopieer" style="padding:4px 10px;margin-left:10px">Kopieer link naar deze toets</button>
        <div style="font-size:.85rem;color:#555">Probleem met een vraag? Stuur deze link naar je docent. Wie hem opent, krijgt precies dezelfde toets.</div>`;
      $("#kopieer").onclick = () => navigator.clipboard.writeText(location.href).then(
        () => { $("#kopieer").textContent = "Link gekopieerd ✔"; },
        () => prompt("Kopieer deze link:", location.href));
      $("#info").classList.remove("verborgen");
      toon(stelSamen(code, ids, max));
    };
    $("#nakijken").onclick = nakijken;
    $("#foutOpnieuw").onclick = () => toon(resultaat.filter(r => r.score < 1).map(r => ({ q: r.q, sectie: r.sectie })));
    $("#opnieuw").onclick = () => {
      $("#toets").innerHTML = ""; $("#code").value = "";
      history.replaceState(null, "", location.pathname);
      ["#uitslag", "#knoppen", "#info"].forEach(s => $(s).classList.add("verborgen"));
      $("#setup").classList.remove("verborgen");
    };
    // Een gedeelde link start direct dezelfde toets.
    if (parseInt(params.get("code"), 10) > 0) $("#start").click();
  }

  return { start, figuur, marker, _stelSamen: stelSamen, _controleer: () => controleer() };
})();
