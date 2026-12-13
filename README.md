# NRG Rune Minter

[![CI](https://github.com/NRGdigital/nrg-rune-minter/actions/workflows/ci.yml/badge.svg)](https://github.com/NRGdigital/nrg-rune-minter/actions/workflows/ci.yml)
[![Latest Release](https://img.shields.io/github/v/release/NRGdigital/nrg-rune-minter)](https://github.com/NRGdigital/nrg-rune-minter/releases)
[![Go Version](https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go)](go.mod)
[![License](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](LICENSE)

**Sovereign, low-R grinded `125 vB` (`15-sat`) `UNCOMMON•GOODS` (`1:0`) Runes batch minter with an animated terminal dashboard.**

Built in pure Go + [Bubble Tea](https://github.com/charmbracelet/bubbletea) by **NRG Digital ([nrg.monster](https://nrg.monster))** under the **Apache-2.0 License** with **`0 sats` service fees**.

> **`v0.1.0` Scope (Bitcoin Core RPC Only):** `v0.1.0` connects directly to your synced **Bitcoin Core** mainnet node over local JSON-RPC (`Mode 1`). Signing keys stay strictly inside `bitcoind`. Standalone API mode (`Mode 2`), the local `stdio` MCP server (`nrg-rune-minter mcp`), and the dual Antigravity / Codex plugin are scheduled in [`docs/ROADMAP.md`](docs/ROADMAP.md).

![Live pre-release terminal dashboard connected to Bitcoin Core over Tor, showing the reported zero leaked IPs and six worker outputs](docs/assets/tui-dashboard.png)

---

## Core Protocol & Safety Highlights

- **Exact `UNCOMMON•GOODS` (`1:0`) Runestone:** Emits the 7-byte `OP_RETURN` scriptPubKey `6a5d0414011400` and recycles all accumulated Runes onto `vout 0`.
- **Deterministic `125 vB` (`<= 500 WU`) Low-R Grinding:** Iterates `nLockTime` (up to `4,096` attempts) via Bitcoin Core's wallet signer for `15 sats` flat fee (`0.120 sat/vB`).
- **Capital & Relay Guardrails:** Enforces a `24-tx` ancestor cap per confirmed worker UTXO, a **`600-sat` worker reserve floor** (`>= 546-sat` dust protection), `testmempoolaccept` pre-flight validation, and an automatic **`0.15 sat/vB` mempool circuit breaker**.
- **Privacy & Telemetry:** Audits Bitcoin Core `getnetworkinfo` live (`TOR ON | LEAKED IPs: 0`), displays worker UTXO runways, block confirmation alerts, and optional Tor-routed Telegram notifications.

---

## 3-Step Quickstart (Linux & Windows WSL)

Linux (`amd64`, `arm64`) and Windows 11 **Ubuntu WSL** are the supported platforms.

### Step 1 — Prepare a Synced Bitcoin Core Wallet (`Mode 1`)
Ensure `server=1` is enabled in `bitcoin.conf`, verify `chain: "main"` and `initialblockdownload: false` (`bitcoin-cli getblockchaininfo`), and create a dedicated wallet with an **unfunded** Native SegWit (`bc1q`) address:

```bash
bitcoin-cli -named createwallet wallet_name=runes_minter load_on_startup=true
bitcoin-cli -rpcwallet=runes_minter getnewaddress "mint-test" "bech32"
```

### Step 2 — Install & Verify `nrg-rune-minter`

**Option A: Checksum-verifying installer (Linux / Ubuntu WSL):**
```bash
curl -fsSL https://raw.githubusercontent.com/NRGdigital/nrg-rune-minter/main/scripts/install.sh | bash
```

*(On Windows 11, run `wsl --install -d Ubuntu` once in Administrator PowerShell and finish Ubuntu setup first.)*

**Option B: Independent checksum & SLSA provenance verification:**
```bash
sha256sum -c SHA256SUMS.txt --ignore-missing
gh attestation verify nrg-rune-minter_<version>_linux_amd64.tar.gz --repo NRGdigital/nrg-rune-minter
```

**Option C: Build from source (`Go 1.24.0+`):**
```bash
git clone https://github.com/NRGdigital/nrg-rune-minter.git
cd nrg-rune-minter
go test -race -v ./...
make build
./bin/nrg-rune-minter
```

### Step 3 — Run the Setup Wizard & Empty-Wallet Test
```bash
nrg-rune-minter --config ~/.nrg-rune-minter/core-test.json
```

Enter your local RPC URL (`http://127.0.0.1:8332`), wallet name (`runes_minter`), and `bc1q` worker address. For cookie authentication, enter the absolute `.cookie` path and leave the username and password blank. For username/password authentication, enter both values and leave the cookie path blank. Keep the address unfunded until the dashboard shows the mainnet tip without connection errors.

For the full beginner walkthrough, see [`docs/TESTING.md`](docs/TESTING.md) or use the AI-guided prompts in [`docs/AGENT-PROMPTS.md`](docs/AGENT-PROMPTS.md).

### HTTP 401 / RPC Authentication

`Health check failed: rpc getblockchaininfo HTTP 401:` means the minter reached the RPC endpoint, typically `127.0.0.1:8332`, and it rejected the credentials. Press **`W`** to reopen setup. Choose either username and password with an empty cookie path, or an absolute cookie path with both credential fields blank. A populated cookie path takes precedence. For Docker `.env` and host configuration lookups, follow the [human-only local steps](docs/TESTING.md#troubleshoot-http-401-rpc-authentication). Never paste RPC passwords or command output into an AI chat.

---

## Patience Guide & Worker Sizing (`600 + 360 * W` sats)

1. **Expect `0.12 sat/vB` Wait Times:** Bitcoin blocks average ~10 minutes, but `0.120 sat/vB` transactions can wait **hours or days**, fail to propagate across higher-floor peers, or never confirm. Never panic-fund while a batch is pending.
2. **Why UniSat Shows `0/1` Confirmations:** Active 24-tx worker chains remain unconfirmed in the mempool until mined, so explorers like UniSat display `0/1` confirmations on the active UTXO tip. That is expected—the minter automatically pauses chaining on that worker until the tip confirms.
3. **Worker Sizing Formula:** Each worker UTXO keeps a `600-sat` reserve floor and spends `360 sats` (`24 * 15 sats`) per full 24-tx wave:
   - `Sats per worker UTXO = 600 + 360 * W` (e.g., `960 sats` for `1` wave / `24` mints; `2,400 sats` for `5` waves / `120` mints; `4,200 sats` for `10` waves / `240` mints).
   - Funding a single `615-sat` output executes one `15-sat` mint and stops at the `600-sat` reserve.

| Dashboard Status | Meaning |
| :--- | :--- |
| `AWAITING WORKER FUNDING` | No confirmed UTXO `>= 615 sats` yet |
| `IN-FLIGHT MEMPOOL QUEUE` | Up to 24 chained txs broadcast and awaiting block confirmation |
| `FEE CIRCUIT BREAKER` | Mempool floor `> 0.15 sat/vB`; auto-resumes when fees drop |
| `RESERVE FLOOR` | Remaining output `< 615 sats` (`>= 600-sat` reserve protected) |

Hotkeys: **`P`** Pause/Resume · **`T`** Refresh Now · **`F`** Change target fee and max mempool rate · **`W`** Setup Wizard · **`Q`** Safe Quit (in-flight txs remain in mempool).

The target fee accepts whole sats per mint (`15` or `15 sats`) or a rate (`0.12 sat/vB`), rounded up using 125 vB. Use `--fee-sats 15` or `--target-sat-vb 0.12` for a session override. The `[F]` editor changes the current session without rewriting saved settings; an already signing or broadcasting transaction may use the previous fee. Fees above 125 sats require confirmation, targets above the max mempool setting produce a warning, and fees cannot exceed 10,000 sats per mint. Eligibility and runway use the active fee and configured reserve.

Use `--start-paused` to inspect the dashboard before enabling minting with `[P]`.

Wallet Totals scan the Core wallet's outgoing, non-conflicted transactions for the exact UNCOMMON•GOODS Runestone at startup and on block-height changes; failed scans retry after two minutes. Newly broadcast local mints update the totals immediately, while transactions created elsewhere appear on the next successful scan. Totals include confirmed and in-flight mints and their fees and are distinct from counts accumulated during the current session. The bottom hint shows how to detach and reconnect when using tmux or screen.

---

## Critical Custody & Safety Warnings

1. **Sweep Runes Only to Rune-Aware Vaults:** Standard Bitcoin Core sends and plain BTC-only wallets (such as **Bitkey**) do **not** emit Runestone Edicts and **can permanently burn your Runes**. Sweep finished `UNCOMMON•GOODS` only using a dedicated **Rune-aware Native SegWit wallet** (such as a dedicated **UniSat** or **Xverse** vault).
2. **Never Share Credentials:** Never share `config.json`, `*.wif`, `.cookie`, `bitcoin.conf`, `wallet.dat`, or RPC passwords with anyone—including AI assistants.
3. **Native Windows Builds:** Release assets include `nrg-rune-minter_<version>_windows_amd64_unsupported.zip` for convenience, but native Windows remains **unsupported** (SmartScreen warnings + harder Tor setup); Ubuntu WSL is the official Windows path.

---

## Documentation & Roadmap

| Document | Purpose |
| :--- | :--- |
| [`docs/FAQ.md`](docs/FAQ.md) | Operator FAQ: RPC auth, dashboard states, fees, funding, confirmations, and tmux |
| [`docs/ROADMAP.md`](docs/ROADMAP.md) | 5-phase plan (`v0.1.0` → `v0.4.0+`) across `nrg-rune-minter` & `nrg-plugins` |
| [`docs/TESTING.md`](docs/TESTING.md) | Step-by-step Core RPC setup, `615-sat` live test, Patience Guide |
| [`docs/AGENT-PROMPTS.md`](docs/AGENT-PROMPTS.md) | Safe Antigravity & Codex prompts for setup, sizing, and daily ops |
| [`docs/MCP-ARCHITECTURE.md`](docs/MCP-ARCHITECTURE.md) | `v0.2.0` / `v0.3.0` MCP schemas, `PreToolUse` secret guard, dual plugin spec |
| [`docs/RELEASE-CHECKLIST.md`](docs/RELEASE-CHECKLIST.md) | Phase 5 pre-flip audit, live verification & post-public smoke-test runbook |
| [`SECURITY.md`](SECURITY.md) | Private vulnerability reporting (`security@nrg.monster`), custody boundaries |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | Contributor setup, offline test rules, SPDX headers |
| [`CHANGELOG.md`](CHANGELOG.md) | Release history & upcoming milestones |

---

## Support & License

**Zero service fees (`0 sats`).** NRG Rune Minter is open-source software by **NRG Digital LLC ([nrg.monster](https://nrg.monster))** under the [Apache License, Version 2.0](LICENSE).

**Voluntary BTC or Runes Donation:** `bc1qt0yfse6tx9d2zsnqedsklpwp5dxa742v2eymyd`
