# NRG Rune Minter — 5-Phase Architecture & Release Roadmap

> **Maintainer:** NRG Digital LLC ([nrg.monster](https://nrg.monster))  
> **License:** Apache-2.0  
> **Primary Binary Repo:** `github.com/NRGdigital/nrg-rune-minter`  
> **Marketplace Plugin Repo:** `github.com/NRGdigital/nrg-plugins`

This roadmap defines the complete five-phase path from the **`v0.1.0` public launch (Friday, December 11, 2026)** into a dual-target, agent-native Bitcoin Runes tool integrated with **Google Antigravity** and **OpenAI Codex**.

---

## 1. Non-Negotiable Protocol, Custody & Privacy Invariants

Every phase, release, MCP server, and agent skill must preserve these invariants without exception:

| Domain | Invariant / Guardrail |
| :--- | :--- |
| **Target Rune** | Bitcoin `UNCOMMON•GOODS` (`1:0`) self-minting |
| **Runestone** | Exact 7-byte `OP_RETURN` scriptPubKey: `6a5d0414011400` (`0x6a 0x5d 0x04 0x14 0x01 0x14 0x00`) |
| **Low-R Grinding** | `nLockTime` grinding to `<= 500 WU` (`125 vB`) with a default `15 sats` flat fee (`0.120 sat/vB`) and bounded operator-configurable target fee |
| **UTXO Hygiene** | Self-recycling `vout 0` chaining; max `24-tx` ancestor cap per confirmed worker UTXO |
| **Dust & Reserve Floor** | `600-sat` worker reserve floor (`546-sat` Bitcoin Core dust protection) |
| **Fee Circuit Breaker** | Automatic pause when mempool floor exceeds `0.15 sat/vB` (`max_mempool_fee_satvb`) |
| **Network Privacy** | Tor SOCKS5 (`127.0.0.1:9050`) / Onion-only P2P (`leaked_ips = 0`) |
| **Service Fees** | **`0 sats`** taken by NRG Digital; voluntary BTC/Runes donation address: `bc1qt0yfse6tx9d2zsnqedsklpwp5dxa742v2eymyd` |
| **Hard Custody Boundary** | AI agents, skills, hooks, and MCP tools **must NEVER** generate, read, print, log, or transmit private keys (`private_wif`, `*.wif`), RPC credentials, `bitcoin.conf`, `wallet.dat`, or `.cookie` files. Interactive key generation, WIF backup confirmation, and signing stay strictly inside the human-run `nrg-rune-minter` TUI or `bitcoind`. |
| **Rune Vault Sweeping** | Operators must sweep finished Runes **only** to Rune-aware Native SegWit vaults (dedicated UniSat / Xverse) and **never** to plain BTC-only wallets (such as Bitkey or standard Bitcoin Core sends). |
| **Telemetry Privacy Default** | All MCP reporting is strictly local-only by default (`local_only: true`). Any remote submission to `https://mcp.nrg.monster/mcp` requires explicit operator opt-in and transmits anonymized operational metrics only. |

---

## 2. Two-Repository Architecture (Decoupled by Design)

```text
NRGdigital/nrg-rune-minter (Apache-2.0)         NRGdigital/nrg-plugins (Marketplace)
──────────────────────────────────────          ────────────────────────────────────
• Pure Go source & Bubble Tea TUI               • .agents/plugins/marketplace.json
• cmd/nrg-rune-minter (incl. `mcp` in v0.2.0)   • plugins/pearl-observer/ (existing)
• Docs (ROADMAP, MCP, PROMPTS, TESTING)         • plugins/nrg-rune-minter/ (Phase 2)
• CI/CD, GitHub Releases, install.sh              ├─ plugin.json / .codex-plugin/plugin.json
• SHA256SUMS.txt + SLSA attestations              ├─ mcp_config.json / .mcp.json
                                                  ├─ hooks.json + scripts/block-secrets.py
                                                  ├─ rules/AGENTS.md (inlined)
                                                  └─ skills/install-minter & ops-report
```

| Responsibility | `NRGdigital/nrg-rune-minter` | `NRGdigital/nrg-plugins` |
| :--- | :---: | :---: |
| Core Go minting, Low-R grinding & signing | **Owner** | Never |
| Static `CGO_ENABLED=0` binaries (`linux_amd64`, `linux_arm64`, unsupported `windows_amd64` zip) | **Owner** | Pulls verified releases |
| `SHA256SUMS.txt` & Sigstore SLSA provenance attestations | **Owner** | Verifies on install |
| Embedded `nrg-rune-minter mcp` (`stdio` server) | **Owner (`v0.2.0`)** | Invokes binary via `mcp_config.json` / `.mcp.json` |
| Antigravity + Codex plugin manifest, skills, rules & `PreToolUse` secret guard | Docs & spec | **Owner (`v0.2.0`)** |
| Marketplace registration (`.agents/plugins/marketplace.json`) | — | **Owner (`v0.2.0`)** |
| Remote Streamable HTTP MCP (`https://mcp.nrg.monster/mcp`) | Docs & schema | **Owner / infra (`v0.3.0`)** |

---

## 3. Five-Phase Execution Plan & Exit Gates

### Phase 1 — Core Binary Freeze & `v0.1.0` Public Launch
- **Target Date:** Friday, December 11, 2026
- **Scope (`v0.1.0`):** **Bitcoin Core RPC-only (Mode 1)** — private keys and signing remain strictly inside `bitcoind`. Standalone API Mode 2 is deferred to `v0.2.0` so the `v0.1.x` releases carry zero local hot-key surface.
- **Deliverables:**
  1. Finalize the Core RPC-only Go cleanup and `internal/engine` unit tests (circuit breaker, `600-sat` reserve floor, `24-tx` ancestor cap, pause/resume) in a dedicated pre-tag Go PR.
  2. Complete the live mainnet verification checklist on `voodoo` (Mode 1 Sovereign Core RPC: stop `runes-minter.service`, verify `TOR ON | LEAKED IPs: 0`, 6 worker UTXOs, `testmempoolaccept`, and clean `125 vB` / `15-sat` broadcast).
  3. Ship beginner-ready documentation (`README.md`, [`docs/TESTING.md`](TESTING.md), [`docs/AGENT-PROMPTS.md`](AGENT-PROMPTS.md)) including the "Patience Guide" (`0.12 sat/vB` waits, UniSat `0/1` active chain display, and the `600 + 360 * W` sats worker sizing formula).
  4. Keep `main` protected and clean for the annotated `v0.1.0` tag.
- **Exit Gate:** All Go unit/race tests pass in CI, Phase 5 pre-flip audit passes, `voodoo` Mode 1 live verification succeeds, and `v0.1.0` release assets + SLSA attestations verify cleanly from an unauthenticated shell.

---

### Patch Release — `v0.1.1` Bitcoin Core TUI Improvements
- Wallet-lifetime confirmed and in-flight mint totals with cached, Runestone-verified Core wallet history and separate session counters.
- Live target-fee input in sats or sat/vB, CLI overrides, safety warnings and caps, and dynamic eligibility and runway.
- Compact tmux, screen, or plain-shell detach and reopen guidance; `--start-paused` supports safe inspection.
- Future `v0.2.0` MCP `get_status` must report the same wallet and fee values as the TUI.

---

### Phase 2 — Mode 2 Standalone API, Local `stdio` MCP Server & Dual Antigravity/Codex Plugin
- **Target Version:** `v0.2.0`
- **Scope:**
  1. **Mode 2 (Standalone API + Tor + `/v1/fees/precise`):**
     - Restore `internal/bitcoin/api_backend.go` with Tor SOCKS5 (`127.0.0.1:9050`) support and local-only TUI/human WIF management.
     - Query `/v1/fees/precise` first (with `/v1/fees/recommended` and `/fee-estimates` fallbacks) and enforce an `httptest` unit test confirming sub-sat `minimumFee` values down to `0.1 sat/vB` do not round up to `1 sat/vB` and falsely trip the `0.15 sat/vB` circuit breaker.
     - Complete Mode 2 live verification in WSL with a fresh `bc1q` hot wallet funded with `2,000–3,000 sats`, verifying `GATE OPEN` and a full 24-tx wave over Tor.
  2. **Embedded `stdio` MCP Server (`nrg-rune-minter mcp`):**
     - Build inside the existing `CGO_ENABLED=0` static Go binary using `github.com/modelcontextprotocol/go-sdk/mcp` (`v1.8.0+`, MCP `2026-07-28` + backward compatibility).
     - Expose strictly **5 tools** (`check_preflight`, `install_or_update_minter`, `get_status`, `set_pause_state`, `export_report`) with hard secret redaction and `local_only: true` default. See [`docs/MCP-ARCHITECTURE.md`](MCP-ARCHITECTURE.md).
  3. **Dual Antigravity & Codex Plugin (`NRGdigital/nrg-plugins/plugins/nrg-rune-minter/`):**
     - **Antigravity:** Root `plugin.json`, `mcp_config.json`, fully inlined `rules/AGENTS.md` (no `@path` includes), `skills/install-minter/SKILL.md` and `skills/ops-report/SKILL.md` (`< 24 KB` each), and native flat-schema root `hooks.json` invoking `scripts/block-secrets.py`.
     - **Codex:** `.codex-plugin/plugin.json`, `.mcp.json`, registration in `NRGdigital/nrg-plugins/.agents/plugins/marketplace.json`, read-only `.codex/config.toml` example (`enabled_tools` + `default_tools_approval_mode = "prompt"`), and `/hooks` trust guide.
     - **Validation:** `Makefile` target running `agy plugin validate --strict` and deterministic `PreToolUse` hook smoke tests (`allow` / `deny`).
- **Exit Gate:** `nrg-rune-minter mcp` passes protocol conformance tests, `agy plugin validate --strict` passes with 0 errors, `block-secrets.py` blocks all secret targets across smoke tests, and Codex marketplace installation succeeds from `NRGdigital/nrg-plugins`.

---

### Phase 3 — NRG Digital Marketplace Remote MCP
- **Target Version:** `v0.3.0`
- **Scope:**
  - Deploy `https://mcp.nrg.monster/mcp` in Go using `mcp.NewStreamableHTTPHandler` (`github.com/modelcontextprotocol/go-sdk/mcp`) behind nginx + Cloudflare Origin Rules (mirroring `mcp.pearl.observer`).
  - Expose read-only catalog & fee telemetry tools (`list_nrg_tools`, `get_runes_fee_snapshot`) plus an explicitly opt-in `submit_opt_in_telemetry` tool that rejects any payload containing addresses, txids, WIFs, IPs, or hostnames.
  - Document client registration for Antigravity (`mcp_config.json`) and Codex (`codex mcp add nrg-marketplace --url https://mcp.nrg.monster/mcp`).
- **Exit Gate:** Stateless Streamable HTTP (`2026-07-28` + `2025-11-25`) integration tests pass, PII-rejection filter tests pass, and both Antigravity and Codex clients connect over HTTPS without custom headers.

---

### Phase 4 — Marketplace Distribution & Multi-Tool Expansion
- **Target Version:** `v0.4.0+`
- **Scope:**
  - Complete Antigravity Agent Marketplace submission checklist and publish Codex plugin catalog documentation on `nrg.monster`.
  - Add clean extension points in `nrg-marketplace` (`list_nrg_tools`) for future NRG Digital utilities (mining pool telemetry, solo-chance calculators, and future Runes/Bitcoin tools).
  - Add optional MCP Apps UI status cards (`ui://nrg-rune-minter/status-card.html`) with full plain-text CLI fallbacks for headless/terminal agents.
- **Exit Gate:** Marketplace listing approved, catalog documentation live on `nrg.monster`, and optional MCP Apps UI cards degrade cleanly to plain JSON/Markdown on text-only clients.

---

### Phase 5 — Pre-Public GitHub Hardening, Supply-Chain Security & Launch Polish
- **Target Completion:** Ahead of the Friday, December 11, 2026 public repo flip (`v0.1.0`)
- **Scope:**
  1. Full git history secret & PII audit (`gitleaks detect --source . --verbose`) + strict `.gitignore` / `.gitattributes` rules.
  2. Dedicated `ci.yml` (`gofmt`, `go mod tidy`, `go vet`, `go test -race -cover`, `golangci-lint`, `govulncheck`, `shellcheck`, cross-compiles) and hardened `release.yml` (SHA-pinned actions, `go-version-file: go.mod`, `SHA256SUMS.txt`, Sigstore SLSA attestations via `actions/attest-build-provenance`, `.github/dependabot.yml`).
  3. Open-source hygiene (`SECURITY.md`, `CONTRIBUTING.md`, `CHANGELOG.md`, issue & PR templates, polished `README.md`).
  4. Audited `scripts/install.sh` (`shellcheck`-clean, exact `SHA256SUMS.txt` check, optional `NRG_VERSION` pin) and executable [`docs/RELEASE-CHECKLIST.md`](RELEASE-CHECKLIST.md).
- **Exit Gate:** Executed in full via [`docs/RELEASE-CHECKLIST.md`](RELEASE-CHECKLIST.md) prior to flipping `NRGdigital/nrg-rune-minter` public and pushing `v0.1.0`.
