"use strict";
/* Zelfgetekende SVG-figuren voor de biologietoets H11. Registreer elke figuur met Toets.figuur(naam, functie). */
const marker = Toets.marker;
const SVG = {
  man() {
    return `<svg viewBox="0 0 360 310" width="420" role="img" aria-label="Schematische tekening voortplantingsorganen man, zijaanzicht">
      <!-- urineblaas -->
      <ellipse cx="170" cy="72" rx="58" ry="42" fill="#b5654a"/>
      <path d="M125 60 Q170 50 215 60 M122 78 Q170 68 218 78 M128 95 Q170 86 212 95" stroke="#9a4f38" stroke-width="3" fill="none"/>
      <!-- zaadblaasje -->
      <path d="M205 118 q15 -14 32 -6 q14 8 26 -2" stroke="#6b6b2a" stroke-width="12" fill="none" stroke-linecap="round"/>
      <!-- prostaat -->
      <ellipse cx="168" cy="128" rx="24" ry="16" fill="#b9a7d8"/>
      <!-- penis met zwellichaam -->
      <path d="M160 145 C150 175 120 185 95 215 L70 262" stroke="#9c4a32" stroke-width="36" fill="none" stroke-linecap="round"/>
      <path d="M160 145 C150 175 120 185 95 215 L70 262" stroke="#b85b40" stroke-width="22" fill="none" stroke-linecap="round"/>
      <!-- eikel -->
      <ellipse cx="66" cy="270" rx="18" ry="14" fill="#d98a75" transform="rotate(-30 66 270)"/>
      <!-- urinebuis -->
      <path d="M168 105 L166 140 C156 175 124 186 99 216 L64 276" stroke="#f2c230" stroke-width="5" fill="none"/>
      <!-- balzak + zaadbal -->
      <ellipse cx="200" cy="238" rx="40" ry="46" fill="#f1d3bd" stroke="#a87b5f" stroke-width="2"/>
      <ellipse cx="198" cy="245" rx="24" ry="30" fill="#a9c4e0"/>
      <!-- bijbal -->
      <path d="M182 218 q16 -16 36 -4 q8 10 4 26" stroke="#f2c230" stroke-width="10" fill="none" stroke-linecap="round"/>
      <!-- zaadleider -->
      <path d="M222 238 C250 200 270 40 215 25 C165 12 130 40 150 85 C156 100 160 112 166 122" stroke="#e6b422" stroke-width="4" fill="none"/>
      ${marker(1, 245, 70, 320, 40)}
      ${marker(2, 125, 85, 30, 40)}
      ${marker(3, 250, 112, 320, 115)}
      ${marker(4, 168, 132, 320, 160)}
      ${marker(5, 125, 188, 30, 160)}
      ${marker(6, 210, 212, 320, 205)}
      ${marker(7, 200, 255, 320, 250)}
      ${marker(8, 82, 248, 30, 230)}
      ${marker(9, 232, 270, 320, 292)}
    </svg>`;
  },
  vrouw() {
    return `<svg viewBox="0 0 360 290" width="420" role="img" aria-label="Schematische tekening voortplantingsorganen vrouw, vooraanzicht">
      <!-- eileiders -->
      <path d="M150 82 Q100 50 72 80 Q60 95 70 108" stroke="#c9574a" stroke-width="9" fill="none" stroke-linecap="round"/>
      <path d="M210 82 Q260 50 288 80 Q300 95 290 108" stroke="#c9574a" stroke-width="9" fill="none" stroke-linecap="round"/>
      <path d="M62 104 l-8 6 M68 110 l-6 9 M74 112 l0 10 M80 110 l5 9" stroke="#c9574a" stroke-width="3"/>
      <path d="M298 104 l8 6 M292 110 l6 9 M286 112 l0 10 M280 110 l-5 9" stroke="#c9574a" stroke-width="3"/>
      <!-- eierstokken -->
      <ellipse cx="102" cy="122" rx="24" ry="14" fill="#f3d6dc" stroke="#c99" stroke-width="1.5"/>
      <ellipse cx="258" cy="122" rx="24" ry="14" fill="#f3d6dc" stroke="#c99" stroke-width="1.5"/>
      <circle cx="96" cy="120" r="4" fill="#fff" stroke="#c99"/><circle cx="110" cy="125" r="3" fill="#fff" stroke="#c99"/>
      <!-- baarmoeder -->
      <path d="M140 72 Q180 58 220 72 Q232 130 196 178 L164 178 Q128 130 140 72 Z" fill="#c9574a"/>
      <!-- baarmoederslijmvlies + holte -->
      <path d="M156 84 L204 84 L183 150 L177 150 Z" fill="#e88f80" stroke="#f5c0b5" stroke-width="4"/>
      <!-- baarmoedermond -->
      <rect x="166" y="176" width="28" height="16" rx="5" fill="#b14a3e"/>
      <!-- vagina -->
      <path d="M165 192 L195 192 L200 262 L160 262 Z" fill="#e3a59a"/>
      <path d="M180 194 L180 260" stroke="#c87a6e" stroke-width="3"/>
      ${marker(1, 122, 62, 60, 30)}
      ${marker(2, 258, 122, 320, 160)}
      ${marker(3, 214, 100, 320, 60)}
      ${marker(4, 199, 100, 320, 110)}
      ${marker(5, 180, 184, 60, 200)}
      ${marker(6, 188, 235, 320, 240)}
    </svg>`;
  },
  zaadcel() {
    return `<svg viewBox="0 0 360 130" width="420" role="img" aria-label="Tekening van een zaadcel">
      <path d="M95 65 C130 40 150 90 185 65 S240 40 270 65 S320 90 345 60" stroke="#3a8f8f" stroke-width="4" fill="none"/>
      <ellipse cx="65" cy="65" rx="32" ry="20" fill="#7cc4c4"/>
      <ellipse cx="62" cy="65" rx="17" ry="11" fill="#1f5f7a"/>
      ${marker(1, 40, 60, 25, 20)}
      ${marker(2, 62, 68, 100, 112)}
      ${marker(3, 220, 58, 220, 18)}
    </svg>`;
  },
  cyclus() {
    const cx = 180, cy = 150, R = 120, r = 88;
    let s = `<svg viewBox="0 0 360 300" width="400" role="img" aria-label="Menstruatiecyclus van 28 dagen in een cirkel">`;
    for (let d = 1; d <= 28; d++) {
      const a0 = ((d - 1) / 28) * 2 * Math.PI - Math.PI / 2, a1 = (d / 28) * 2 * Math.PI - Math.PI / 2;
      const p = (rad, a) => `${(cx + rad * Math.cos(a)).toFixed(1)} ${(cy + rad * Math.sin(a)).toFixed(1)}`;
      const kleur = d <= 5 ? "#d63b3b" : d <= 13 ? "#e8e08a" : d === 14 ? "#3b7bd6" : "#8db33a";
      s += `<path d="M${p(R, a0)} A${R} ${R} 0 0 1 ${p(R, a1)} L${p(r, a1)} A${r} ${r} 0 0 0 ${p(r, a0)} Z" fill="${kleur}" stroke="#fff" stroke-width="1.5"/>`;
      const am = (a0 + a1) / 2;
      s += `<text x="${(cx + 104 * Math.cos(am)).toFixed(1)}" y="${(cy + 104 * Math.sin(am) + 4).toFixed(1)}" font-size="11" text-anchor="middle" font-family="sans-serif" fill="${d === 14 || d <= 5 ? '#fff' : '#222'}">${d}</text>`;
    }
    s += `<text x="${cx}" y="${cy - 5}" text-anchor="middle" font-size="14" font-family="sans-serif">dag 1–28</text>
          <text x="${cx}" y="${cy + 14}" text-anchor="middle" font-size="11" font-family="sans-serif" fill="#555">kleuren: rood, geel, blauw, groen</text></svg>`;
    return s;
  },
  karyogram() {
    let s = `<svg viewBox="0 0 360 230" width="420" role="img" aria-label="Chromosomenparen van één cel">
             <rect width="360" height="230" fill="#16244a"/>`;
    for (let i = 0; i < 23; i++) {
      const col = i % 8, row = Math.floor(i / 8);
      const x = 22 + col * 43, yb = 60 + row * 62;
      const lang = i < 22 ? 44 - i * 1.5 : null;
      const kleuren = ["#f2c230", "#7ccf6a", "#e86b5a", "#6ab6e8"];
      const chrom = (cx, h, c) => `<rect x="${cx}" y="${yb - h}" width="6" height="${h}" rx="3" fill="${c}"/><rect x="${cx}" y="${yb - h * 0.6}" width="6" height="2" fill="#16244a"/>`;
      if (lang) {
        s += chrom(x, lang, kleuren[i % 4]) + chrom(x + 9, lang, kleuren[i % 4]);
      } else {
        s += chrom(x, 34, "#f2c230") + chrom(x + 9, 12, "#e86b5a");
        s += `<circle cx="${x + 7}" cy="${yb - 16}" r="22" fill="none" stroke="#fff" stroke-width="1.5"/>`;
        s += `<text x="${x + 3}" y="${yb + 12}" fill="#fff" font-size="9" font-family="sans-serif">?</text><text x="${x + 12}" y="${yb + 12}" fill="#fff" font-size="9" font-family="sans-serif">?</text>`;
      }
      s += `<text x="${x + 7}" y="${yb + 22}" fill="#cfd8ef" font-size="9" text-anchor="middle" font-family="sans-serif">${i + 1}</text>`;
    }
    return s + `</svg>`;
  }
};
Object.entries(SVG).forEach(([naam, f]) => Toets.figuur(naam, f));
