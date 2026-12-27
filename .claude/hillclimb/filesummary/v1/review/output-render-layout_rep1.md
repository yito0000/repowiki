# output-render-layout（2 回目）

ソース：[internal/output/render/layout.go](../../../../../internal/output/render/layout.go)、[internal/output/render/pkgsite.go](../../../../../internal/output/render/pkgsite.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 10 ブロック

## ブロック 1：正しい

対象：`internal/output/render/layout.go`

```text
This file defines where module and package pages are placed in the output and how pages link to each other and to source files. It also holds small helpers for writing Markdown links and code spans.
```

判定の理由：ModulePagePath、PackagePagePath、linker、mdLink、code の内容と一致する。

## ブロック 2：正しい

対象：`internal/output/render/layout.go`

```text
Package pages are placed under a `pkg/` directory inside the module's directory, so that the page of the root package does not collide with the module page.
```

判定の理由：PackagePagePath は modules/<module>/pkg/<rel>/index.md を返し、衝突回避の理由もコメントのとおりである。

## ブロック 3：正しい

対象：`internal/output/render/layout.go`

```text
`linker` builds escaped relative links. A page-to-page link is computed from the source page's directory. A source link resolves the repository-relative file against the repository root, relative to the page's location in the output directory, and adds a `#L` line anchor when the line is positive.
```

判定の理由：page と source の実装どおりで、相対パスの基準、エスケープ、line > 0 のときの #L の付与がすべて一致する。

## ブロック 4：正しい

対象：`internal/output/render/layout.go`

```text
The exported methods `Page`, `Source` and `Lang` are the public entry points that let `linker` satisfy `designdoc.Links`. `linker` also carries the language used for fixed wording.
```

判定の理由：Page、Source、Lang が designdoc.Links を満たすための公開の入り口であることと、lang が固定の文言の言語であることは、コードとコメントから確認できる。

## ブロック 5：正しい

対象：`internal/output/render/layout.go`

```text
`mdLink` escapes square brackets in the link text only when their counts are unbalanced, because an escape inside a code span would show up literally. `code` switches to double-backtick delimiters when the string itself contains a backtick.
```

判定の理由：mdLink は角括弧の数が一致しないときだけエスケープし、code はバッククォートを含む文字列を二重のバッククォートで囲む。

## ブロック 6：正しい

対象：`internal/output/render/pkgsite.go`

```text
This file decides whether a package page links to pkg.go.dev or to an in-house pkgsite, and builds that URL. When no link is produced, the page lists the public API instead.
```

判定の理由：pkgsiteURL は pkg.go.dev または社内の pkgsite の URL を作り、リンクしない場合は公開 API の一覧を書くとコメントにある。

## ブロック 7：正しい

対象：`internal/output/render/pkgsite.go`

```text
`PkgsiteOptions.Mode` selects the behavior. `never` produces no link. `auto` (also the empty value) links only when the module is on a public host and a version is known. `always` links to pkg.go.dev, and any other value is used as the base URL of a pkgsite. The version is appended with `@` when present.
```

判定の理由：pkgsiteURL の switch の各分岐と、version が空でないときに @ を付けて追加する処理に一致する。

## ブロック 8：正しい

対象：`internal/output/render/pkgsite.go`

```text
Public hosts are judged statically from a fixed prefix list, without querying the network or reading GOPRIVATE.
```

判定の理由：isPublicHost は固定の publicHosts との前方一致で静的に判定し、ネットワークも GOPRIVATE も使わない。

## ブロック 9：正しい

対象：`internal/output/render/pkgsite.go`

```text
`moduleVersion` picks the highest valid semantic version among the tags on the analyzed commit that matches the module's major version path. It skips versions with build metadata, and for a module in a subdirectory it considers only tags prefixed with that directory.
```

判定の理由：接頭辞の除去、semver の妥当性、ビルドメタデータの除外、CheckPathMajor による確認、最大のバージョンの選択がコードと一致する。

## ブロック 10：正しい

対象：`internal/output/render/pkgsite.go`

```text
If no tag matches, `moduleVersion` returns a pseudo-version built from the commit time and the first 12 characters of the commit hash, provided the pseudo-version option is enabled and the commit is known. Otherwise it returns an empty string.
```

判定の理由：一致するタグがなく、pseudo が有効で Commit が空でなければ、CommitTime とコミットの先頭 12 文字から疑似バージョンを返し、それ以外は空文字列を返す。

