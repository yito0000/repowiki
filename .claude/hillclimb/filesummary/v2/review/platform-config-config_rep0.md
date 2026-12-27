# platform-config-config（1 回目）

ソース：[internal/platform/config/config.go](../../../../../internal/platform/config/config.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 1・細かい矛盾 1・確かめられない 0・全 7 ブロック

## ブロック 5：重い矛盾

```text
The Validate functions check GOOS, GOARCH, pkgsite, call graph, concurrency, and usage limit values against fixed lists or numeric ranges. Load calls them for the matching keys, so the same rules apply to the file and any other caller.
```

判定の理由：すべての値を固定の一覧か数値の範囲と照合するという主張が誤り。pkgsite に http(s) の URL を指定した場合、ValidatePkgsite は一覧にない値でも url.Parse でスキームとホストを確かめて受け入れる。

```go
	if u, err := url.Parse(v); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		return nil
	}
```

## ブロック 7：細かい矛盾

```text
WriteInitial creates a .repowiki/config.yaml containing only an explicit English language line when no config exists yet. It returns true only when it wrote the file, and it propagates errors other than a missing file. The starter text is in English because the language it sets is en.
```

判定の理由：書き出したときだけ true を返すという主張が誤り。workspace.Write が失敗した場合も、戻り値は true とエラーの組になる。ただし書き込みの失敗時に限られ、エラーも同時に返る。

```go
	return true, workspace.Write(repoRoot, workspace.Config, []byte(initialConfig))
```

## ブロック 1：正しい

```text
This file defines the Config struct that holds the settings read from .repowiki/config.yaml in the analyzed repository, together with the Load function that parses that file and the WriteInitial function that creates a starter config file.
```

判定の理由：Config 構造体、設定ファイルを解析する Load、初期ファイルを書き出す WriteInitial は、いずれもこのファイルに定義されている。

## ブロック 2：正しい

```text
The package doc states that only this file and command-line flags decide settings that can change the output, so the environment variables of the person running the tool do not affect the output.
```

判定の理由：パッケージコメントに、出力を変えうる設定はこのファイルとコマンドラインの指定だけから決め、環境変数からは決めないと書かれている。コードにも環境変数の参照はない。

## ブロック 3：正しい

```text
Load reads the config file and returns an empty Config when the file is missing. It decodes the YAML as a node tree, rejects a non-mapping top level, and switches on each known key to validate and store its value. Unknown keys and ignored keys produce warning strings rather than errors, while invalid known values return an error that names the key.
```

判定の理由：Load はファイルがなければ空の Config を返し、yaml.Node で解析してマッピング以外の最上位を拒否する。未知の項目と無視する項目は警告になり、不正な値はキー名を含むエラーになる。

## ブロック 4：正しい

```text
Defaults are applied separately by Config.WithDefaults, which fills empty language, model, page-threshold, diagram-node, and sequence-depth fields with constants such as English, the Sonnet summary model, and the Opus page model. Fields like concurrency, usage limit, and call graph are left at zero so that command-line defaults can apply.
```

判定の理由：WithDefaults は言語、モデル、ページの閾値、図のノード数、シーケンスの深さだけを既定値で埋める。Concurrency、UsageLimit、CallGraph は埋めず、コメントでも空ならコマンドラインの既定値を使うとされている。

## ブロック 6：正しい

```text
The allow_credits key is intentionally not read from the file. Load emits a warning telling the user to pass --allow-credits on the generate command, because the choice to use paid usage belongs to the person running the tool rather than the person who wrote the config.
```

判定の理由：allow_credits の値は Config に格納されず、generate の実行時に --allow-credits を渡すよう促す警告が出る。理由もコード中のコメントと一致する。

