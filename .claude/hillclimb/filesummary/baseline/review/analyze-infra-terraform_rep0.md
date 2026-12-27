# analyze-infra-terraform（1 回目）

ソース：[internal/analyze/infra/terraform.go](../../../../../internal/analyze/infra/terraform.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 9 ブロック

## ブロック 1：正しい

```text
This file reads Terraform source for one module directory. It parses .tf and .tfvars files with HCL and turns resources, data sources and external module calls into graph nodes. It also evaluates variable-dependent attributes and count/for_each settings for each environment.
```

判定の理由：readTerraform が .tf と .tfvars を HCL で解析してノードを作り、evaluate が環境ごとに変数を使う属性と count/for_each を評価しており、記述どおりである。

## ブロック 2：正しい

```text
tfModule holds what was read from one directory: its resources, module calls, variable defaults, per-environment tfvars values, and base values from terraform.tfvars and *.auto.tfvars that apply to every environment. tfResource pairs a graph node and its infra data with the HCL body, attributes and referenced addresses.
```

判定の理由：tfModule と tfResource のフィールドとコメントが記述と一致する。

## ブロック 3：正しい

```text
readTerraform skips files whose links point outside the repository. A file with HCL errors is skipped with a warning, and other read errors are returned. Resource and data blocks become infra resource nodes whose constant scalar attributes are recorded, except meta-arguments such as count, for_each, depends_on, provider and lifecycle.
```

判定の理由：ErrOutside は continue、その他の読み込みエラーは return、HCL のエラーは warn して読み飛ばし、skipTerraformAttrs のメタ引数は属性から除かれており、記述どおりである。

## ブロック 4：正しい

```text
Module blocks with a local source (starting with ./ or ../) are not recorded as calls, because that directory is read as a separate module and expanded. Remote modules become module-call nodes with their source and version. Variable blocks contribute their default values.
```

判定の理由：isLocalSource が真なら continue し、それ以外は Source と Version を持つ呼び出しノードになり、variable の default は m.vars に入る。ローカルのモジュールを別に読んで展開することもコメントで確認できる。

## ブロック 5：正しい

```text
tfvars files in the module directory named terraform.tfvars or *.auto.tfvars set base values. Any other tfvars file defines an environment named after the file, or after its directory when the file is terraform.tfvars. Values override in the order default, base, then environment.
```

判定の理由：tfvars の base と環境への振り分け、terraform.tfvars のときにディレクトリ名を使うこと、varsFor の上書き順がすべてコードと一致する。

## ブロック 6：正しい

```text
references collects the resource, data source and module addresses used in a body's expressions, including nested blocks, in a stable order without duplicates. traversalAddress converts a traversal to an address and returns an empty string for var, local, each, count, path, terraform and self.
```

判定の理由：references は属性名を整列し、入れ子のブロックもたどって重複を除く。traversalAddress は列挙された根に対して空文字列を返す。

## ブロック 7：正しい

```text
evaluate records per-environment attribute values for attributes that use var, by evaluating them with each environment's variables. It also resolves count and for_each per environment to set presence, multiplicity and undetermined flags on the resource data.
```

判定の理由：evaluate は var を使う属性の値を環境ごとに EnvValues に記録し、count/for_each から Presence、Multiple、Undetermined を設定しており、記述どおりである。

## ブロック 8：正しい

```text
countOf treats a count above zero as present and above one as multiple. For for_each, any non-empty collection counts as present and multiple. Unknown, null or wrongly typed values are reported as undetermined. evalWith exposes the variables to HCL as a single var object and fails on errors or unknown results.
```

判定の理由：countOf の n > 0、n > 1 の判定、for_each の扱い、known=false の条件と、evalWith の var オブジェクトおよび失敗条件がコードと一致する。

## ブロック 9：正しい

```text
scalarString renders strings, numbers and booleans as text. It renders lists, tuples and sets as JSON when the result is at most 200 bytes. Null, unknown and other values are rejected.
```

判定の理由：scalarString は文字列、数、真偽値を文字列にし、リスト、タプル、セットは 200 バイト以下のときだけ JSON にする。マップなどその他の値は false を返す。

