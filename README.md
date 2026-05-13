# adosctl

Azure DevOps Server administration CLI for on-premises environments.

`adosctl` is a single-binary Go CLI for administering Azure DevOps Server (TFS / AzDO on-prem). It targets SysAdmins in air-gapped, STIG-hardened, and DoD IL4-IL6 environments where the cloud-only `az devops` CLI cannot be used.

## Installation

```bash
# Copy the binary to your PATH (air-gapped friendly)
cp adosctl.exe C:\Tools\

# Or install from source
go install github.com/adamdost-0/adosctl/cmd/adosctl@latest
```

## Quick Start

```bash
# Configure connection (PAT supplied via environment, not persisted by default)
$env:ADOSCTL_PAT = "your-pat-token"
adosctl auth login --server-url https://tfs.contoso.com:8080/tfs --method pat

# Verify connectivity and list projects
adosctl auth status
adosctl project list

# Local security posture + auditor-friendly control evidence
adosctl security audit
adosctl compliance check --baseline dod -o json
```

## Documentation

Deep guides live in [`docs/`](docs/README.md):

- [Architecture](docs/architecture.md) — layers, command tree, project structure
- [Authentication](docs/authentication.md) — PAT, NTLM, Kerberos, SSPI
- [Configuration](docs/configuration.md) — config file and environment variables
- [TLS / Certificates](docs/tls-certificates.md) — DoD PKI and custom CA bundles
- [Output Formats](docs/output-formats.md) — table, JSON, YAML, CSV
- [Security Audit](docs/security-audit.md) — local posture checks
- [Compliance Evidence](docs/compliance.md) — NIST 800-53 / 800-171 mapping
- [Building from Source](docs/building.md) — standard, SSPI, FIPS builds

## License

MIT
