# output-render-layout（2 回目）

ソース：[internal/output/render/layout.go](../../../../../internal/output/render/layout.go)、[internal/output/render/pkgsite.go](../../../../../internal/output/render/pkgsite.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 7 ブロック

## ブロック 6：細かい矛盾

対象：`internal/output/render/pkgsite.go`

```text
In auto mode, a link is produced only when the module path is on a known public host and a version exists. The public host check is static and does not query the network or read GOPRIVATE. A mode of never suppresses the link, always forces the pkg.go.dev base, and any other value is used as the base URL of an internal pkgsite.
```

判定の理由：「auto、never、always 以外の値はすべて社内 pkgsite のベース URL になる」という主張は、Mode が空文字列の場合に成り立ちません。空の場合は auto と同じ扱いになり、ベース URL としては使われません。

```go
	case "", "auto":
		if !isPublicHost(modulePath) || version == "" {
			return ""
		}
```

## ブロック 1：正しい

対象：`internal/output/render/layout.go`

```text
This file defines the link and path helpers used by the rendered wiki pages. It computes the output paths for module and package pages and builds relative links between pages and to source files.
```

判定の理由：ModulePagePath と PackagePagePath が出力パスを計算し、linker がページ間とソースへの相対リンクを作るため、記述どおりです。

## ブロック 2：正しい

対象：`internal/output/render/layout.go`

```text
Package pages are placed under a pkg/ subdirectory of their module's page directory. The comment says this keeps a root package from colliding with the module's own page.
```

判定の理由：PackagePagePath は modules/<module>/pkg/<rel>/index.md を返し、コメントもルートのパッケージとモジュールのページの衝突を避けるためと述べています。

## ブロック 3：正しい

対象：`internal/output/render/layout.go`

```text
The linker holds the repository root, the output directory, and a language. Page links are computed relative to the page's directory, and source links point back to the repository root, with an optional line anchor. The linker also exposes Page, Source, and Lang so that it satisfies the designdoc.Links interface.
```

判定の理由：linker のフィールド、ページのディレクトリを基準にした相対リンク、repoRoot 配下のファイルへのリンクと任意の #L 行番号、designdoc.Links 用の公開メソッドは、いずれもコードとコメントに一致します。

## ブロック 4：正しい

対象：`internal/output/render/layout.go`

```text
Markdown helpers escape paths for URLs and build Markdown links and inline code spans. Square brackets in link text are escaped only when they are unbalanced, and code spans switch to a double-backtick delimiter when the text contains a backtick.
```

判定の理由：escapePath、mdLink、code の動作と一致します。角括弧は開きと閉じの数が異なるときだけエスケープされ、バッククォートを含む文字列は二重バッククォートで囲まれます。

## ブロック 5：正しい

対象：`internal/output/render/pkgsite.go`

```text
This file decides which pkg.go.dev link, if any, a package page should show. It also determines the module version that goes into that link, using the tags and commit information from version control.
```

判定の理由：pkgsiteURL がリンクの有無と URL を決め、moduleVersion が vcs.Info のタグとコミット情報からバージョンを決めるため、記述どおりです。

## ブロック 7：正しい

対象：`internal/output/render/pkgsite.go`

```text
The module version is the highest valid semantic-version tag that matches the module's subdirectory prefix and major version, with build-metadata tags skipped. If no such tag exists and pseudo-versions are enabled, a pseudo-version is built from the commit hash and commit time.
```

判定の理由：moduleVersion は接頭辞とメジャーバージョンが合う有効な semver タグの最大値を選び、ビルドメタデータ付きのタグを除外します。該当タグがなく pseudo が有効なら、コミットのハッシュと時刻から疑似バージョンを作ります。

