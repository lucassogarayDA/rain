# Rust engine

Rain keeps its Go CLI and starts the Rust engine as a separate process.

## First migration slice

The first Rust-owned operation is deterministic resource input hashing. The Go
build pipeline still discovers the files and preserves the existing SHA-256
input format. When `rain-engine` is available, Go sends one versioned JSON
request and Rust hashes the files. If the worker is not installed, the existing
Go implementation remains the fallback.

## Build

From the repository root:

```sh
cd engine
cargo build --release
```

Make the resulting `engine/target/release/rain-engine` executable available on
`PATH`, or point Rain to it with `RAIN_ENGINE_PATH`.

## Process protocol

Protocol version: `1`

The process reads one JSON request from stdin and writes one JSON response to
stdout. Diagnostics belong on stderr. The initial operation is `hash_files`.

```json
{
  "protocol": 1,
  "operation": "hash_files",
  "files": [
    {"name": "AndroidManifest.xml", "path": "app/src/main/AndroidManifest.xml"}
  ]
}
```

The hash preserves the existing Rain algorithm: for each input, in caller
provided order, SHA-256 the file contents, then append the UTF-8 file name,
a zero byte, the file digest, and another zero byte to the aggregate SHA-256.

The protocol is intentionally versioned so later engine operations can be
added without coupling Go and Rust implementation details.
