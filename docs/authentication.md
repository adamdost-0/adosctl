# Authentication

`adosctl` supports multiple authentication methods for Azure DevOps Server. The active method is chosen at login and recorded in `~/.adosctl/config.toml`.

## Supported Methods

| Method | Flag | Use Case |
|--------|------|----------|
| PAT | `--method pat` | CI pipelines, automation, cross-platform |
| NTLM | `--method ntlm` | On-prem Windows environments |
| Kerberos | `--method kerberos` | AD-integrated Linux/macOS (future) |
| SSPI | `--method sspi` | Windows SSO, zero-prompt auth (future) |

## PAT credential model

PATs are **not persisted by default**.

`adosctl auth login --pat-token ...` records the server, collection, and auth method, then expects the token to be supplied through the `ADOSCTL_PAT` environment variable for command execution. Persisting a PAT requires the explicit `--store-token` flag and is reported as a high-severity finding by `adosctl security audit`.

```bash
# Recommended: token supplied through process environment
adosctl auth login --server-url https://tfs.contoso.com:8080/tfs --method pat
$env:ADOSCTL_PAT = "your-pat-token"

# Explicit risk acceptance: stores PAT in ~/.adosctl/config.toml
adosctl auth login --server-url https://tfs.contoso.com:8080/tfs --method pat --pat-token YOUR_PAT --store-token
```

## NTLM credential model

NTLM credentials may be supplied via flags, config, or the `ADOSCTL_USERNAME` / `ADOSCTL_PASSWORD` / `ADOSCTL_DOMAIN` environment variables. NTLM is reported as a **medium** finding by `adosctl security audit` because it is discouraged in DoD environments — prefer PAT over validated TLS, or Kerberos/SSPI once available.

## Verifying connectivity

```bash
adosctl auth status
```

This issues a minimal authenticated request against the configured server and prints success or a structured error.

## See Also

- [configuration.md](configuration.md) — config file and environment variables
- [tls-certificates.md](tls-certificates.md) — TLS and DoD PKI configuration
- [security-audit.md](security-audit.md) — how auth posture is evaluated
