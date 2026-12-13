"use strict";
const test = require("node:test");
const assert = require("node:assert");
const { execFileSync } = require("node:child_process");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");

const zetOm = doel => execFileSync(process.execPath, [path.join(__dirname, "omzetten.js"), doel], { encoding: "utf8" });
const alles = map => Object.fromEntries(fs.readdirSync(map, { recursive: true })
  .filter(f => fs.statSync(path.join(map, f)).isFile()).sort()
  .map(f => [f, fs.readFileSync(path.join(map, f), "utf8")]));

test("opnieuw omzetten verandert niets", t => {
  const doel = fs.mkdtempSync(path.join(os.tmpdir(), "omzetten-"));
  t.after(() => fs.rmSync(doel, { recursive: true }));
  zetOm(doel);
  const vragen = path.join(doel, "entities/vragen");
  const [eerste] = fs.readdirSync(vragen);
  assert.match(eerste, /^VR-[0-9A-Z]{6}\.md$/);
  fs.appendFileSync(path.join(vragen, eerste), "Aangepast door een docent.\n");
  const voor = alles(doel);
  assert.match(zetOm(doel), /overgeslagen/);
  assert.deepStrictEqual(alles(doel), voor);
});

test("de toetsen in deze repo staan al in rela", () => {
  const namen = fs.readdirSync(path.join(__dirname, "../../toetsen/entities/toetsen"));
  const doel = fs.mkdtempSync(path.join(os.tmpdir(), "omzetten-"));
  try {
    zetOm(doel);
    assert.deepStrictEqual(fs.readdirSync(path.join(doel, "entities/toetsen")).sort(), namen.sort());
  } finally { fs.rmSync(doel, { recursive: true }); }
});
