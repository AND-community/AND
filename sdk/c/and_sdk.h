/* Single-header C99 WASI SDK for portable .and AND plugins.
 * Compile with wasi-sdk:
 *   $WASI_SDK_PATH/bin/clang --target=wasm32-wasip1 -O2 -o plugin.wasm main.c
 */
#ifndef AND_SDK_H
#define AND_SDK_H

#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#ifdef __wasm__
__attribute__((import_module("and"), import_name("api_cagir")))
extern int32_t and_host_api_cagir(uint32_t req_ptr, uint32_t req_len);

__attribute__((import_module("and"), import_name("api_oku")))
extern int32_t and_host_api_oku(uint32_t buf_ptr, uint32_t buf_len);
#else
static inline int32_t and_host_api_cagir(uint32_t req_ptr, uint32_t req_len) {
    (void)req_ptr; (void)req_len; return -1;
}
static inline int32_t and_host_api_oku(uint32_t buf_ptr, uint32_t buf_len) {
    (void)buf_ptr; (void)buf_len; return -1;
}
#endif

static inline size_t and_json_escaped_len(const char *s) {
    size_t n = 0;
    for (; s && *s; s++) {
        unsigned char c = (unsigned char)*s;
        if (c == '"' || c == '\\' || c == '\n' || c == '\r' || c == '\t') n += 2;
        else if (c < 0x20) n += 6;
        else n += 1;
    }
    return n;
}

static inline char *and_write_escaped(char *dst, const char *s) {
    for (; s && *s; s++) {
        unsigned char c = (unsigned char)*s;
        switch (c) {
            case '"':  *dst++ = '\\'; *dst++ = '"'; break;
            case '\\': *dst++ = '\\'; *dst++ = '\\'; break;
            case '\n': *dst++ = '\\'; *dst++ = 'n'; break;
            case '\r': *dst++ = '\\'; *dst++ = 'r'; break;
            case '\t': *dst++ = '\\'; *dst++ = 't'; break;
            default:
                if (c < 0x20) {
                    dst += sprintf(dst, "\\u%04x", c);
                } else {
                    *dst++ = (char)c;
                }
        }
    }
    return dst;
}

