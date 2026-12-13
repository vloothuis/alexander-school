#!/usr/bin/env node
"use strict";
/*
 * Zet de toetsen van de statische versie om naar het rela-project in toetsen/.
 * Gebruik (vanuit de hoofdmap van de repo):
 *   node sail/omzetten/omzetten.js
 *
 * Het script laadt elk vragenbestand met een nagebootste Toets-engine, en schrijft:
 *  - entiteiten en relaties naar toetsen/entities en toetsen/relations;
 *  - figuren als SVG naar toetsen/custom/figuren;
 *  - voor toetsen met sommen: het sommen-script naar toetsen/custom/sommen.
 * Bestaande bestanden van een eerdere omzetting worden overschreven. Het script
 * wist geen entiteiten die een docent zelf heeft toegevoegd.
 */
const fs = require("fs");
const path = require("path");
const vm = require("vm");
const crypto = require("crypto");

const ROOT = path.resolve(__dirname, "../..");
const UIT = path.join(ROOT, "toetsen");

// Welke toetsen, met een korte naam en de periode.
const TOETSEN = [
  { map: "periode-2/bio", naam: "p2-bio", periode: "Periode 2", vak: "Biologie" },
  { map: "periode-2/aardrijkskunde", naam: "p2-aardrijkskunde", periode: "Periode 2", vak: "Aardrijkskunde" },
  { map: "periode-2/wiskunde", naam: "p2-wiskunde", periode: "Periode 2", vak: "Wiskunde" },
  { map: "periode-2/engels-woordjes", naam: "p2-engels-woordjes", periode: "Periode 2", vak: "Engels" },
  { map: "periode-2/engels-grammatica", naam: "p2-engels-grammatica", periode: "Periode 2", vak: "Engels" },
  { map: "periode-2/engels-werkwoorden", naam: "p2-engels-werkwoorden", periode: "Periode 2", vak: "Engels" },
  { map: "periode-2/frans", naam: "p2-frans", periode: "Periode 2", vak: "Frans" },
  { map: "periode-2/nederlands", naam: "p2-nederlands", periode: "Periode 2", vak: "Nederlands" },
  { map: "sjabloon", naam: "sjabloon", periode: "Voorbeeld", vak: "Voorbeeld" }
];

// De scripts van een toetspagina, in de volgorde van index.html, zonder de engine.
function scripts(map) {
  const html = fs.readFileSync(path.join(ROOT, map, "index.html"), "utf8");
  return [...html.matchAll(/<script src="([^"?]+)/g)].map(m => m[1]).filter(s => !s.includes("engine/"));
}

// marker() uit engine/toets.js, zodat figuren hetzelfde worden getekend.
const MARKER = `function marker(n, x, y, lx, ly) {
    return \`<line x1="\${x}" y1="\${y}" x2="\${lx}" y2="\${ly}" stroke="#222" stroke-width="1.2"/>
      <circle cx="\${x}" cy="\${y}" r="2.5" fill="#222"/>
      <circle cx="\${lx}" cy="\${ly}" r="11" fill="#fff" stroke="#222" stroke-width="1.5"/>
      <text x="\${lx}" y="\${ly + 4.5}" font-size="13" font-weight="bold" text-anchor="middle" font-family="sans-serif">\${n}</text>\`;
  }`;

function laad(map) {
  let def = null;
  const figuren = {};
  const Toets = { start: d => { def = d; }, figuur: (n, f) => { figuren[n] = f; } };
  const ctx = vm.createContext({ Toets, console, Math, JSON });
  vm.runInContext(MARKER + "; Toets.marker = marker;", ctx);
  const bronnen = scripts(map).map(s => fs.readFileSync(path.join(ROOT, map, s), "utf8"));
  // Bestanden delen const-namen (zoals W in hulp.js), dus samen in één script.
  vm.runInContext(bronnen.join("\n;\n"), ctx, { filename: map });
  if (!def) throw new Error(`${map}: Toets.start is niet aangeroepen`);
  return { def, figuren, bronnen };
}

