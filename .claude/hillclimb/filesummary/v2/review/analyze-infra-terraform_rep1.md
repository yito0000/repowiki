# analyze-infra-terraform（2 回目）

ソース：[internal/analyze/infra/terraform.go](../../../../../internal/analyze/infra/terraform.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 1・全 7 ブロック

## ブロック 6：確かめられない

```text
References are found by walking every attribute and nested block of a resource and turning each traversal into an address such as aws_vpc.main, data.x.y, or module.name. Variables, locals, and similar roots are ignored. This is how the wiki links resources to each other.
```

判定の理由：参照の収集とアドレス化の説明はコードと一致するが、「wiki がリソース同士をリンクする方法である」という主張は、refs の利用側のコードが資料にないため確認できない。

## ブロック 1：正しい

```text
This file reads Terraform modules: it parses the .tf files and .tfvars files in one module directory, collects resources, data sources and module calls, and works out their values for each environment.
```

判定の理由：readTerraform が .tf と .tfvars を解析してリソース、データソース、モジュール呼び出しを集め、evaluate が環境ごとの値を決めており、記述と一致する。

## ブロック 2：正しい

```text
readTerraform parses each .tf file, records resource and data blocks as graph nodes with their literal scalar attributes, and records module blocks with a non-local source as module calls. Local module sources are skipped because their directories are read as separate modules. Variable defaults are stored for later evaluation.
```

判定の理由：resource/data ブロックのノード化、定数属性の記録、ローカルでない source のモジュール呼び出しの記録、variable の既定値の保存は、いずれもコードどおりである。

## ブロック 3：正しい

```text
Values from .tfvars files are split into a base set that applies to every environment (terraform.tfvars and *.auto.tfvars in the module directory) and a per-environment set named after the file, or after the parent directory for a terraform.tfvars file elsewhere. Files outside the repository root are skipped, and files with parse errors produce a warning and are skipped.
```

判定の理由：base と環境別の振り分け、terraform.tfvars のときに親ディレクトリ名を使うこと、ErrOutside のスキップ、解析エラー時の警告とスキップは、すべてコードと一致する。

## ブロック 4：正しい

```text
The file's comment says that tfvars directories are environment directories such as envs/, and that .tfvars files inside them are read as environments. Values are resolved with the precedence of variable defaults, then base tfvars, then the environment's own tfvars.
```

判定の理由：readTerraform のコメントに envs/ などのディレクトリの .tfvars を環境として読むとあり、varsFor も既定値、base、環境の順に上書きしている。

## ブロック 5：正しい

```text
evaluate fills in per-environment values for attributes that use var references, and works out whether each resource exists in an environment from its count or for_each. A resource whose count or for_each cannot be determined is marked as undetermined. Count-based resources are marked as possibly multiple when they are greater than one.
```

判定の理由：evaluate は var を使う属性の環境別の値と count/for_each による有無を求め、決められなければ Undetermined とし、count は 1 を超えると Multiple になるので、記述と一致する。

## ブロック 7：正しい

```text
scalarString turns strings, numbers, and booleans into text, and lists, tuples, and sets into JSON when the result is 200 bytes or less. Other values, and values that are null or not fully known, are not converted.
```

判定の理由：scalarString は文字列、数、真偽値を文字列にし、リスト、タプル、セットは JSON が 200 バイト以下のときだけ変換し、null や未知の値などは変換しないので、記述と一致する。

