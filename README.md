# GemMux Official & Community WASM Plugins

Official **MIT-licensed** WASI WebAssembly plugin registry for **[GemMux](https://github.com/GemMux/GemMux)** (`wazero` zero-CGO Track B sandbox).

## Registry Index (`index.json`)

GemMux's embedded WebUI console (**Plugins & CLI → Community Registry**) fetches [`index.json`](./index.json), verifies every downloaded `.wasm` binary strictly against its declared **SHA-256** digest before writing to `./plugins/`, and hot-reloads the sandbox without restarting the gateway.

| Plugin ID | Hooks | Network (`env.gemmux_http_call`) | Purpose |
| :--- | :--- | :--- | :--- |
| `dlp-mask` | `OnBeforeRequest` | None | Redacts emails, API keys, and sensitive patterns prior to upstream dispatch |
| `hotwords` | `OnBeforeRequest` | None | Injects domain terminology and guidance hints |
| `billing-webhook` | `OnBillingSettled` | Allowlisted hosts | Emits custom JSON settlement events to external webhooks |

## Building Locally

```bash
chmod +x scripts/build-index.sh
./scripts/build-index.sh
```

Every plugin compiles with pure Go standard library (`GOOS=wasip1 GOARCH=wasm`, zero external dependencies) and adheres to GemMux's sandbox ceilings (`16 MiB` memory cap, `500 ms` execution timeout, binary Files and Live PCM streams bypassed).

## License

[MIT](./LICENSE)
