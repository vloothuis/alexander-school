// Opnieuw inloggen. Is de login verlopen, dan geeft de server 401. De
// webclient volgt geen redirect, maar Pratique laat inloggen als de browser
// de pagina opnieuw opent. Daarom herlaadt deze fetch de pagina, hoogstens
// één keer per minuut: helpt het niet, dan toont de client de fout.

const SLEUTEL = "oefentoets.herladen";
const WACHT = 60_000;

export interface Omgeving {
  fetch: typeof fetch;
  herlaad: () => void;
  opslag: () => Pick<Storage, "getItem" | "setItem">;
  nu: () => number;
}

export function metOpnieuwInloggen(o: Omgeving): typeof fetch {
  let bezig = false;
  return async (input, init) => {
    const res = await o.fetch(input, init);
    if (res.status !== 401) return res;
    if (!bezig && !magHerladen(o)) return res;
    if (!bezig) {
      bezig = true;
      o.herlaad();
    }
    // De pagina gaat weg. Zonder antwoord toont de client intussen geen fout.
    return new Promise<Response>(() => {});
  };
}

/** Onthoudt het tijdstip. Kan dat niet, dan is herladen een risico op een lus. */
function magHerladen(o: Omgeving): boolean {
  try {
    const opslag = o.opslag();
    const vorige = Number(opslag.getItem(SLEUTEL) ?? "0");
    const nu = o.nu();
    // Een tijdstip in de toekomst (de klok ging terug) telt niet.
    if (vorige <= nu && nu - vorige < WACHT) return false;
    opslag.setItem(SLEUTEL, String(nu));
    return opslag.getItem(SLEUTEL) === String(nu);
  } catch {
    return false;
  }
}
