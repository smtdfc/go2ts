# go2ts

`go2ts` is a Go CLI tool that converts Go source code into equivalent TypeScript declarations using the standard library's parser, type checker, and AST. No regex-based parsing.

## Features

- Structs with JSON/YAML/custom tags, embedded structs (flatten, extends, or intersection), nested anonymous structs
- Generics with constraint interfaces
- Union types from type-constraint interfaces (`~int | ~float64`)
- Enum-like const groups with `iota` and three output styles
- Package-level vars (opt-in)
- Cross-package references with import type in split mode
- `go2ts.yaml` config file, flag overrides, and watch mode
- Clear diagnostics (`file:line:col`) instead of panics

## Install

```sh
go install github.com/smtdfc/go2ts/cmd/go2ts
```

## Usage

```sh
go2ts ./...                     # print to stdout
go2ts --out=types.ts ./...      # single file
go2ts --split --out=dist ./...  # one file per package + index.ts
```

### Flags

| Flag                   | Default    | Description                                     |
| ---------------------- | ---------- | ----------------------------------------------- |
| `--out`                | stdout     | Output file, or directory with `--split`        |
| `--split`              | false      | Emit one `.ts` file per package plus `index.ts` |
| `--exclude`            |            | Repeatable glob pattern to skip files           |
| `--include-unexported` | false      | Include unexported declarations                 |
| `--include-vars`       | false      | Emit package-level vars                         |
| `--date-as`            | `string`   | `string` or `Date` for `time.Time`              |
| `--int64-as`           | `number`   | `number`, `string`, or `bigint` for 64-bit ints |
| `--any-as`             | `unknown`  | `unknown` or `any` for `interface{}`            |
| `--optional-style`     | `question` | `question`, `undefined`, or `null`              |
| `--export`             | `true`     | Emit `export` keywords                          |
| `--readonly`           | false      | Mark all fields readonly                        |
| `--watch`              | false      | Regenerate on file changes                      |
| `--tag`                | `json`     | Struct tag to use for names                     |
| `--enum-style`         | `union`    | `union`, `enum`, or `const-object`              |
| `--order`              | `source`   | `source` or `alphabetical`                      |
| `--embed-style`        | `flatten`  | `flatten`, `extends`, or `intersection`         |
| `--field-case`         | `original` | `original`, `lower`, `camel`, `pascal`, `snake` |
| `--method-only`        | `skip`     | `skip` or `unknown` for method-only interfaces  |
| `--config`             |            | Explicit path to `go2ts.yaml`                   |

Config file precedence: flag > config > default.

### Config file

`go2ts.yaml` in the working directory (or `--config`):

```yaml
dateAs: Date
int64As: bigint
optionalStyle: undefined
readonly: true
typeMappings:
  time.Time: Date
  example.com/myapp.ID: "string | number"
```

### Directives

```go
//go2ts:ignore
type Hidden struct{}

//go2ts:name Renamed
type Original struct{}

//go2ts:type Record<string, number>
type Override struct{}

//go2ts:enum=enum
type Color string
const ( Red Color = "red" )
```

## Architecture

- `cmd/go2ts` – CLI entry point
- `internal/cli` – flag parsing, config precedence, watch loop
- `internal/config` – `go2ts.yaml` schema, stdlib-only YAML subset parser
- `internal/loader` – `go list` + source type checker
- `internal/model` – language-agnostic IR
- `internal/mapper` – Go AST/`go/types` → IR
- `internal/emitter/ts` – IR → TypeScript
- `pkg/go2ts` – public library API
- `internal/diag` – `file:line:col` diagnostics

## Tests

```sh
make test         # go test ./...
make race         # go test -race ./...
make cover        # coverage report
make goldens      # regenerate golden files
```

Golden files live in `testdata/<feature>/output.ts.golden`. Run `make goldens` to regenerate after output changes.

TypeScript validity of all goldens is checked in CI via `scripts/check-typescript.sh`.
