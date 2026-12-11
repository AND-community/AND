# AND C WASI SDK (`and_sdk.h`)

Single-header C99 SDK for portable `.and` plugins compiled with `wasi-sdk`.

## Quick Start

```sh
and eklenti yeni ornek_c --dil c --webui
cd ornek_c
clang --target=wasm32-wasip1 -O2 -o plugin.wasm main.c
and eklenti paketle .
```
