# discord-phoenix

Configuration manifest verifier and build-channel helper in **Go** for **Discord Phoenix** native **Rust / GPUI** client workflows (`Sunbird` / `DiscordPhoenixPatcher` / `Gravecord` ecosystem)—validating experimental flag toggles, native plugin sandboxes, and GPU-accelerated voice/stream layouts without Electron overhead.

<p align="center">
<img width="1280" height="800" alt="images1" src="https://github.com/user-attachments/assets/181889a8-728e-497d-803f-432b9a14f1ee" />
<img width="1280" height="800" alt="images2" src="https://github.com/user-attachments/assets/8714cdce-7873-4580-ac65-42280d1bbf2b" />


## Native GPUI Build & Sunbird Plugin Manifests (Go)

- **Manifest Guard (`internal/phoenix/manifest.go`)** — validates client build channels (`alpha`, `canary`), enforces strict plugin runtime boundaries (`sandbox-ts`), and verifies experiment overrides cleanly.
- **Starter Config (`configs/sunbird_plugins.json`)** — defines enabled UI plugins (`AccountPanelServerProfile`, `AddAttachments`, `AlwaysAnimate`), voice noise suppression modes, and `--no-experiments` flags.
<img width="1280" height="800" alt="images3" src="https://github.com/user-attachments/assets/31a452e3-64ab-4f04-aafd-9e7fc65779e1" />

```bash
go run ./cmd/phoenix-ctl -config configs/sunbird_plugins.json
```

<p align="center">
<img width="1280" height="800" alt="images4" src="https://github.com/user-attachments/assets/928bb1f3-fa8b-486e-808e-223bdd01390b" />


## Hardware Voice, Stream & Emoji Pickers

Replacing Chromium/Electron tabs with native GPUI rendering drops idle RAM usage dramatically during voice calls, Go Live screen shares, and rich-embed message streams.

<p align="center">
<img width="1280" height="800" alt="images5" src="https://github.com/user-attachments/assets/a7aa0425-c8de-4e5f-9fd6-69d086886f72" />
