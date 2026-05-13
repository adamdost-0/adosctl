# Architecture

`adosctl` is a single-binary Go CLI structured as a layered application. This page describes the layers, the request flow, the command surface, and the security-and-compliance pipeline.

<p align="center">
  <img src="architecture.svg" alt="Architecture Overview" width="100%"/>
</p>

## Layers

| Layer | Package | Responsibility |
|-------|---------|----------------|
| Entry point | `cmd/adosctl/` | Binary entry, version injection via ldflags |
| CLI commands | `internal/cli/` | Cobra command definitions and handlers |
| Auth providers | `internal/auth/` | PAT and NTLM transports, TLS config |
| Config | `internal/config/` | Viper-based config load/validate, `~/.adosctl/config.toml` |
| Output | `internal/output/` | Multi-format renderer (table, JSON, YAML, CSV) |
| Security | `internal/security/` | Local audit and compliance evidence model |

## Auth Flow

<p align="center">
  <img src="auth-flow.svg" alt="Authentication Flow" width="100%"/>
</p>

See [authentication.md](authentication.md) for the credential model and supported methods.

## Command Tree

<p align="center">
  <img src="command-tree.svg" alt="Command Tree" width="100%"/>
</p>

## Security and Compliance Flow

<p align="center">
  <img src="security-compliance.svg" alt="Security and Compliance Flow" width="100%"/>
</p>

See [security-audit.md](security-audit.md) and [compliance.md](compliance.md) for the local posture checks and control-mapping pipeline.

## Project Structure

```
adosctl/
├── .github/extensions/        # Copilot CLI agentic workflow extension (with hard gates for todo critique + completion verification)
├── cmd/adosctl/main.go        # Binary entry point
├── internal/
│   ├── auth/                  # Auth providers (PAT, NTLM, TLS)
│   │   ├── auth.go            # Provider interface + factory
│   │   ├── pat.go             # PAT (Basic Auth) transport
│   │   ├── ntlm.go            # NTLM transport (go-ntlmssp)
│   │   └── tls.go             # TLS config (custom CA, DoD PKI)
│   ├── cli/                   # Cobra command handlers
│   │   ├── root.go            # Root command, global flags, Viper init
│   │   ├── auth.go            # auth login|status
│   │   ├── compliance.go      # compliance check
│   │   ├── project.go         # project list|show|create|delete
│   │   ├── repo.go            # repo list|create|delete
│   │   ├── pool.go            # pool list|create, agent list
│   │   └── security.go        # security audit
│   ├── config/config.go       # Config struct, load, validate
│   ├── output/formatter.go    # Multi-format output (table|json|yaml|csv)
│   └── security/              # Local audit and compliance evidence model
│       ├── audit.go           # Findings, severity gating, local posture checks
│       └── compliance.go      # Control mapping and baseline normalization
├── docs/                      # Documentation and flow diagrams (SVG)
├── manifests/                 # Declarative state manifests (Phase 2)
├── go.mod / go.sum
├── Makefile
└── README.md
```

## See Also

- [authentication.md](authentication.md) — auth methods (PAT, NTLM, Kerberos, SSPI)
- [configuration.md](configuration.md) — config file and env vars
- [tls-certificates.md](tls-certificates.md) — DoD PKI and custom CA bundles
- [security-audit.md](security-audit.md) — local posture checks
- [compliance.md](compliance.md) — control-mapping evidence
- [building.md](building.md) — building from source (FIPS, CGO)
