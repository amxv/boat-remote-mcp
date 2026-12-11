# Contributing

Boat Remote MCP aims to keep the tool surface small, predictable and secure. Issues and pull requests are welcome for bugs, tests, documentation and narrowly scoped improvements. Discuss new capabilities before implementing them, especially operations that expand Boat permissions.

## Development

Use Go 1.26+ and run:

```bash
make fmt
make check
```

For documentation changes, use Bun and run `make docs-install`, `make docs-check` and `make docs-build` in that order.

Use mock Boat responses and test issuers; never invoke real stop/resume operations in tests. Use synthetic hostnames, machine IDs, names and credentials in examples. Token verification comes from the `github.com/amxv/keymaster/resource` module; update it with `go get github.com/amxv/keymaster@latest`.

Keep the API and documentation deployments separate. The docs project requires no credentials. Report security issues privately as described in [SECURITY.md](SECURITY.md).
