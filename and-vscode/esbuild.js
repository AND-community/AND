// esbuild.js — extension.ts'i tek bir CommonJS paketine (dist/extension.js)
// derler. "vscode" modülü VS Code tarafından çalışma anında sağlanır, bu
// yüzden external bırakılır; jszip gibi npm bağımlılıkları paket içine
// gömülür (kullanıcı node_modules kurmadan .vsix'i kurabilsin diye). Gömülen
// paketlerin lisans bildirimleri her derlemede THIRD_PARTY_NOTICES.txt'ye
// yazılır (bkz. bildirimler.js). AYARLAR, bildirimlerin güncelliğini denetleyen
// test (src/bildirimler.test.ts) paketi aynı biçimde derlesin diye dışa açılır.

const esbuild = require("esbuild");
const bildirimler = require("./bildirimler");

const AYARLAR = {
  absWorkingDir: __dirname,
  entryPoints: ["src/extension.ts"],
  bundle: true,
  outfile: "dist/extension.js",
  external: ["vscode"],
  format: "cjs",
  platform: "node",
  target: "node18",
};

async function build() {
  const watch = process.argv.includes("--watch");
  const production = process.argv.includes("--production");
  const ctx = await esbuild.context({
    ...AYARLAR,
    sourcemap: !production,
    minify: production,
    metafile: true,
    logLevel: "info",
  });

  if (watch) {
    await ctx.watch();
  } else {
    const sonuc = await ctx.rebuild();
    await ctx.dispose();
    bildirimler.yaz(sonuc.metafile, __dirname);
  }
}

module.exports = { AYARLAR };

if (require.main === module) {
  build().catch((err) => {
    console.error(err);
    process.exit(1);
  });
}
