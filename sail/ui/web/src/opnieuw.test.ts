import assert from "node:assert/strict";
import { test } from "node:test";
import { metOpnieuwInloggen } from "./opnieuw.ts";

function proef(statussen: number[], kapot = false) {
  const m = new Map<string, string>();
  const p = { nu: 1_000_000, herladen: 0 };
  const opslag = () => {
    if (kapot) throw new Error("geen opslag");
    return { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v) };
  };
  // nieuw is een nieuwe pagina: alleen sessionStorage blijft.
  const nieuw = () =>
    metOpnieuwInloggen({
      fetch: async () => new Response("", { status: statussen.shift() ?? 200 }),
      herlaad: () => void p.herladen++,
      opslag,
      nu: () => p.nu,
    });
  return { p, nieuw };
}

const wacht = (x: Promise<Response>) => Promise.race([x.then((r) => r.status), new Promise((r) => setTimeout(() => r("wacht"), 20))]);

test("twee keer 401 geeft één herlaadbeurt", async () => {
  const { p, nieuw } = proef([401, 401]);
  assert.equal(await wacht(nieuw()("/a")), "wacht");
  assert.equal(p.herladen, 1);
  assert.equal(await wacht(nieuw()("/a")), 401);
  assert.equal(p.herladen, 1);
});

test("een geslaagd verzoek ertussen geeft geen lus", async () => {
  const { p, nieuw } = proef([401, 200, 401]);
  await wacht(nieuw()("/a"));
  const f = nieuw();
  assert.equal(await wacht(f("/shell")), 200);
  assert.equal(await wacht(f("/page")), 401);
  assert.equal(p.herladen, 1);
});

test("twee verzoeken tegelijk herladen één keer, en later mag het weer", async () => {
  const { p, nieuw } = proef([401, 401, 401]);
  const f = nieuw();
  assert.deepEqual(await Promise.all([wacht(f("/a")), wacht(f("/b"))]), ["wacht", "wacht"]);
  assert.equal(p.herladen, 1);
  p.nu += 61_000;
  await wacht(nieuw()("/a"));
  assert.equal(p.herladen, 2);
});

test("zonder opslag, of bij een andere fout, herlaadt hij niet", async () => {
  const a = proef([401], true);
  assert.equal(await wacht(a.nieuw()("/a")), 401);
  const b = proef([403]);
  assert.equal(await wacht(b.nieuw()("/a")), 403);
  assert.equal(a.p.herladen + b.p.herladen, 0);
});