// Vaste ids, zodat een tweede omzetting dezelfde bestanden overschrijft.
function id(prefix, ...delen) {
  const h = crypto.createHash("sha256").update(delen.join("\u0000")).digest();
  return prefix + BigInt("0x" + h.subarray(0, 8).toString("hex")).toString(36).slice(0, 6).toUpperCase();
}

// YAML die rela leest: elke tekst als JSON-string (geldige YAML).
function yaml(obj, inspring = "") {
  let s = "";
  for (const [k, v] of Object.entries(obj)) {
    if (v === undefined || v === null || (Array.isArray(v) && !v.length)) continue;
    if (Array.isArray(v)) {
      s += `${inspring}${k}:\n`;
      for (const x of v) {
        if (x && typeof x === "object") {
          const regels = yaml(x, inspring + "    ").split("\n").filter(Boolean);
          s += `${inspring}  - ${regels[0].trimStart()}\n` + regels.slice(1).map(r => r + "\n").join("");
        } else s += `${inspring}  - ${JSON.stringify(x)}\n`;
      }
    } else s += `${inspring}${k}: ${JSON.stringify(v)}\n`;
  }
  return s;
}

function schrijf(rel, inhoud) {
  const p = path.join(UIT, rel);
  fs.mkdirSync(path.dirname(p), { recursive: true });
  fs.writeFileSync(p, inhoud);
}

function entiteit(type, map, eid, props) {
  schrijf(`entities/${map}/${eid}.md`, `---\nid: ${eid}\ntype: ${type}\n${yaml(props)}---\n`);
}

function relatie(van, rel, naar) {
  schrijf(`relations/${van}--${rel}--${naar}.md`, `---\nfrom: ${van}\nrelation: ${rel}\nto: ${naar}\n---\n`);
}

// Een woord van een open vraag: | is het scheidingsteken, een spatie aan de rand wordt _.
function woord(w, waar) {
  if (w.includes("|") || /^_|_$/.test(w)) throw new Error(`${waar}: woord ${JSON.stringify(w)} bevat | of begint of eindigt met _`);
  return w.replace(/^\s/, "_").replace(/\s$/, "_");
}

function vorm(j, waar) {
  const lijst = [].concat(j);
  lijst.forEach(x => { if (String(x).includes("|")) throw new Error(`${waar}: vorm ${JSON.stringify(x)} bevat |`); });
  return lijst.map(String).join("|");
}

function svgBestand(naam, svg) {
  const s = String(svg).trim();
  const metNs = s.includes("xmlns=") ? s : s.replace(/^<svg\b/, '<svg xmlns="http://www.w3.org/2000/svg"');
  schrijf(`custom/figuren/${naam}.svg`, metNs + "\n");
}

function vraagProps(q, t, waar, fig) {
  const p = { soort: q.type, tekst: q.v, bron: q.bron, uitleg: typeof q.uitleg === "string" ? q.uitleg : undefined, spelling: q.spelling, hint: q.hint };
  if (q.fig) p.figuur = fig(q.fig);
  switch (q.type) {
    case "mc": Object.assign(p, { juist: String(q.juist), fout: q.fout.map(f => ({ tekst: String(f) })), aantal: q.aantal }); break;
    case "open": Object.assign(p, { model: q.model, groepen: q.groepen.map(g => ({ naam: g.naam, woorden: g.woorden.map(w => woord(w, waar)).join("|"), spelling: g.spelling })) }); break;
    case "koppel": Object.assign(p, { paren: q.paren.map(([l, r]) => ({ links: String(l), rechts: String(r) })), aantal: q.aantal }); break;
    case "volgorde": Object.assign(p, { stappen: q.stappen.map(x => ({ tekst: String(x) })) }); break;
    case "vervoeg": Object.assign(p, { vakjes: q.vakjes.map(k => ({ voor: k.voor, juist: vorm(k.juist, waar), na: k.na })) }); break;
    case "label":
      Object.assign(p, { wat: q.wat, vraagnummers: q.vraag && q.vraag.join(", "),
        labels: Object.entries(q.labels).map(([n, naam]) => ({ nummer: Number(n), naam, uitleg: q.uitleg && q.uitleg[naam.replace(/^(de|het) /, "")] })) });
      delete p.uitleg;
      break;
    case "som": p.generator = waar; break;
    default: throw new Error(`${waar}: onbekend type ${q.type}`);
  }
  return p;
}

