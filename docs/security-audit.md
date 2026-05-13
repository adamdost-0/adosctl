# Security Audit

`adosctl security audit` performs **local** posture checks that do not require network connectivity or server-side mutation. It is designed to produce evidence that is useful before a DoD audit or ATO review.

## Running

```bash
# Table output with high-severity gating by default
adosctl security audit

# Machine-readable output for pipeline capture
adosctl security audit -o json

# Gate on medium-and-above findings (fail the process)
adosctl security audit --fail-on medium

# Report only, never fail the process
adosctl security audit --fail-on none
```

## What is checked

| Check Area | What is Evaluated |
|------------|-------------------|
| Server URL | Server is configured and uses HTTPS |
| Collection | Collection is explicit, not only implicit `DefaultCollection` |
| TLS | Certificate verification is enabled; custom CA bundle path is readable when configured |
| Authentication | PAT is acceptable over validated TLS; NTLM is reported as a medium finding because it is discouraged in DoD environments |
| Secret storage | PATs and NTLM passwords are not persisted in config by default |
| Config permissions | `config.toml` is owner-only on POSIX; Windows ACLs are inspected with `icacls` for broad read/write principals |

## Severity model

Findings carry a severity (`high`, `medium`, `low`, `info`). The `--fail-on` flag sets the minimum severity that causes a non-zero exit.

## See Also

- [compliance.md](compliance.md) — control-mapping evidence built on these findings
- [tls-certificates.md](tls-certificates.md)
- [authentication.md](authentication.md)
- [output-formats.md](output-formats.md)
