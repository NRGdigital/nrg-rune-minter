# NRG Rune Minter — Agent Setup & Operations Prompts

Use these copy-pasteable prompts with **Google Antigravity** or **OpenAI Codex** to install, configure, verify, size, and monitor **NRG Rune Minter** safely.

> [!CAUTION]
> **Hard Custody & Secret Boundary:**
> Never paste private keys (`*.wif`), `config.json`, Bitcoin Core `.cookie` contents, `bitcoin.conf` passwords, wallet passphrases, or wallet backups into any AI chat. These prompts instruct the assistant to inspect environment prerequisites and guide you step-by-step while keeping all credentials strictly local.

---

## Before You Start

1. **`v0.1.0` Scope:** `v0.1.0` uses **Bitcoin Core RPC (Mode 1)** only—your signing keys stay inside `bitcoind`. (Standalone API Mode 2 is scheduled for `v0.2.0`; see [ROADMAP.md](ROADMAP.md).)
2. **Supported Platforms:** Linux (`amd64`, `arm64`) and Windows 11 with **Ubuntu WSL**.
3. **Human-Run Steps:** Whenever a command requires `sudo`, Windows Administrator PowerShell, wallet creation/unlocking, or funding, let the assistant explain the exact command and run it yourself in the named terminal.

---

## Prompt 1 — Preflight & Verified Installation (Linux / Windows WSL)

```text
Help me prepare my computer for NRG Rune Minter (v0.1.0, Bitcoin Core RPC mode). My experience level is beginner.

1. First identify my operating system, CPU architecture, available disk space, and whether Bitcoin Core (`bitcoind`, `bitcoin-cli`), Tor (`127.0.0.1:9050`), and (on Windows) Ubuntu/WSL are installed. Check whether a node is already running without reading or printing any secrets, passwords, `.cookie` contents, `bitcoin.conf` credentials, or `config.json`.
2. Preserve all existing nodes, configurations, and wallets; do not reset, delete, overwrite, or expose them.
3. On Linux or Ubuntu WSL, guide me through installing `nrg-rune-minter` from the official GitHub Release (`NRGdigital/nrg-rune-minter`) using `scripts/install.sh` or manual tarball download, and verify BOTH `SHA256SUMS.txt` and `gh attestation verify` (if `gh` is available). Stop immediately if checksum or provenance verification fails.
4. Never ask me to reveal a password, private key, WIF, `.cookie` contents, or wallet backup. Do not fund a wallet, broadcast a transaction, or spend BTC. Tell me what you verified directly and give me any commands I must run myself one at a time.
```

---

## Prompt 2A — Mode 1: Install & Configure Bitcoin Core (RPC Only)

```text
Continue the NRG Rune Minter setup using Bitcoin Core RPC (Mode 1). Use an existing synced mainnet node if suitable; otherwise guide me through installing a supported Bitcoin Core release from its official source (`bitcoincore.org`) for my OS and architecture, verifying the release signatures/checksums before running anything.

1. Check available disk space and explain that Initial Block Download (IBD) can take hours or days depending on hardware and connection. If storage is limited, discuss pruning tradeoffs before editing settings. Never start a second node against the same data directory.
2. Help me enable local JSON-RPC (`server=1` in `bitcoin.conf`), preserving all existing settings. Prefer `.cookie` authentication on the same machine; never expose wallet RPC to the public internet and never print `rpcpassword`, `rpcauth`, or `.cookie` contents.
3. If I want Tor peer privacy before the new node connects to peers, pause before starting `bitcoind` so we can configure Tor in Prompt 2B first. Explain that prior clearnet peer connections on an existing node cannot be undone retroactively.
```

---

## Prompt 2B — Mode 1: Optional Tor Setup for Bitcoin Core

> Use this after Bitcoin Core is installed and before starting initial peer connections. Tor for Bitcoin peer traffic is configured in Bitcoin Core, not inside `nrg-rune-minter`.

```text
Help me configure Tor for my Bitcoin Core node using the official Bitcoin Core Tor documentation (`https://github.com/bitcoin/bitcoin/blob/master/doc/tor.md`) and official Tor packages for my Linux/WSL distribution.

