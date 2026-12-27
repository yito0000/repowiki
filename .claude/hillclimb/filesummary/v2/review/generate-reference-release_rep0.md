# generate-reference-release（1 回目）

ソース：[internal/generate/reference/release.go](../../../../../internal/generate/reference/release.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 6 ブロック

## ブロック 1：正しい

```text
This file decides how the reference is split into modules and which module owns each declaration, package, or unit. It contains the split decision, the module-ownership lookup, and a helper that picks the dominant module for a feature.
```

判定の理由：DecideSplit、ModuleOf、moduleOfUnit の三つの役割と一致しており、誤りはない。

## ブロック 2：正しい

```text
The Split type records two flags: whether the reference is divided by module, and whether that choice could not be determined because several modules exist but none has a tag.
```

判定の理由：Split は ByModule と Undetermined の二つの bool を持ち、後者は複数モジュールでどれにも有効なタグがないときに立つため、記述どおりである。

## ブロック 3：正しい

```text
DecideSplit returns a per-module split when a previous split was recorded and there are multiple modules. Otherwise it keeps a single reference when there is at most one module, or when the latest semver tag of each module points to the same version and commit. It marks the decision as undetermined when there are multiple modules but no tags.
```

判定の理由：recorded かつ複数モジュールなら分割、一つ以下または最新タグのバージョンとコミットが一致すれば単一、複数モジュールでタグがなければ Undetermined となり、コードと一致する。

## ブロック 4：正しい

```text
Latest-tag selection matches each module's tags by its directory prefix and ignores tags with nested paths or invalid semver. A split by module is chosen as soon as two modules disagree on their latest version or commit.
```

判定の理由：ディレクトリの接頭辞でタグを絞り、残りに「/」を含むものや不正な semver を無視し、最新タグのバージョンかコミットが異なるモジュールが見つかった時点で ByModule を返すので正しい。

## ブロック 5：正しい

```text
ModuleOf finds the module path for a node. Declarations and packages use the module of their owning package, and other nodes use the deepest module whose directory contains their source file, with the root module as a fallback.
```

判定の理由：宣言とパッケージは所属パッケージの Module を返し、それ以外は最も長く一致するモジュールのディレクトリで決め、ルートモジュールは他に一致がないときに使われるので正しい。

## ブロック 6：正しい

```text
moduleOfUnit counts how many members of a feature belong to each module and returns the module with the most members. Ties are resolved by taking the module whose path sorts first, which keeps the result deterministic.
```

判定の理由：members をモジュールごとに数え、ソート済みのパス順に厳密な大なりで比較するため、最多のモジュールが選ばれ、同数ならパス順で先のものになる。

