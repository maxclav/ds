# Benchmarks

Benchmarks live in each package's `benchmark_test.go`. This package has no shared
benchmark helpers yet.

Run all benchmarks from the repository root:

```sh
go test -run '^$' -bench . -benchmem ./...
```

Replace `./...` with a package path, such as `./stack`, to focus on one package.
`-benchmem` includes memory use and allocation counts.
