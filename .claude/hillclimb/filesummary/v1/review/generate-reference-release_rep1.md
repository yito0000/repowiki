# generate-reference-release（2 回目）

ソース：[internal/generate/reference/release.go](../../../../../internal/generate/reference/release.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 7 ブロック

## ブロック 2：細かい矛盾

```text
Split is the result of the decision. ByModule means the reference is divided by module. Undetermined means there are multiple modules but no tags, so the way to divide could not be determined.
```

判定の理由：Undetermined を「タグがない」場合に限る点が不正確。複数モジュールでタグが存在しても、どのモジュールにも対応する有効な semver タグがない場合(例: 独自形式のタグだけの場合)には Undetermined が立つ。判定できなかったという意味自体は正しい。

```go
	if len(found) == 0 {
		return Split{Undetermined: true}
	}
```

## ブロック 1：正しい

```text
This file decides whether the reference documentation is split per module. It also determines which module a graph node, or a feature made of several members, belongs to.
```

判定の理由：DecideSplit が分割の判定を、ModuleOf と moduleOfUnit がノードと機能の属するモジュールの決定を行っており、記述どおり。

## ブロック 3：正しい

```text
DecideSplit judges the release unit from tags. The recorded argument notes that a previous run split the reference; when it is true, the reference is split regardless of the tag conditions. A repository with one module, or whose tagged modules all have their latest tag at the same version on the same commit, is not split.
```

判定の理由：recorded が真で複数モジュールならタグを見る前に ByModule を返し、モジュールが一つの場合や最新タグのバージョンとコミットがすべて一致する場合は分割しないため、記述どおり。

## ブロック 4：正しい

```text
In the code, recorded only takes effect when there is more than one module. A module's tags are those prefixed with its directory (no prefix for the root), and only valid semantic versions with no further slash are compared to find the latest one.
```

判定の理由：recorded は len(mods) > 1 のときだけ効き、ディレクトリの接頭辞、残りのスラッシュの除外、semver の検証と比較もコードと一致する。

## ブロック 5：正しい

```text
Undetermined is set both when there are no tags at all and when no module has a matching version tag. Modules without a matching tag are left out of the comparison.
```

判定の理由：タグが0件のときと found が空のときの両方で Undetermined を返し、該当タグのないモジュールは found に加えられず比較から外れる。

## ブロック 6：正しい

```text
ModuleOf returns the path of the module a node belongs to. Declarations and packages use the module of their package. Other nodes are assigned to the module whose directory most deeply contains their source location.
```

判定の理由：宣言は属するパッケージの Module、パッケージは自身の Module を返し、それ以外は Location.File を含む最長のディレクトリのモジュールを選ぶため、記述どおり。

## ブロック 7：正しい

```text
moduleOfUnit returns the module that the largest number of a feature's members belong to. Ties go to the module that comes first in path order.
```

判定の理由：モジュールごとに members を数え、パス順に並べたうえで厳密に多い場合だけ更新するため、最多のモジュールが選ばれ、同数ならパス順で先のものになる。

