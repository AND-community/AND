# AND Rust WASI SDK (`and_sdk`)

Zero-dependency Rust helpers for portable `.and` plugins targeting `wasm32-wasip1`.

## Quick Start

```sh
rustup target add wasm32-wasip1
and eklenti yeni ornek_rust --dil rust --webui
cd ornek_rust
cargo build --target wasm32-wasip1 --release
cp target/wasm32-wasip1/release/*.wasm plugin.wasm
and eklenti paketle .
```
