# analyze-infra-terraform（1 回目）

ソース：[internal/analyze/infra/terraform.go](../../../../../internal/analyze/infra/terraform.go)

生成：claude-haiku-5-5 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 10 ブロック

## ブロック 1：正しい

```text
terraform.go reads one Terraform module directory, parsing its .tf and .tfvars files into infra resource nodes, module call nodes, and per-environment attribute values and presence.
```

判定の理由：readTerraform は一つのモジュールの .tf と .tfvars を読み、リソースのノード、モジュール呼び出しのノード、環境ごとの値と有無を作るので、記述どおりである。

## ブロック 2：正しい

```text
resource and data blocks become infra resource nodes. Their literal scalar attributes are recorded, while meta-arguments such as count, for_each, depends_on, provider, and lifecycle are skipped.
```

判定の理由：resource と data のブロックは KindInfraResource のノードになり、定数として評価できる属性が記録される。skipTerraformAttrs の5つのメタ引数は属性の一覧から除かれる。

## ブロック 3：正しい

```text
module blocks with a remote source become module call nodes that keep the source and version. Local sources starting with ./ or ../ are skipped, because those directories are read as modules of their own.
```

判定の理由：isLocalSource は ./ と ../ で始まる source を判定して読み飛ばし、それ以外は Source と Version を持つモジュール呼び出しのノードになる。理由もコード中のコメントと一致する。

## ブロック 4：正しい

```text
terraform.tfvars and *.auto.tfvars in the module directory form a base layer shared by all environments. Other .tfvars files define an environment, named by the file name or, for terraform.tfvars in a subdirectory, by the parent directory name.
```

判定の理由：モジュール直下の terraform.tfvars と *.auto.tfvars は base に入り、それ以外はファイル名が環境名になる。サブディレクトリの terraform.tfvars は、それを含むディレクトリの名前が環境名になる。

## ブロック 5：正しい

```text
varsFor builds the variable values for an environment by layering variable defaults, then the base tfvars, then the environment's own tfvars, with later layers overriding earlier ones.
```

判定の理由：varsFor は vars、base、envs[env] の順に上書きしており、記述どおりである。

## ブロック 6：正しい

```text
evaluate resolves attributes that use var.* into a value for each environment. It also determines, per environment, whether a resource that uses count or for_each is present and whether it can have multiple instances, marking it undetermined when the value cannot be known.
```

判定の理由：evaluate は var を使う属性を環境ごとに評価し、count や for_each も環境ごとに countOf で判定して、有無と Multiple を決める。値が分からなければ Undetermined を立てる。

## ブロック 7：正しい

```text
countOf interprets a count value as present when greater than zero and multiple when greater than one. For for_each it treats any iterable with elements as present and multiple. Null, unknown, or non-iterable values are reported as not known.
```

判定の理由：count は n > 0 で有り、n > 1 で複数となり、for_each は要素があれば有りかつ複数となる。null、未知の値、反復できない for_each の値は known が false になる。

## ブロック 8：正しい

```text
references collects the resource, data source, and module addresses used in a block's expressions, including nested blocks. traversalAddress maps references to var, local, each, count, path, terraform, and self to no address.
```

判定の理由：references は入れ子のブロックも再帰的にたどってアドレスを集める。traversalAddress は列挙された7つのルート名に対して空文字列を返す。

## ブロック 9：正しい

```text
evalWith evaluates an expression with the variables exposed under a var object, and fails if evaluation errors or the result is not wholly known. scalarString turns strings, numbers, and booleans into text, and lists, tuples, and sets into JSON when the result is 200 bytes or less.
```

判定の理由：evalWith は var オブジェクトを使って評価し、エラーか未知の値を含む場合は false を返す。scalarString の変換と、JSON が200バイト以下という条件もコードと一致する。

## ブロック 10：正しい

```text
Files that fail to parse are reported through the warn callback and skipped. Files that resolve outside the repository are silently skipped, and the warning is left to the caller.
```

判定の理由：構文解析のエラーは warn で知らせて読み飛ばす。ErrOutside のファイルは警告なしで読み飛ばし、警告は呼び出し元側の cmd/repowiki が出すとコメントにある。

