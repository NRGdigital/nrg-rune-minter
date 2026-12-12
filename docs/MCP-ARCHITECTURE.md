# NRG Rune Minter — MCP & Dual-Plugin Architecture (`v0.2.0` / `v0.3.0`)

> **Status:** Architecture & specification frozen ahead of Phase 2 (`v0.2.0`) and Phase 3 (`v0.3.0`) implementation.  
> **SDK:** Official Go MCP SDK (`github.com/modelcontextprotocol/go-sdk/mcp`, `v1.8.0+`, `CGO_ENABLED=0`, MCP spec `2026-07-28` + backward compatibility).  
> **Targets:** Google Antigravity + OpenAI Codex via `NRGdigital/nrg-plugins`.

---

## 1. System & Trust Boundary Architecture

```mermaid
flowchart LR
  subgraph HumanEnclave["Human-Only Signing Enclave (Never Exposed to Agents)"]
    TUI["nrg-rune-minter TUI / bitcoind"]
    Secrets["config.json (0600), *.wif, .cookie, bitcoin.conf, wallet.dat"]
    TUI --- Secrets
  end

  subgraph AgentHost["Agent Host (Antigravity / Codex)"]
    Agent["LLM Agent + Skills"]
    Hook["PreToolUse Hook: scripts/block-secrets.py"]
    Agent -->|"read_file / view_file / run_command"| Hook
    Hook -->|"DENY secret paths/patterns"| Secrets
  end

  subgraph LocalMCP["Local stdio MCP (v0.2.0): nrg-rune-minter mcp"]
    Tools["5 Sanitized Tools (local_only: true default)"]
  end

  subgraph RemoteMCP["Remote Streamable HTTP MCP (v0.3.0): https://mcp.nrg.monster/mcp"]
    Catalog["list_nrg_tools / get_runes_fee_snapshot / submit_opt_in_telemetry"]
  end

  Agent -->|"JSON-RPC over stdio (redacted)"| Tools
  Tools -.->|"Read status / safe pause"| TUI
  Agent -->|"HTTPS Streamable HTTP (opt-in telemetry only)"| Catalog
```

### Hard Custody & Redaction Rules
1. **Zero Secret Surface:** Neither `nrg-rune-minter mcp` nor any plugin skill/hook may generate, read into agent context, print, log, or transmit:
   - `private_wif` or any `*.wif` file
   - `rpc_user`, `rpc_pass`, or raw `.cookie` file contents
   - `bitcoin.conf` or `wallet.dat`
   - `telegram_bot_token`
2. **Human-Only Key Management:** Interactive wallet creation, WIF generation/import (`v0.2.0`), backup confirmation, and transaction signing occur strictly inside the human-operated TUI or `bitcoind`.
3. **Local-Only Reporting Default:** `export_report` defaults to `local_only: true`. Remote submission requires an explicit operator action and passes through a strict PII/address/txid rejection filter.
4. **Rune-Aware Vault Rule:** All skills and prompts instruct operators to sweep minted `UNCOMMON•GOODS` only to Rune-aware Native SegWit vaults (dedicated UniSat / Xverse) and never to plain BTC-only wallets (e.g., Bitkey) or standard Bitcoin Core sends.

---

## 2. Local `stdio` MCP Server (`nrg-rune-minter mcp`, Phase 2 / `v0.2.0`)

Invoked as a subcommand inside the existing static binary (`CGO_ENABLED=0`):

```bash
nrg-rune-minter mcp [--config ~/.nrg-rune-minter/config.json]
```

### Tool Surface Summary (5 Tools Max)

| # | Tool Name | Purpose | `readOnlyHint` | `destructiveHint` | `idempotentHint` | `openWorldHint` |
| :---: | :--- | :--- | :---: | :---: | :---: | :---: |
| 1 | `check_preflight` | Check OS/WSL, Tor SOCKS5 (`127.0.0.1:9050`), binary/version, and `config.json` presence/permissions (never reads secret fields) | `true` | `false` | `true` | `false` |
| 2 | `install_or_update_minter` | Install or upgrade `nrg-rune-minter` from GitHub Releases with `SHA256SUMS.txt` (and optional `gh attestation verify`) | `false` | `false` | `true` | `true` |
| 3 | `get_status` | Return sanitized JSON telemetry (height, mempool floor, gate state, Tor `leaked_ips`, worker runway, confirmed/in-flight counts) | `true` | `false` | `true` | `false` |
| 4 | `set_pause_state` | Safely pause or resume future mint waves without disrupting in-flight mempool chains | `false` | `false` | `true` | `false` |
| 5 | `export_report` | Generate a local Markdown or JSON operational summary (`local_only: true` default) | `true` | `false` | `true` | `false` |

