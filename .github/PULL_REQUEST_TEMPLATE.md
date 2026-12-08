## Summary

<!-- Describe what this PR changes and why. -->

## Type of Change

- [ ] Bug fix
- [ ] Feature / enhancement
- [ ] Documentation / release hardening
- [ ] CI / build / dependency update

## Verification & Safety Checklist

- [ ] `gofmt -l .` produces no output
- [ ] `go vet ./...` passes
- [ ] `go test -race -v ./...` passes (offline tests only; no mainnet funds or real keys)
- [ ] Zero real WIFs, RPC credentials, `.cookie` contents, `config.json` files, or personal IPs committed
- [ ] Core Runes safety invariants preserved (`6a5d0414011400`, `vout 0` recycling, `24-tx` cap, `>= 546-sat` dust floor, `0 sats` service fee)
- [ ] Documentation / `CHANGELOG.md` updated where applicable
