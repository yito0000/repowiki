# output-render-layout（2 回目）

ソース：[internal/output/render/layout.go](../../../../../internal/output/render/layout.go)、[internal/output/render/pkgsite.go](../../../../../internal/output/render/pkgsite.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

対象：`internal/output/render/layout.go`

```text
This file decides where generated pages live under the output directory and how pages link to each other and to source files. It also has small Markdown helpers for links and code spans.
```

判定の理由：ModulePagePath などの出力パス、linker によるページ間とソースへのリンク、mdLink と code の補助関数があり、記述どおりです。

## ブロック 2：正しい

対象：`internal/output/render/layout.go`

```text
Module pages go to modules/<module>/index.md. Package pages go under a pkg/ subdirectory of the module, so the root package does not collide with the module page.
```

判定の理由：ModulePagePath は modules/<module>/index.md を返し、PackagePagePath は pkg の下に置きます。衝突を避けるという理由もコメントとコードに一致します。

## ブロック 3：正しい

対象：`internal/output/render/layout.go`

```text
The linker holds absolute repo and output roots and the language for fixed text. It builds relative links from one page to another page, or to a source file with an optional line anchor. Paths are URL-escaped.
```

判定の理由：linker は絶対パスの repoRoot と outDir、および lang を持ちます。page と source は相対リンクを作って escapePath を通し、行番号が 0 より大きいときだけ #L を付けます。

## ブロック 4：正しい

対象：`internal/output/render/layout.go`

```text
The exported methods Page, Source and Lang wrap the private ones so the linker satisfies the designdoc.Links interface.
```

判定の理由：Page と Source は非公開の page と source を呼び、Lang は非公開の lang フィールドを返します。designdoc.Links を満たすためという目的もコメントにあります。

## ブロック 5：正しい

対象：`internal/output/render/layout.go`

```text
mdLink escapes square brackets in link text only when they are unbalanced. code wraps text in a code span and uses double backticks when the text contains a backtick.
```

判定の理由：mdLink は [ と ] の個数が異なるときだけエスケープし、code はバッククォートを含む文字列を二重のバッククォートで囲みます。

## ブロック 6：正しい

対象：`internal/output/render/pkgsite.go`

```text
This file decides whether a package page links to pkg.go.dev or to an internal pkgsite, and what version the link carries. If it returns no link, the page lists the public API instead.
```

判定の理由：pkgsiteURL は pkg.go.dev か社内の pkgsite の URL をバージョン付きで返します。空文字列の場合に公開 API の一覧を書くことはコメントに明記されています。

## ブロック 7：正しい

対象：`internal/output/render/pkgsite.go`

```text
The mode is auto, always, never, or a custom pkgsite base URL, and an empty value means auto. In auto mode a link is made only for a known public host and only when a version is known.
```

判定の理由：Mode の値と、空を auto とみなす点は switch 文に一致します。auto では公開ホストでないか version が空なら空文字列を返します。

## ブロック 8：正しい

対象：`internal/output/render/pkgsite.go`

```text
Public hosts are checked against a fixed static list. The check does not query the network or read GOPRIVATE.
```

判定の理由：isPublicHost は固定の publicHosts との前方一致だけで判定し、ネットワークへの問い合わせも GOPRIVATE の参照もしません。

## ブロック 9：正しい

対象：`internal/output/render/pkgsite.go`

```text
The module version is the highest valid semver tag on the analyzed commit. Submodules use tags prefixed with their directory, and tags must match the module's major version. With no tag and pseudo-versions enabled, a pseudo-version is built from the commit time and a 12-character revision.
```

判定の理由：moduleVersion はディレクトリの接頭辞とメジャーバージョンが合う有効な semver タグの最大のものを選びます。該当するタグがなく pseudo が有効なら、CommitTime と 12 文字に切ったリビジョンから疑似バージョンを作ります。