function zetOm(t, volgorde) {
  const { def, figuren, bronnen } = laad(t.map);
  const toetsId = id("TS-", t.naam);
  const gebruikt = new Set();
  const fig = naam => {
    if (!figuren[naam]) throw new Error(`${t.naam}: figuur ${naam} bestaat niet`);
    const bestand = `${t.naam}-${naam}`;
    if (!gebruikt.has(bestand)) { svgBestand(bestand, figuren[naam]()); gebruikt.add(bestand); }
    return bestand;
  };
  let sommen = 0;
  const heeftSommen = def.secties.some(s => s.onderwerpen.some(o => (o.varianten || [o]).some(q => q.type === "som")));
  entiteit("toets", "toetsen", toetsId, {
    titel: def.titel, ondertitel: def.ondertitel, periode: t.periode, vak: t.vak, kleur: def.kleur, spelling: def.spelling, volgorde,
    script: heeftSommen ? t.naam : undefined, tekens: def.tekens ? def.tekens.join(" ") : undefined,
    bronnen: Object.entries(def.bronnen || {}).map(([sleutel, tekst]) => ({ sleutel, tekst }))
  });
  const onderdelen = {};
  def.secties.forEach((s, si) => {
    const oid = id("OD-", t.naam, s.id);
    onderdelen[s.id] = oid;
    entiteit("onderdeel", "onderdelen", oid, { titel: s.titel, sleutel: s.id, volgorde: si + 1 });
    relatie(oid, "in_toets", toetsId);
    s.onderwerpen.forEach((o, oi) => {
      const varianten = o.varianten || [o];
      varianten.forEach((q, vi) => {
        const sleutel = o.varianten ? `${s.id}.${oi + 1}.${vi + 1}` : `${s.id}.${oi + 1}`;
        if (q.type === "som") sommen++;
        const props = vraagProps(q, t, sleutel, fig);
        props.onderwerp = o.varianten ? `${s.id}-${oi + 1}` : undefined;
        props.volgorde = (oi + 1) * 10 + vi;
        const vid = id("VR-", t.naam, sleutel);
        entiteit("vraag", "vragen", vid, props);
        relatie(vid, "in_onderdeel", oid);
      });
    });
  });
  (def.begrippen || []).forEach((b, bi) => {
    const bid = id("BG-", t.naam, String(bi), b.term);
    let figuur;
    if (b.svg) { figuur = `${t.naam}-begrip-${bi + 1}`; svgBestand(figuur, b.svg); }
    entiteit("begrip", "begrippen", bid, { term: b.term, uitleg: b.uitleg, bron: b.bron, figuur, volgorde: bi + 1 });
    relatie(bid, "begrip_van", toetsId);
    if (b.sectie && onderdelen[b.sectie]) relatie(bid, "bij_onderdeel", onderdelen[b.sectie]);
  });
  if (sommen) {
    // Het sommen-script: de oorspronkelijke bestanden. De server leest er alleen de
    // sommen uit (Toets.start registreert ze onder dezelfde sleutels als hierboven).
    schrijf(`custom/sommen/${t.naam}.js`, `/* Omgezet uit ${t.map}. Alleen de sommen (type "som") worden gebruikt;\n   de andere vragen staan in rela. */\n` + bronnen.join("\n;\n"));
  }
  console.log(`${t.naam}: ${def.secties.length} onderdelen, ${(def.begrippen || []).length} begrippen, ${sommen} sommen`);
}

TOETSEN.forEach((t, i) => zetOm(t, i + 1));