static inline size_t and_url_encoded_len(const char *s) {
    size_t n = 0;
    for (; s && *s; s++) {
        unsigned char c = (unsigned char)*s;
        if ((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
            c == '-' || c == '_' || c == '.' || c == '~') {
            n += 1;
        } else {
            n += 3;
        }
    }
    return n;
}

static inline char *and_write_url_encoded(char *dst, const char *s) {
    static const char hex[] = "0123456789ABCDEF";
    for (; s && *s; s++) {
        unsigned char c = (unsigned char)*s;
        if ((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
            c == '-' || c == '_' || c == '.' || c == '~') {
            *dst++ = (char)c;
        } else {
            *dst++ = '%';
            *dst++ = hex[(c >> 4) & 0xF];
            *dst++ = hex[c & 0xF];
        }
    }
    return dst;
}

/* Calls an AND API endpoint. Caller must free() the returned string (or NULL on error). */
static inline char *and_api_call(const char *method, const char *path, const char *body_json) {
    if (!method || !path) return NULL;
    if (!body_json) body_json = "";
    size_t cap = 64 + and_json_escaped_len(method) + and_json_escaped_len(path) + and_json_escaped_len(body_json);
    char *req = (char *)malloc(cap);
    if (!req) return NULL;

    char *p = req;
    memcpy(p, "{\"method\":\"", 11); p += 11;
    p = and_write_escaped(p, method);
    memcpy(p, "\",\"path\":\"", 10); p += 10;
    p = and_write_escaped(p, path);
    memcpy(p, "\",\"body\":\"", 10); p += 10;
    p = and_write_escaped(p, body_json);
    memcpy(p, "\"}", 3); p += 2;

    int32_t n = and_host_api_cagir((uint32_t)(uintptr_t)req, (uint32_t)(p - req));
    free(req);
    if (n <= 0) return NULL;

    char *resp = (char *)malloc((size_t)n + 1);
    if (!resp) return NULL;
    int32_t ok = and_host_api_oku((uint32_t)(uintptr_t)resp, (uint32_t)n);
    if (ok < 0 || ok > n) {
        free(resp);
        return NULL;
    }
    resp[ok] = '\0';
    return resp;
}

static inline char *and_kv_get(const char *key) {
    if (!key) return NULL;
    size_t cap = 32 + and_url_encoded_len(key);
    char *path = (char *)malloc(cap);
    if (!path) return NULL;
    memcpy(path, "/api/v1/kv/get?key=", 19);
    char *end = and_write_url_encoded(path + 19, key);
    *end = '\0';
    char *res = and_api_call("GET", path, "");
    free(path);
    return res;
}

static inline char *and_kv_set(const char *key, const char *value_b64) {
    if (!key) return NULL;
    if (!value_b64) value_b64 = "";
    size_t cap = 32 + and_json_escaped_len(key) + and_json_escaped_len(value_b64);
    char *body = (char *)malloc(cap);
    if (!body) return NULL;
    char *p = body;
    memcpy(p, "{\"key\":\"", 8); p += 8;
    p = and_write_escaped(p, key);
    memcpy(p, "\",\"value\":\"", 11); p += 11;
    p = and_write_escaped(p, value_b64);
    memcpy(p, "\"}", 3);
    char *res = and_api_call("POST", "/api/v1/kv/set", body);
    free(body);
    return res;
}

static inline char *and_p2p_join(const char *channel) {
    if (!channel) return NULL;
    size_t cap = 32 + and_json_escaped_len(channel);
    char *body = (char *)malloc(cap);
    if (!body) return NULL;
    char *p = body;
    memcpy(p, "{\"channel\":\"", 12); p += 12;
    p = and_write_escaped(p, channel);
    memcpy(p, "\"}", 3);
    char *res = and_api_call("POST", "/api/v1/p2p/join", body);
    free(body);
    return res;
}

static inline char *and_p2p_publish(const char *channel, const char *payload_b64) {
    if (!channel) return NULL;
    if (!payload_b64) payload_b64 = "";
    size_t cap = 48 + and_json_escaped_len(channel) + and_json_escaped_len(payload_b64);
    char *body = (char *)malloc(cap);
    if (!body) return NULL;
    char *p = body;
    memcpy(p, "{\"channel\":\"", 12); p += 12;
    p = and_write_escaped(p, channel);
    memcpy(p, "\",\"payload_b64\":\"", 17); p += 17;
    p = and_write_escaped(p, payload_b64);
    memcpy(p, "\"}", 3);
    char *res = and_api_call("POST", "/api/v1/p2p/publish", body);
    free(body);
    return res;
}

static inline char *and_net_fetch(const char *method, const char *url, const char *body_str) {
    if (!method || !url) return NULL;
    if (!body_str) body_str = "";
    size_t cap = 48 + and_json_escaped_len(method) + and_json_escaped_len(url) + and_json_escaped_len(body_str);
    char *body = (char *)malloc(cap);
    if (!body) return NULL;
    char *p = body;
    memcpy(p, "{\"method\":\"", 11); p += 11;
    p = and_write_escaped(p, method);
    memcpy(p, "\",\"url\":\"", 9); p += 9;
    p = and_write_escaped(p, url);
    memcpy(p, "\",\"body\":\"", 10); p += 10;
    p = and_write_escaped(p, body_str);
    memcpy(p, "\"}", 3);
    char *res = and_api_call("POST", "/api/v1/net/fetch", body);
    free(body);
    return res;
}

static inline void and_send_line(const char *json_line) {
    if (!json_line) return;
    for (const char *s = json_line; *s; s++) {
        if (*s != '\r' && *s != '\n') {
            fputc(*s, stdout);
        }
    }
    fputc('\n', stdout);
    fflush(stdout);
}

static inline void and_send_web_msg(const char *raw_json) {
    fputs("{\"tur\":\"webMesaj\",\"veri\":", stdout);
    if (!raw_json) {
        fputs("{}", stdout);
    } else {
        for (const char *s = raw_json; *s; s++) {
            fputc((*s == '\r' || *s == '\n') ? ' ' : *s, stdout);
        }
    }
    fputs("}\n", stdout);
    fflush(stdout);
}

static inline void and_notify(const char *text, const char *durum) {
    if (!text) text = "";
    if (!durum) durum = "bilgi";
    size_t cap = 64 + and_json_escaped_len(text) + and_json_escaped_len(durum);
    char *line = (char *)malloc(cap);
    if (!line) return;
    char *p = line;
    memcpy(p, "{\"tur\":\"bildirim\",\"metin\":\"", 27); p += 27;
    p = and_write_escaped(p, text);
    memcpy(p, "\",\"durum\":\"", 11); p += 11;
    p = and_write_escaped(p, durum);
    memcpy(p, "\"}", 3); p += 2;
    *p = '\0';
    and_send_line(line);
    free(line);
}

#endif /* AND_SDK_H */
