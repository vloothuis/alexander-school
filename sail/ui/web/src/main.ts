import type {} from "@sourcehaven/halyard/lit/app";
import { Renderers } from "@sourcehaven/halyard/lit";
import { registerComponents } from "@sourcehaven/halyard-components";
import "@sourcehaven/halyard-components/style.css";

// De Halyard-webclient met de renderers van halyard-components, op de binding
// van de oefentoets-server. Paden van pagina's zijn paden in de adresbalk; de
// server serveert deze shell voor elk pad buiten /api/.
const base = new URL("/api/halyard", location.href).href;

// rela weigert een /api/-verzoek zonder Origin of Referer. Een browser laat
// Origin weg bij een GET op dezelfde origin, dus de Referer moet er altijd zijn.
const fetchMetOrigin: typeof fetch = (input, init) => {
  const headers = new Headers(init?.headers);
  headers.set("Origin", location.origin);
  return globalThis.fetch(input, { ...init, headers, credentials: "same-origin", referrerPolicy: "same-origin" });
};

const app = document.querySelector("halyard-app")!;
app.renderers = registerComponents(new Renderers());
app.fetch = fetchMetOrigin;
// Een plaatje in Markdown of op een flashcard is een pad op de server.
app.asset = (path: string) => base + path;
app.server = base;
await import("@sourcehaven/halyard/lit/app");
