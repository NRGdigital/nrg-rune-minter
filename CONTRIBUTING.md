# Contributing to NRG Rune Minter

Thank you for helping improve **NRG Rune Minter** (Apache-2.0, NRG Digital LLC / [nrg.monster](https://nrg.monster)).

Before starting large architectural changes, review [`docs/ROADMAP.md`](docs/ROADMAP.md) so your pull request aligns with the current phase boundaries.

---

## Development Setup

- **Go:** `1.24.0` or newer (aligned with `go.mod`)
- **Supported Test/Build OS:** Linux (`amd64`, `arm64`) or Windows 11 Ubuntu WSL (native Windows builds are convenience/unsupported)
- **Recommended Local Tools:** `golangci-lint`, `govulncheck`, `shellcheck`, `gitleaks`

```bash
git clone https://github.com/NRGdigital/nrg-rune-minter.git
cd nrg-rune-minter
go mod tidy
gofmt -l .
go vet ./...
go test -race -cover -v ./...
```

---

## Mandatory Safety & Custody Rules for Contributors

1. **Zero Real Keys or Credentials in Tests or Fixtures:** Never commit real WIF private keys, RPC passwords, `.cookie` tokens, `config.json` files, `wallet.dat`, personal IP addresses, or hostnames. Use `httptest.NewServer` and deterministically generated test fixtures only.
2. **Do Not Test Against Mainnet in Automated Tests:** Unit tests (`go test ./...`) must run completely offline without touching mainnet nodes or spending sats.
3. **Preserve Core Protocol Invariants:**
   - Target Rune: `UNCOMMON•GOODS` (`1:0`), exact 7-byte Runestone `6a5d0414011400`
   - Low-R `nLockTime` grinding: `<= 500 WU` (`125 vB`) at `15 sats` default (`0.120 sat/vB`)
   - Self-recycling `vout 0`, `24-tx` ancestor cap, `600-sat` worker reserve floor (`>= 546 sats` dust limit)
   - `0.15 sat/vB` mempool circuit breaker
   - `0 sats` service fee (do not add protocol/developer fee outputs)
4. **Preserve AI / MCP Secret Boundary:** Any agent rules, docs, or future MCP tools must never read, print, or transmit `private_wif`, `*.wif`, `config.json` secrets, `.cookie`, `bitcoin.conf`, or `wallet.dat`.

---

## Code & Pull Request Standards

1. **SPDX License Headers:** Every new `.go` source file must start with:
   ```go
   // Copyright 2026 NRG Digital LLC (https://nrg.monster)
   // SPDX-License-Identifier: Apache-2.0
   ```
2. **Formatting & Linting:** Run `gofmt -l .`, `go vet ./...`, `go test -race ./...`, `golangci-lint run`, and `govulncheck ./...`. Shell scripts in `scripts/` must use LF line endings and pass `shellcheck`.
3. **Commit Messages:** Keep commits focused and clear (e.g., `fix(engine): ...`, `docs: ...`, `ci: ...`).
4. **Pull Requests:** Complete every item in [`.github/PULL_REQUEST_TEMPLATE.md`](.github/PULL_REQUEST_TEMPLATE.md). Target `main` via feature branches; never push directly to `main`.
