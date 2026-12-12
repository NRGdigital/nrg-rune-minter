# NRG Rune Minter — Testing & Beginner Operator Guide (`v0.1.0`)

> **Scope:** `v0.1.0` connects directly to your synced **Bitcoin Core** node over JSON-RPC (Mode 1). Standalone API Mode 2 is deferred to [`v0.2.0`](ROADMAP.md).  
> **Safety First:** Start with an **empty, dedicated `bc1q` worker address**. This software runs on **real Bitcoin mainnet**—there is no simulator mode.

For AI-guided setup in Google Antigravity or OpenAI Codex, use [`docs/AGENT-PROMPTS.md`](AGENT-PROMPTS.md). For release gate verification, see [`docs/RELEASE-CHECKLIST.md`](RELEASE-CHECKLIST.md).

---

## 1. Prepare Your Bitcoin Core Node

You need a **fully synced Bitcoin Core mainnet node** with JSON-RPC enabled (`server=1` in `bitcoin.conf`, followed by a Core restart if newly added).

The simplest configuration runs Bitcoin Core and `nrg-rune-minter` inside the same Linux or Ubuntu WSL environment. If Core runs on another host, use a reachable private LAN/VPN endpoint—**never expose wallet RPC to the public internet**.

Check sync status:

```bash
bitcoin-cli getblockchaininfo
```

Verify both fields before proceeding:
- `"chain": "main"`
- `"initialblockdownload": false`