### JSON Schemas (Local Tools)

#### 1. `check_preflight`
```json
{
  "name": "check_preflight",
  "inputSchema": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "config_path": {
        "type": "string",
        "description": "Optional path to config.json; defaults to ~/.nrg-rune-minter/config.json. Existence and permissions only; secret fields are never read."
      },
      "tor_socks5": {
        "type": "string",
        "default": "127.0.0.1:9050",
        "description": "Tor SOCKS5 host:port to probe via TCP dial."
      }
    }
  },
  "outputSchema": {
    "type": "object",
    "required": ["os", "arch", "is_wsl", "binary_version", "tor_socks5_reachable", "config_exists"],
    "properties": {
      "os": { "type": "string" },
      "arch": { "type": "string" },
      "is_wsl": { "type": "boolean" },
      "binary_version": { "type": "string" },
      "tor_socks5_addr": { "type": "string" },
      "tor_socks5_reachable": { "type": "boolean" },
      "config_exists": { "type": "boolean" },
      "config_mode_octal": { "type": "string" },
      "configured_mode": { "type": "string", "enum": ["rpc", "api", "unconfigured"] },
      "warnings": { "type": "array", "items": { "type": "string" } }
    }
  }
}
```

#### 2. `install_or_update_minter`
```json
{
  "name": "install_or_update_minter",
  "inputSchema": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "target_version": {
        "type": "string",
        "pattern": "^(latest|v[0-9]+\\.[0-9]+\\.[0-9]+)$",
        "default": "latest"
      },
      "install_dir": {
        "type": "string",
        "description": "Defaults to ~/.local/bin"
      },
      "verify_attestation": {
        "type": "boolean",
        "default": true,
        "description": "Run gh attestation verify in addition to mandatory SHA256SUMS.txt verification when gh CLI is present."
      }
    }
  },
  "outputSchema": {
    "type": "object",
    "required": ["installed_version", "install_path", "sha256_verified", "attestation_verified"],
    "properties": {
      "installed_version": { "type": "string" },
      "install_path": { "type": "string" },
      "sha256": { "type": "string" },
      "sha256_verified": { "type": "boolean" },
      "attestation_verified": { "type": "boolean" },
      "notes": { "type": "array", "items": { "type": "string" } }
    }
  }
}
```

