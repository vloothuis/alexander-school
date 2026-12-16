import type {} from "@sourcehaven/halyard/lit/app";
import { Renderers } from "@sourcehaven/halyard/lit";
import { registerComponents } from "@sourcehaven/halyard-components";
import "@sourcehaven/halyard-components/style.css";
import { metOpnieuwInloggen } from "./opnieuw";

// De Halyard-webclient met de renderers van halyard-components, op de binding
// van de oefentoets-server. Paden van pagina's zijn paden in de adresbalk; de
// server serveert deze shell voor elk pad buiten /api/.
const base = new URL("/api/halyard", location.href).href;

// rela weigert een /api/-verzoek zonder Origin of Referer. Een browser laat
// Origin weg bij een GET op dezelfde origin en laat een script hem niet
// zetten, dus de Referer moet er altijd zijn.
const fetchMetReferer: typeof fetch = (input, init) =>
  globalThis.fetch(input, { ...init, credentials: "same-origin", referrerPolicy: "same-origin" });

const app = document.querySelector("halyard-app")!;
app.renderers = registerComponents(new Renderers());
app.fetch = metOpnieuwInloggen({
  fetch: fetchMetReferer,
  herlaad: () => location.reload(),
  opslag: () => sessionStorage,
  nu: Date.now,
});
// Een plaatje in Markdown of op een flashcard is een pad op de server.
app.asset = (path: string) => base + path;
app.server = base;
await import("@sourcehaven/halyard/lit/app");
// De Halyard-inspector (Outline en Pick) voor wie de pagina's bouwt: altijd
// in de dev-server en in een debug-build (`npm run build:debug`), anders met
// ?inspect in het adres. Hij leest alleen en zit in een eigen bestand, dat een
// leerling niet laadt.
if (import.meta.env.MODE !== "production" || new URLSearchParams(location.search).has("inspect")) {
  await import("@sourcehaven/halyard/lit/inspect");
}
