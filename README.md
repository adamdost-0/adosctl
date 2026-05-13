# adosctl

Azure DevOps Server administration CLI for on-premises environments.

## Overview

`adosctl` is a single-binary CLI tool for administering Azure DevOps Server (TFS/AzDO on-prem). It targets SysAdmins in air-gapped, STIG-hardened, and DoD IL4-IL6 environments where the cloud-only `az devops` CLI cannot be used.

## Architecture

<p align="center">
  <img src="docs/architecture.svg" alt="Architecture Overview" width="100%"/>
</p>

The tool is structured as a layered Go application:

| Layer | Package | Responsibility |
|-------|---------|----------------|
| Entry point | `cmd/adosctl/` | Binary entry, version injection via ldflags |
| CLI commands | `internal/cli/` | Cobra command definitions and handlers |
| Auth providers | `internal/auth/` | PAT and NTLM transports, TLS config |
| Config | `internal/config/` | Viper-based config load/validate, `~/.adosctl/config.toml` |
| Output | `internal/output/` | Multi-format renderer (table, JSON, YAML, CSV) |

### Auth Flow

<p align="center">
  <img src="docs/auth-flow.svg" alt="Authentication Flow" width="100%"/>
</p>

### Command Tree

<p align="center">
  <img src="docs/command-tree.svg" alt="Command Tree" width="100%"/>
</p>

### Security and Compliance Flow

<p align="center">
  <img src="docs/security-compliance.svg" alt="Security and Compliance Flow" width="100%"/>
</p>

## Installation

```bash
# Copy the binary to your PATH (air-gapped friendly)
cp adosctl.exe C:\Tools\

# Or install from source
go install github.com/adamdost-0/adosctl/cmd/adosctl@latest
```

## Quick Start

```bash
# Configure connection
$env:ADOSCTL_PAT = "your-pat-token"
adosctl auth login --server-url https://tfs.contoso.com:8080/tfs --method pat

# Verify connectivity
adosctl auth status

# List projects
adosctl project list

# Create a project
adosctl project create "MyProject" --description "New team project"

# List repos in a project
adosctl repo list --project MyProject

# List agent pools
adosctl pool list

# Run local security posture checks
adosctl security audit

# Generate auditor-friendly control evidence
adosctl compliance check --baseline dod -o json
```

## Authentication Methods

| Method | Flag | Use Case |
|--------|------|----------|
| PAT | `--method pat` | CI pipelines, automation, cross-platform |
| NTLM | `--method ntlm` | On-prem Windows environments |
| Kerberos | `--method kerberos` | AD-integrated Linux/macOS (future) |
| SSPI | `--method sspi` | Windows SSO, zero-prompt auth (future) |

PATs are **not persisted by default**. `adosctl auth login --pat-token ...` records the server, collection, and auth method, then expects the token to be supplied through `ADOSCTL_PAT` for command execution. Persisting a PAT requires the explicit `--store-token` flag and is reported as a high-severity finding by `adosctl security audit`.

```bash
# Recommended: token supplied through process environment
adosctl auth login --server-url https://tfs.contoso.com:8080/tfs --method pat
$env:ADOSCTL_PAT = "your-pat-token"

# Explicit risk acceptance: stores PAT in ~/.adosctl/config.toml
adosctl auth login --server-url https://tfs.contoso.com:8080/tfs --method pat --pat-token YOUR_PAT --store-token
```

## Output Formats

All commands support `--output` (`-o`) flag:

```bash
adosctl project list -o json    # JSON output
adosctl project list -o yaml    # YAML output
adosctl project list -o csv     # CSV output
adosctl project list -o table   # Table output (default)
```

## Configuration

Config file: `~/.adosctl/config.toml`

