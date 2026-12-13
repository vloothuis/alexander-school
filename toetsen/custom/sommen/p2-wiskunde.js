/* Omgezet uit periode-2/wiskunde. Alleen de sommen (type "som") worden gebruikt;
   de andere vragen staan in rela. */
"use strict";
/*
 * Hulpfuncties voor de wiskundesommen: getallen en formules netjes schrijven,
 * en figuren (assenstelsel, driehoeken, tabellen) als SVG tekenen.
 * Alle tekst in de SVG bestaat uit getallen en letters die we zelf kiezen.
 */
const W = (() => {
  const rond = (x, d = 6) => Math.round(x * 10 ** d) / 10 ** d;
  // Getal met komma en echt minteken: -1.5 -> "−1,5"
  const g = x => String(rond(x)).replace(".", ",").replace("-", "−");
  // Getal vóór een letter: 1 -> "", -1 -> "−", 0.5 -> "½"
  const coef = a => a === 1 ? "" : a === -1 ? "−" : a === 0.5 ? "½" : a === -0.5 ? "−½" : g(a);
  // poly([[2, "x²"], [-6, "x"], [0, ""]]) -> "2x² − 6x"
  function poly(termen) {
    let s = "";
    for (const [c, v] of termen) {
      if (!c) continue;
      const t = v ? coef(Math.abs(c)) + v : g(Math.abs(c));
      s += s ? (c < 0 ? " − " : " + ") + t : (c < 0 ? "−" : "") + t;
    }
    return s || "0";
  }
  const plus = c => c ? (c < 0 ? ` − ${g(-c)}` : ` + ${g(c)}`) : "";
  const haakje = p => p === 0 ? "x" : p > 0 ? `(x − ${g(p)})` : `(x + ${g(-p)})`;
  const tussen = x => x < 0 ? `(${g(x)})` : g(x); // negatief getal in een berekening tussen haakjes
  const punt = (x, y) => Number.isInteger(rond(x)) && Number.isInteger(rond(y)) ? `(${g(x)}, ${g(y)})` : `(${g(x)}; ${g(y)})`;
  const isKwadraat = n => Number.isInteger(Math.sqrt(n));
  const wortel = n => isKwadraat(n) ? g(Math.sqrt(n)) : `√${n}`;

  /* ---------- assenstelsel met grafieken ---------- */
  // fns: [{ f, kleur, naam }], punten: [[x, y, tekst]]
  function assen({ x: [x0, x1], y: [y0, y1], fns = [], punten = [], vert = [] }) {
    const s = Math.min(320 / (x1 - x0), 300 / (y1 - y0)), pad = 22;
    const B = (x1 - x0) * s + 2 * pad, H = (y1 - y0) * s + 2 * pad;
    const X = x => pad + (x - x0) * s, Y = y => pad + (y1 - y) * s;
    const stap = Math.max(x1 - x0, y1 - y0) > 12 ? 2 : 1;
    const id = "k" + Math.floor(Math.random() * 1e9);
    let o = `<svg viewBox="0 0 ${rond(B, 1)} ${rond(H, 1)}" width="${Math.round(B * 1.15)}" role="img" aria-label="Assenstelsel">
      <defs><clipPath id="${id}"><rect x="${pad}" y="${pad}" width="${rond(B - 2 * pad, 1)}" height="${rond(H - 2 * pad, 1)}"/></clipPath></defs><g stroke="#ddd" stroke-width="1">`;
    for (let x = Math.ceil(x0); x <= x1; x++) o += `<line x1="${X(x)}" y1="${pad}" x2="${X(x)}" y2="${H - pad}"/>`;
    for (let y = Math.ceil(y0); y <= y1; y++) o += `<line x1="${pad}" y1="${Y(y)}" x2="${B - pad}" y2="${Y(y)}"/>`;
    o += `</g><g stroke="#333" stroke-width="1.5"><line x1="${pad - 6}" y1="${Y(0)}" x2="${B - pad + 8}" y2="${Y(0)}"/><line x1="${X(0)}" y1="${H - pad + 6}" x2="${X(0)}" y2="${pad - 8}"/></g>
      <g font-family="sans-serif" font-size="11" fill="#333">
      <text x="${B - pad + 6}" y="${Y(0) - 6}" font-style="italic">x</text><text x="${X(0) + 6}" y="${pad - 6}" font-style="italic">y</text>`;
    for (let x = Math.ceil(x0 / stap) * stap; x <= x1; x += stap) if (x) o += `<text x="${X(x)}" y="${Y(0) + 14}" text-anchor="middle">${g(x)}</text>`;
    for (let y = Math.ceil(y0 / stap) * stap; y <= y1; y += stap) if (y) o += `<text x="${X(0) - 5}" y="${Y(y) + 4}" text-anchor="end">${g(y)}</text>`;
    o += `<text x="${X(0) - 5}" y="${Y(0) + 14}" text-anchor="end">0</text></g><g clip-path="url(#${id})" fill="none" stroke-width="2.5">`;
    for (const { f, kleur = "#b03a2e" } of fns) {
      const d = [];
      for (let i = 0; i <= 240; i++) { const x = x0 + (x1 - x0) * i / 240, y = f(x); d.push(`${rond(X(x), 1)},${rond(Y(Math.max(y0 - 50, Math.min(y1 + 50, y))), 1)}`); }
      o += `<polyline stroke="${kleur}" points="${d.join(" ")}"/>`;
    }
    o += `</g>` + vert.map(x => `<line x1="${X(x)}" y1="${pad}" x2="${X(x)}" y2="${H - pad}" stroke="#2f6fb0" stroke-width="2" stroke-dasharray="5 4"/>`).join("");
    for (const [x, y, t] of punten) o += `<circle cx="${X(x)}" cy="${Y(y)}" r="3.5" fill="#222"/>` +
      (t ? `<text x="${X(x) + 6}" y="${Y(y) - 6}" font-family="sans-serif" font-size="12">${t}</text>` : "");
    return o + `</svg>`;
  }
  // Bereik voor een parabool met top (p, q): de top en de assen zijn altijd te zien.
  function bereikParabool(a, p, q) {
    const x = [Math.min(Math.floor(p - 4), -1), Math.max(Math.ceil(p + 4), 1)];
    const y = a > 0 ? [Math.min(Math.floor(q - 1), -1), Math.max(Math.ceil(q + 7), 1)] : [Math.min(Math.floor(q - 7), -1), Math.max(Math.ceil(q + 1), 1)];
    return { x, y };
  }

  /* ---------- figuur met punten en lijnen (driehoeken, huis) ---------- */
  // punten: { A: [x, y] }, lijnen: [["A","B"]], vlak: ["A","B","C"], maten: [["A","B","5"]],
  // haak: [["A","B","C"]] = rechte hoek bij A tussen AB en AC, stippel: [["E","F"]]
  function figuur({ punten, lijnen = [], vlak = null, maten = [], haak = [], stippel = [], nadruk = [], namen = true }) {
    const ps = Object.values(punten);
    const minX = Math.min(...ps.map(p => p[0])), maxX = Math.max(...ps.map(p => p[0]));
    const minY = Math.min(...ps.map(p => p[1])), maxY = Math.max(...ps.map(p => p[1]));
    const pad = 34 + Math.max(0, ...maten.map(m => String(m[2]).length - 3)) * 6.5;
    const s = Math.min(280 / (maxX - minX || 1), 200 / (maxY - minY || 1));
    const B = (maxX - minX) * s + 2 * pad, H = (maxY - minY) * s + 2 * pad;
    const P = n => [pad + (punten[n][0] - minX) * s, pad + (maxY - punten[n][1]) * s];
    const mx = ps.reduce((t, p) => t + pad + (p[0] - minX) * s, 0) / ps.length, my = ps.reduce((t, p) => t + pad + (maxY - p[1]) * s, 0) / ps.length;
    const weg = ([x, y], afst) => { const dx = x - mx, dy = y - my, l = Math.hypot(dx, dy) || 1; return [x + dx / l * afst, y + dy / l * afst]; };
    let o = `<svg viewBox="0 0 ${rond(B, 1)} ${rond(H, 1)}" width="${Math.round(B * 1.2)}" role="img" aria-label="Figuur">`;
    if (vlak) o += `<polygon points="${vlak.map(n => P(n).map(v => rond(v, 1)).join(",")).join(" ")}" fill="#fbe9e1"/>`;
    o += `<g stroke="#b03a2e" stroke-width="2.2" stroke-linejoin="round">` + lijnen.map(([a, b]) => `<line x1="${rond(P(a)[0], 1)}" y1="${rond(P(a)[1], 1)}" x2="${rond(P(b)[0], 1)}" y2="${rond(P(b)[1], 1)}"/>`).join("") + `</g>`;
    o += `<g stroke="#2f6fb0" stroke-width="5" stroke-linecap="round">` + nadruk.map(([a, b]) => `<line x1="${rond(P(a)[0], 1)}" y1="${rond(P(a)[1], 1)}" x2="${rond(P(b)[0], 1)}" y2="${rond(P(b)[1], 1)}"/>`).join("") + `</g>`;
    o += `<g stroke="#555" stroke-width="1.5" stroke-dasharray="3 3">` + stippel.map(([a, b]) => `<line x1="${rond(P(a)[0], 1)}" y1="${rond(P(a)[1], 1)}" x2="${rond(P(b)[0], 1)}" y2="${rond(P(b)[1], 1)}"/>`).join("") + `</g>`;
    for (const [v, a, b] of haak) {
      const V = P(v), eenh = n => { const Q = P(n), l = Math.hypot(Q[0] - V[0], Q[1] - V[1]); return [(Q[0] - V[0]) / l * 11, (Q[1] - V[1]) / l * 11]; };
      const u = eenh(a), w = eenh(b);
      o += `<polyline fill="none" stroke="#555" stroke-width="1.3" points="${rond(V[0] + u[0], 1)},${rond(V[1] + u[1], 1)} ${rond(V[0] + u[0] + w[0], 1)},${rond(V[1] + u[1] + w[1], 1)} ${rond(V[0] + w[0], 1)},${rond(V[1] + w[1], 1)}"/>`;
    }
    o += `<g font-family="sans-serif" font-size="14" fill="#222">`;
    if (namen) for (const n of Object.keys(punten)) { const [x, y] = weg(P(n), 14); o += `<text x="${rond(x, 1)}" y="${rond(y + 5, 1)}" text-anchor="middle" font-style="italic">${n}</text>`; }
    for (const [a, b, t] of maten) {
      const A = P(a), C = P(b), m = [(A[0] + C[0]) / 2, (A[1] + C[1]) / 2];
      let nx = -(C[1] - A[1]), ny = C[0] - A[0]; const l = Math.hypot(nx, ny) || 1; nx /= l; ny /= l;
      if ((m[0] + nx - mx) ** 2 + (m[1] + ny - my) ** 2 < (m[0] - nx - mx) ** 2 + (m[1] - ny - my) ** 2) { nx = -nx; ny = -ny; }
      const af = 13 + Math.abs(nx) * String(t).length * 3.4; // lange tekst naast een schuine of verticale lijn verder weg
      o += `<text x="${rond(m[0] + nx * af, 1)}" y="${rond(m[1] + ny * af + 5, 1)}" text-anchor="middle" fill="#b03a2e">${t}</text>`;
    }
    return o + `</g></svg>`;
  }

  // Rechthoekige driehoek met rechte hoek bij namen[0], rechthoekszijden p (naar namen[1]) en q (naar namen[2]).
  // Draait de driehoek in een willekeurige stand. maten: { "01": "5", "02": "?", "12": "13" }
  function rechthoekig(h, namen, p, q, maten) {
    const hoek = h.kies([0, 90, 180, 270]) * Math.PI / 180 + (h.getal(0, 1) ? 0.3 : 0), spiegel = h.getal(0, 1) ? -1 : 1;
    const draai = ([x, y]) => [x * Math.cos(hoek) - y * spiegel * Math.sin(hoek), x * Math.sin(hoek) + y * spiegel * Math.cos(hoek)];
    const punten = { [namen[0]]: [0, 0], [namen[1]]: draai([p, 0]), [namen[2]]: draai([0, q]) };
    return figuur({ punten, lijnen: [[namen[0], namen[1]], [namen[1], namen[2]], [namen[2], namen[0]]], vlak: [...namen],
      haak: [[namen[0], namen[1], namen[2]]], maten: Object.entries(maten).map(([k, t]) => [namen[k[0]], namen[k[1]], t]) });
  }

  /* ---------- tabel ---------- */
  function tabel(rijen) {
    const k = 52, r = 30, B = rijen[0].length * k, H = rijen.length * r;
    let o = `<svg viewBox="0 0 ${B + 2} ${H + 2}" width="${B * 1.2}" role="img" aria-label="Tabel"><g font-family="sans-serif" font-size="14" text-anchor="middle">`;
    rijen.forEach((rij, i) => rij.forEach((c, j) => {
      o += `<rect x="${1 + j * k}" y="${1 + i * r}" width="${k}" height="${r}" fill="${j === 0 ? "#eef4e6" : "#fff"}" stroke="#999"/>` +
        `<text x="${1 + j * k + k / 2}" y="${1 + i * r + 20}" ${j === 0 ? 'font-style="italic" font-weight="bold"' : ""}>${c}</text>`;
    }));
    return o + `</g></svg>`;
  }

  return { rond, g, coef, poly, plus, haakje, tussen, punt, isKwadraat, wortel, assen, bereikParabool, figuur, rechthoekig, tabel };
})();