1. Inspect my OS, Bitcoin Core version, Tor service status, and running processes without printing credentials or sensitive addresses. Ask before changing an existing node's networking or restarting it.
2. Explain the difference between routing outbound peers through a general Tor SOCKS5 proxy (`proxy=127.0.0.1:9050`) versus restricting automatic outbound peers to onion addresses (`onlynet=onion`). Clarify that `onlynet=onion` does not restrict manually added peers (`addnode`/`connect`) or inbound peers unless configured separately, and never claim anonymity is guaranteed.
3. Verify Tor is listening on `127.0.0.1:9050` and reachable by Bitcoin Core. Preserve `bitcoin.conf` safely without duplicate or conflicting options, keep RPC local and `.cookie`-authenticated, and do not expose an inbound onion service unless I explicitly ask.
4. After restarting services, inspect `bitcoin-cli getnetworkinfo` and `bitcoin-cli getpeerinfo` (without printing secrets) and confirm whether Tor is reachable and `localaddresses` is empty (`LEAKED IPs: 0`). Remind me that Tor and Core must both be running after a reboot.
```

---

## Prompt 2C — Start Core, Verify Sync & Create Dedicated `runes_minter` Wallet

```text
Continue only once Bitcoin Core is configured. Start Core safely without launching a duplicate daemon or exposing RPC.

1. Run `bitcoin-cli getblockchaininfo` and report `chain`, `blocks`, `verificationprogress`, and `initialblockdownload`. Do not proceed to wallet setup until `chain` is `main` and `initialblockdownload` is `false`.
2. Check whether a wallet named `runes_minter` already exists. If it does not exist, guide me through creating a dedicated wallet with Core-managed private keys (not watch-only or external signer) and generating a Native SegWit `bc1q` address:
   - `bitcoin-cli -named createwallet wallet_name=runes_minter load_on_startup=true`
   - `bitcoin-cli -rpcwallet=runes_minter getnewaddress "mint-test" "bech32"`
3. Help me back up the Core wallet privately and explain how to unlock an encrypted wallet locally in Core without ever sending my passphrase to chat.
4. Record only the public `bc1q` worker address and the path to `.cookie` (never its contents). Keep the `bc1q` address unfunded for the initial connection check.
```

---

## Prompt 3 — Empty-Wallet Connection Test & First Live Mint (`615 sats`)

```text
My Bitcoin Core node is synced on mainnet and my dedicated `runes_minter` `bc1q` worker address is unfunded.

1. Walk me through launching `nrg-rune-minter` (e.g., `nrg-rune-minter --config ~/.nrg-rune-minter/core-test.json`) and entering the setup wizard fields one by one:
   - RPC URL (`http://127.0.0.1:8332` when Core and the minter share the same Linux/WSL environment)
   - Core Wallet (`runes_minter`)
   - Worker `bc1q` address
   - `.cookie` path (leave RPC username/password blank when using cookie auth)
   - Flat Fee: `15` sats (`0.120 sat/vB` at `125 vB`)
   - Max Mempool Circuit Breaker: `0.15` sat/vB
2. Confirm the dashboard shows the node's block height, `TOR ON | LEAKED IPs: 0` (if Tor is enabled), and `AWAITING WORKER FUNDING` with no recurring connection errors. Have me press `Q` and reopen to confirm config persistence. Remind me this empty test does not prove signing or broadcasting yet.
3. Then explain how I can optionally run a minimal mainnet test myself by sending a single `615-sat` (`0.00000615 BTC`) output to my worker `bc1q` address (one `15-sat` mint leaving the `600-sat` reserve floor), reminding me to wait for >= 1 confirmation before minting begins. Never send funds or broadcast on my behalf.
```

---

## Prompt 4 — Mode 2 Standalone API + Tor (`v0.2.0+`) & Beginner "Patience Guide"

> **Note:** Standalone API Mode 2 is scheduled for `v0.2.0` (deferred from `v0.1.0`). Use the Patience Guide section immediately for any `0.12 sat/vB` live run.

```text
Explain how NRG Rune Minter behaves once live minting starts, and (for v0.2.0+ Standalone API mode) how Mode 2 works safely over Tor without exposing my private key.

