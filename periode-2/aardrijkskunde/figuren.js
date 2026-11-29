"use strict";
/* Zelfgetekende SVG-figuren voor de aardrijkskundetoets periode 2. */
(() => {
const m = Toets.marker;
const SVG = {
  waterkringloop: () => `<svg viewBox="0 0 400 260" width="460" role="img" aria-label="Schema van de waterkringloop">
    <rect width="400" height="260" fill="#eaf4fb"/>
    <path d="M0 200 L150 200 L150 260 L0 260Z" fill="#4a86c5"/>
    <path d="M150 200 Q220 120 280 90 L400 60 L400 260 L150 260Z" fill="#b9a47a"/>
    <path d="M150 230 Q260 225 400 215 L400 260 L150 260Z" fill="#7fb0d8" opacity=".8"/>
    <path d="M330 75 C300 120 250 170 150 200" stroke="#2f6fb0" stroke-width="5" fill="none"/>
    <g fill="#fff" stroke="#999"><ellipse cx="90" cy="45" rx="45" ry="20"/><ellipse cx="300" cy="35" rx="50" ry="20"/></g>
    <g stroke="#2f6fb0" stroke-width="2"><line x1="290" y1="58" x2="284" y2="80"/><line x1="305" y1="58" x2="299" y2="80"/><line x1="320" y1="58" x2="314" y2="80"/></g>
    <g stroke="#e07b00" stroke-width="2" fill="none" marker-end="url(#pijl)"><path d="M70 190 L80 75"/><path d="M220 140 L230 75"/></g>
    <path d="M140 45 L245 35" stroke="#555" stroke-width="2" marker-end="url(#pijl)"/>
    <g stroke="#2f6fb0" stroke-width="2" marker-end="url(#pijl)"><path d="M330 125 L330 185"/></g>
    <circle cx="228" cy="132" r="9" fill="#3c8c3c"/><rect x="226" y="140" width="4" height="12" fill="#6b4b2a"/>
    <defs><marker id="pijl" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 0L10 5L0 10z" fill="#555"/></marker></defs>
    ${m(1, 76, 130, 25, 120)} ${m(2, 190, 40, 190, 12)} ${m(3, 305, 72, 370, 95)}
    ${m(4, 330, 160, 375, 175)} ${m(5, 300, 230, 360, 245)} ${m(6, 226, 108, 175, 100)} ${m(7, 172, 181, 180, 225)} ${m(8, 60, 230, 25, 245)}
  </svg>`,
  dalen: () => `<svg viewBox="0 0 400 170" width="440" role="img" aria-label="Twee dalen in doorsnede, A en B">
    <path d="M10 30 L80 150 L100 150 L170 30 L190 30 L190 165 L10 165Z" fill="#a98d63"/>
    <path d="M80 150 L100 150 L95 158 L85 158Z" fill="#4a86c5"/>
    <path d="M220 30 C228 120 240 150 300 150 C360 150 372 120 380 30 L390 30 L390 165 L210 165 L210 30Z" fill="#a98d63"/>
    <path d="M222 30 C230 118 240 142 300 142 C360 142 370 118 378 30Z" fill="#dfeef8" stroke="#7aa" stroke-dasharray="4 3"/>
    <text x="85" y="20" font-size="16" font-weight="bold">A</text><text x="295" y="20" font-size="16" font-weight="bold">B</text>
  </svg>`,
  meander: () => `<svg viewBox="0 0 400 220" width="440" role="img" aria-label="Bovenaanzicht van een meanderende rivier">
    <rect width="400" height="220" fill="#d9e8c4"/>
    <path d="M0 60 C120 60 140 180 220 170 C300 160 280 50 400 60" stroke="#4a86c5" stroke-width="26" fill="none"/>
    <path d="M118 112 C130 150 160 175 200 168" stroke="#e8d28a" stroke-width="10" fill="none" transform="translate(4,-26)"/>
    <text x="120" y="30" font-size="13">stroomrichting →</text>
    ${m(1, 190, 186, 120, 205)} ${m(2, 165, 104, 205, 95)}
  </svg>`,
  kust: () => `<svg viewBox="0 0 420 190" width="480" role="img" aria-label="Doorsnede van de kust bij Hageveld, van zee (links) naar het binnenland (rechts)">
    <rect width="420" height="190" fill="#eaf4fb"/>
    <rect x="0" y="120" width="60" height="70" fill="#4a86c5"/>
    <path d="M60 120 L100 112 L120 50 L150 30 L180 55 L200 70 L230 60 L250 100 L265 105 L285 85 L300 88 L320 120 L420 125 L420 190 L60 190Z" fill="#e6cf8f"/>
    <path d="M300 125 L420 128 L420 150 L300 145Z" fill="#6b4b2a"/>
    <path d="M300 145 L420 150 L420 165 L300 162Z" fill="#8a8f8f"/>
    <g fill="#3c8c3c"><circle cx="265" cy="98" r="6"/><circle cx="235" cy="56" r="6"/></g>
    <text x="5" y="185" font-size="11" fill="#fff">zee</text>
    ${m(1, 85, 116, 80, 90)} ${m(2, 150, 32, 110, 15)} ${m(3, 285, 86, 290, 40)} ${m(4, 360, 138, 385, 105)} ${m(5, 360, 156, 390, 178)}
  </svg>`
};
Object.entries(SVG).forEach(([n, f]) => Toets.figuur(n, f));
})();
