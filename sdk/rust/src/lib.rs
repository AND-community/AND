//! Zero-dependency WASI SDK for portable `.and` plugins written in Rust (`wasm32-wasip1`).
//!
//! Host imports (`wasm_import_module = "and"`):
//! - `api_cagir(req_ptr, req_len) -> i32`: passes `{"method","path","body"}` JSON and returns response byte length.
//! - `api_oku(buf_ptr, buf_len) -> i32`: reads `{"status","body","error"}` JSON into linear memory.

use std::io::{self, Write};

#[cfg(target_arch = "wasm32")]
#[link(wasm_import_module = "and")]
extern "C" {
    fn api_cagir(req_ptr: u32, req_len: u32) -> i32;
    fn api_oku(buf_ptr: u32, buf_len: u32) -> i32;
}

#[cfg(not(target_arch = "wasm32"))]
unsafe fn api_cagir(_req_ptr: u32, _req_len: u32) -> i32 {
    -1
}

#[cfg(not(target_arch = "wasm32"))]
unsafe fn api_oku(_buf_ptr: u32, _buf_len: u32) -> i32 {
    -1
}

/// Calls an AND host API endpoint (e.g. `GET /api/v1/identity`, `POST /api/v1/kv/set`).
/// Returns the raw JSON envelope `{"status":...,"body":...,"error":...}` as UTF-8.
pub fn api_call_raw(method: &str, path: &str, body_json: &str) -> Result<String, String> {
    let payload = format!(
        r#"{{"method":"{}","path":"{}","body":{}}}"#,
        json_escape(method),
        json_escape(path),
        json_string(body_json)
    );
    let bytes = payload.as_bytes();
    let len = unsafe { api_cagir(bytes.as_ptr() as u32, bytes.len() as u32) };
    if len <= 0 {
        return Err(format!("and.api_cagir failed with code {len}"));
    }
    let mut buf = vec![0u8; len as usize];
    let read = unsafe { api_oku(buf.as_mut_ptr() as u32, buf.len() as u32) };
    if read < 0 || (read as usize) > buf.len() {
        return Err(format!("and.api_oku failed with code {read}"));
    }
    String::from_utf8(buf[..read as usize].to_vec()).map_err(|e| e.to_string())
}

pub fn kv_get(key: &str) -> Result<String, String> {
    api_call_raw("GET", &format!("/api/v1/kv/get?key={}", url_encode_basic(key)), "")
}

pub fn kv_set(key: &str, value_b64: &str) -> Result<String, String> {
    let body = format!(
        r#"{{"key":"{}","value":"{}"}}"#,
        json_escape(key),
        json_escape(value_b64)
    );
    api_call_raw("POST", "/api/v1/kv/set", &body)
}

pub fn p2p_join(channel: &str) -> Result<String, String> {
    let body = format!(r#"{{"channel":"{}"}}"#, json_escape(channel));
    api_call_raw("POST", "/api/v1/p2p/join", &body)
}

pub fn p2p_publish(channel: &str, data_b64: &str) -> Result<String, String> {
    let body = format!(
        r#"{{"channel":"{}","payload_b64":"{}"}}"#,
        json_escape(channel),
        json_escape(data_b64)
    );
    api_call_raw("POST", "/api/v1/p2p/publish", &body)
}

pub fn p2p_poll(since_seq: u64, limit: u32) -> Result<String, String> {
    api_call_raw(
        "GET",
        &format!("/api/v1/p2p/poll?since={since_seq}&limit={limit}"),
        "",
    )
}

pub fn net_fetch(method: &str, url: &str, body_str: &str) -> Result<String, String> {
    let body = format!(
        r#"{{"method":"{}","url":"{}","body":"{}"}}"#,
        json_escape(method),
        json_escape(url),
        json_escape(body_str)
    );
    api_call_raw("POST", "/api/v1/net/fetch", &body)
}

/// Writes a single newline-delimited protocol JSON line to AND stdout and flushes.
pub fn send_line(json_line: &str) {
    let clean = json_line.replace(['\r', '\n'], "");
    let mut out = io::stdout().lock();
    let _ = out.write_all(clean.as_bytes());
    let _ = out.write_all(b"\n");
    let _ = out.flush();
}

/// Sends a JSON payload to the sandboxed `assets/ui` Web UI iframe (`webMesaj`).
pub fn send_web_message(raw_json: &str) {
    let clean = raw_json.replace(['\r', '\n'], " ");
    send_line(&format!(r#"{{"tur":"webMesaj","veri":{clean}}}"#));
}

/// Shows an AND toast notification (`durum`: `"bilgi"`, `"iyi"`, `"uyari"`, `"hata"`).
pub fn notify(text: &str, durum: &str) {
    send_line(&format!(
        r#"{{"tur":"bildirim","metin":"{}","durum":"{}"}}"#,
        json_escape(text),
        json_escape(durum)
    ));
}

/// Requests AND's host-mediated single-file picker (`dosyaAc`).
pub fn request_open_file(id: &str, title: &str, accept: &str, max_bytes: u64) {
    send_line(&format!(
        r#"{{"tur":"dosyaAc","id":"{}","baslik":"{}","kabul":"{}","enBuyuk":{}}}"#,
        json_escape(id),
        json_escape(title),
        json_escape(accept),
        max_bytes
    ));
}

/// Requests user-confirmed file save (`dosyaKaydet`).
pub fn request_save_file(name: &str, mime_type: &str, data_base64: &str) {
    send_line(&format!(
        r#"{{"tur":"dosyaKaydet","ad":"{}","turMime":"{}","veriBase64":"{}"}}"#,
        json_escape(name),
        json_escape(mime_type),
        json_escape(data_base64)
    ));
}

pub fn json_escape(s: &str) -> String {
    let mut out = String::with_capacity(s.len());
    for c in s.chars() {
        match c {
            '"' => out.push_str(r#"\""#),
            '\\' => out.push_str(r#"\\"#),
            '\n' => out.push_str(r#"\n"#),
            '\r' => out.push_str(r#"\r"#),
            '\t' => out.push_str(r#"\t"#),
            c if (c as u32) < 0x20 => out.push_str(&format!(r"\u{:04x}", c as u32)),
            c => out.push(c),
        }
    }
    out
}

fn json_string(s: &str) -> String {
    format!(r#""{}""#, json_escape(s))
}

fn url_encode_basic(s: &str) -> String {
    let mut out = String::with_capacity(s.len());
    for b in s.bytes() {
        match b {
            b'A'..=b'Z' | b'a'..=b'z' | b'0'..=b'9' | b'-' | b'_' | b'.' | b'~' => {
                out.push(b as char);
            }
            _ => out.push_str(&format!("%{b:02X}")),
        }
    }
    out
}
