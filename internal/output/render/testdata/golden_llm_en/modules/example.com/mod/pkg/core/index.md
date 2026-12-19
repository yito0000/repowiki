# example.com/mod/core

Module [example.com/mod](../../index.md), directory [core](../../../../../../core)

Package core does the work.

## Overview

core does the work.  - with a list Evidence: [`Kind`](../../../../../../core/core.go#L13)

- Documented. Documented in: [`example.com/mod/core`](../../../../../../core)

## Usage

Callers use `Runner.Run`. Evidence: [`Runner.Run`](../../../../../../core/core.go#L19)

## File descriptions

### core.go

#### Overview

core.go defines Kind. Evidence: [`Kind`](../../../../../../core/core.go#L13), [`core.go`](../../../../../../core/core.go#L1)

### native.go

See [the page for native.go](native.go.md) for the description.

### Missing summaries

- [win.go](../../../../../../core/win.go) has no summary because the LLM call failed.

## Public API

| Declaration | Kind | Overview |
| --- | --- | --- |
| [`type Kind int`](../../../../../../core/core.go#L13) | Type | Kind is a kind. |
| [`func (i Kind) String() string`](../../../../../../core/kind_string.go#L5) | Method |  |
| [`type Runner struct`](../../../../../../core/core.go#L16) | Type | Runner runs. |
| [`func (r *Runner) Run() string`](../../../../../../core/core.go#L19) | Method | Run runs the runner. |

## Imported packages

| Package | Origin |
| --- | --- |
| [example.com/mod/tools](../../tools/pkg/index.md) | This repository |
| `fmt` | Standard library |

## Test design

Test functions: Test 2.

| Test function | Kind | Functions under test | Cases | Parallel | testdata |
| --- | --- | --- | --- | --- | --- |
| [`TestRun`](../../../../../../core/core_test.go#L5) | Test | [`Runner.Run`](../../../../../../core/core.go#L19) |  |  |  |
| [`TestExt`](../../../../../../core/core_ext_test.go#L9) | Test | [`Runner.Run`](../../../../../../core/core.go#L19) |  |  |  |

## Files

| File | Lines | Declarations | Remarks |
| --- | --- | --- | --- |
| [core.go](../../../../../../core/core.go#L1) | 21 | 4 |  |
| [core_ext_test.go](../../../../../../core/core_ext_test.go#L1) | 9 | 1 | Test |
| [core_test.go](../../../../../../core/core_test.go#L1) | 5 | 1 | Test |
| [kind_string.go](../../../../../../core/kind_string.go#L1) | 5 | 1 | Generated code |

## Generated code

| File | Tool | Generated from | Regenerate with |
| --- | --- | --- | --- |
| [kind_string.go](../../../../../../core/kind_string.go#L1) | `stringer` |  | [`//go:generate stringer -type=Kind`](../../../../../../core/core.go#L10) |

## Files excluded from this build configuration (linux/amd64)

- [native.go](../../../../../../core/native.go): cgo

- [win.go](../../../../../../core/win.go): build constraint (`//go:build windows`)
