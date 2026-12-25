# generate-reference-release（1 回目）

ソース：[internal/generate/reference/release.go](../../../../../internal/generate/reference/release.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 2・確かめられない 0・全 6 ブロック

## ブロック 2：細かい矛盾

```text
Split is the result of the split decision. ByModule means the reference is divided per module. Undetermined means there are several modules but no tags, so the split could not be decided.
```

判定の理由：Undetermined を「モジュールが複数でタグが一つもない」場合に限っているが、コードはタグが存在しても、どのモジュールにも有効な semver のタグが対応しない場合に Undetermined を立てる。semver でないタグだけがあるような、少ない状況でのみ外れ、判定できなかったという意味は変わらない。

```go
	if len(found) == 0 {
		return Split{Undetermined: true}
	}
```

## ブロック 3：細かい矛盾

```text
DecideSplit derives the release unit from tags. If a previous split was recorded and there are multiple modules, it always splits. With one module, or when every tagged module's latest tag has the same version and commit, it stays unified. With no tags it stays unified and sets Undetermined.
```

判定の理由：「タグがなければ Undetermined を立てる」は、モジュールが一つ以下の場合には成り立たず、タグを調べる前に空の Split を返すため Undetermined は false のままである。外れるのはモジュールが一つでタグもない場合のフラグだけで、一つにまとめるという結果は正しい。

```go
	if len(mods) <= 1 {
		return Split{}
	}
```

## ブロック 1：正しい

```text
This file decides how the reference documentation is divided between Go modules. It also maps graph nodes to the module that owns them. These helpers let page generation group features by module when a repository ships several independently released modules.
```

判定の理由：DecideSplit が分け方を判定し、ModuleOf と moduleOfUnit がノードや機能をモジュールに対応付けており、記述と一致する。ページ生成側での利用も、パッケージの宣言一覧にある FeatureModules が Split を受け取ることと整合する。

## ブロック 4：正しい

```text
For each module, DecideSplit looks at tags that start with the module directory prefix. It keeps only valid semver versions with no further slash, and picks the highest. If any module's latest version or commit differs from the first, the result is a split by module.
```

判定の理由：ディレクトリの接頭辞での絞り込み、残りに「/」を含むものや無効な semver の除外、最大バージョンの選択、先頭との version と commit の比較は、いずれもコードのとおりである。

## ブロック 5：正しい

```text
ModuleOf returns the module path for a node. Declarations and packages take the module of their package. Other nodes use the module whose directory most deeply contains the source file, with the root module as the fallback.
```

判定の理由：宣言とパッケージはパッケージの Module を返し、それ以外はファイルをもっとも深く含むディレクトリのモジュールを選び、ルートモジュールは長さ 0 の候補として代替になるため、記述と一致する。

## ブロック 6：正しい

```text
moduleOfUnit picks the module that holds the most of a feature's members. Ties go to the module that comes first in path order.
```

判定の理由：メンバー数をモジュールごとに数え、パス順に並べたうえで、より多い場合にだけ置き換えるため、同数ならパス順で先のモジュールが選ばれる。

