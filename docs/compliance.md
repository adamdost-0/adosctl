# Compliance Evidence

`adosctl compliance check` maps local security-audit findings to auditor-friendly control evidence. The default `dod` baseline normalizes to `nist-800-53-rev5-moderate`.

## Running

```bash
adosctl compliance check
adosctl compliance check --baseline nist-800-171 -o json
adosctl compliance check --baseline nist-800-53-rev5-moderate --fail-on medium
```

## Supported baselines

- `dod` — alias for `nist-800-53-rev5-moderate`
- `nist-800-53-rev5-moderate`
- `nist-800-171`

## Output

The command emits, per control:

- Control ID (e.g., `AC-7`, `SC-8`)
- Check ID (the underlying local-audit check)
- Status (`pass`, `fail`, `not-applicable`, `manual`)
- Severity
- Evidence (the audit finding that informed the status)
- Remediation guidance

This is intentionally **offline-first** so it can run in disconnected enclaves. Future work should add optional non-mutating server probing for TLS version, certificate chain, and negotiated cipher evidence.

## See Also

- [security-audit.md](security-audit.md) — the underlying local checks
- [output-formats.md](output-formats.md) — JSON capture for audit packages