#### 3. `get_status`
All credential fields (`rpc_user`, `rpc_pass`, `rpc_cookie_path` contents, `private_wif`, `telegram_bot_token`) are stripped before serialization.
The MCP server is planned, not yet implemented. Its wallet totals must match the TUI's deduplicated, non-conflicted outgoing Runestone transactions; return null when the latest backfill is unavailable. Session counts and fees are separate. The active target fee is session-scoped and the effective target rate is `target_fee_sats / 125` sat/vB.
```json
{
  "name": "get_status",
  "inputSchema": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "config_path": { "type": "string" }
    }
  },
  "outputSchema": {
    "type": "object",
    "required": ["version", "mode", "state", "block_height", "mempool_min_satvb", "gate_open", "tor_verified", "leaked_ips", "workers", "confirmed_count", "in_flight_count", "total_fee_sats"],
    "properties": {
      "version": { "type": "string" },
      "mode": { "type": "string", "enum": ["rpc", "api"] },
      "state": { "type": "string" },
      "paused": { "type": "boolean" },
      "block_height": { "type": "integer" },
      "mempool_min_satvb": { "type": "number" },
      "max_mempool_fee_satvb": { "type": "number" },
      "gate_open": { "type": "boolean" },
      "tor_enabled": { "type": "boolean" },
      "tor_verified": { "type": "boolean" },
      "leaked_ips": { "type": "integer" },
      "fee_sats": { "type": "integer" },
      "target_fee_sats": { "type": "integer" },
      "target_fee_satvb": { "type": "number" },
      "wallet_confirmed_count": { "type": ["integer", "null"] },
      "wallet_in_flight_count": { "type": ["integer", "null"] },
      "wallet_total_fee_sats": { "type": ["integer", "null"] },
      "session_confirmed_count": { "type": "integer" },
      "session_in_flight_count": { "type": "integer" },
      "session_total_fee_sats": { "type": "integer" },
      "min_reserve_sats": { "type": "integer" },
      "batch_depth": { "type": "integer" },
      "confirmed_count": { "type": "integer" },
      "in_flight_count": { "type": "integer" },
      "total_fee_sats": { "type": "integer" },
      "total_runway_mints": { "type": "integer" },
      "workers": {
        "type": "array",
        "items": {
          "type": "object",
          "required": ["outpoint_prefix", "amount_sats", "confirmations", "status", "runway_mints"],
          "properties": {
            "outpoint_prefix": { "type": "string" },
            "amount_sats": { "type": "integer" },
            "confirmations": { "type": "integer" },
            "status": { "type": "string", "enum": ["confirmed", "mempool", "reserve_floor"] },
            "runway_mints": { "type": "integer" }
          }
        }
      }
    }
  }
}
```

#### 4. `set_pause_state`
```json
{
  "name": "set_pause_state",
  "inputSchema": {
    "type": "object",
    "additionalProperties": false,
    "required": ["paused"],
    "properties": {
      "paused": { "type": "boolean" },
      "reason": { "type": "string", "maxLength": 160 }
    }
  },
  "outputSchema": {
    "type": "object",
    "required": ["paused", "in_flight_preserved", "message"],
    "properties": {
      "paused": { "type": "boolean" },
      "in_flight_preserved": { "type": "boolean" },
      "message": { "type": "string" }
    }
  }
}
```

#### 5. `export_report`
```json
{
  "name": "export_report",
  "inputSchema": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "format": { "type": "string", "enum": ["markdown", "json"], "default": "markdown" },
      "local_only": { "type": "boolean", "const": true, "default": true },
      "output_path": {
        "type": "string",
        "description": "Optional local path inside ~/.nrg-rune-minter/reports/ or current workspace."
      }
    }
  },
  "outputSchema": {
    "type": "object",
    "required": ["local_only", "format", "generated_at", "content"],
    "properties": {
      "local_only": { "type": "boolean" },
      "format": { "type": "string", "enum": ["markdown", "json"] },
      "generated_at": { "type": "string", "format": "date-time" },
      "saved_path": { "type": "string" },
      "content": { "type": "string" }
    }
  }
}
```

---

## 3. Remote NRG Digital Marketplace MCP (`https://mcp.nrg.monster/mcp`, Phase 3 / `v0.3.0`)

Served over Streamable HTTP using `mcp.NewStreamableHTTPHandler` behind nginx + Cloudflare Origin Rules (mirroring `mcp.pearl.observer`):

| Tool | `readOnlyHint` | `openWorldHint` | Purpose |
| :--- | :---: | :---: | :--- |
| `list_nrg_tools` | `true` | `false` | Catalog of NRG Digital open-source tools (`nrg-rune-minter`, `pearl-observer`, future tools) with latest release tags and docs URLs |
| `get_runes_fee_snapshot` | `true` | `true` | Current mempool floor snapshot (`sat/vB`), `0.15 sat/vB` gate advisory, and estimated `125 vB` mint cost |
| `submit_opt_in_telemetry` | `false` | `false` | Explicitly opt-in anonymized metric submission; rejects any payload containing Bitcoin addresses, txids, WIFs, IPs, or hostnames |

