/* Single-header C99 WASI SDK for portable .and AND plugins.
 * Compile with wasi-sdk:
 *   clang --target=wasm32-wasip1 -O2 -o plugin.wasm main.c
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

/* Calls an AND API endpoint. Caller must free() the returned string (or NULL on error). */
static inline char *and_api_call(const char *method, const char *path, const char *body_json) {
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
    if (ok < 0) {
        free(resp);
        return NULL;
    }
    resp[ok] = '\0';
    return resp;
}

static inline void and_send_line(const char *json_line) {
    if (!json_line) return;
    fputs(json_line, stdout);
    fputc('\n', stdout);
    fflush(stdout);
}

static inline void and_send_web_msg(const char *raw_json) {
    printf("{\"tur\":\"webMesaj\",\"veri\":%s}\n", raw_json ? raw_json : "{}");
    fflush(stdout);
}

static inline void and_notify(const char *text, const char *durum) {
    size_t cap = 64 + and_json_escaped_len(text) + and_json_escaped_len(durum);
    char *line = (char *)malloc(cap);
    if (!line) return;
    char *p = line;
    memcpy(p, "{\"tur\":\"bildirim\",\"metin\":\"", 27); p += 27;
    p = and_write_escaped(p, text);
    memcpy(p, "\",\"durum\":\"", 11); p += 11;
    p = and_write_escaped(p, durum ? durum : "bilgi");
    memcpy(p, "\"}", 3); p += 2;
    *p = '\0';
    and_send_line(line);
    free(line);
}

#endif /* AND_SDK_H */
