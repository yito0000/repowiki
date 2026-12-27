# analyze-infra-terraform（2 回目）

ソース：[internal/analyze/infra/terraform.go](../../../../../internal/analyze/infra/terraform.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
This file reads one Terraform module directory, meaning its .tf and .tfvars files, into an in-memory model of resources, external module calls and variable values. It then works out how resource attributes and presence differ between environments.
```

判定の理由：readTerraform が .tf と .tfvars を tfModule に読み込み、evaluate が環境ごとの属性値と有無を決めており、記述と一致する。

## ブロック 2：正しい

```text
Files that point outside the repository are skipped silently here, and a file with HCL parse errors is skipped with a warning. Other read errors abort the module.
```

判定の理由：ErrOutside は警告なしで continue、パースエラーは warn して continue、その他の読み取りエラーは return nil, err となっており、記述どおりである。

## ブロック 3：正しい

```text
Resource and data blocks become resource nodes, with data sources addressed under a "data." prefix. Only attributes that evaluate without variables to a representable value are recorded as static attributes, and meta arguments such as count, for_each and provider are left out.
```

判定の理由：data には "data." が付き、属性は a.Expr.Value(nil) と scalarString が成功したものだけが記録され、skipTerraformAttrs のメタ引数は除かれる。

## ブロック 4：正しい

```text
A module block with a local source (starting with ./ or ../) produces no module-call node, because that directory is read and expanded as a separate module. Other module blocks are recorded with their source and version.
```

判定の理由：isLocalSource が ./ と ../ を判定して continue し、それ以外は Source と Version を持つノードになる。別モジュールとして展開することもコメントで確認できる。

## ブロック 5：正しい

```text
Values from terraform.tfvars and *.auto.tfvars in the module directory form a base that applies to every environment. Any other tfvars file defines an environment named after the file, or after its parent directory when the file is terraform.tfvars. Variables resolve as defaults, then base, then environment values.
```

判定の理由：base と環境の振り分け、terraform.tfvars のときの親ディレクトリ名の使用、varsFor の上書き順(既定値、base、環境)がすべてコードと一致する。

## ブロック 6：正しい

```text
References are collected from every expression in a resource body, including nested blocks, and turned into resource, data source or module addresses. Roots such as var, local, each and count are ignored.
```

判定の理由：references は入れ子のブロックも再帰的にたどり、traversalAddress は var、local、each、count などに空を返すので、記述どおりである。

## ブロック 7：正しい

```text
For attributes that use variables, the value is evaluated once per environment and recorded only when it is fully known. The evaluation context supplies only var, so expressions that depend on anything else yield no value.
```

判定の理由：evaluate は変数を使う属性を環境ごとに evalWith で評価し、完全に既知の値だけを記録する。評価コンテキストの変数は var だけである。

## ブロック 8：正しい

```text
count and for_each determine whether a resource is present and whether it can have multiple instances. A for_each resource is always treated as multiple. If the value cannot be determined, the resource is marked undetermined, and per-environment presence is recorded only when the expression uses variables.
```

判定の理由：Multiple は for_each なら常に true になり、値が不明なら Undetermined が立つ。Presence は usesVar が真のときだけ追加される。

## ブロック 9：正しい

```text
Strings, numbers and booleans are rendered as text. Lists, tuples and sets are rendered as JSON only when the result is at most 200 bytes, and maps and objects are not rendered, although the function's comment mentions maps.
```

判定の理由：scalarString は文字列、数、真偽値を文字列にし、リスト、タプル、セットは JSON が 200 バイト以下のときだけ返す。マップとオブジェクトは返さず、コメントがマップに触れている点も正しい。

