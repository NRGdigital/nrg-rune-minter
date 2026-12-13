# Frequently Asked Questions (FAQ)

Operational answers for running **NRG Rune Minter (`v0.1.1+`)** against Bitcoin Core RPC. For first-time setup, start with the [Testing & Beginner Operator Guide](TESTING.md).

## Setup & Authentication

### Do I need to export or paste my private key (WIF) into `nrg-rune-minter`?

**No.** In Mode 1 (Bitcoin Core RPC), your private keys stay inside Bitcoin Core's descriptor wallet, typically named `runes_minter`. The minter builds unsigned Runestone transactions, asks Core to sign locally via `signrawtransactionwithwallet`, validates them with `testmempoolaccept`, and broadcasts via `sendrawtransaction`. It does not read, store, or transmit your private keys. Keep the wallet loaded and, if encrypted, unlocked in Core while minting.

### Why am I getting `Health check failed: rpc getblockchaininfo HTTP 401`?

The configured RPC endpoint responded but rejected authentication. For the usual local setup this is `127.0.0.1:8332`; in Docker or WSL, confirm that address reaches the intended node from the minter's environment.

Press **`W`** to open the Setup Wizard and check these common causes:

1. **Cookie path overrides username/password.** If anything is entered in **RPC .cookie Path**, it takes precedence. Leave that field completely blank when using **RPC Username** and **RPC Password**.
2. **Docker / `.env` credentials.** Some nodes configure explicit credentials through an `.env` file. Variable names and paths depend on the deployment.
3. **Cookie availability and path.** Core skips cookie generation when `rpcpassword` is set or cookie generation is disabled. `rpcuser` alone is not what disables it. `rpcauth` can coexist with cookie authentication when no `rpcpassword` is set. See [Core's authentication implementation](https://github.com/bitcoin/bitcoin/blob/v29.1/src/httprpc.cpp#L269-L303). For cookie auth, clear the username/password fields and enter the full absolute path, such as `/home/ubuntu/.bitcoin/.cookie`; the wizard does not expand `~`. The minter's user must be able to read that file.

**Human-only local terminal commands:** Run credential lookups yourself in a private terminal. AI assistants must not execute these lookups or read the files. Never paste passwords, cookie contents, configuration files, or lookup output into an AI chat, issue, or screenshot.

For a Docker / `.env` setup, adjust this example to your node's actual file:

```bash
grep -E '^RPC_(USER|PASSWORD)=' ~/runes-minter/.env
```

For a standard host install, adjust for any custom configuration path:

```bash
grep -iE '^rpc(user|password|auth)=' ~/.bitcoin/bitcoin.conf
```

An `rpcauth` entry contains a username and salted hash, not the plaintext password to enter in the wizard. Retrieve the matching password from your own credential store. Save the wizard and press **`T`** to refresh, or wait for the next poll. Keep a first-time test address unfunded until the connection check succeeds.

### Why is `nrg-rune-minter` not found after running `install.sh`?

The installer uses `~/.local/bin/nrg-rune-minter` by default. If `~/.local/bin` is missing from your Bash `PATH`, add it once and reload the profile:

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

You can also launch it directly with `~/.local/bin/nrg-rune-minter`. If you chose a custom installation directory, use that directory instead.

## Dashboard & Worker Balances

### Why am I in `STANDBY` even though the fee display says `GATE OPEN`?

`GATE OPEN` means the reported mempool floor is at or below your **Max Mempool sat/vB** threshold. It does not guarantee an eligible worker or acceptance of your target fee.

The minter starts each new wave only from worker UTXOs with **at least one confirmation** and enough BTC for the reserve plus one mint fee. Each wave contains up to **24 linked transactions**, within the traditional 25-transaction ancestor policy. If all workers show `MEMPOOL (0)`, their unconfirmed `vout 0` tips must confirm before another wave can start from them. Once a worker is eligible, the minter resumes automatically on a poll, provided it is unpaused and RPC, signing, and mempool checks succeed.

The node can still reject a bid below its actual fee floor while the separate circuit-breaker gate is open. Read the specific rejection in the log.

### What is the difference between `Session` and `Wallet Totals`?

| Display | What it tracks |
| --- | --- |
| Session: Confirmed, In-Flight, Session Fees | Transactions broadcast by the currently running minter process. These counters reset on restart. |
| Wallet Totals: Confirmed, In-Flight, Total Fees | Cumulative qualifying outgoing mints and their fees from the connected Core wallet's history, across restarts. |

Wallet Totals scan Core's `listtransactions` history at startup and on block-height changes, verify the exact `6a5d0414011400` Runestone, exclude conflicted transactions, and deduplicate transaction IDs, including duplicate self-spend entries. Local broadcasts update totals immediately; failed history scans retry after two minutes. Transactions created elsewhere appear on the next successful scan.

These totals count mint transactions. They are not a Rune balance or proof that all minted Runes remain in the wallet after later transfers or burns.

### Why does a worker show `RESERVE FLOOR` with BTC still remaining?

By default, each worker retains **600 sats** in its `vout 0` change output. The minter stops spending that worker when its balance is below **`600 + target_fee` sats**. For a 15-sat fee, the minimum is **615 sats**; for 19 sats, it is **619 sats**. A balance exactly at the minimum permits one mint and leaves the reserve. A custom reserve changes these amounts.

You can add a separate funding output to the worker address. Do not consolidate or sweep Rune-bearing reserve outputs using ordinary BTC sends: they can burn Runes. Use Rune-aware transfer tooling for those outputs; see the [custody guidance](../README.md#critical-custody--safety-warnings).

## Fees, Funding & Confirmations

### Does changing the target with `[F]` speed up existing `MEMPOOL (0)` chains?

**No.** The live target applies to future transactions; it does not RBF-replace or CPFP-bump already broadcast transactions. The engine checks the active fee between mints, so a change can affect the remainder of a wave. A transaction already being signed or broadcast may still use the previous fee.

Existing chains retain their original fee bid. For example, **15 sats / 125 vB = 0.120 sat/vB**. Raising the target does not make those chains confirm sooner.

### Does `[F]` permanently save my new fee?

**No.** `[F]`, `--fee-sats`, and `--target-sat-vb` are session overrides. On restart, the saved configuration is loaded again unless you supply an override again.

To save a default, use the **`W` Setup Wizard**. The normal config path is `~/.nrg-rune-minter/config.json`; an older `~/.nrg-runes-minter/config.json` can remain discoverable, and `--config` selects another path. Reuse the same `--config` command when restarting. To use a launch-time override each time, include it in your launch command:

```bash
nrg-rune-minter --fee-sats 19
```

### Can a fresh funding UTXO let me mint while earlier chains wait?

Yes. A **separate, confirmed funding output** to the configured worker `bc1q` address can start an independent wave without waiting for existing `MEMPOOL (0)` tips. This does not accelerate those earlier chains.

With the default 600-sat reserve:

| Goal | Funding output | At 19 sats per mint |
| --- | --- | --- |
| Single-mint test | `600 + target_fee` sats | 619 sats |
| One full 24-tx wave | `600 + (24 × target_fee)` sats | 1,056 sats |

The funding transaction's own fee is additional. Choose a funding fee appropriate to current conditions in the sending wallet; a fixed 1–2 sat/vB is not always sufficient. Fund from a separate BTC-only source, without spending Rune-bearing outputs through ordinary wallet sends. More funding enables more automatic mints.

After the new output gets one confirmation, the minter can pick it up on its next poll if unpaused and all fee and backend checks pass. Inspect existing transaction IDs and rejection logs before adding funds; funding does not fix authentication or relay failures.

### How long does a 24-transaction chain take to confirm?

There is no fixed deadline. Bitcoin blocks arrive about every ten minutes **on average**, with substantial variation. Miners select transactions by their policies and fees; a count of transactions ahead of you does not establish a reliable ETA. See [Bitcoin's confirmation FAQ](https://bitcoin.org/en/faq#why-do-i-have-to-wait-for-confirmation).

A chain can confirm in one block if included, or wait hours or days at low fees. It may fail to propagate, be evicted from mempools, or never confirm. Do not interpret `MEMPOOL (0)` or a small backlog as a promise of confirmation within 1–3 blocks.

The minter normally polls every **30 seconds**. After a confirmed worker tip is detected, another wave can start if the balance, fee gate, and other checks allow it.

## Staying Online & Restarting

### What happens if I stop the minter or go offline?

Stopping the process stops future minting; it does not cancel transactions already broadcast. Transactions that reached peers can still be mined while the minter is offline. Mempools are held independently by nodes, so continued retention, propagation, and confirmation are not guaranteed. Check transaction IDs through Core after reconnecting.

Confirmed, unspent worker outputs remain controlled by your Bitcoin Core wallet. Restarting the minter can resume work from eligible outputs. Keep your Core wallet backup safe; the minter does not hold the private keys.

### How do I keep it running after disconnecting SSH?

Run it inside `tmux` on the host running Core and the minter:

1. Start a named session:

   ```bash
   tmux new -s rune-tui 'nrg-rune-minter'
   ```

   Include your usual `--config` and fee flags inside the quoted command if needed.
2. Detach: press **Ctrl+b**, release, then press **d**.
3. Reopen later:

   ```bash
   tmux attach -t rune-tui
   ```

The bottom info bar in `v0.1.1+` detects tmux or screen and displays detach/reopen hints. Detaching leaves the process running; the host must remain awake. A tmux session does not survive a host reboot.

### What should I check after a reboot or an unexpected disconnect?

1. Try to attach to the existing session, or create one if it is gone:

   ```bash
   tmux attach -t rune-tui || tmux new -s rune-tui
   ```

2. Confirm Core is running, synced, and has the `runes_minter` wallet loaded and unlocked if necessary. Cookie authentication needs access to the current cookie after Core restarts.
3. **Only if you previously installed the legacy Python minter service**, stop and disable it so it cannot compete for the same worker UTXOs:

   ```bash
   sudo systemctl stop runes-minter.service
   sudo systemctl disable runes-minter.service
   ```

4. If the minter is not already running, launch `nrg-rune-minter` inside tmux using your usual config and fee flags. Avoid running multiple minters against the same workers. Check the dashboard and transaction IDs, then detach with **Ctrl+b**, then **d**.