> **Tor Privacy Note:** Peer P2P privacy is configured in Bitcoin Core (not in `nrg-rune-minter`). See Prompt 2B in [`docs/AGENT-PROMPTS.md`](AGENT-PROMPTS.md) or [Bitcoin Core's Tor guide](https://github.com/bitcoin/bitcoin/blob/master/doc/tor.md). Tor can make initial blockchain sync slower.

---

## 2. Create a Dedicated Worker Wallet & Address

Create a separate Bitcoin Core wallet dedicated to Runes minting (never use a watch-only wallet or your primary cold-storage wallet):

```bash
bitcoin-cli -named createwallet wallet_name=runes_minter load_on_startup=true
bitcoin-cli -rpcwallet=runes_minter getnewaddress "mint-test" "bech32"
```

1. Record the returned `bc1q...` address—this is **your** worker address (not the NRG Digital donation address in the footer).
2. Back up the `runes_minter` wallet through Bitcoin Core.
3. Keep the wallet loaded; if encrypted, unlock it in Core when live signing is needed.
4. **Do not fund the address yet.**

---

## 3. Install & Verify the Binary (Linux / Windows WSL)

Linux (`amd64`, `arm64`) and Windows 11 **Ubuntu WSL** are the supported platforms.

### Windows 11 First-Time WSL Setup
Open PowerShell as Administrator once:

```powershell
wsl --install -d Ubuntu
```

Restart if prompted, then open **Ubuntu** to complete your Linux username/password setup.

### Option A: Automated Checksum-Verified Installer (Public Releases)
```bash
curl -fsSL https://raw.githubusercontent.com/NRGdigital/nrg-rune-minter/main/scripts/install.sh | bash
```

### Option B: Manual Release Archive + Verification
Download `nrg-rune-minter_<tag>_linux_<arch>.tar.gz` and `SHA256SUMS.txt` from [GitHub Releases](https://github.com/NRGdigital/nrg-rune-minter/releases), then verify **both** the SHA-256 checksum and SLSA build provenance before running:

```bash
sha256sum -c SHA256SUMS.txt --ignore-missing
# Optional (requires GitHub CLI `gh`):
gh attestation verify nrg-rune-minter_<tag>_linux_amd64.tar.gz --repo NRGdigital/nrg-rune-minter
```

### Launch with a Dedicated Test Config
```bash
nrg-rune-minter --config ~/.nrg-rune-minter/core-test.json
```

*(Reuse the exact same `--config` command whenever reopening this test.)*

---

## 4. Complete the Core Connection Wizard

There is no mode-selection screen in `v0.1.0`. Use `Tab` / `↑` / `↓` / `Enter` to move through the fields:

![Bitcoin Core setup wizard with a local RPC endpoint and empty credential fields](assets/tui-setup-wizard.png)

| Field | Recommended Value |
| :--- | :--- |
| **Bitcoin Core RPC URL** | `http://127.0.0.1:8332` (when Core is in the same Linux/WSL environment) |
| **Bitcoin Core Wallet** | `runes_minter` (or your dedicated wallet's exact name) |
| **Worker bc1q Address** | The `bc1q...` address generated in Step 2 |
| **RPC Username** | Enter the RPC username for password authentication. Leave blank for cookie authentication. |
| **RPC Password** | Enter the RPC password for password authentication. Leave blank for cookie authentication. |
| **RPC .cookie Path** | Enter an absolute path such as `/home/<user>/.bitcoin/.cookie` for cookie authentication. Leave blank for username/password authentication. |
| **Flat Fee (sats/mint)** | Leave `15` (`0.120 sat/vB` at `125 vB`) |
| **Max Mempool sat/vB** | Leave `0.15` (circuit breaker) |

> **Tip:** When cookie authentication is active, Bitcoin Core generates a fresh cookie on startup. Enter the file path in the wizard and keep the file contents private. Press `Enter` on the last field to save and launch the dashboard.

### Troubleshoot HTTP 401 / RPC Authentication

`Health check failed: rpc getblockchaininfo HTTP 401:` means the minter reached the configured endpoint (here, Bitcoin Core at `127.0.0.1:8332`) and authentication was rejected. Confirm that this address points to the intended node. In Docker or WSL, `127.0.0.1` is local to the environment where the minter runs.

![Terminal dashboard showing HTTP 401 in the getblockchaininfo health check](assets/tui-http-401.png)

1. **Human-only local terminal commands.** Run the applicable lookup yourself in a private terminal. These commands can display sensitive values. Keep the output in your terminal and never paste RPC passwords, cookie contents, or lookup output into an AI chat, issue, or screenshot.

   Docker or `.env`-backed setup (adjust the path to the file your node actually uses):

   ```bash
   grep -E '^RPC_(USER|PASSWORD)=' ~/runes-minter/.env
   ```

   Standard host install (adjust the path if Core uses a custom configuration file):

   ```bash
   grep -iE '^rpc(user|password|auth)=' ~/.bitcoin/bitcoin.conf
   ```

   An `rpcauth` line contains a username and salted hash. Get the matching plaintext password from your own credential store.
2. **Username/password.** Press **`W`**. Enter **RPC Username** and **RPC Password** in the wizard and clear **RPC .cookie Path** completely. Any value in the cookie path takes precedence over the username and password.
3. **Cookie authentication.** Press **`W`**, clear the username and password, and enter the absolute path to the node's current cookie, such as `/home/<user>/.bitcoin/.cookie`. The wizard needs the full path and does not expand `~`. Confirm the minter's user can read the file in its own environment. Bitcoin Core skips cookie generation when `rpcpassword` is set or cookie generation is disabled. A separate `rpcauth` credential can coexist with cookie authentication when no `rpcpassword` is set. See [Bitcoin Core's RPC authentication implementation](https://github.com/bitcoin/bitcoin/blob/v29.1/src/httprpc.cpp#L269-L303).
4. Save the wizard, then press **`T`** to refresh or wait for the next poll. A successful check shows the mainnet tip and mempool floor without a new 401. Keep the test wallet unfunded during troubleshooting.

---

## 5. Empty-Wallet Connection Check (Zero Funds Spent)

Allow 1–2 minutes for the first poll cycle and confirm:
1. Your node's mainnet block height appears under **Tip**.
2. Your exact `bc1q...` address appears under **Worker Addr**.
3. **Privacy** displays `TOR ON | LEAKED IPs: 0` (when Tor + onion-only P2P is configured in Core).
4. Status displays `AWAITING WORKER FUNDING` (or `FEE CIRCUIT BREAKER` if your node's mempool floor exceeds `0.15 sat/vB`) with **no recurring connection or authentication errors**.
5. Press **`Q`** to quit, then relaunch with the exact same command to verify persistence.

> Note: An empty-wallet check verifies RPC connectivity and configuration persistence only; it does not test signing or broadcasting.

![Live pre-release dashboard showing a Bitcoin Core mainnet tip, an open fee gate, the Tor privacy indicator, and six worker outputs](assets/tui-dashboard.png)

The live dashboard above illustrates a successful connection in an existing worker wallet. An unfunded test address will have an empty worker table.

---

## 6. Minimal Live Test (`615 sats`) & Worker Sizing

Once the empty-wallet check passes, you can test **one single mint** by sending a **single output of `615 sats` (`0.00000615 BTC`)** to your worker `bc1q` address:
- `15 sats` pays the `125 vB` (`0.120 sat/vB`) mint fee.
- `600 sats` remains on `vout 0` as the dust/reserve floor.
- The sending wallet's network fee is separate (note: some exchanges/wallets cannot send outputs as small as `615 sats`).

### Worker Sizing Formula (`600 + 360 * W` sats)
Each confirmed worker UTXO can chain up to **24 transactions** per wave (`24 * 15 = 360 sats`) while preserving the `600-sat` reserve floor:

```text
Sats per Worker UTXO = 600 + 360 * W
```

- `W = 1` wave (`24` mints): **`960 sats`**
- `W = 5` waves (`120` mints): **`2,400 sats`**
- `W = 10` waves (`240` mints): **`4,200 sats`**
- Splitting funds into `2–6` separate UTXOs on your worker address enables parallel 24-tx waves per block.

---

## 7. The Patience Guide (Read Before Funding More)

1. **Expect Real Wait Times at `0.12 sat/vB`:** Bitcoin blocks arrive roughly every 10 minutes on average, **not** as a confirmation guarantee for `0.12 sat/vB` transactions. At sub-sat fee rates, mints can wait **hours or days**, fail to propagate across high-floor peers, or never confirm. See [Bitcoin's confirmation FAQ](https://bitcoin.org/en/faq#why-do-i-have-to-wait-for-confirmation).
2. **Why UniSat / Explorers Show `0/1` Confirmations:** While a 24-tx chain is unconfirmed in the mempool, explorers like UniSat display `0/1` confirmations on the active worker UTXO tip. That is normal—**do not panic-fund or re-send BTC** while a wave is in flight.
3. **Automatic Polling:** The engine checks every `30 seconds` and resumes automatically once funding has at least `1` confirmation and the mempool floor is `<= 0.15 sat/vB`.
4. **Hotkeys & Persistence:** **`P`** pauses future waves, **`T`** triggers an immediate refresh, **`W`** reopens setup, and **`Q`** quits cleanly without cancelling already-broadcast mempool transactions. Session counters reset on restart; verify confirmed txids in your node or a block explorer.

### Dashboard Status Reference

| Dashboard Message | Meaning / Next Action |
| :--- | :--- |
| `AWAITING WORKER FUNDING` | No eligible confirmed UTXO `>= 615 sats`; expected before funding or while initial funding has `0` confirmations. |
| `FEE CIRCUIT BREAKER` | Your node's mempool/relay floor exceeds `0.15 sat/vB`; new waves wait automatically until organic fees cool. |
| `IN-FLIGHT MEMPOOL QUEUE` | Up to `24` chained txs broadcast per worker and awaiting block confirmation. |
| `RESERVE FLOOR` | Output is `< 615 sats` (`>= 600 sats` reserve preserved); cannot fund another mint without top-up or consolidation. |
| `BACKEND CONNECTION ISSUE` | Check the log panel for RPC URL, wallet load/unlock state, or `.cookie` path errors. |
| `BROADCAST REJECTED` | Core rejected `testmempoolaccept` or `sendrawtransaction` (e.g., node policy floor `> 0.12 sat/vB`); read the exact rejection message before adjusting settings. |

---

## 8. Custody, Issue Reporting & Safe Vault Sweeping

- **Sweep Only to Rune-Aware Vaults:** Standard Bitcoin Core sends (`sendtoaddress`) and plain BTC-only wallets (such as **Bitkey**) do **not** emit Runestone Edicts and **will burn your Runes**. When you are ready to move or consolidate minted `UNCOMMON•GOODS`, sweep them only with a **Rune-aware Native SegWit wallet** (such as a dedicated **UniSat** or **Xverse** vault).
- **Share Logs, Never Secrets:** When opening a GitHub issue, share only the app version, redacted error message, and optional public txid. **Never** share `config.json`, `*.wif`, `.cookie`, `bitcoin.conf`, or RPC credentials.

### References
- [Windows WSL Install Guide](https://learn.microsoft.com/en-us/windows/wsl/install)
- [Bitcoin Core 29.1 Release Notes (0.1 sat/vB relay floor)](https://bitcoincore.org/en/releases/29.1/)
- [Bitcoin Core `createwallet` RPC](https://bitcoincore.org/en/doc/30.0.0/rpc/wallet/createwallet/)
- [Bitcoin Core `getnewaddress` RPC](https://bitcoincore.org/en/doc/30.0.0/rpc/wallet/getnewaddress/)
- [Bitcoin Confirmation FAQ](https://bitcoin.org/en/faq#why-do-i-have-to-wait-for-confirmation)
