# NRG Rune Minter — Phase 5 Release & Pre-Public Go-Live Checklist

Execute every section below in order before flipping `NRGdigital/nrg-rune-minter` from private to public and tagging **`v0.1.0` (Friday, December 11, 2026)**.

---

## Part A — Full Git History Secret & PII Audit

Verify across **all commits and branches** that zero real secrets or personal infrastructure details exist in git history:

- [ ] Run full-history secret scan in WSL/Linux:
  ```bash
  gitleaks detect --source . --verbose --redact
  ```
- [ ] Run supplemental regex check for Bitcoin WIFs (`5...`, `K...`, `L...`), xprvs, Core `__cookie__` tokens, Telegram bot tokens, RFC-1918 IPs, and personal hostnames:
  ```bash
  git log --all -p | grep -iE '(L[1-9A-HJ-NP-Za-km-z]{51}|K[1-9A-HJ-NP-Za-km-z]{51}|5[HJK][1-9A-HJ-NP-Za-km-z]{49}|xprv|tprv|__cookie__|bot[0-9]{8,}:|rpcpassword|192\.168\.|10\.[0-9]+\.)'
  ```
- [ ] Confirm `.gitignore` excludes `config.json`, `*core-test*.json`, `*.wif`, `*.key`, `.cookie`, `.env`, `.env.*`, `bitcoin.conf`, `wallet.dat`, `*.bak`, `/bin/`, `/dist/`, `coverage.out`.
- [ ] Confirm `git status` shows no untracked test binaries or local config artifacts (`make clean` if `dist/` or `bin/` exist locally).

---

## Part B — Code, Lint, Vulnerability & Installer Audit

Run on Linux / WSL (where `CGO_ENABLED=1` is available for `-race`):

- [ ] Formatting check (must produce empty output):
  ```bash
  gofmt -l .
  ```
- [ ] Module integrity check:
  ```bash
  go mod tidy && git diff --exit-code go.mod go.sum
  ```
- [ ] Static analysis & race-enabled test suite:
  ```bash
  go vet ./...
  go test -race -cover -v ./...
  ```
- [ ] Linter & vulnerability scan:
  ```bash
  golangci-lint run
  govulncheck ./...
  ```
- [ ] Cross-compile verification (`CGO_ENABLED=0`):
  ```bash
  CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -trimpath -o /dev/null ./cmd/nrg-rune-minter
  CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -trimpath -o /dev/null ./cmd/nrg-rune-minter
  CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o /dev/null ./cmd/nrg-rune-minter
  ```
- [ ] Installer audit (LF line endings + `shellcheck`):
  ```bash
  file scripts/install.sh
  bash -n scripts/install.sh
  shellcheck scripts/install.sh
  ```
- [ ] Verify all GitHub Actions in `.github/workflows/*.yml` are pinned to full 40-character commit SHAs and aligned to `go-version-file: go.mod`.

---

## Part C — Live Mainnet Verification Checklists

### Mode 1 — Sovereign Bitcoin Core RPC on `voodoo` (**Required for `v0.1.0`**)
- [ ] Stop any existing background minter service cleanly (`sudo systemctl stop runes-minter.service`) so two instances do not race UTXOs.
- [ ] Verify Bitcoin Core is synced (`bitcoin-cli getblockchaininfo` → `chain: "main"`, `initialblockdownload: false`).
- [ ] Launch `nrg-rune-minter` against the `runes_minter` wallet and confirm dashboard shows **`TOR ON | LEAKED IPs: 0`**.
- [ ] Confirm **6 worker UTXOs** appear in the Worker UTXOs table with accurate balances and runways.
- [ ] Verify `testmempoolaccept` passes and a real `UNCOMMON•GOODS` (`6a5d0414011400`) transaction broadcasts at **`125 vB`** (`<= 500 WU`) and **`15 sats`** (`0.120 sat/vB`), recycling `vout 0`.
- [ ] Record the confirmed public txid in private release validation notes (never commit personal wallet configs).

