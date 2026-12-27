# output-render-layout（1 回目）

ソース：[internal/output/render/layout.go](../../../../../internal/output/render/layout.go)、[internal/output/render/pkgsite.go](../../../../../internal/output/render/pkgsite.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

対象：`internal/output/render/layout.go`

```text
This file builds the relative paths and Markdown link helpers that the rendered wiki uses to connect module, package, and source pages.
```

判定の理由：ModulePagePath、PackagePagePath、linker、mdLink の内容と一致する。

## ブロック 2：正しい

対象：`internal/output/render/layout.go`

```text
Package pages are placed under a pkg/ subdirectory of the module page path, so a root package does not collide with the module's own page.
```

判定の理由：PackagePagePath は modules/<module>/pkg/<rel>/index.md を返し、ルートのパッケージもモジュールの index.md と衝突しない。

## ブロック 3：正しい

対象：`internal/output/render/layout.go`

```text
The linker type holds the repository root, the output directory, and the language. Its exported Page, Source, and Lang methods exist so it satisfies the link interface used by the design documentation.
```

判定の理由：linker は repoRoot、outDir、lang を持ち、公開メソッドは designdoc.Links を満たすためのものとコメントにあり、コードとも矛盾しない。

## ブロック 4：正しい

対象：`internal/output/render/layout.go`

```text
The helper mdLink escapes square brackets in link text only when they are unbalanced, and code wraps text in backticks, using double backticks when the text itself contains a backtick.
```

判定の理由：mdLink は角括弧の開きと閉じの数が異なるときだけエスケープし、code はバッククォートを含む文字列を二重のバッククォートで囲む。

## ブロック 5：正しい

対象：`internal/output/render/pkgsite.go`

```text
This file decides whether a package's API reference links to pkg.go.dev, and which version it shows. When no link is made, the package page lists the public API itself.
```

判定の理由：pkgsiteURL がリンクの有無とバージョンを決め、空文字列の場合はページに公開 API の一覧を書くとコメントにある。

## ブロック 6：正しい

対象：`internal/output/render/pkgsite.go`

```text
The options Mode accepts auto, always, never, or a custom pkgsite base URL, with an empty value treated as auto. PseudoVersion allows links with pseudo-versions for untagged commits.
```

判定の理由：PkgsiteOptions の定義と pkgsiteURL の switch の処理に一致する。

## ブロック 7：正しい

対象：`internal/output/render/pkgsite.go`

```text
The public-host check is static: it matches the module path against a fixed list of well-known hosts by prefix, without network access and without reading GOPRIVATE.
```

判定の理由：isPublicHost は固定の publicHosts と前方一致で比べるだけで、ネットワークも GOPRIVATE も使わない。

## ブロック 8：正しい

対象：`internal/output/render/pkgsite.go`

```text
The module version is the highest valid semantic version tag that matches the module's subdirectory prefix and major version path, ignoring tags with build metadata. If no tag matches and pseudo-versions are enabled with a known commit, a pseudo-version is generated instead.
```

判定の理由：moduleVersion は接頭辞、semver の妥当性、ビルドメタデータ、メジャーバージョンでタグを絞って最大のものを選び、なければ条件付きで疑似バージョンを返す。

## ブロック 9：正しい

対象：`internal/output/render/pkgsite.go`

```text
The final URL depends on the mode: never yields no link, auto requires a public host and a known version, always links regardless, and any other value is used as the base URL. The version is appended after an @ sign when present.
```

判定の理由：pkgsiteURL の switch の各分岐と、version が空でないときに @ を付けて連結する処理に一致する。

