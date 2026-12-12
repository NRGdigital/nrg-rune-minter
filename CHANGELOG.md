# Changelog

All notable changes to **NRG Rune Minter** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Planned (`v0.2.0`)
- Standalone API Mode 2 (`internal/bitcoin/api_backend.go`) with Tor SOCKS5 (`127.0.0.1:9050`) and `/v1/fees/precise` primary mempool floor query + `httptest` sub-sat unit tests.
- Embedded `nrg-rune-minter mcp` (`stdio` MCP server, 5 sanitized tools, `local_only: true` default) using `github.com/modelcontextprotocol/go-sdk/mcp`.
- Dual Google Antigravity + OpenAI Codex plugin bundle in `NRGdigital/nrg-plugins/plugins/nrg-rune-minter/` with `PreToolUse` secret guard (`scripts/block-secrets.py`).

### Planned (`v0.3.0`)
- Remote NRG Digital Marketplace Streamable HTTP MCP (`https://mcp.nrg.monster/mcp`) with read-only catalog/fee tools and explicit opt-in anonymized telemetry.

---

## [0.1.1] - 2026-12-12

### Added
- Wallet-lifetime confirmed and in-flight mint totals and fees from paginated, deduplicated Bitcoin Core wallet history, displayed separately from session statistics.
- Target fees in sats or sat/vB, `--fee-sats` / `--target-sat-vb` overrides, and a live `[F]` editor with warnings, confirmation above 125 sats, and a 10,000-sat hard cap. Live changes last for the current session and apply to the next mint attempt.
- A terminal session hint for tmux, screen, and plain shells, plus `--start-paused` for inspecting the dashboard before minting.

---

## [0.1.0] - 2026-12-11

### Added
- **Bitcoin Core RPC Minting Engine (`Mode 1`):** Connects directly to a synced Bitcoin Core mainnet node over JSON-RPC using `.cookie` or username/password authentication so private keys stay strictly inside `bitcoind`.
- **Deterministic `125 vB` (`500 WU`) Low-R Grinding:** Iterates `nLockTime` (up to `4,096` attempts) for `UNCOMMON•GOODS` (`1:0`) `6a5d0414011400` Runestone transactions with `vout 0` self-recycling.
- **Capital & Relay Guardrails:** `24-tx` ancestor cap per confirmed worker UTXO, `600-sat` worker reserve floor (`>= 546 sats` dust limit), `0.15 sat/vB` mempool circuit breaker, `testmempoolaccept` pre-flight check, and Tor/onion leak monitoring (`TOR ON | LEAKED IPs: 0`).
- **Animated Bubble Tea TUI:** First-run setup wizard (`--wizard`), live telemetry log, worker UTXO runway table, block confirmation flash banner, pause/resume (`[P]`), manual refresh (`[T]`), and optional Tor-routed Telegram alerts.
- **Distribution & Supply-Chain Hardening:** Reproducible `CGO_ENABLED=0` GitHub Releases (`linux_amd64`, `linux_arm64`, unsupported `windows_amd64` zip), `SHA256SUMS.txt`, Sigstore SLSA build provenance attestations, hardened `scripts/install.sh`, CI (`ci.yml`), Dependabot, and full phase/operator documentation (`docs/ROADMAP.md`, `docs/MCP-ARCHITECTURE.md`, `docs/AGENT-PROMPTS.md`, `docs/TESTING.md`, `docs/RELEASE-CHECKLIST.md`).
