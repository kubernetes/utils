This package is forked from https://github.com/davecgh/go-spew at v1.1.1. It
is a copy of the `spew/` directory.

`k8s.io/utils/dump` and `k8s.io/utils/diff` use it. Kubernetes hashes what
this code prints. Do not change the output.

Only the subset that `dump` and `diff` call is included: `ConfigState.Sprintf`,
`ConfigState.Sdump` and the code that these two methods use. The code that
formats values is unchanged from upstream. Each difference from upstream is a
deletion.

## What is removed

- The tests and `testdata/`.
- `doc.go`: the package documentation.
- `config.go`: the exported `ConfigState` methods other than `Sprintf` and
  `Sdump`, and `NewDefaultConfig`.
- `spew.go`: the exported functions other than `Sprintf`. The map key sorter
  in `common.go` calls `Sprintf`.
- `dump.go`: the package-level `Fdump`, `Sdump` and `Dump`.
- `bypasssafe.go`: the variant that does not use the `unsafe` package.
- `bypass.go`: the build constraint.

`common.go` and `format.go` are identical to upstream.

## Build tags

Upstream compiles `bypasssafe.go` in place of `bypass.go` when the build has
one of the tags `safe`, `disableunsafe`, `appengine` or `js`. This copy has no
build constraints. Those tags have no effect. Each build uses the `unsafe`
package to read unexported fields and to call methods on values that are not
addressable.

A program that imports `dump` or `diff` and builds with one of those tags gets
this behavior:

- The output is the output of the default upstream build. With the tags,
  upstream sorts some map keys in a different order. `TestForHash` in
  `dump/dump_test.go` has cases for such keys.
- `bypass.go` panics at init if it does not know the layout of
  `reflect.Value`. There is no fallback that uses only reflection.

Each `GOOS=js` build sets the tag `js`. With the Go toolchain, the `dump` and
`diff` tests pass on `GOOS=js GOARCH=wasm` (Go 1.27).