1. Explain the **Patience Guide** in plain English:
   - Why `15 sats` at `125 vB` (`0.120 sat/vB`) can wait hours or days to confirm (or fail to propagate if peers enforce a higher floor), even though Bitcoin blocks average 10 minutes.
   - Why active worker chains show `0/1` confirmations on UniSat or explorers while a 24-tx batch is in flight—and why I must NOT panic-fund or double-spend while a wave is unconfirmed.
   - How the `0.15 sat/vB` circuit breaker protects me from fee spikes (and why `v0.2.0` Mode 2 queries `/v1/fees/precise` first so sub-sat floors like `0.10–0.14 sat/vB` are not rounded up to `1 sat/vB`).
2. For `v0.2.0+` Mode 2 planning: confirm that WIF generation/import and backup confirmation happen strictly inside the human-run TUI (`chmod 0600`), that Tor SOCKS5 (`127.0.0.1:9050`) routes API requests privately, and that you will never read `config.json` or `*.wif`.
```

---

## Prompt 5 — Worker Sizing & UTXO Splitting Calculator (`600 + 360 * W` sats)

Every confirmed worker UTXO reserves `600 sats` at the floor (`>= 546 sats` dust protection) and can fire up to `24` chained transactions per confirmed wave (`24 * 15 sats = 360 sats` per wave).

The funding formula per worker UTXO for **`W` full 24-tx waves** is:

```text
Worker UTXO size (sats) = 600 + 360 * W
```

| Full 24-tx Waves (`W`) | Total Mints | Exact Sats per Worker UTXO | Example Total Across `4` Parallel Workers |
| :---: | :---: | :---: | :---: |
| `1` | `24` | `960 sats` | `3,840 sats` (`96` mints) |
| `5` | `120` | `2,400 sats` | `9,600 sats` (`480` mints) |
| `10` | `240` | `4,200 sats` | `16,800 sats` (`960` mints) |
| `25` | `600` | `9,600 sats` | `38,400 sats` (`2,400` mints) |
| `100` | `2,400` | `36,600 sats` | `146,400 sats` (`9,600` mints) |

```text
Help me calculate worker UTXO sizing for my budget without reading any private keys or configs.

Using the formula `600 + 360 * W` sats per worker UTXO (where `600` is the dust/reserve floor and `360 = 24 * 15 sats` is one 24-tx wave at `15 sats/mint`), ask me for:
1. My total BTC budget in sats for minting fees, and
2. How many parallel worker UTXOs (e.g., 2, 4, or 6) I want to fund on my `bc1q` worker address.

Compute the exact satoshi amount per worker UTXO, total waves `W` per worker, total possible `UNCOMMON•GOODS` mints, and the reserve sats that remain locked on each worker at the end. Remind me that splitting into multiple UTXOs runs parallel 24-tx waves per block, and that funding transaction fees are separate.
```

---

## Prompt 6 — Daily Local Ops Report & Safe Rune Vault Sweeping

```text
Summarize my NRG Rune Minter operational status strictly locally (`local_only: true`) without reading secrets (`config.json`, `*.wif`, `.cookie`, `bitcoin.conf`, `wallet.dat`) or uploading anything remotely.

1. In `v0.2.0+` (when the `nrg-rune-minter` MCP server is available), call `get_status` and `export_report` with `local_only: true`. In `v0.1.0`, summarize only the non-secret telemetry I paste from the dashboard (`BlockHeight`, `MempoolMinSatV`, `TorVerified` / `LeakedIPs`, worker UTXO balances/runways, and confirmed/in-flight counts).
2. Flag if `MempoolMinSatV` is above `0.15 sat/vB` (circuit breaker), if `LeakedIPs > 0`, or if any worker UTXO is near the `600-sat` reserve floor.
3. Remind me of safe sweep hygiene when I am ready to move minted `UNCOMMON•GOODS`:
   - **ONLY** sweep Rune-bearing UTXOs using a **Rune-aware Native SegWit wallet** (such as a dedicated **UniSat** or **Xverse** vault) that constructs proper Runestone Edict transfers.
   - **NEVER** send Rune-bearing UTXOs with standard Bitcoin Core `sendtoaddress` or plain BTC-only wallets (such as **Bitkey**), because non-Rune-aware spends can burn all accumulated Runes on that UTXO.
```
