# adosctl Documentation

This directory holds the full documentation for `adosctl`. The repository-root `README.md` is intentionally kept lean — everything below is the deep reference.

## Guides

| Topic | File | Status |
|---|---|---|
| Architecture overview | [`architecture.md`](architecture.md) | available |
| Authentication (PAT, NTLM, TLS) | [`authentication.md`](authentication.md) | available |
| Configuration (`config.toml`, env vars) | [`configuration.md`](configuration.md) | available |
| Command reference | _`commands.md`_ | *(planned)* |
| TLS / certificate setup (DoD PKI) | [`tls-certificates.md`](tls-certificates.md) | available |
| Security audit | [`security-audit.md`](security-audit.md) | available |
| Compliance evidence (NIST 800-53/171) | [`compliance.md`](compliance.md) | available |
| Output formats (table, JSON, YAML, CSV) | [`output-formats.md`](output-formats.md) | available |
| Building from source (incl. FIPS, CGO) | [`building.md`](building.md) | available |
| Contributing | _`contributing.md`_ | *(planned)* |

## Diagrams

All diagrams live alongside this index, in SVG form:

| Diagram | File |
|---|---|
| Architecture overview | [`architecture.svg`](architecture.svg) |
| Authentication flow | [`auth-flow.svg`](auth-flow.svg) |
| Command tree | [`command-tree.svg`](command-tree.svg) |
| Security & compliance flow | [`security-compliance.svg`](security-compliance.svg) |

## Authoring conventions

- File names: kebab-case, `.md` extension.
- One topic per file. Don't bundle unrelated concerns.
- Reference SVG diagrams from the relevant topic page; don't duplicate them in `README.md`.
- Every new `/docs/<topic>.md` MUST be linked from this index.
- Do NOT add deep content to the repo-root `README.md` — it stays lean per OSS CLI conventions (gh, kubectl, terraform).
- The `agentic-workflow` extension enforces Gate C: it will prompt for confirmation before allowing creation of root-level `.md` files outside the standard whitelist (README, CONTRIBUTING, CODE_OF_CONDUCT, SECURITY, CHANGELOG, LICENSE, NOTICE), and before allowing SVG files to be created outside `/docs/`.
