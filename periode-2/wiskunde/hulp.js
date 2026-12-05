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
