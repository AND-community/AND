import { test } from "node:test";
import assert from "node:assert/strict";
import * as fs from "node:fs";
import * as os from "node:os";
import * as path from "node:path";
import { createGroup, createProject, saveProject } from "./groupProjectStore";
import { projeCalismaDizini, projeEtkinCalismaDizini } from "./paths";
import { findProjectForFolder } from "./projectLocator";

function tmpDir(t: { after: (fn: () => void) => void }): string {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "and-vscode-locator-"));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  return dir;
}

test("projeEtkinCalismaDizini: calisma_yolu varsa onu, yoksa varsayilan calisma dizinini doner", (t) => {
  const root = tmpDir(t);
  const ozel = path.join(root, "ozel-klasor");

  assert.equal(
    projeEtkinCalismaDizini(root, { id: "abc", calisma_yolu: `  ${ozel}  ` }),
    ozel
  );
  assert.equal(
    projeEtkinCalismaDizini(root, { id: "abc", calisma_yolu: "   " }),
    projeCalismaDizini(root, "abc")
  );
  assert.equal(
    projeEtkinCalismaDizini(root, { id: "abc" }),
    projeCalismaDizini(root, "abc")
  );
});

test("findProjectForFolder: ozel calisma_yolu ve varsayilan calisma dizinini bulur", (t) => {
  const root = tmpDir(t);
  const g = createGroup(root, "deneme", { ad: "ben", peer_id: "peer1" });

  const ozelProje = createProject(root, g.id, "web proje");
  const ozelKlasor = path.join(tmpDir(t), "Proje9 Bootstrap");
  fs.mkdirSync(ozelKlasor, { recursive: true });
  ozelProje.calisma_yolu = ozelKlasor;
  saveProject(root, ozelProje);

  const varsayilanProje = createProject(root, g.id, "normal proje");

  const bulunanOzel = findProjectForFolder(root, ozelKlasor);
  assert.equal(bulunanOzel?.proje.id, ozelProje.id);

  const bulunanVarsayilan = findProjectForFolder(root, projeCalismaDizini(root, varsayilanProje.id));
  assert.equal(bulunanVarsayilan?.proje.id, varsayilanProje.id);
});
