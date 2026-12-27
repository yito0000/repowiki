# output-render-layout（1 回目）

ソース：[internal/output/render/layout.go](../../../../../internal/output/render/layout.go)、[internal/output/render/pkgsite.go](../../../../../internal/output/render/pkgsite.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 11 ブロック

## ブロック 1：正しい

対象：`internal/output/render/layout.go`

```text
This file defines where module and package pages live in the output directory and how pages link to each other and to source files. It also has small helpers for writing Markdown links and code spans.
```

判定の理由：ModulePagePath、PackagePagePath、linker、mdLink、code の内容と一致する。

## ブロック 2：正しい

対象：`internal/output/render/layout.go`

```text
The product overview page is placed directly under the output directory as `index.md`. A module page is at `modules/<module path>/index.md`.
```

判定の理由：IndexPagePath は "index.md" で、ModulePagePath は modules/<module path>/index.md を返す。

## ブロック 3：正しい

対象：`internal/output/render/layout.go`

```text
Package pages are placed under `pkg/` inside the module's directory, so that the page of the root package does not collide with the module page.
```

判定の理由：PackagePagePath は modules/<module path>/pkg/ の下にパスを作り、衝突を避ける理由もコメントのとおりである。

## ブロック 4：正しい

対象：`internal/output/render/layout.go`

```text
The `linker` type holds the absolute repository root, the absolute output directory and the language of fixed wording. It builds escaped relative links between pages, and its exported `Page`, `Source` and `Lang` methods exist to satisfy `designdoc.Links`.
```

判定の理由：linker の3つのフィールド、escapePath による相対リンクの生成、designdoc.Links を満たすための公開メソッドという説明は、いずれもコードとコメントに一致する。

## ブロック 5：正しい

対象：`internal/output/render/layout.go`

```text
A source link is relative from the page's directory to the file in the repository, with a `#L` line anchor when the line is greater than zero. If no relative path can be computed, the joined target path is used instead.
```

判定の理由：source はページのディレクトリからの相対パスを作り、line > 0 のとき #L を付け、filepath.Rel が失敗すると結合済みの target を使う。

## ブロック 6：正しい

対象：`internal/output/render/layout.go`

```text
`mdLink` escapes square brackets in the link text only when they are unbalanced, because inside a code span an escape would show up literally. `code` switches to double backticks when the string itself contains a backtick.
```

判定の理由：mdLink は角括弧の開きと閉じの数が異なるときだけエスケープし、code は文字列にバッククォートを含むとき二重のバッククォートを使う。

## ブロック 7：正しい

対象：`internal/output/render/pkgsite.go`

```text
This file decides whether a package page links to pkg.go.dev or an internal pkgsite, and builds that URL, including the module version derived from the analyzed commit.
```

判定の理由：pkgsiteURL と moduleVersion が、リンクの可否の判定、URL の組み立て、コミットからのバージョンの決定を行っている。

## ブロック 8：正しい

対象：`internal/output/render/pkgsite.go`

```text
`PkgsiteOptions.Mode` is `auto`, `always`, `never` or the URL of an internal pkgsite, and an empty value means `auto`. `PseudoVersion` enables links with a pseudo-version for untagged commits.
```

判定の理由：PkgsiteOptions のフィールドの説明と、pkgsiteURL の switch で空文字列を auto と同じに扱う処理に一致する。

## ブロック 9：正しい

対象：`internal/output/render/pkgsite.go`

```text
Public hosts are judged statically from a fixed list of module path prefixes, without querying the network or reading GOPRIVATE.
```

判定の理由：isPublicHost は固定の publicHosts との前方一致だけで判定し、ネットワークも GOPRIVATE も参照しない。

## ブロック 10：正しい

対象：`internal/output/render/pkgsite.go`

```text
`moduleVersion` picks the highest valid tag on the commit that has no build metadata and matches the module's major version; a module in a subdirectory uses tags of the form `<dir>/v1.2.3`. With no such tag, it returns a pseudo-version only if that option is enabled and the commit is known, and otherwise an empty string.
```

判定の理由：moduleVersion はビルドメタデータがなくメジャーバージョンが合う有効なタグのうち最大のものを選ぶ。なければ、pseudo が有効でコミットがある場合だけ疑似バージョンを返し、それ以外は空文字列を返す。

## ブロック 11：正しい

対象：`internal/output/render/pkgsite.go`

```text
`pkgsiteURL` returns an empty string in `never` mode, or in `auto` mode when the host is not public or there is no version; the page then lists the public API instead. `always` uses pkg.go.dev, any other mode value is used as the base URL, and `@version` is appended only when a version exists.
```

判定の理由：pkgsiteURL の switch の各分岐と、version が空でないときだけ @version を付ける処理に一致する。公開 API の一覧を書くことも関数のコメントにある。

