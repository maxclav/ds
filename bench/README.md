# Benchmarks

Benchmarks live in each package's `benchmark_test.go`. This package has no shared
benchmark helpers yet.

Run all benchmarks from the repository root:

```sh
go test -run '^$' -bench . -benchmem ./...
```

Replace `./...` with a package path, such as `./stack`, to focus on one package.
`-benchmem` includes memory use and allocation counts.

## Compared with the standard library

`maps`, `set`, `heap`, `queue`, `stack` and `linkedlist` also have
`BenchmarkVsStdlib...` benchmarks that run the same workload on a `ds` type
(sub-benchmark `impl=ds`) and on its standard-library equivalent (`impl=stdlib`,
or a named alternative such as `impl=bools`). Run them several times and let
[benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) put the
implementations side by side:

```sh
go test -run '^$' -bench VsStdlib -benchmem -count 6 ./... > vs.txt
go run golang.org/x/perf/cmd/benchstat@latest -col /impl vs.txt
```

Each package README summarizes its results under "Compared with the standard
library".
