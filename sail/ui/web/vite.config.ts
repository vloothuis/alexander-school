import { defineConfig, type Plugin } from "vite";

// De dev-server stuurt de Halyard-API door naar een draaiende oefentoets-server.
// Start die met `-allowed-origin http://localhost:5177`.
const target = process.env["OEFENTOETS_URL"] || "http://localhost:8080";

// Schrijft dist/.gitkeep: git bewaart dat bestand, zodat de Go-embed van dist/
// ook zonder build compileert. emptyOutDir zou het anders weghalen.
function keepDist(): Plugin {
  return {
    name: "keep-dist",
    apply: "build",
    generateBundle() {
      this.emitFile({ type: "asset", fileName: ".gitkeep", source: "" });
    },
  };
}

export default defineConfig({
  root: import.meta.dirname,
  base: "/",
  plugins: [keepDist()],
  // Eén kopie van Lit en van de core, gedeeld door de client en de renderers.
  resolve: { dedupe: ["lit", "@sourcehaven/halyard"] },
  build: { outDir: "dist", emptyOutDir: true, assetsDir: "assets" },
  server: { port: 5177, proxy: { "/api/halyard": { target } } },
});
