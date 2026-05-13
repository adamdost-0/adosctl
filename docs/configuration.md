# Configuration

`adosctl` reads configuration from `~/.adosctl/config.toml` via Viper, with environment-variable overrides.

## Config file

Default path: `~/.adosctl/config.toml`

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

## Environment variables

Environment variables override the config file:

| Variable | Purpose |
|----------|---------|
| `ADOSCTL_SERVER` | Server URL |
| `ADOSCTL_COLLECTION` | Collection name |
| `ADOSCTL_PAT` | Personal Access Token (not persisted) |
| `ADOSCTL_USERNAME` | NTLM username |
| `ADOSCTL_PASSWORD` | NTLM password |
| `ADOSCTL_DOMAIN` | NTLM domain |
| `ADOSCTL_CA_CERT` | Path to CA certificate bundle (PEM) |

## File permissions

`config.toml` should be **owner-only** on POSIX (`chmod 600`) and have ACLs restricted to the user on Windows. `adosctl security audit` flags overly permissive ACLs.

## See Also

- [authentication.md](authentication.md)
- [tls-certificates.md](tls-certificates.md)
- [security-audit.md](security-audit.md)
