# generate-reference-release（2 回目）

ソース：[internal/generate/reference/release.go](../../../../../internal/generate/reference/release.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 1・確かめられない 0・全 6 ブロック

## ブロック 2：細かい矛盾

```text
Split is the result of the split decision. ByModule means the reference is split per module. Undetermined means there are several modules but no tags, so the decision could not be made.
```

判定の理由：Undetermined を「モジュールが複数でタグがない」場合とする点が不正確。タグが存在しても、どのモジュールにも有効な semver のタグが対応しない場合(例: release-1 のようなタグだけの場合)にも Undetermined が立つ。判定できなかったという意味自体は正しい。

```go
	if len(found) == 0 {
		return Split{Undetermined: true}
	}
```

## ブロック 1：正しい

```text
release.go decides how the reference documentation is divided across modules. It uses module and tag nodes in the graph to choose between a single reference and one reference per module. It also maps nodes and features to the module they belong to.
```

判定の理由：DecideSplit がモジュールとタグのノードから分け方を決め、ModuleOf と moduleOfUnit がノードと機能をモジュールに対応付けており、記述はコードと一致する。

## ブロック 3：正しい

```text
DecideSplit determines the release unit from tags. If a previous split was recorded and there are several modules, it always splits. With one module or none it does not split. With several modules and no tags it does not split by module and sets Undetermined.
```

判定の理由：記録ありでモジュールが複数なら ByModule、モジュールが一つ以下なら空の Split、複数でタグがなければ Undetermined を返しており、記述はコードと一致する。

## ブロック 4：正しい

```text
For each module, DecideSplit finds the highest valid semver tag. It uses the module directory as a tag prefix and ignores tags with extra path separators or invalid versions. If those latest tags all share the same version and commit, the modules count as one release. Otherwise it splits by module. If no module has a usable tag, the result is Undetermined.
```

判定の理由：ディレクトリを接頭辞とするタグの選別、最大の semver の選択、バージョンとコミットの比較、使えるタグがない場合の Undetermined は、いずれもコードのとおりである。

## ブロック 5：正しい

```text
ModuleOf returns the module path a node belongs to. Declarations and packages take the module of their package. Other nodes get the module whose directory most deeply contains the node's source file, with the root module as the fallback.
```

判定の理由：宣言とパッケージはパッケージの Module を返し、それ以外はもっとも深いディレクトリのモジュールを選び、ルートのモジュールは他に一致がないときに使われるため、記述はコードと一致する。

## ブロック 6：正しい

```text
moduleOfUnit returns the module that holds the most members of a feature. Ties go to the path that sorts first.
```

判定の理由：メンバー数をモジュールごとに数え、パスの昇順に走査して真に多い場合だけ更新するので、同数ならパスの順で先のものになり、記述はコードと一致する。

