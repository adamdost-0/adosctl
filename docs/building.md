# Building from Source

`adosctl` is pure Go and builds without CGO for most targets.

## Standard build

```bash
# Default build (pure Go, no CGO)
make build

# Cross-platform builds (Linux, macOS, Windows)
make build-all
```

## Windows with SSPI

SSPI support (Windows SSO, zero-prompt auth) requires CGO and the Windows SDK.

```bash
make build-windows-sspi
```

## FIPS 140-2/3 compliant build

For DoD-regulated environments requiring FIPS-validated cryptography:

```bash
make build-fips
```

This invokes a Go toolchain configured to use a FIPS-validated crypto backend. The resulting binary advertises FIPS mode at startup.

## Verifying the build

```bash
./adosctl --version
```

The version string is injected via `ldflags` at build time and includes commit SHA, build date, and FIPS mode (if applicable).

## See Also

- [architecture.md](architecture.md) — package layout and layering
