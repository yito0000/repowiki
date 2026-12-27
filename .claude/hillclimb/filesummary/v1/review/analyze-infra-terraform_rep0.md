# analyze-infra-terraform（1 回目）

ソース：[internal/analyze/infra/terraform.go](../../../../../internal/analyze/infra/terraform.go)

生成：claude-sonnet-5-6 ／ 判定：claude-opus-5-6 ／ 重い矛盾 0・細かい矛盾 0・確かめられない 0・全 10 ブロック

## ブロック 1：正しい

```text
This file reads one Terraform module directory from its .tf and .tfvars files. It produces resource and data source entries, non-local module calls, variable values, and per-environment information about attribute values and resource presence.
```

判定の理由：readTerraform は一つのディレクトリの .tf と .tfvars を読み、リソース、ローカル以外のモジュール呼び出し、変数の値、環境ごとの値と有無を作るので、記述どおりである。

## ブロック 2：正しい

```text
`tfModule` holds what was read from one directory: resources, module calls, variable defaults, per-environment tfvars values, and base values. Base values come from terraform.tfvars and *.auto.tfvars and apply to every environment.
```

判定の理由：tfModule のフィールドと一致する。base は varsFor でどの環境にも重ねられる。

## ブロック 3：正しい

```text
`readTerraform` skips files that resolve outside the repository without warning here, and warns and skips files with HCL parse errors. Other read errors abort the call.
```

判定の理由：ErrOutside は警告なしで continue、HCL の構文エラーは warn して continue、その他の読み込みエラーは return nil, err となっており、記述どおりである。

## ブロック 4：正しい

```text
For `resource` and `data` blocks, only top-level attributes that evaluate as constants to a supported value are recorded. The meta arguments count, for_each, depends_on, provider and lifecycle are left out of that list.
```

判定の理由：b.Body.Attributes だけを Value(nil) で評価し、scalarString で変換できたものを記録する。skipTerraformAttrs の五つのメタ引数は除かれる。

## ブロック 5：正しい

```text
Module calls with a source starting with `./` or `../` are not recorded as call nodes. According to the comment, the local module's directory is read as a separate module and expanded.
```

判定の理由：isLocalSource が ./ と ../ の接頭辞を判定し、該当すれば continue で記録しない。別のモジュールとして読んで展開するという説明もコメントと一致する。

## ブロック 6：正しい

```text
A tfvars file in the module directory named terraform.tfvars or *.auto.tfvars feeds the base values. Any other tfvars file defines an environment named after the file, except that a terraform.tfvars outside the module directory is named after its parent directory.
```

判定の理由：switch の条件と、default で env が terraform のときに親ディレクトリ名を使う処理に一致する。

## ブロック 7：正しい

```text
`references` walks a block body, including nested blocks, and returns the distinct resource, data source and module addresses its expressions refer to. `traversalAddress` returns nothing for var, local, each, count, path, terraform and self references.
```

判定の理由：references は入れ子のブロックを再帰的にたどり、seen で重複を除く。traversalAddress は挙げられた七つのルートに空文字列を返す。

## ブロック 8：正しい

```text
`varsFor` builds an environment's variables by layering variable defaults, then base values, then the environment's tfvars. `evalWith` exposes only `var` to the expression, so anything that depends on other references fails to evaluate and is treated as unknown.
```

判定の理由：varsFor は vars、base、envs[env] の順に上書きする。evalWith の評価コンテキストには var しかなく、他の参照はエラーになって false が返る。

## ブロック 9：正しい

```text
`evaluate` records per-environment values for top-level attributes that use variables. For resources with count or for_each, it marks whether there can be multiple instances or the result is undetermined, and records per-environment presence when the expression uses a variable.
```

判定の理由：evaluate は変数を使う属性の値を EnvValues に記録し、count や for_each から Multiple と Undetermined を決め、式が変数を使うときに Presence を記録するので、記述どおりである。

## ブロック 10：正しい

```text
`scalarString` turns strings, numbers and booleans into text, and encodes lists, tuples and sets as JSON only when the result is at most 200 bytes. Null, unknown, map and object values are not converted, although the source comment says maps become JSON.
```

判定の理由：文字列、数、真偽値は文字列になり、リスト、タプル、セットは JSON が 200 バイト以下のときだけ返る。マップとオブジェクトは変換されず、コメントとの食い違いの指摘も正しい。