### Mode 2 — Standalone API + Tor in WSL (**Required for `v0.2.0` / `v0.1.1` Gate**)
- [ ] Confirm `internal/bitcoin/api_backend.go` queries `/v1/fees/precise` first (with `/v1/fees/recommended` and `/fee-estimates` fallbacks).
- [ ] Confirm `httptest` unit test passes verifying sub-sat `minimumFee` (`0.1 sat/vB`) does not round up to `1 sat/vB` and trip the `0.15 sat/vB` circuit breaker.
- [ ] Ensure local Tor service is active (`127.0.0.1:9050`) in Ubuntu WSL.
- [ ] Fund a fresh `bc1q` worker wallet with `2,000–3,000 sats` (`1+` confirmation).
- [ ] Verify dashboard displays **`GATE OPEN`** (`<= 0.15 sat/vB`), Tor routing active, and a full **`24-tx` chained wave** broadcasts cleanly over Tor.

---

## Part D — Pre-Flip, Public Flip & Annotated `v0.1.0` Release

1. **Merge Pre-Tag PRs to `main`:**
   - [ ] Merge the `v0.1.0` Core RPC-only cleanup + `internal/engine` unit test PR into `main`.
   - [ ] Merge `docs/phase-plan-and-hardening` into `main`.
   - [ ] Confirm `ci.yml` (`go-ci` + `shellcheck`) is green on `main`.
2. **GitHub Repository Security Settings:**
   - [ ] Enable **Private Vulnerability Reporting** (Security → Advisories → Enable).
   - [ ] Enable **Dependabot alerts** & **Dependabot security updates**.
   - [ ] Configure **Branch Protection / Ruleset** on `main` (require PR reviews, require `go-ci` and `shellcheck` status checks, block force-pushes and branch deletion).
3. **Flip Visibility & Tag `v0.1.0`:**
   - [ ] Flip `NRGdigital/nrg-rune-minter` repository visibility from **Private** to **Public**.
   - [ ] Pull clean `main`, verify `git log -n 3`, and push an **annotated** `v0.1.0` tag:
     ```bash
     git checkout main && git pull --ff-only origin main
     git tag -a v0.1.0 -m "NRG Rune Minter v0.1.0 — Bitcoin Core RPC public release"
     git push origin v0.1.0
     ```
4. **Confirm GitHub Release & Attestations:**
   - [ ] Wait for `.github/workflows/release.yml` (`verify` + `release` jobs) to succeed.
   - [ ] Verify all 4 release assets are attached to `v0.1.0`:
     - `nrg-rune-minter_v0.1.0_linux_amd64.tar.gz`
     - `nrg-rune-minter_v0.1.0_linux_arm64.tar.gz`
     - `nrg-rune-minter_v0.1.0_windows_amd64_unsupported.zip`
     - `SHA256SUMS.txt`
   - [ ] Verify Sigstore SLSA Build Provenance attestations appear under the repo's **Attestations** tab.

---

## Part E — Post-Public Clean-Environment Smoke Tests

Run from a **clean container or fresh WSL user shell without GitHub credentials** to prove unauthenticated public installation works end-to-end:

- [ ] **1. Unauthenticated `curl` installer one-liner:**
  ```bash
  curl -fsSL https://raw.githubusercontent.com/NRGdigital/nrg-rune-minter/main/scripts/install.sh | bash
  ~/.local/bin/nrg-rune-minter --version
  ```
- [ ] **2. Independent `sha256sum` & SLSA provenance verification:**
  ```bash
  TMP="$(mktemp -d)" && cd "$TMP"
  curl -fsSLO https://github.com/NRGdigital/nrg-rune-minter/releases/download/v0.1.0/nrg-rune-minter_v0.1.0_linux_amd64.tar.gz
  curl -fsSLO https://github.com/NRGdigital/nrg-rune-minter/releases/download/v0.1.0/SHA256SUMS.txt
  grep " nrg-rune-minter_v0.1.0_linux_amd64.tar.gz$" SHA256SUMS.txt | sha256sum -c -
  gh attestation verify nrg-rune-minter_v0.1.0_linux_amd64.tar.gz --repo NRGdigital/nrg-rune-minter
  rm -rf "$TMP"
  ```
- [ ] **3. Direct Go module install check (`GOPROXY=direct`):**
  ```bash
  GOPROXY=direct go install github.com/NRGdigital/nrg-rune-minter/cmd/nrg-rune-minter@v0.1.0
  "$(go env GOPATH)/bin/nrg-rune-minter" --version
  ```
- [ ] **4. Confirm `NRGdigital/nrg-plugins` readiness note:** Open follow-up issue/PR tracker for Phase 2 (`v0.2.0` `mcp` subcommand + `plugins/nrg-rune-minter/`).