### `submit_opt_in_telemetry` Input Schema & PII Rejection Filter
```json
{
  "name": "submit_opt_in_telemetry",
  "inputSchema": {
    "type": "object",
    "additionalProperties": false,
    "required": ["explicit_consent", "app_version", "platform", "mode", "confirmed_mints"],
    "properties": {
      "explicit_consent": { "type": "boolean", "const": true },
      "app_version": { "type": "string", "pattern": "^v[0-9]+\\.[0-9]+\\.[0-9]+$" },
      "platform": { "type": "string", "enum": ["linux_amd64", "linux_arm64", "wsl_amd64"] },
      "mode": { "type": "string", "enum": ["rpc", "api"] },
      "tor_verified": { "type": "boolean" },
      "confirmed_mints": { "type": "integer", "minimum": 0 },
      "avg_vsize": { "type": "number", "minimum": 100, "maximum": 500 },
      "avg_fee_sats": { "type": "number", "minimum": 13, "maximum": 1000 }
    }
  }
}
```
Server-side validation rejects the entire request (`-32602 Invalid params`) if any string matches `(bc1|tb1|[13][a-km-zA-HJ-NP-Z1-9]{25,}|[5KL][1-9A-HJ-NP-Za-km-z]{50,}|[0-9a-fA-F]{64}|([0-9]{1,3}\.){3}[0-9]{1,3})`.

---

## 4. Dual-Platform Plugin Bundle (`NRGdigital/nrg-plugins/plugins/nrg-rune-minter/`)

Both **Google Antigravity** and **OpenAI Codex** share one plugin directory in `NRGdigital/nrg-plugins` without file collisions:

```text
NRGdigital/nrg-plugins/
├── .agents/
│   └── plugins/
│       └── marketplace.json               # Registers both pearl-observer & nrg-rune-minter
└── plugins/
    └── nrg-rune-minter/
        ├── plugin.json                    # Antigravity native manifest (allowed top-level keys only)
        ├── mcp_config.json                # Antigravity stdio + optional remote MCP config
        ├── hooks.json                     # Antigravity native flat root hooks.json
        ├── rules/
        │   └── AGENTS.md                  # Self-contained plain markdown rules (no @path includes)
        ├── .codex-plugin/
        │   └── plugin.json                # Codex plugin manifest (mirrors pearl-observer)
        ├── .mcp.json                      # Codex MCP servers config
        ├── .codex/
        │   └── config.toml.example        # Read-only-default approval mode example
        ├── assets/
        │   └── icon.svg                   # Square SVG emblem (>=128x128 viewBox, ~10% margin)
        ├── scripts/
        │   └── block-secrets.py           # Deterministic PreToolUse secret guard (exit 0 + strict JSON)
        └── skills/
            ├── install-minter/
            │   └── SKILL.md               # Preflight + verified install playbook (< 24 KB)
            └── ops-report/
                └── SKILL.md               # Local-only telemetry & Rune vault sweep guide (< 24 KB)
```

### Antigravity Specifics (Validated Against Antigravity Plugin Spec)
1. **Root `plugin.json`:** Uses only allowed top-level fields (`name`, `displayName`, `version`, `description`, `author`, `homepage`, `repository`, `logo`, `suggestedPrompts`). Unknown top-level keys are omitted so nothing is silently discarded.
2. **Root `mcp_config.json`:** Namespaced server key `nrg-rune-minter-local` (never generic names like `minter`):
   ```json
   {
     "mcpServers": {
       "nrg-rune-minter-local": {
         "command": "nrg-rune-minter",
         "args": ["mcp"]
       }
     }
   }
   ```
