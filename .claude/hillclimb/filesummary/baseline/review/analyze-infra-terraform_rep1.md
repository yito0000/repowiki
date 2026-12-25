# analyze-infra-terraform（2 回目）

ソース：[internal/analyze/infra/terraform.go](../../../../../internal/analyze/infra/terraform.go)

生成：claude-sonnet-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 7 ブロック

## ブロック 1：正しい

```text
This file reads the Terraform part of a repository. For one module directory it parses the .tf and .tfvars files with HCL. It collects resources, data sources, remote module calls and variable values into a tfModule, and it works out how attributes and resource presence differ between environments.
```

判定の理由：readTerraform が1つのモジュールディレクトリの .tf と .tfvars を HCL で解析して tfModule に集め、evaluate が環境ごとの属性値と有無を決めており、記述はコードと一致する。

## ブロック 2：正しい

```text
readTerraform builds graph nodes for each resource and data block, with the address as its name and the file and line range as its location. It records constant scalar attributes, skipping meta-arguments such as count, for_each, depends_on, provider and lifecycle. Files that fail to parse produce a warning and are skipped. Files whose links point outside the repository are skipped silently.
```

判定の理由：ノードの名前と位置、skipTerraformAttrs によるメタ引数の除外、解析失敗時の警告とスキップ、ErrOutside のときの警告なしの continue は、いずれもコードどおりである。

## ブロック 3：正しい

```text
Module blocks with a local source (starting with ./ or ../) are not recorded as calls, because the target directory is read as a separate module and expanded. Only non-local modules become module-call nodes, with their source and version.
```

判定の理由：isLocalSource が ./ と ../ を判定して continue し、それ以外の module だけが Source と Version を持つ呼び出しノードになる。別モジュールとして読んで展開する点もコード内のコメントで裏付けられる。

## ブロック 4：正しい

```text
Variable values come from three places. Variable defaults go into vars. terraform.tfvars and *.auto.tfvars files in the module directory go into base, which applies to every environment. Any other .tfvars file becomes a named environment. The environment name is the file name without .tfvars, or the parent directory name when the file is terraform.tfvars. varsFor merges them with defaults first, then base, then the environment.
```

判定の理由：vars、base、envs への振り分け、環境名の決め方（terraform.tfvars なら親ディレクトリ名）、varsFor の上書き順は、すべてコードと一致する。

## ブロック 5：正しい

```text
references walks a resource body, including nested blocks, and collects the addresses of other resources, data sources and modules that it refers to. traversalAddress converts a traversal into such an address. It returns an empty string for var, local, each, count, path, terraform and self.
```

判定の理由：references は入れ子のブロックも再帰的にたどってアドレスを集め、traversalAddress は列挙された7つのルート名に対して空文字列を返す。

## ブロック 6：正しい

```text
evaluate goes through each resource and each environment. For attributes that use variables, it evaluates the expression and records an environment-specific value. For count or for_each, it decides whether the resource is present in each environment and whether it can be multiple. It marks the resource as undetermined when the value cannot be fully known.
```

判定の理由：evaluate は変数を使う属性を環境ごとに評価して EnvValues に記録し、count や for_each から有無と複数の可能性を決め、値が確定しないときは Undetermined を true にする。

## ブロック 7：正しい

```text
scalarString turns strings, numbers and booleans into strings. It turns lists, tuples and sets into JSON, but only when the result is at most 200 bytes. Null and unknown values, and maps, are rejected.
```

判定の理由：文字列、数、真偽値は文字列に、リスト、タプル、セットは200バイト以下のときだけ JSON になり、null、未知の値、マップは false を返す。ソースのコメントはマップも JSON にすると述べるが、コードは記述のとおりである。

