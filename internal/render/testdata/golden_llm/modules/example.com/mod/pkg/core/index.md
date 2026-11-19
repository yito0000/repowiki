# example.com/mod/core

モジュール [example.com/mod](../../index.md)、ディレクトリ [core](../../../../../../core)

Package core does the work.

## 概要

core does the work.  - with a list 根拠：[`Kind`](../../../../../../core/core.go#L13)

- Documented. 出典：[`example.com/mod/core`](../../../../../../core)

## 使い方

Callers use `Runner.Run`. 根拠：[`Runner.Run`](../../../../../../core/core.go#L19)

## ファイルの解説

### core.go

#### 概要

core.go defines Kind. 根拠：[`Kind`](../../../../../../core/core.go#L13)、[`core.go`](../../../../../../core/core.go#L1)

### native.go

解説は [native.go のページ](native.go.md) にある。

### 欠けた要約

- [win.go](../../../../../../core/win.go) の要約は、LLM の呼び出しが失敗したため欠けている。

## 公開 API

| 宣言 | 種類 | 概要 |
| --- | --- | --- |
| [`type Kind int`](../../../../../../core/core.go#L13) | 型 | Kind is a kind. |
| [`func (i Kind) String() string`](../../../../../../core/kind_string.go#L5) | メソッド |  |
| [`type Runner struct`](../../../../../../core/core.go#L16) | 型 | Runner runs. |
| [`func (r *Runner) Run() string`](../../../../../../core/core.go#L19) | メソッド | Run runs the runner. |

## 依存先のパッケージ

| パッケージ | 種別 |
| --- | --- |
| [example.com/mod/tools](../../tools/pkg/index.md) | リポジトリ内 |
| `fmt` | 標準ライブラリ |

## テスト設計

テスト関数は Test 2。

| テスト関数 | 種類 | 呼ぶ本体の関数 | ケース | 並列 | testdata |
| --- | --- | --- | --- | --- | --- |
| [`TestRun`](../../../../../../core/core_test.go#L5) | Test | [`Runner.Run`](../../../../../../core/core.go#L19) |  |  |  |
| [`TestExt`](../../../../../../core/core_ext_test.go#L9) | Test | [`Runner.Run`](../../../../../../core/core.go#L19) |  |  |  |

## ファイル

| ファイル | 行数 | 宣言 | 備考 |
| --- | --- | --- | --- |
| [core.go](../../../../../../core/core.go#L1) | 21 | 4 |  |
| [core_ext_test.go](../../../../../../core/core_ext_test.go#L1) | 9 | 1 | テスト |
| [core_test.go](../../../../../../core/core_test.go#L1) | 5 | 1 | テスト |
| [kind_string.go](../../../../../../core/kind_string.go#L1) | 5 | 1 | 生成コード |

## 生成コード

| ファイル | ツール | 生成の入力 | 再生成 |
| --- | --- | --- | --- |
| [kind_string.go](../../../../../../core/kind_string.go#L1) | `stringer` |  | [`//go:generate stringer -type=Kind`](../../../../../../core/core.go#L10) |

## このビルド構成（linux/amd64）で除外されたファイル

- [native.go](../../../../../../core/native.go)：cgo

- [win.go](../../../../../../core/win.go)：ビルド制約（`//go:build windows`）
