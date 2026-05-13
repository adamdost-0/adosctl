# TLS and Certificate Configuration

By default, `adosctl` uses the **OS certificate store** (`certlm.msc` on Windows, `/etc/ssl/certs/` on Linux). If DoD PKI root and intermediate CAs are installed in the system store, no additional configuration is needed.

For environments where system certificate installation is incomplete or not possible, `adosctl` supports a custom CA bundle.

## Custom CA bundle

The custom bundle **appends to** the system cert pool — it does not replace it.

```bash
# Per-command override
adosctl project list --ca-cert /path/to/dod-ca-bundle.pem

# Or via config.toml
# [tls]
# ca_cert = "/path/to/dod-ca-bundle.pem"

# Or via environment variable
export ADOSCTL_CA_CERT=/path/to/dod-ca-bundle.pem
```

## Skipping TLS verification (testing only)

```bash
adosctl auth status --insecure-skip-verify
```

This prints a warning and is flagged as a **high** finding by `adosctl security audit`. Never use in production or against air-gapped DoD systems with live data.

## Priority order

```
--ca-cert flag  >  tls.ca_cert in config.toml  >  ADOSCTL_CA_CERT env var  >  OS cert store
```

## See Also

- [configuration.md](configuration.md)
- [security-audit.md](security-audit.md)
