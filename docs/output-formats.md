# Output Formats

All commands support the `--output` (`-o`) flag, served by the renderer in `internal/output/formatter.go`.

| Format | Flag | Notes |
|--------|------|-------|
| Table | `-o table` | Default. Human-readable, terminal-friendly. |
| JSON | `-o json` | Machine-readable, suitable for pipelines and audit capture. |
| YAML | `-o yaml` | Structured, diff-friendly. |
| CSV | `-o csv` | Spreadsheet and audit-evidence friendly. |

## Examples

```bash
adosctl project list -o json
adosctl project list -o yaml
adosctl project list -o csv
adosctl project list -o table
```

## Pipeline capture

JSON is the recommended format for capture in CI pipelines or audit collection:

```bash
adosctl security audit -o json > audit-evidence.json
adosctl compliance check --baseline dod -o json > compliance-evidence.json
```

## See Also

- [security-audit.md](security-audit.md)
- [compliance.md](compliance.md)