;
"use strict";
/*
 * Wiskunde periode 2: H3 Verbanden (3.1-3.3) en H5 De stelling van Pythagoras (5.1-5.2).
 * Bijna alle vragen zijn sommen ("type: som"): een functie kiest elke keer andere, nette getallen.
 * In de toets vult de leerling getallen in. In de oefenmodus wordt een deel meerkeuze.
 */
(() => {
const { g, coef, poly, plus, haakje, tussen, punt, isKwadraat, wortel, assen, bereikParabool, figuur, rechthoekig, tabel, rond } = W;
const mc = (h) => h.oefen && h.getal(0, 1) === 1; // in de oefenmodus de helft meerkeuze
const NAMEN = ["ABC", "KLM", "PQR", "DEF", "XYZ", "STU"];
const TRIPELS = [[3, 4, 5], [5, 12, 13], [8, 15, 17], [7, 24, 25], [6, 8, 10], [9, 12, 15], [12, 16, 20], [20, 21, 29]];
// Vaste figuren voor de flashcards.
const DRIEHOEK = { A: [0, 0], B: [4, 0], C: [0, 3] }, ZIJDEN = [["A", "B"], ["B", "C"], ["C", "A"]];
const driehoekKaart = (nadruk, maten) => figuur({ punten: DRIEHOEK, lijnen: ZIJDEN, vlak: ["A", "B", "C"], haak: [["A", "B", "C"]], nadruk, maten, namen: false });
const KAART = {
  rhz: driehoekKaart([["A", "B"], ["A", "C"]], [["A", "B", "rechthoekszijde"], ["A", "C", "rechthoekszijde"]]),
  schuin: driehoekKaart([["B", "C"]], [["B", "C", "schuine zijde"]]),
  pyth: driehoekKaart([], [["A", "B", "a"], ["A", "C", "b"], ["B", "C", "c"]]),
  lijn: assen({ x: [-3, 4], y: [-1, 4], fns: [{ f: x => 0.5 * x + 1 }], punten: [[0, 1, "(0, b)"], [2, 2, ""]] }),
  rc: assen({ x: [-3, 4], y: [-1, 4], fns: [{ f: x => 0.5 * x + 1 }], punten: [[0, 1, ""], [2, 2, "+2 → +1"]] }),
  evenredig: assen({ x: [-2, 4], y: [-2, 5], fns: [{ f: x => 1.5 * x }], punten: [[0, 0, "O"]] }),
  dal: assen({ x: [-2, 4], y: [-5, 5], fns: [{ f: x => x * x - 2 * x - 3 }], punten: [[1, -4, "top"]] }),
  berg: assen({ x: [-2, 4], y: [-2, 5], fns: [{ f: x => -((x - 1) ** 2) + 4 }], punten: [[1, 4, "top"]] }),
  as: assen({ x: [-2, 4], y: [-5, 5], fns: [{ f: x => x * x - 2 * x - 3 }], vert: [1], punten: [[1, -4, "x = 1"]] }),
  topvorm: assen({ x: [-1, 5], y: [-1, 6], fns: [{ f: x => (x - 2) ** 2 + 1 }], punten: [[2, 1, "(p, q)"]] }),
  nulvorm: assen({ x: [-3, 5], y: [-4, 5], fns: [{ f: x => -0.5 * (x + 2) * (x - 3) }], punten: [[-2, 0, "(m, 0)"], [3, 0, "(n, 0)"]] }),
  hulplijn: figuur({ punten: { A: [0, 0], B: [4, 0], C: [2, 4], D: [2, 0] }, lijnen: [["A", "B"], ["B", "C"], ["C", "A"]], vlak: ["A", "B", "C"],
    nadruk: [["C", "D"]], haak: [["D", "B", "C"]], maten: [["C", "D", "hulplijn"]] })
};
const afgerond = (x, d) => ({ juist: rond(x, d), marge: 0.5 * 10 ** -d + 1e-9, toon: g(rond(x, d)) });

Toets.start({
  titel: "Oefentoets Wiskunde periode 2",
  ondertitel: "Verbanden en de stelling van Pythagoras",
  kleur: "#9c3b2b",
  bronnen: {
    lin: "Boek H3 §3.1 Lineaire verbanden",
    kwad: "Boek H3 §3.2 Kwadratische verbanden (blz. 72)",
    vorm: "Boek H3 §3.3 Kwadratische vormen (blz. 76)",
    pyth: "Boek H5 §5.1 De stelling van Pythagoras (blz. 124)",
    toep: "Boek H5 §5.2 Toepassingen in het platte vlak"
  },
  begrippen: [
    { term: "lineair verband", svg: KAART.lijn, uitleg: "Verband met een rechte lijn als grafiek. In een tabel is de toe- of afname steeds gelijk. Formule: y = ax + b.", sectie: "lin", bron: "lin" },
    { term: "richtingscoëfficiënt", svg: KAART.rc, uitleg: "Het getal a in y = ax + b. Bij a > 0 loopt de lijn omhoog, bij a < 0 omlaag. Zoveel wordt y groter als x 1 groter wordt.", sectie: "lin", bron: "lin" },
    { term: "startgetal", svg: KAART.lijn, uitleg: "Het getal b in y = ax + b: de y-coördinaat van het snijpunt met de y-as.", sectie: "lin", bron: "lin" },
    { term: "recht evenredig verband", svg: KAART.evenredig, uitleg: "Wordt x k keer zo groot, dan wordt y ook k keer zo groot. Formule y = cx; de grafiek is een lijn door de oorsprong.", sectie: "lin", bron: "lin" },
    { term: "evenredigheidsconstante", uitleg: "Het getal c in y = cx. Het is de verhouding y : x, en gelijk aan de richtingscoëfficiënt.", sectie: "lin", bron: "lin" },
    { term: "verhoudingstabel", uitleg: "Tabel waarin de verhouding tussen de getallen in een kolom steeds gelijk is. Je mag een kolom vermenigvuldigen of delen, en kolommen optellen of aftrekken.", sectie: "lin", bron: "lin" },
    { term: "kwadratische formule", uitleg: "Formule van de vorm y = ax² + bx + c, met a ongelijk aan 0.", sectie: "kwad", bron: "kwad" },
    { term: "parabool", svg: KAART.dal, uitleg: "De grafiek van een kwadratisch verband.", sectie: "kwad", bron: "kwad" },
    { term: "dalparabool", svg: KAART.dal, uitleg: "Parabool met a > 0. De top is het laagste punt.", sectie: "kwad", bron: "kwad" },
    { term: "bergparabool", svg: KAART.berg, uitleg: "Parabool met a < 0. De top is het hoogste punt.", sectie: "kwad", bron: "kwad" },
    { term: "top van een parabool", svg: KAART.dal, uitleg: "Het punt waar de parabool de kleinste of grootste waarde bereikt. x_top = −b / 2a; y_top vind je door x_top in te vullen.", sectie: "kwad", bron: "kwad" },
    { term: "symmetrieas", svg: KAART.as, uitleg: "Verticale lijn door de top van de parabool. Vergelijking: x = x_top.", sectie: "kwad", bron: "kwad" },
    { term: "y = a(x − p)² + q", svg: KAART.topvorm, uitleg: "Kwadratische vorm waaruit je de top direct afleest: de top is (p, q).", sectie: "vorm", bron: "vorm" },
    { term: "y = a(x − m)(x − n)", svg: KAART.nulvorm, uitleg: "Kwadratische vorm waaruit je de snijpunten met de x-as direct afleest: (m, 0) en (n, 0). De top ligt midden tussen m en n.", sectie: "vorm", bron: "vorm" },
    { term: "rechthoekszijden", svg: KAART.rhz, uitleg: "De twee zijden die grenzen aan de rechte hoek van een rechthoekige driehoek.", sectie: "pyth", bron: "pyth" },
    { term: "schuine zijde (hypotenusa)", svg: KAART.schuin, uitleg: "De zijde tegenover de rechte hoek. Altijd de langste zijde.", sectie: "pyth", bron: "pyth" },
    { term: "stelling van Pythagoras", svg: KAART.pyth, uitleg: "In een rechthoekige driehoek geldt a² + b² = c², met a en b de rechthoekszijden en c de schuine zijde.", sectie: "pyth", bron: "pyth" },
    { term: "hulplijn", svg: KAART.hulplijn, uitleg: "Extra lijn die je tekent om een rechthoekige driehoek zichtbaar te maken, bijvoorbeeld de hoogte in een gelijkbenige driehoek.", sectie: "toep", bron: "toep" }
  ],
  secties: [
    /* ======================= 3.1 Lineaire verbanden ======================= */
    { id: "lin", titel: "3.1 Lineaire verbanden", onderwerpen: [
      { type: "som", sleutel: "lin.1", bron: "lin", maak(h) { // recht evenredig: formule opstellen
        const c = h.kies([0.5, 1.5, 2, 2.5, 3, 3.5, 4, 5, 6, 0.75]), x = h.getal(2, 9), y = c * x;
        const v = `Gegeven is dat y recht evenredig is met x. Bij x = ${x} hoort y = ${g(y)}. Stel een formule op voor dit verband.`;
        const uitwerking = ["Recht evenredig, dus y = c · x", `c = y : x = ${g(y)} : ${x} = ${g(c)}`, `y = ${coef(c)}x`];
        if (mc(h)) return { type: "mc", v, juist: `y = ${coef(c)}x`, fout: [`y = ${g(y)}x`, `y = x + ${g(y - x)}`, `y = ${coef(c)}x + ${x}`],
          uitleg: `Bij een recht evenredig verband is y = c · x met c = y : x = ${g(c)}.`, uitwerking };
        return { v, vakjes: [{ voor: "y =", na: "· x", juist: c }], uitwerking };
      } },
      { type: "som", sleutel: "lin.2", bron: "lin", maak(h) { // lijn door twee snijpunten met de assen
        const a = h.kies([-0.5, -1, -1.5, -2, -3, 0.5, 1, 2]);
        let p = h.getal(2, 8) * h.kies([1, -1]); if (!Number.isInteger(a * p)) p *= 2;
        const b = -a * p;
        const v = `Stel een formule op van de lijn die de y-as snijdt in (0, ${g(b)}) en de x-as in (${g(p)}, 0).`;
        const uitwerking = [`Startgetal: b = ${g(b)}`, `a = toename y : toename x = (0 − ${tussen(b)}) : (${g(p)} − 0) = ${g(a)}`, `y = ${poly([[a, "x"], [b, ""]])}`];
        if (mc(h)) return { type: "mc", v, juist: `y = ${poly([[a, "x"], [b, ""]])}`, uitwerking, uitleg: `Het startgetal is ${g(b)} en de richtingscoëfficiënt is ${g(a)}.`,
          fout: [`y = ${poly([[-a, "x"], [b, ""]])}`, `y = ${poly([[a, "x"], [p, ""]])}`, `y = ${poly([[b, "x"], [a, ""]])}`] };
        return { v, vakjes: [{ voor: "y =", na: "x +", juist: a }, { juist: b }], uitwerking,
          hint: "Is het startgetal negatief? Typ dan een min, bijvoorbeeld −3. Een komma of breuk mag ook." };
      } },
      { type: "som", sleutel: "lin.3", bron: "lin", maak(h) { // formule uit tabel
        const a = h.kies([-3, -2, -1, -0.5, 0.5, 1.5, 2, 3]), b = h.getal(-5, 5) || 4;
        const xs = [-1, 0, 1, 2, 3];
        return { v: "Hieronder staat de tabel van een lineair verband. Stel de formule op.",
          svg: tabel([["x", ...xs.map(g)], ["y", ...xs.map(x => g(a * x + b))]]),
          vakjes: [{ voor: "y =", na: "x +", juist: a }, { juist: b }],
          hint: "Is het startgetal negatief? Typ dan een min. Een komma of breuk mag ook.",
          uitwerking: [`Bij x = 0 hoort y = ${g(b)}, dus b = ${g(b)}`, `Als x 1 groter wordt, wordt y steeds ${g(a)} ${a < 0 ? "(dus kleiner)" : "groter"}, dus a = ${g(a)}`, `y = ${poly([[a, "x"], [b, ""]])}`] };
      } },
      { type: "som", sleutel: "lin.4", bron: "lin", maak(h) { // formule bij grafiek
        const a = h.kies([-2, -1, -0.5, 0.5, 1, 2, 1.5, -1.5]), b = h.getal(-3, 3);
        const v = "Hieronder zie je de grafiek van een lineair verband. Lees de richtingscoëfficiënt en het startgetal af.";
        const svg = assen({ x: [-5, 5], y: [-5, 5], fns: [{ f: x => a * x + b }], punten: [[0, b, ""], [2, 2 * a + b, ""]] });
        const uitwerking = [`De lijn snijdt de y-as in (0, ${g(b)}), dus b = ${g(b)}`, `Van x = 0 naar x = 2 gaat y van ${g(b)} naar ${g(2 * a + b)}: dat is ${g(2 * a)} per 2, dus a = ${g(a)}`, `y = ${poly([[a, "x"], [b, ""]])}`];
        if (mc(h)) return { type: "mc", v: "Welke formule hoort bij deze grafiek?", svg, uitwerking, juist: `y = ${poly([[a, "x"], [b, ""]])}`, uitleg: `Startgetal ${g(b)}, richtingscoëfficiënt ${g(a)}.`,
          fout: [`y = ${poly([[-a, "x"], [b, ""]])}`, `y = ${poly([[a, "x"], [-b, ""]])}`, `y = ${poly([[b || 1, "x"], [a, ""]])}`] };
        return { v, svg, vakjes: [{ voor: "a =", juist: a }, { voor: "b =", juist: b }], uitwerking };
      } },
      { type: "som", sleutel: "lin.5", bron: "lin", maak(h) { // verhoudingstabel
        const ctx = h.kies([
          { wie: "Een vliegtuig vliegt", per: [750, 800, 850, 900], e1: "uur", e2: "km" },
          { wie: "Een auto rijdt", per: [60, 75, 80, 90, 100], e1: "uur", e2: "km" },
          { wie: "Er stroomt water in een vijver", per: [12, 15, 18, 24, 25], e1: "minuten", e2: "liter" }]);
        const c = h.kies(ctx.per), t1 = h.getal(2, 9); let t2 = h.getal(2, 15); if (t2 === t1) t2 = t1 + 3;
        const v = `${ctx.wie} met een constante snelheid. Na ${t1} ${ctx.e1} is dat ${c * t1} ${ctx.e2}. Hoeveel ${ctx.e2} is dat na ${t2} ${ctx.e1}?`;
        const uitwerking = [`${t1} ${ctx.e1} → ${c * t1} ${ctx.e2}`, `: ${t1} → 1 → ${c} ${ctx.e2}`, `× ${t2} → ${t2} ${ctx.e1} → ${c * t2} ${ctx.e2}`];
        if (mc(h)) return { type: "mc", v, juist: `${c * t2} ${ctx.e2}`, fout: [`${c * t1 + t2 - t1} ${ctx.e2}`, `${c * (t2 + 1)} ${ctx.e2}`, `${c * t1 * t2} ${ctx.e2}`],
          uitleg: `Eerst delen door ${t1} (dat geeft ${c} per 1), dan vermenigvuldigen met ${t2}.`, uitwerking };
        return { v, vakjes: [{ juist: c * t2, na: ctx.e2 }], uitwerking };
      } },
      { type: "som", sleutel: "lin.6", bron: "lin", maak(h) { // recht evenredig of niet?
        const c = h.kies([2, 3, 4, 1.5, 2.5, 5]), b = h.getal(0, 1) ? 0 : h.kies([-3, -2, 1, 2, 3]);
        const xs = [1, 2, 3, 4, 6];
        return { type: "mc", v: "Is y recht evenredig met x in deze tabel?", svg: tabel([["x", ...xs.map(g)], ["y", ...xs.map(x => g(c * x + b))]]),
          juist: b ? "Nee, y : x is niet steeds hetzelfde getal" : `Ja, y : x is steeds ${g(c)}`,
          fout: b ? [`Ja, y : x is steeds ${g(c)}`, "Ja, y neemt steeds evenveel toe", "Nee, de toename is niet gelijk"]
                  : ["Nee, y : x is niet steeds hetzelfde getal", "Nee, de toename is niet gelijk", "Ja, want y wordt groter als x groter wordt"],
          uitleg: b ? `Het verband is wel lineair (y = ${poly([[c, "x"], [b, ""]])}), maar het startgetal is niet 0. De lijn gaat niet door de oorsprong.`
                    : `Het verband is y = ${coef(c)}x. De verhouding y : x is steeds ${g(c)}, en de lijn gaat door de oorsprong.` };
      } },
      { varianten: [
        { type: "mc", bron: "lin", v: "Hoe zie je aan een grafiek dat een verband recht evenredig is?", juist: "Het is een rechte lijn door de oorsprong",
          fout: ["Het is een rechte lijn", "De lijn loopt omhoog", "De lijn snijdt de x-as"], uitleg: "Recht evenredig is lineair met startgetal 0: een rechte lijn door (0, 0)." },
        { type: "mc", bron: "lin", v: "Hoe zie je aan een tabel dat een verband lineair is?", juist: "De toe- of afname van y is steeds gelijk als x steeds evenveel toeneemt",
          fout: ["y : x is steeds hetzelfde getal", "y wordt steeds groter", "Bij x = 0 hoort y = 0"], uitleg: "Gelijke stappen in x geven gelijke stappen in y. y : x steeds gelijk geldt alleen bij recht evenredig." },
        { type: "mc", bron: "lin", v: "y is recht evenredig met x, met y = 4x. Is x ook recht evenredig met y?", juist: "Ja, want x = ¼y",
          fout: ["Nee, alleen y hangt af van x", "Nee, want 4 is geen breuk", "Alleen als x positief is"], uitleg: "Uit y = 4x volgt x = ¼y. Dat is weer de vorm x = c · y." },
        { type: "mc", bron: "lin", v: "Wat betekent een negatieve richtingscoëfficiënt?", juist: "De lijn loopt omlaag",
          fout: ["De lijn snijdt de y-as onder de x-as", "De lijn loopt omhoog", "De lijn gaat door de oorsprong"], uitleg: "Bij a < 0 wordt y kleiner als x groter wordt. Waar de lijn de y-as snijdt, bepaalt het startgetal." }
      ] }
    ] },

    /* ======================= 3.2 Kwadratische verbanden ======================= */
    { id: "kwad", titel: "3.2 Kwadratische verbanden", onderwerpen: [
      { type: "som", sleutel: "kwad.1", bron: "kwad", maak(h) { // top uit standaardvorm
        const a = h.kies([1, -1, 2, -2, 3, -3, 0.5, -0.5]); let p = h.getal(-5, 5); const q = h.getal(-9, 9);
        if (Math.abs(a) === 1 && h.getal(0, 2) === 0) p += 0.5;
        const b = -2 * a * p, c = a * p * p + q, f = poly([[a, "x²"], [b, "x"], [c, ""]]);
        const v = `Bereken de coördinaten van de top van de grafiek van y = ${f}.`;
        const uitwerking = [`a = ${g(a)} en b = ${g(b)}`, `x_top = −b / 2a = −${tussen(b)} / (2 · ${tussen(a)}) = ${g(p)}`,
          `y_top = ${g(a)} · ${tussen(p)}² ${b < 0 ? "−" : "+"} ${g(Math.abs(b))} · ${tussen(p)}${plus(c)} = ${g(q)}`, `Top: ${punt(p, q)}`];
        if (mc(h)) { const fx = x => a * x * x + b * x + c;
          return { type: "mc", v, juist: `Top ${punt(p, q)}`, uitwerking, uitleg: `x_top = −b / 2a en dan x_top invullen in de formule.`,
            fout: [`Top ${punt(-p, fx(-p))}`, `Top ${punt(p, c)}`, `Top ${punt(-p, q)}`, `Top ${punt(b / a, fx(b / a))}`] }; }
        return { v, vakjes: [{ voor: "top: (", na: ";", juist: p }, { na: ")", juist: q }], uitwerking };
      } },
      { type: "som", sleutel: "kwad.2", bron: "kwad", maak(h) { // symmetrieas uit formule of grafiek
        const a = h.kies([1, -1, 2, -2, 0.5, -0.5]), p = h.getal(-3, 3) + (h.getal(0, 2) ? 0 : 0.5), q = h.getal(-4, 3);
        if (h.getal(0, 1)) {
          const b = -2 * a * p, c = rond(a * p * p + q, 4);
          return { v: `Geef de vergelijking van de symmetrieas van de grafiek van y = ${poly([[a, "x²"], [b, "x"], [c, ""]])}.`,
            vakjes: [{ voor: "x =", juist: p }], uitwerking: [`x_top = −b / 2a = −${tussen(b)} / (2 · ${tussen(a)}) = ${g(p)}`, `Symmetrieas: x = ${g(p)}`] };
        }
        return { v: "Geef de vergelijking van de symmetrieas van deze parabool.", svg: assen({ ...bereikParabool(a, p, q), fns: [{ f: x => a * (x - p) ** 2 + q }] }),
          vakjes: [{ voor: "x =", juist: p }], uitwerking: [`De top ligt bij x = ${g(p)}. De symmetrieas is de verticale lijn door de top: x = ${g(p)}`] };
      } },
      { type: "som", sleutel: "kwad.3", bron: "kwad", maak(h) { // hoe vaak snijdt de grafiek de x-as
        const a = h.kies([1, -1, 2, -2, 0.5, -3]), p = h.getal(-4, 4), q = h.kies([-6, -3, -2, -1, 0, 1, 2, 4, 5]);
        const b = -2 * a * p, c = a * p * p + q, n = q === 0 ? 1 : (a > 0) === (q < 0) ? 2 : 0;
        return { type: "mc", v: `Hoe vaak snijdt de grafiek van y = ${poly([[a, "x²"], [b, "x"], [c, ""]])} de x-as?`,
          juist: `${n} keer`, fout: ["0 keer", "1 keer", "2 keer"], uitleg: `a = ${g(a)}, dus een ${a > 0 ? "dal" : "berg"}parabool. De top is ${punt(p, q)}; die ligt ${q > 0 ? "boven" : q < 0 ? "onder" : "op"} de x-as.`,
          uitwerking: [`x_top = −b / 2a = ${g(p)}`, `y_top = ${g(q)}`, `${a > 0 ? "Dal" : "Berg"}parabool met top ${q > 0 ? "boven" : q < 0 ? "onder" : "op"} de x-as → ${n} snijpunt${n === 1 ? "" : "en"}`] };
      } },
      { type: "som", sleutel: "kwad.4", bron: "kwad", maak(h) { // dal of berg
        const a = h.kies([-0.1, -2, -1, -0.5, 0.25, 1, 2, 3]), b = h.getal(-8, 8), c = h.getal(-100, 100);
        return { type: "mc", v: `Is de grafiek van y = ${poly([[a, "x²"], [b, "x"], [c, ""]])} een dal- of een bergparabool?`,
          juist: a > 0 ? "Dalparabool, want a > 0" : "Bergparabool, want a < 0",
          fout: a > 0 ? ["Bergparabool, want a > 0", c < 0 ? "Bergparabool, want c < 0" : "Bergparabool, want c > 0", "Dalparabool, want b > 0"]
                      : ["Dalparabool, want a < 0", c < 0 ? "Dalparabool, want c < 0" : "Dalparabool, want c > 0", "Bergparabool, want b < 0"],
          uitleg: `Alleen het getal a voor x² telt: a = ${g(a)}.` };
      } },
      { type: "som", sleutel: "kwad.5", bron: "kwad", maak(h) { // snijpunt met de y-as
        const a = h.kies([1, -1, 2, -3, 0.5]), b = h.getal(-9, 9), c = h.getal(-20, 20) || 7;
        return { v: `Geef de coördinaten van het snijpunt van de grafiek van y = ${poly([[a, "x²"], [b, "x"], [c, ""]])} met de y-as.`,
          vakjes: [{ voor: "(", na: ";", juist: 0 }, { na: ")", juist: c }],
          uitwerking: ["Op de y-as is x = 0", `y = ${g(a)} · 0² ${b < 0 ? "−" : "+"} ${g(Math.abs(b))} · 0${plus(c)} = ${g(c)}`, `Snijpunt: (0, ${g(c)})`] };
      } },
      { type: "som", sleutel: "kwad.6", bron: "kwad", maak(h) { // winst
        const a = h.kies([0.05, 0.1, 0.02, 0.04]), qt = h.kies([100, 150, 200, 250, 300, 400, 450, 500]);
        const b = rond(2 * a * qt, 4), Wmax = rond(a * qt * qt, 2), f = `W = ${poly([[-a, "q²"], [b, "q"]])}`;
        const intro = `De winst van een bedrijf is ${f}. W is de winst in euro's en q het aantal verkochte producten.`;
        const soort = h.getal(0, 2);
        if (soort === 0) {
          let n = h.getal(1, 9) * 50; if (n === qt) n += 50;
          const Wn = rond(-a * n * n + b * n, 2);
          return { v: `${intro} Bereken de winst als er ${n} producten verkocht zijn.`, vakjes: [{ voor: "W = €", juist: Wn }],
            uitwerking: [`W = −${g(a)} · ${n}² + ${g(b)} · ${n}`, `W = ${g(rond(-a * n * n, 2))} + ${g(rond(b * n, 2))} = ${g(Wn)} euro`] };
        }
        const uitw = [`q_top = −b / 2a = −${g(b)} / (2 · −${g(a)}) = ${qt}`, `W = −${g(a)} · ${qt}² + ${g(b)} · ${qt} = ${g(Wmax)}`];
        if (soort === 1) return { v: `${intro} Bij welk aantal producten is de winst maximaal? Hoe groot is de winst dan?`,
          vakjes: [{ voor: "aantal:", juist: qt }, { voor: "winst: €", juist: Wmax }], uitwerking: uitw };
        return { v: `${intro} Bij welk aantal q > 0 is de winst precies 0 euro?`, vakjes: [{ voor: "q =", juist: 2 * qt }],
          uitwerking: [uitw[0], "De grafiek gaat door (0, 0). Een parabool is symmetrisch, dus het andere snijpunt met de as ligt even ver aan de andere kant van de top.", `q = 2 · ${qt} = ${2 * qt}`] };
      } },
      { type: "mc", bron: "kwad", v: "Met welke formule bereken je de x-coördinaat van de top van y = ax² + bx + c?", juist: "x = −b / 2a",
        fout: ["x = b / 2a", "x = −2a / b", "x = −c / a"], uitleg: "x-top = −b gedeeld door 2a. Let op het minteken." }
    ] },

    /* ======================= 3.3 Kwadratische vormen ======================= */
    { id: "vorm", titel: "3.3 Kwadratische vormen", onderwerpen: [
      { type: "som", sleutel: "vorm.1", bron: "vorm", maak(h) { // top uit a(x-p)^2+q
        const a = h.kies([5, 3, 2, 0.5, -0.5, -1, -2, -3, -9]), p = h.getal(-9, 9) + (h.getal(0, 3) ? 0 : 0.5), q = h.getal(-12, 12) || 11;
        const f = `y = ${coef(a)}${p === 0 ? "x" : haakje(p)}²${plus(q)}`;
        const v = `Geef de coördinaten van de top van de grafiek van ${f}.`;
        const uitwerking = [`De vorm is y = a(x − p)² + q, met p = ${g(p)} en q = ${g(q)}`, `Top: ${punt(p, q)} (${a > 0 ? "dal" : "berg"}parabool, want a = ${g(a)})`];
        if (mc(h)) return { type: "mc", v, juist: `Top ${punt(p, q)}`, uitwerking, uitleg: "Bij y = a(x − p)² + q is de top (p, q). Let op: bij (x + 3) is p = −3.",
          fout: [`Top ${punt(-p, q)}`, `Top ${punt(p, -q)}`, `Top ${punt(q, p)}`, `Top ${punt(a, q)}`] };
        return { v, vakjes: [{ voor: "top: (", na: ";", juist: p }, { na: ")", juist: q }], uitwerking };
      } },
      { type: "som", sleutel: "vorm.2", bron: "vorm", maak(h) { // snijpunten x-as uit a(x-m)(x-n)
        const a = h.kies([1, -1, 2, -2, 0.5, -9, 3]), m = h.getal(-8, 3); const n = m + h.getal(1, 9);
        const f = `y = ${coef(a)}${haakje(m)}${haakje(n)}`;
        return { v: `Geef de snijpunten van de grafiek van ${f} met de x-as.`, hint: "Zet het kleinste getal eerst. Een negatief getal typ je met een min.",
          vakjes: [{ voor: "(", na: "; 0) en", juist: m }, { voor: "(", na: "; 0)", juist: n }],
          uitwerking: [`De vorm is y = a(x − m)(x − n), met m = ${g(m)} en n = ${g(n)}`, `Snijpunten: (${g(m)}, 0) en (${g(n)}, 0)`] };
      } },
      { type: "som", sleutel: "vorm.3", bron: "vorm", maak(h) { // top uit a(x-m)(x-n)
        const a = h.kies([1, -1, 2, -2, 0.5, -0.5, 3, -9]), m = h.getal(-7, 3); const n = m + h.getal(1, 8);
        const xt = (m + n) / 2, yt = rond(a * (xt - m) * (xt - n), 4);
        const v = `Bereken de coördinaten van de top van de grafiek van y = ${coef(a)}${haakje(m)}${haakje(n)}.`;
        const uitwerking = [`Snijpunten met de x-as: x = ${g(m)} en x = ${g(n)}`, `x_top ligt in het midden: (${g(m)} + ${g(n)}) / 2 = ${g(xt)}`,
          `y_top = ${g(a)} · (${g(xt)} − ${tussen(m)})(${g(xt)} − ${tussen(n)}) = ${g(yt)}`, `Top: ${punt(xt, yt)}`];
        if (mc(h)) return { type: "mc", v, juist: `Top ${punt(xt, yt)}`, uitwerking, uitleg: "De top ligt midden tussen de snijpunten met de x-as. Vul die x in de formule in.",
          fout: [`Top ${punt(-xt, yt)}`, `Top ${punt(xt, -yt)}`, `Top ${punt(xt, a * m * n)}`, `Top ${punt((n - m) / 2, yt)}`] };
        return { v, vakjes: [{ voor: "top: (", na: ";", juist: xt }, { na: ")", juist: yt }], uitwerking };
      } },
      { type: "som", sleutel: "vorm.4", bron: "vorm", maak(h) { // formule bij grafiek
        const a = h.kies([1, -1, 2, -2, 0.5, -0.5]), p = h.getal(-3, 3), q = h.getal(-4, 4);
        const svg = assen({ ...bereikParabool(a, p, q), fns: [{ f: x => a * (x - p) ** 2 + q }], punten: [[p, q, ""], [p + 2, a * 4 + q, ""]] });
        const f = `y = ${coef(a)}${p === 0 ? "x" : haakje(p)}²${plus(q)}`;
        const uitwerking = [`Top: ${punt(p, q)}, dus p = ${g(p)} en q = ${g(q)}`, `2 stappen naar rechts vanaf de top gaat y ${g(4 * a)} ${a > 0 ? "omhoog" : "omlaag"}; 2² · a = ${g(4 * a)}, dus a = ${g(a)}`, f];
        if (mc(h)) return { type: "mc", v: "Welke formule hoort bij deze parabool?", svg, juist: f, uitwerking, uitleg: `De top is ${punt(p, q)} en a = ${g(a)}.`,
          fout: [`y = ${coef(a)}${-p === 0 ? "x" : haakje(-p)}²${plus(q)}`, `y = ${coef(-a)}${p === 0 ? "x" : haakje(p)}²${plus(q)}`, `y = ${coef(a)}${q === 0 ? "x" : haakje(q)}²${plus(p)}`] };
        return { v: "Stel een formule op voor deze parabool in de vorm y = a(x − p)² + q. Gebruik de stippen.", svg,
          vakjes: [{ voor: "a =", juist: a }, { voor: "p =", juist: p }, { voor: "q =", juist: q }],
          hint: "Let op het teken van p: bij (x + 2) is p = −2.", uitwerking };
      } },
      { varianten: [
        { type: "mc", bron: "vorm", v: "Uit welke vorm lees je de top van een parabool direct af?", juist: "y = a(x − p)² + q", fout: ["y = a(x − m)(x − n)", "y = ax² + bx + c", "y = ax + b"],
          uitleg: "Bij y = a(x − p)² + q is de top (p, q)." },
        { type: "mc", bron: "vorm", v: "Uit welke vorm lees je de snijpunten met de x-as direct af?", juist: "y = a(x − m)(x − n)", fout: ["y = a(x − p)² + q", "y = ax² + bx + c", "y = ax + b"],
          uitleg: "Bij y = a(x − m)(x − n) zijn de snijpunten (m, 0) en (n, 0)." },
        { type: "mc", bron: "vorm", v: "Een parabool heeft geen snijpunten met de x-as. Kan de formule dan de vorm y = a(x − m)(x − n) hebben?", juist: "Nee, die vorm kan alleen als er snijpunten met de x-as zijn",
          fout: ["Ja, als a negatief is", "Ja, als m en n gelijk zijn", "Ja, altijd"], uitleg: "m en n zijn juist de x-coördinaten van de snijpunten met de x-as." }
      ] }
    ] },

    /* ======================= 5.1 De stelling van Pythagoras ======================= */
    { id: "pyth", titel: "5.1 De stelling van Pythagoras", onderwerpen: [
      { type: "som", sleutel: "pyth.1", bron: "pyth", maak(h) { // schuine zijde
        const N = h.kies(NAMEN); let a, b, c2;
        if (h.getal(0, 1)) { const t = h.kies(TRIPELS), k = h.kies([1, 1, 2]); [a, b] = h.schud([t[0] * k, t[1] * k]); }
        else { do { a = h.getal(1, 12); b = h.getal(1, 12); } while (isKwadraat(a * a + b * b)); }
        c2 = a * a + b * b;
        const z = (i, j) => N[i] + N[j];
        const v = `Gegeven is driehoek ${N} met ∠${N[0]} = 90°, ${z(0, 1)} = ${a} en ${z(0, 2)} = ${b}. Bereken de lengte van ${z(1, 2)}.`;
        const svg = rechthoekig(h, N, a, b, { "01": String(a), "02": String(b), "12": "?" });
        const uitwerking = ["a² + b² = c²", `${z(0, 1)}² + ${z(0, 2)}² = ${z(1, 2)}²`, `${a}² + ${b}² = ${z(1, 2)}²`, `${a * a} + ${b * b} = ${z(1, 2)}²`, `${c2} = ${z(1, 2)}²`, `${z(1, 2)} = ${wortel(c2)}`];
        if (mc(h)) return { type: "mc", v, svg, uitwerking, juist: wortel(c2), uitleg: `${z(1, 2)} is de schuine zijde, dus ${z(1, 2)}² = ${a}² + ${b}².`,
          fout: [wortel(Math.abs(a * a - b * b) || 2), String(a + b), `√${a + b}`, wortel(2 * c2)] };
        return isKwadraat(c2) ? { v, svg, uitwerking, vakjes: [{ voor: z(1, 2) + " =", juist: Math.sqrt(c2) }] }
          : { v, svg, uitwerking, vakjes: [{ voor: z(1, 2) + " = √", juist: c2 }], hint: "Geef het exacte antwoord: typ het getal onder het wortelteken." };
      } },
      { type: "som", sleutel: "pyth.2", bron: "pyth", maak(h) { // rechthoekszijde
        const N = h.kies(NAMEN); let a, c, b2;
        if (h.getal(0, 1)) { const t = h.kies(TRIPELS), k = h.kies([1, 1, 2]); a = h.kies([t[0], t[1]]) * k; c = t[2] * k; }
        else { do { c = h.getal(4, 15); a = h.getal(1, c - 1); } while (isKwadraat(c * c - a * a)); }
        b2 = c * c - a * a;
        const z = (i, j) => N[i] + N[j];
        const v = `Gegeven is driehoek ${N} met ∠${N[0]} = 90°, ${z(1, 2)} = ${c} en ${z(0, 1)} = ${a}. Bereken de lengte van ${z(0, 2)}.`;
        const svg = rechthoekig(h, N, a, Math.sqrt(b2), { "01": String(a), "02": "?", "12": String(c) });
        const uitwerking = ["a² + b² = c²", `${z(0, 2)}² + ${z(0, 1)}² = ${z(1, 2)}²`, `${z(0, 2)}² + ${a}² = ${c}²`, `${z(0, 2)}² + ${a * a} = ${c * c}`, `${z(0, 2)}² = ${b2}`, `${z(0, 2)} = ${wortel(b2)}`];
        if (mc(h)) return { type: "mc", v, svg, uitwerking, juist: wortel(b2), uitleg: `${z(0, 2)} is een rechthoekszijde: je trekt af in plaats van op te tellen.`,
          fout: [wortel(c * c + a * a), String(c - a), `√${c - a}`] };
        return isKwadraat(b2) ? { v, svg, uitwerking, vakjes: [{ voor: z(0, 2) + " =", juist: Math.sqrt(b2) }] }
          : { v, svg, uitwerking, vakjes: [{ voor: z(0, 2) + " = √", juist: b2 }], hint: "Geef het exacte antwoord: typ het getal onder het wortelteken." };
      } },
      { type: "som", sleutel: "pyth.3", bron: "pyth", maak(h) { // wortel vereenvoudigen
        const k = h.getal(2, 6), m = h.kies([2, 3, 5, 6, 7, 10]), n = k * k * m;
        const v = `Schrijf √${n} zo eenvoudig mogelijk.`, uitwerking = [`√${n} = √(${k * k} · ${m}) = √${k * k} · √${m} = ${k}√${m}`];
        if (mc(h)) return { type: "mc", v, uitwerking, juist: `${k}√${m}`, fout: [`${k * k}√${m}`, `${m}√${k}`, `${k}√${k * m}`, `${m}√${k * k}`], uitleg: `Zoek het grootste kwadraat in ${n}: dat is ${k * k}.` };
        return { v, vakjes: [{ juist: k, na: "√" }, { juist: m }], uitwerking, hint: `Bijvoorbeeld √27 = 3√3: typ 3 en 3.` };
      } },
      { type: "som", sleutel: "pyth.4", bron: "pyth", maak(h) { // lijnstuk op roosterpapier
        const dx = h.getal(1, 5), dy = h.getal(1, 4), x0 = h.getal(0, 5 - dx), y0 = h.getal(0, 4 - dy), omhoog = h.getal(0, 1);
        const A = [x0, omhoog ? y0 : y0 + dy], B = [x0 + dx, omhoog ? y0 + dy : y0], L = dx * dx + dy * dy;
        let svg = `<svg viewBox="0 0 220 180" width="250" role="img" aria-label="Lijnstuk op roosterpapier"><g fill="#999">`;
        for (let x = 0; x <= 5; x++) for (let y = 0; y <= 4; y++) svg += `<circle cx="${20 + x * 36}" cy="${160 - y * 36}" r="2.5"/>`;
        const P = ([x, y]) => [20 + x * 36, 160 - y * 36];
        svg += `</g><line x1="${P(A)[0]}" y1="${P(A)[1]}" x2="${P(B)[0]}" y2="${P(B)[1]}" stroke="#b03a2e" stroke-width="3"/>
          <g font-family="sans-serif" font-style="italic" font-size="14"><text x="${P(A)[0] - 14}" y="${P(A)[1] - 6}">A</text><text x="${P(B)[0] + 6}" y="${P(B)[1] - 6}">B</text></g></svg>`;
        return { v: "De afstand tussen twee roosterpunten is 1. Bereken de lengte van AB.", svg,
          vakjes: [isKwadraat(L) ? { voor: "AB =", juist: Math.sqrt(L) } : { voor: "AB = √", juist: L }],
          hint: isKwadraat(L) ? undefined : "Geef het exacte antwoord: typ het getal onder het wortelteken.",
          uitwerking: [`Teken een rechthoekige driehoek met rechthoekszijden ${dx} (horizontaal) en ${dy} (verticaal)`, `AB² = ${dx}² + ${dy}² = ${dx * dx} + ${dy * dy} = ${L}`, `AB = ${wortel(L)}`] };
      } },
      { type: "som", sleutel: "pyth.5", bron: "pyth", maak(h) { // welke zijde is de schuine zijde
        const N = h.kies(NAMEN), i = h.getal(0, 2), r = N[i], rest = N.replace(r, "");
        return { type: "mc", v: `In driehoek ${N} is ∠${r} = 90°. Welke zijde is de schuine zijde?`, juist: rest,
          fout: [r + rest[0], r + rest[1]], uitleg: `De schuine zijde ligt tegenover de rechte hoek bij ${r}. Dat is de zijde zonder ${r}: ${rest}.` };
      } }
    ] },

    /* ======================= 5.2 Toepassingen ======================= */
    { id: "toep", titel: "5.2 Toepassingen in het platte vlak", onderwerpen: [
      { type: "som", sleutel: "toep.1", bron: "toep", maak(h) { // dakrand van een huis
        const w = h.kies([4, 5, 6, 7, 8, 9, 10]), muur = h.kies([2.5, 3, 3.5, 4]), dak = h.kies([1.5, 2, 2.5, 3, 3.5, 4]), H = muur + dak;
        const ce = Math.sqrt((w / 2) ** 2 + dak ** 2);
        const svg = figuur({ punten: { A: [0, 0], B: [w, 0], C: [w, muur], D: [0, muur], E: [w / 2, H], F: [w / 2, muur] },
          lijnen: [["A", "B"], ["B", "C"], ["C", "E"], ["E", "D"], ["D", "A"]], vlak: ["A", "B", "C", "E", "D"], stippel: [["E", "F"], ["D", "C"]],
          maten: [["A", "B", `${g(w)} m`], ["A", "D", `${g(muur)} m`]] });
        return { v: `Hierboven zie je het vooraanzicht van een huis. De muren zijn ${g(muur)} m hoog en het huis is ${g(w)} m breed. De nok E ligt ${g(H)} m boven de grond, precies in het midden. Bereken de lengte van de dakrand CE in meters. Rond af op één decimaal.`,
          svg, vakjes: [{ voor: "CE ≈", na: "m", ...afgerond(ce, 1) }],
          uitwerking: ["Teken hulplijn EF: driehoek CEF is rechthoekig bij F", `CF = ${g(w)} : 2 = ${g(w / 2)} en EF = ${g(H)} − ${g(muur)} = ${g(dak)}`,
            `CE² = ${g(w / 2)}² + ${g(dak)}² = ${g((w / 2) ** 2)} + ${g(dak ** 2)} = ${g((w / 2) ** 2 + dak ** 2)}`, `CE = √${g((w / 2) ** 2 + dak ** 2)} ≈ ${g(rond(ce, 1))} m`] };
      } },
      { type: "som", sleutel: "toep.2", bron: "toep", maak(h) { // oppervlakte gelijkbenige driehoek
        const k = h.getal(2, 6), s = k + h.getal(1, 6), h2 = s * s - k * k, hoogte = Math.sqrt(h2);
        const svg = figuur({ punten: { A: [0, 0], B: [2 * k, 0], C: [k, hoogte], D: [k, 0] }, lijnen: [["A", "B"], ["B", "C"], ["C", "A"]], vlak: ["A", "B", "C"],
          stippel: [["C", "D"]], haak: [["D", "B", "C"]], maten: [["A", "B", String(2 * k)], ["A", "C", String(s)], ["B", "C", String(s)]] });
        const ex = isKwadraat(h2) ? g(k * hoogte) : `${k}√${h2}`;
        return { v: `Driehoek ABC is gelijkbenig met AC = BC = ${s} en AB = ${2 * k}. Bereken de oppervlakte. Rond af op één decimaal.`, svg,
          vakjes: [{ voor: "oppervlakte ≈", ...afgerond(k * hoogte, 1) }],
          uitwerking: ["Teken hulplijn CD: de hoogte. D ligt midden op AB", `CD² + ${k}² = ${s}², dus CD² = ${s * s} − ${k * k} = ${h2}`, `CD = ${wortel(h2)}`,
            `Oppervlakte = ½ · ${2 * k} · ${wortel(h2)} = ${ex} ≈ ${g(rond(k * hoogte, 1))}`] };
      } },
      { type: "som", sleutel: "toep.3", bron: "toep", maak(h) { // twee driehoeken (opgave 74)
        const a = h.getal(2, 6), d = a + h.getal(2, 7), e = h.getal(1, 4), ac2 = d * d - a * a, bc2 = ac2 + (a + e) ** 2;
        const svg = figuur({ punten: { A: [0, 0], C: [Math.sqrt(ac2), 0], D: [0, -a], B: [0, -(a + e)] }, lijnen: [["A", "C"], ["A", "B"], ["B", "C"], ["D", "C"]],
          haak: [["A", "C", "B"]], maten: [["A", "D", String(a)], ["D", "B", String(e)], ["D", "C", String(d)]] });
        return { v: `In de figuur is ∠A = 90°, AD = ${a}, DB = ${e} en DC = ${d}. Bereken de lengte van BC.`, svg,
          vakjes: [isKwadraat(bc2) ? { voor: "BC =", juist: Math.sqrt(bc2) } : { voor: "BC = √", juist: bc2 }],
          hint: isKwadraat(bc2) ? undefined : "Geef het exacte antwoord: typ het getal onder het wortelteken.",
          uitwerking: [`Driehoek ADC: AC² + ${a}² = ${d}², dus AC² = ${d * d} − ${a * a} = ${ac2}`, `AB = ${a} + ${e} = ${a + e}`,
            `Driehoek ABC: BC² = AC² + AB² = ${ac2} + ${(a + e) ** 2} = ${bc2}`, `BC = ${wortel(bc2)}`] };
      } },
      { type: "som", sleutel: "toep.4", bron: "toep", maak(h) { // praktijk: tokkelen of ladder
        if (h.getal(0, 1)) {
          const hoog = h.kies([60, 75, 80, 90, 100, 110, 120]), hor = h.kies([150, 180, 200, 220, 250, 280, 300]), L = Math.sqrt(hoog * hoog + hor * hor);
          return { v: `Je tokkelt vanaf een hoogte van ${hoog} m naar beneden langs een strak gespannen lijn. Je overbrugt een horizontale afstand van ${hor} m. Bereken de lengte van de lijn in meters nauwkeurig.`,
            vakjes: [{ voor: "lengte ≈", na: "m", ...afgerond(L, 0) }],
            uitwerking: [`lijn² = ${hoog}² + ${hor}² = ${hoog * hoog} + ${hor * hor} = ${hoog * hoog + hor * hor}`, `lijn = √${hoog * hoog + hor * hor} ≈ ${g(rond(L, 0))} m`] };
        }
        const L = h.kies([3, 3.5, 4, 4.5, 5, 6]), voet = h.kies([0.8, 1, 1.2, 1.5]), hg = Math.sqrt(L * L - voet * voet);
        return { v: `Een ladder van ${g(L)} m staat tegen een muur. De voet staat ${g(voet)} m van de muur. Hoe hoog komt de ladder tegen de muur? Rond af op één decimaal.`,
          svg: figuur({ punten: { M: [0, 0], V: [voet, 0], T: [0, hg] }, lijnen: [["M", "V"], ["V", "T"], ["M", "T"]], haak: [["M", "V", "T"]], namen: false,
            maten: [["M", "V", `${g(voet)} m`], ["V", "T", `${g(L)} m`], ["M", "T", "?"]] }),
          vakjes: [{ voor: "hoogte ≈", na: "m", ...afgerond(hg, 1) }],
          uitwerking: ["De ladder is de schuine zijde", `hoogte² + ${g(voet)}² = ${g(L)}²`, `hoogte² = ${g(L * L)} − ${g(voet * voet)} = ${g(rond(L * L - voet * voet, 4))}`, `hoogte ≈ ${g(rond(hg, 1))} m`] };
      } },
      { type: "som", sleutel: "toep.5", bron: "toep", maak(h) { // schuin oversteken
        const l = h.kies([40, 50, 60, 80, 90, 100, 120]), b = h.kies([20, 25, 30, 35, 45, 50]), d = Math.sqrt(l * l + b * b), winst = l + b - d;
        return { v: `Een grasveld is een rechthoek van ${l} m bij ${b} m. Je loopt schuin over het veld van de ene hoek naar de overkant, in plaats van langs twee zijden. Hoeveel meter loop je minder? Rond af op één decimaal.`,
          vakjes: [{ voor: "", na: "m minder", ...afgerond(winst, 1) }],
          uitwerking: [`Langs de randen: ${l} + ${b} = ${l + b} m`, `Schuin: √(${l}² + ${b}²) = √${l * l + b * b} ≈ ${g(rond(d, 2))} m`, `Verschil ≈ ${g(rond(winst, 1))} m`] };
      } }
    ] }
  ]
});
})();
