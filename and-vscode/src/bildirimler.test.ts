// THIRD_PARTY_NOTICES.txt, .vsix'e gömülen npm paketlerinin lisans
// bildirimleridir (bkz. bildirimler.js). Paket bellekte esbuild.js'in
// ayarlarıyla yeniden derlenir; depodaki dosya o derlemenin üreteceğiyle
// aynı olmalı. Bir bağımlılık eklenince, çıkınca ya da sürümü değişince bu
// test "npm run build" çalıştırılana dek başarısız olur.

import * as assert from "node:assert/strict";
import * as fs from "node:fs";
import * as path from "node:path";
import { test } from "node:test";
import * as esbuild from "esbuild";

const KOK = path.resolve(__dirname, "..");
// eslint-disable-next-line @typescript-eslint/no-require-imports
const { AYARLAR } = require(path.join(KOK, "esbuild.js"));
// eslint-disable-next-line @typescript-eslint/no-require-imports
const bildirimler = require(path.join(KOK, "bildirimler.js"));

test("THIRD_PARTY_NOTICES.txt gömülen paketlerle güncel", async () => {
  const sonuc = await esbuild.build({ ...AYARLAR, write: false, metafile: true, logLevel: "silent" });
  const beklenen: string = bildirimler.uret(sonuc.metafile, KOK);
  const dosya = fs.readFileSync(path.join(KOK, bildirimler.DOSYA), "utf8").replace(/\r/g, "");
  assert.equal(dosya, beklenen, "THIRD_PARTY_NOTICES.txt eski; npm run build ile yeniden üret");
});

test("gömülen her paketin lisans metni bildirimde", async () => {
  const sonuc = await esbuild.build({ ...AYARLAR, write: false, metafile: true, logLevel: "silent" });
  const paketler: { ad: string; surum: string }[] = bildirimler.paketler(sonuc.metafile, KOK);
  assert.ok(paketler.some((p) => p.ad === "jszip"), "jszip pakete gömülü olmalı");
  const metin: string = bildirimler.uret(sonuc.metafile, KOK);
  for (const p of paketler) {
    assert.ok(metin.includes(`\n${p.ad} ${p.surum}\n`), `${p.ad} ${p.surum} için lisans bölümü yok`);
  }
  assert.ok(metin.includes("Jean-loup Gailly"), "pako'nun zlib (Zlib lisansı) bildirimi yok");
});
