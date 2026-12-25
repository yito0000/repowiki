# output-render-layout（1 回目）

ソース：[internal/output/render/layout.go](../../../../../internal/output/render/layout.go)、[internal/output/render/pkgsite.go](../../../../../internal/output/render/pkgsite.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

対象：`internal/output/render/layout.go`

```text
This file decides where generated pages are placed under the output directory and how pages link to each other and to source files. It also has small Markdown helpers for links and inline code.
```

判定の理由：出力先でのページのパス、ページ間とソースへの相対リンク、mdLink と code の補助関数がこのファイルにあり、記述と一致する。

## ブロック 2：正しい

対象：`internal/output/render/layout.go`

```text
ModulePagePath puts a module page at modules/<module>/index.md. PackagePagePath puts a package page under the module's pkg/ directory, so the root package does not collide with the module page.
```

判定の理由：ModulePagePath は modules/<module>/index.md を返し、PackagePagePath は pkg/ の下に置くため、ルートのパッケージもモジュールのページと衝突しない。

## ブロック 3：正しい

対象：`internal/output/render/layout.go`

```text
The linker type holds the absolute repository root, the absolute output directory and the language for fixed wording. Its page method builds a relative link between two output pages. Its source method builds a relative link from a page to a repository file and adds a #L line anchor when the line is positive. Both methods escape the path for use in a URL.
```

判定の理由：linker の 3 つのフィールド、page と source の相対リンク、line > 0 のときの #L の付加、escapePath によるエスケープはすべてコードどおり。

## ブロック 4：正しい

対象：`internal/output/render/layout.go`

```text
The exported Page, Source and Lang methods only forward to the internal ones. They exist so that linker satisfies the designdoc.Links interface.
```

判定の理由：Page と Source は内部のメソッドに、Lang は内部のフィールド lang に委ねるだけで、designdoc.Links を満たすためという目的もコメントに書かれている。

## ブロック 5：正しい

対象：`internal/output/render/layout.go`

```text
mdLink escapes square brackets in the link text only when they are unbalanced. The code helper wraps text in a code span and uses double backticks when the text itself contains a backtick.
```

判定の理由：mdLink は角括弧の開きと閉じの数が異なるときだけエスケープし、code はバッククォートを含む文字列を二重のバッククォートで囲む。

## ブロック 6：正しい

対象：`internal/output/render/pkgsite.go`

```text
This file decides whether a package page links to pkg.go.dev or to an in-house pkgsite, and which module version the link uses. When no link is made, the page lists the public API instead.
```

判定の理由：pkgsiteURL がリンクの有無、リンク先、バージョンを決める。リンクしない場合に公開 API の一覧を書くことも、関数のコメントで裏付けられる。

## ブロック 7：正しい

対象：`internal/output/render/pkgsite.go`

```text
PkgsiteOptions has a Mode of auto, always, never or an in-house pkgsite URL, where empty means auto. It also has a flag that allows pseudo-version links for commits without a tag. In auto mode a link is made only when the module is on a known public host and a version was found.
```

判定の理由：Mode の値と空を auto とみなす扱い、PseudoVersion の意味、auto で公開ホストかつバージョンがある場合だけリンクする条件は、いずれもコードと一致する。

## ブロック 8：正しい

対象：`internal/output/render/pkgsite.go`

```text
isPublicHost checks the module path against a fixed list of public hosts. It does not query the network or read GOPRIVATE.
```

判定の理由：isPublicHost は固定の publicHosts との前方一致などで判定するだけで、ネットワークにも GOPRIVATE にもアクセスしない。

## ブロック 9：正しい

対象：`internal/output/render/pkgsite.go`

```text
moduleVersion picks the highest valid semver tag on the analyzed commit that has no build metadata and matches the module's major version. A module in a subdirectory uses tags of the form <dir>/v1.2.3. If no tag matches and pseudo-versions are enabled, it builds a pseudo-version from the commit time and a revision truncated to 12 characters.
```

判定の理由：ビルドメタデータがなくメジャーバージョンに合う最大の semver タグを選び、サブディレクトリでは <dir>/ の接頭辞を使う。タグがなければコミット時刻と 12 文字に切り詰めたリビジョンで疑似バージョンを作る点もコードどおり。

