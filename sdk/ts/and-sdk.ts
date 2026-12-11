// Zero-dependency AssemblyScript (TypeScript -> WASI) SDK for portable `.and` plugins.
// Compile with: `asc assembly/index.ts -o plugin.wasm --optimize` (with WASI shim)

// @ts-ignore AssemblyScript decorator
@external("and", "api_cagir")
declare function hostApiCagir(reqPtr: u32, reqLen: u32): i32;

// @ts-ignore AssemblyScript decorator
@external("and", "api_oku")
declare function hostApiOku(bufPtr: u32, bufLen: u32): i32;

export function jsonEscape(s: string): string {
  let out = "";
  for (let i = 0; i < s.length; i++) {
    const c = s.charCodeAt(i);
    if (c === 34) out += '\\"';
    else if (c === 92) out += "\\\\";
    else if (c === 10) out += "\\n";
    else if (c === 13) out += "\\r";
    else if (c === 9) out += "\\t";
    else out += String.fromCharCode(c);
  }
  return out;
}

export function apiCallRaw(method: string, path: string, bodyJson: string = ""): string {
  const req =
    '{"method":"' + jsonEscape(method) +
    '","path":"' + jsonEscape(path) +
    '","body":"' + jsonEscape(bodyJson) + '"}';
  const reqBuf = String.UTF8.encode(req);
  const n = hostApiCagir(changetype<u32>(reqBuf), <u32>reqBuf.byteLength);
  if (n <= 0) return "";
  const respBuf = new ArrayBuffer(n);
  const ok = hostApiOku(changetype<u32>(respBuf), <u32>n);
  if (ok < 0) return "";
  return String.UTF8.decode(respBuf.slice(0, ok));
}

export function kvGet(key: string): string {
  return apiCallRaw("GET", "/api/v1/kv/get?key=" + encodeURIComponent(key));
}

export function kvSet(key: string, valueBase64: string): string {
  return apiCallRaw(
    "POST",
    "/api/v1/kv/set",
    '{"key":"' + jsonEscape(key) + '","value":"' + jsonEscape(valueBase64) + '"}',
  );
}

export function p2pJoin(channel: string): string {
  return apiCallRaw("POST", "/api/v1/p2p/join", '{"channel":"' + jsonEscape(channel) + '"}');
}

export function p2pPublish(channel: string, dataBase64: string): string {
  return apiCallRaw(
    "POST",
    "/api/v1/p2p/publish",
    '{"channel":"' + jsonEscape(channel) + '","data":"' + jsonEscape(dataBase64) + '"}',
  );
}

export function netFetch(method: string, url: string, bodyBase64: string = ""): string {
  return apiCallRaw(
    "POST",
    "/api/v1/net/fetch",
    '{"method":"' + jsonEscape(method) + '","url":"' + jsonEscape(url) + '","body_b64":"' + jsonEscape(bodyBase64) + '"}',
  );
}

export function sendLine(jsonLine: string): void {
  process.stdout.write(jsonLine + "\n");
}

export function sendWebMessage(rawJson: string): void {
  sendLine('{"tur":"webMesaj","veri":' + rawJson + "}");
}

export function notify(text: string, durum: string = "bilgi"): void {
  sendLine('{"tur":"bildirim","metin":"' + jsonEscape(text) + '","durum":"' + jsonEscape(durum) + '"}');
}
