# Security Policy

## Supported Versions

| Version | Supported | Notes |
| :--- | :---: | :--- |
| `v0.1.x` | Yes | Bitcoin Core RPC-only (`Mode 1`); signing keys stay inside `bitcoind` |
| `< v0.1.0` | No | Pre-release development commits |

---

## Reporting a Vulnerability

**Do NOT open a public GitHub issue for security vulnerabilities, key-exposure bugs, or Runestone safety bugs.**

1. **Primary Channel (Preferred):** Report privately via **GitHub Private Vulnerability Reporting** (`Security` → `Advisories` → `Report a vulnerability` in `NRGdigital/nrg-rune-minter`).
2. **Fallback Email:** Send encrypted or plain vulnerability details to **`security@nrg.monster`** with the subject `[SECURITY] nrg-rune-minter: <short summary>`.

### What to Include
- Affected version / tag or commit SHA
- Reproduction steps, proof-of-concept, or failing test case (using **synthetic/test fixtures only—never real mainnet keys**)
- Impact assessment (e.g., Runestone construction, `vout 0` change/dust floor, RPC credential leakage, CI/supply-chain)

### Response Targets
- **Acknowledgement:** within `48 hours`
- **Triage & severity assessment:** within `5 business days`
- **Coordinated fix & advisory:** as soon as verified, with credit unless anonymity is requested

---

## Non-Custodial Scope & Operational Disclaimers

1. **Non-Custodial Software:** NRG Digital takes **`0 sats`** in service fees and never holds, recovers, or accesses operator funds, private keys, WIFs, RPC passwords, or `.cookie` files.
2. **Bitcoin Core Boundary (`v0.1.0`):** In `v0.1.0`, private keys and transaction signing remain strictly inside your local `bitcoind` wallet. Do not expose Bitcoin Core JSON-RPC to the public internet.
3. **Irreversible Rune-Burn Risk:** Spending Rune-bearing UTXOs with standard Bitcoin Core sends (`sendtoaddress`) or plain BTC-only wallets (such as **Bitkey**) without proper Runestone Edicts **permanently burns accumulated Runes**. Sweep minted `UNCOMMON•GOODS` **only** to dedicated **Rune-aware Native SegWit vaults** (such as dedicated **UniSat** or **Xverse** wallets).
4. **AI / MCP Secret Boundary:** Any AI assistant, skill, hook, or future MCP server (`v0.2.0+`) is prohibited from reading, printing, logging, or transmitting `config.json`, `*.wif`, `.cookie`, `bitcoin.conf`, `wallet.dat`, or `private_wif`.
5. **No Confirmation Guarantee:** `15-sat` (`0.120 sat/vB` at `125 vB`) mints are sub-sat mainnet transactions that depend on peer relay policy and miner inclusion and may wait hours, days, or never confirm.

---

## Verifying Release Artifacts

Always verify downloaded release binaries before execution:

```bash
# 1. Verify SHA-256 checksum
sha256sum -c SHA256SUMS.txt --ignore-missing

# 2. Verify Sigstore SLSA build provenance (GitHub CLI)
gh attestation verify nrg-rune-minter_<version>_linux_amd64.tar.gz --repo NRGdigital/nrg-rune-minter
```
