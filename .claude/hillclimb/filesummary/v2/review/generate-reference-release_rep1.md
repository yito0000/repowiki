# generate-reference-release（2 回目）

ソース：[internal/generate/reference/release.go](../../../../../internal/generate/reference/release.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
This file decides how the reference documentation is divided by module. It also assigns declarations, packages, and feature units to the module they belong to.
```

判定の理由：DecideSplit が分け方を判定し、ModuleOf と moduleOfUnit が宣言・パッケージ・機能の属するモジュールを決めており、記述どおりである。

## ブロック 2：正しい

```text
DecideSplit returns a Split value. If a previous split was recorded and there are multiple modules, it always splits by module. With one module or no modules, it does not split.
```

判定の理由：recorded が真でモジュールが複数なら ByModule: true を返し、モジュールが一つ以下なら空の Split を返すので、記述どおりである。

## ブロック 3：正しい

```text
When there are multiple modules and no tags, DecideSplit does not split and marks the result as undetermined. Otherwise it splits by module only if the latest tag of each module does not point to the same version on the same commit.
```

判定の理由：タグがなければ Undetermined だけを立て、タグがあれば最新タグのバージョンとコミットの組が異なるときだけ ByModule を返す。前回の記録がある場合の例外はブロック2で先に述べられており、それを前提とした記述として正しい。

## ブロック 4：正しい

```text
For each module, the latest tag is found by matching the module directory prefix and keeping only valid semantic versions without a further slash. Modules with no matching tag are skipped in the comparison.
```

判定の理由：モジュールのディレクトリを接頭辞として照合し、残りに「/」を含むものや semver として無効なものを除いて最大のバージョンを選ぶ。該当タグのないモジュールは found に加えられず、比較から外れる。

## ブロック 5：正しい

```text
The Split struct has two flags: ByModule, which means the reference is divided per module, and Undetermined, which means the module layout could not be decided from tags.
```

判定の理由：Split は ByModule と Undetermined の二つの bool を持ち、意味もコードでの使われ方と一致する。

## ブロック 6：正しい

```text
ModuleOf finds the module path for a node. Declarations and packages use the module of their owning package. Other nodes use the module whose directory is the deepest one containing their source file, with the root module as a fallback.
```

判定の理由：宣言は属するパッケージの Module、パッケージは自身の Module を返す。それ以外はファイルを含むもっとも深いディレクトリのモジュールを選び、なければルートモジュールになるので、記述どおりである。

## ブロック 7：正しい

```text
moduleOfUnit chooses the module that owns the most members of a feature unit. Ties are broken by taking the module path that sorts first.
```

判定の理由：members をモジュールごとに数え、パス順に並べて厳密に多いときだけ置き換えるため、最多のモジュールが選ばれ、同数ならパスの順で先のものになる。