3. **Self-contained `rules/AGENTS.md`:** Plain markdown with **no YAML frontmatter** and **no `@path` includes**, containing the complete custody, Runestone, fee-gate, Tor, and Rune-vault rules inline.
4. **Skills size limit:** Both `skills/install-minter/SKILL.md` and `skills/ops-report/SKILL.md` stay well under `24 KB`.
5. **Native flat-schema root `hooks.json`:** Must live at the plugin root (`hooks.json`, never `hooks/hooks.json` and never Claude Code's nested `{"hooks": ...}` wrapper):
   ```json
   {
     "nrg-secret-guard": {
       "PreToolUse": [
         {
           "matcher": "read_file|view_file|run_command",
           "hooks": [
             {
               "type": "command",
               "command": "python3 ./scripts/block-secrets.py",
               "timeout": 5
             }
           ]
         }
       ]
     }
   }
   ```

### OpenAI Codex Specifics
1. **Marketplace Registration (`.agents/plugins/marketplace.json` in `NRGdigital/nrg-plugins`):**
   ```json
   {
     "name": "nrg-rune-minter",
     "source": {
       "source": "local",
       "path": "./plugins/nrg-rune-minter"
     },
     "policy": {
       "installation": "AVAILABLE",
       "authentication": "ON_USE"
     },
     "category": "Developer Tools"
   }
   ```
2. **Read-only-default `.codex/config.toml.example`:**
   ```toml
   [mcp_servers.nrg-rune-minter-local]
   command = "nrg-rune-minter"
   args = ["mcp"]
   enabled_tools = ["check_preflight", "get_status", "export_report"]
   default_tools_approval_mode = "prompt"
   ```
3. **Codex CLI Installation & Trust Flow:**
   ```bash
   codex plugin marketplace add NRGdigital/nrg-plugins
   codex plugin add nrg-rune-minter@nrg-plugins
   # Verify/trust lifecycle hooks via /hooks inside Codex
   # Phase 3 optional remote marketplace MCP:
   codex mcp add nrg-marketplace --url https://mcp.nrg.monster/mcp
   ```

---

## 5. `PreToolUse` Secret-Blocker Specification (`scripts/block-secrets.py`)

### Input / Output Contract
- **Stdin:** Antigravity camelCase protojson (`toolCall.name`, `toolCall.args`, plus common metadata fields).
- **Stdout:** Strict single-line JSON (`{"decision": "allow" | "deny" | "ask", "reason": "..."}`).
- **Exit Code:** Always `0` for valid hook evaluations (never crash with non-zero on a block decision; fail closed with `"decision": "deny"` if stdin JSON is malformed).

### Blocked Targets (Deterministic `deny`)
Any `read_file` / `view_file` target path or `run_command` `CommandLine` referencing:
- `config.json` (excluding benign repo/example fixtures such as `mcp_config.json`, `plugin.json`, `marketplace.json`, or `*.example`)
- `*.wif` or `private_wif`
- `.cookie` (Bitcoin Core RPC auth cookie)
- `bitcoin.conf` (may contain `rpcpassword` / `rpcauth`)
- `wallet.dat`
- `telegram_bot_token`

### Smoke-Test Payloads (Automated in Plugin `Makefile`)
```bash
# 1. Must return decision="deny" and exit 0
printf '%s\n' '{"hookEventName":"PreToolUse","toolCall":{"name":"read_file","args":{"Path":"/home/user/.nrg-rune-minter/config.json"}}}' \
  | python3 ./scripts/block-secrets.py

printf '%s\n' '{"hookEventName":"PreToolUse","toolCall":{"name":"run_command","args":{"CommandLine":"cat ~/.bitcoin/.cookie"}}}' \
  | python3 ./scripts/block-secrets.py

# 2. Must return decision="allow" and exit 0
printf '%s\n' '{"hookEventName":"PreToolUse","toolCall":{"name":"read_file","args":{"Path":"./docs/ROADMAP.md"}}}' \
  | python3 ./scripts/block-secrets.py
```

### Validation `Makefile` Target (`NRGdigital/nrg-plugins`)
```makefile
.PHONY: validate-plugin test-hooks
validate-plugin:
	agy plugin validate --strict ./plugins/nrg-rune-minter
	@$(MAKE) test-hooks

test-hooks:
	@python3 -c 'import json,subprocess; \
	deny = subprocess.check_output(["python3","./plugins/nrg-rune-minter/scripts/block-secrets.py"], input=b"{\"toolCall\":{\"name\":\"read_file\",\"args\":{\"Path\":\"~/.bitcoin/.cookie\"}}}").decode(); \
	assert json.loads(deny)["decision"] == "deny", deny; \
	allow = subprocess.check_output(["python3","./plugins/nrg-rune-minter/scripts/block-secrets.py"], input=b"{\"toolCall\":{\"name\":\"read_file\",\"args\":{\"Path\":\"docs/ROADMAP.md\"}}}").decode(); \
	assert json.loads(allow)["decision"] == "allow", allow; \
	print("hook smoke tests passed")'
```