```toml
server = "https://tfs.contoso.com:8080/tfs"
collection = "DefaultCollection"
project = "MyDefaultProject"
output = "table"

[auth]
method = "pat"
# PATs are not stored by default. Use ADOSCTL_PAT unless --store-token is explicitly accepted.

[tls]
# Path to PEM-encoded CA certificate bundle (DoD PKI, self-signed, or custom CAs)
# Appends to system cert store — does not replace it
ca_cert = "/path/to/dod-ca-bundle.pem"

# Skip TLS verification (testing/initial setup ONLY — never in production)
# insecure_skip_verify = true
```

Environment variables (override config):
- `ADOSCTL_SERVER` — server URL
- `ADOSCTL_COLLECTION` — collection name
- `ADOSCTL_PAT` — Personal Access Token
- `ADOSCTL_USERNAME` / `ADOSCTL_PASSWORD` / `ADOSCTL_DOMAIN` — NTLM credentials
- `ADOSCTL_CA_CERT` — path to CA certificate bundle (PEM)

## TLS / Certificate Configuration

By default, `adosctl` uses the **OS certificate store** (`certlm.msc` on Windows, `/etc/ssl/certs/` on Linux). If DoD PKI root/intermediate CAs are installed in the system store, no additional configuration is needed.

For environments where system cert installation isn't complete or possible:

```bash
# Point to a custom CA bundle (appends to system certs, doesn't replace)
adosctl project list --ca-cert /path/to/dod-ca-bundle.pem

# Or set via config.toml
# [tls]
# ca_cert = "/path/to/dod-ca-bundle.pem"

# Or via environment variable
export ADOSCTL_CA_CERT=/path/to/dod-ca-bundle.pem

# Skip verification for initial testing only (prints a warning)
adosctl auth status --insecure-skip-verify
```

**Priority order**: `--ca-cert` flag > `tls.ca_cert` in config.toml > `ADOSCTL_CA_CERT` env var > OS cert store

## Security Audit

`adosctl security audit` performs local posture checks that do not require network connectivity or server mutation. It is designed to produce evidence that is useful before a DoD audit or ATO review.

```bash
# Table output with high-severity gating by default
adosctl security audit

# Machine-readable output for pipeline capture
adosctl security audit -o json

# Gate on medium and above findings
adosctl security audit --fail-on medium

# Report only, never fail the process
adosctl security audit --fail-on none
```

Current checks include:

| Check Area | What is Evaluated |
|------------|-------------------|
| Server URL | Server is configured and uses HTTPS |
| Collection | Collection is explicit, not only implicit `DefaultCollection` |
| TLS | Certificate verification is enabled; custom CA bundle path is readable when configured |
| Authentication | PAT is acceptable over validated TLS; NTLM is reported as a medium finding because it is discouraged in DoD environments |
| Secret storage | PATs and NTLM passwords are not persisted in config by default |
| Config permissions | `config.toml` is owner-only on POSIX; Windows ACLs are inspected with `icacls` for broad read/write principals |

## Compliance Evidence

`adosctl compliance check` maps the local security audit findings to auditor-friendly control evidence. The default `dod` baseline normalizes to `nist-800-53-rev5-moderate`.

```bash
adosctl compliance check
adosctl compliance check --baseline nist-800-171 -o json
adosctl compliance check --baseline nist-800-53-rev5-moderate --fail-on medium
```

The command outputs control ID, check ID, status, severity, evidence, and remediation. This is intentionally offline-first so it can run in disconnected enclaves. Future work should add optional non-mutating server probing for TLS version, certificate chain, and negotiated cipher evidence.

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
├── docs/                      # Architecture and flow diagrams (SVG)
├── manifests/                  # Declarative state manifests (Phase 2)
├── go.mod / go.sum
├── Makefile
└── README.md
```

## Building

```bash
# Standard build (pure Go, no CGO)
make build

# Cross-platform builds
make build-all

# Windows with SSPI support (requires CGO)
make build-windows-sspi

# FIPS 140-2/3 compliant build
make build-fips
```

## License

MIT
