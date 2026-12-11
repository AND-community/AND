// Zero-dependency AssemblyScript (TypeScript -> WASI) SDK for portable `.and` plugins.
// Compile with: `asc assembly/index.ts -o plugin.wasm --optimize`

// @ts-ignore AssemblyScript decorator
@external("and", "api_cagir")
declare function hostApiCagir(reqPtr: u32, reqLen: u32): i32;

// @ts-ignore AssemblyScript decorator
@external("and", "api_oku")
declare function hostApiOku(bufPtr: u32, bufLen: u32): i32;

// @ts-ignore AssemblyScript WASI preview1
@external("wasi_snapshot_preview1", "fd_write")
declare function wasiFdWrite(fd: i32, iovsPtr: i32, iovsLen: i32, nwrittenPtr: i32): i32;

// @ts-ignore AssemblyScript WASI preview1
@external("wasi_snapshot_preview1", "fd_read")
declare function wasiFdRead(fd: i32, iovsPtr: i32, iovsLen: i32, nreadPtr: i32): i32;

function writeStdout(text: string): void {
  const bytes = String.UTF8.encode(text);
  const len = bytes.byteLength;
  if (len <= 0) return;
  const iov = new ArrayBuffer(12);
  store<u32>(changetype<usize>(iov), changetype<u32>(bytes));
  store<u32>(changetype<usize>(iov) + 4, <u32>len);
  wasiFdWrite(1, changetype<i32>(iov), 1, changetype<i32>(iov) + 8);
}

export function readStdinLine(): string | null {
  let acc: Array<u8> = [];
  const ch = new ArrayBuffer(1);
  const iov = new ArrayBuffer(12);
  store<u32>(changetype<usize>(iov), changetype<u32>(ch));
  store<u32>(changetype<usize>(iov) + 4, 1);
  while (true) {
    store<u32>(changetype<usize>(iov) + 8, 0);
    const err = wasiFdRead(0, changetype<i32>(iov), 1, changetype<i32>(iov) + 8);
    const nread = load<u32>(changetype<usize>(iov) + 8);
    if (err !== 0 || nread === 0) {
      if (acc.length === 0) return null;
      break;
    }
    const b = load<u8>(changetype<usize>(ch));
    if (b === 10) break;
    if (b !== 13) acc.push(b);
  }
  const out = new ArrayBuffer(acc.length);
  for (let i = 0; i < acc.length; i++) {
    store<u8>(changetype<usize>(out) + i, acc[i]);
  }
  return String.UTF8.decode(out);
}

export function jsonEscape(s: string): string {
  let out = "";
  const hex = "0123456789abcdef";
  for (let i = 0; i < s.length; i++) {
    const c = s.charCodeAt(i);
    if (c === 34) out += '\\"';
    else if (c === 92) out += "\\\\";
    else if (c === 10) out += "\\n";
    else if (c === 13) out += "\\r";
    else if (c === 9) out += "\\t";
    else if (c < 0x20) {
      out += "\\u00" + hex.charAt((c >> 4) & 0xf) + hex.charAt(c & 0xf);
    } else {
      out += String.fromCharCode(c);
    }
  }
  return out;
}

function urlEncode(s: string): string {
  const bytes = String.UTF8.encode(s);
  const hex = "0123456789ABCDEF";
  let out = "";
  for (let i = 0; i < bytes.byteLength; i++) {
    const b = load<u8>(changetype<usize>(bytes) + i);
    const isUnreserved =
      (b >= 65 && b <= 90) ||
      (b >= 97 && b <= 122) ||
      (b >= 48 && b <= 57) ||
      b === 45 ||
      b === 95 ||
      b === 46 ||
      b === 126;
    if (isUnreserved) {
      out += String.fromCharCode(b);
    } else {
      out += "%" + hex.charAt((b >> 4) & 0xf) + hex.charAt(b & 0xf);
    }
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
  if (ok < 0 || ok > n) return "";
  return String.UTF8.decode(respBuf.slice(0, ok));
}

export function kvGet(key: string): string {
  return apiCallRaw("GET", "/api/v1/kv/get?key=" + urlEncode(key));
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
    '{"channel":"' + jsonEscape(channel) + '","payload_b64":"' + jsonEscape(dataBase64) + '"}',
  );
}

export function netFetch(method: string, url: string, bodyStr: string = ""): string {
  return apiCallRaw(
    "POST",
    "/api/v1/net/fetch",
    '{"method":"' + jsonEscape(method) + '","url":"' + jsonEscape(url) + '","body":"' + jsonEscape(bodyStr) + '"}',
  );
}

function stripNewlines(s: string): string {
  let out = "";
  for (let i = 0; i < s.length; i++) {
    const c = s.charCodeAt(i);
    if (c === 10 || c === 13) out += " ";
    else out += String.fromCharCode(c);
  }
  return out;
}

export function sendLine(jsonLine: string): void {
  writeStdout(stripNewlines(jsonLine) + "\n");
}

export function sendWebMessage(rawJson: string): void {
  sendLine('{"tur":"webMesaj","veri":' + stripNewlines(rawJson) + "}");
}

export function notify(text: string, durum: string = "bilgi"): void {
  sendLine('{"tur":"bildirim","metin":"' + jsonEscape(text) + '","durum":"' + jsonEscape(durum) + '"}');
}
