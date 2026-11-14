# Contributing

Thanks for helping improve `ds`.

## Development

Do feature work on a branch and open a pull request; keep `main` clean.

```sh
make check
```

`make check` runs gofmt, `go vet`, golangci-lint, and `go test -race` with a
coverage summary. Tool versions are pinned in [mise.toml](mise.toml); run
`mise install` once to get them. `make bench` runs every benchmark.

## Expectations

- Standard library only; do not add third-party dependencies.
- Keep a doc comment on every exported symbol, with the time complexity of each
  operation.
- Each package keeps its `doc.go`, `README.md`, `example_test.go`,
  `fuzz_test.go`, and `benchmark_test.go` current with new behavior.
- New code is covered by tests.
- `make check` passes before you open the pull request.
