# ファイル要約の評価の入力（40 件）

ソースは repowiki のコミット `42fd477fc890`、出力の言語は `en`、選ぶときのシードは 1。
正解の文章は用意しない。採点では、プロンプトに入っているソースそのものを正とする。

| # | ファイル | 層 | 領域 | 行数 | 入力トークン（概算） | プロンプト全文 |
| ---: | --- | --- | --- | ---: | ---: | --- |
| 1 | [cmd/repowiki/main.go](../../../cmd/repowiki/main.go) | 中（150〜349行） | cmd | 221 | 2910 | [開く](inputs/cmd-repowiki-main.md) |
| 2 | [internal/analyze/apidef/link.go](../../../internal/analyze/apidef/link.go)<br>[internal/analyze/apidef/proto.go](../../../internal/analyze/apidef/proto.go) | 組 | analyze | 109 | 1730 | [開く](inputs/analyze-apidef-link.md) |
| 3 | [internal/analyze/ci/ci.go](../../../internal/analyze/ci/ci.go) | 中（150〜349行） | analyze | 333 | 4565 | [開く](inputs/analyze-ci-ci.md) |
| 4 | [internal/analyze/golang/analyze.go](../../../internal/analyze/golang/analyze.go) | 大（350行以上） | analyze | 668 | 8614 | [開く](inputs/analyze-golang-analyze.md) |
| 5 | [internal/analyze/golang/deps.go](../../../internal/analyze/golang/deps.go) | 小（150行未満） | analyze | 61 | 3671 | [開く](inputs/analyze-golang-deps.md) |
| 6 | [internal/analyze/golang/entry/cli.go](../../../internal/analyze/golang/entry/cli.go) | 中（150〜349行） | analyze | 344 | 7571 | [開く](inputs/analyze-golang-entry-cli.md) |
| 7 | [internal/analyze/golang/entry/external.go](../../../internal/analyze/golang/entry/external.go) | 中（150〜349行） | analyze | 242 | 6627 | [開く](inputs/analyze-golang-entry-external.md) |
| 8 | [internal/analyze/golang/env.go](../../../internal/analyze/golang/env.go) | 小（150行未満） | analyze | 137 | 4601 | [開く](inputs/analyze-golang-env.md) |
| 9 | [internal/analyze/golang/files.go](../../../internal/analyze/golang/files.go) | 小（150行未満） | analyze | 105 | 4082 | [開く](inputs/analyze-golang-files.md) |
| 10 | [internal/analyze/golang/tests/table.go](../../../internal/analyze/golang/tests/table.go) | 中（150〜349行） | analyze | 188 | 2938 | [開く](inputs/analyze-golang-tests-table.md) |
| 11 | [internal/analyze/infra/infra.go](../../../internal/analyze/infra/infra.go) | 中（150〜349行） | analyze | 259 | 3893 | [開く](inputs/analyze-infra-infra.md) |
| 12 | [internal/analyze/infra/kubernetes.go](../../../internal/analyze/infra/kubernetes.go) | 中（150〜349行） | analyze | 339 | 4674 | [開く](inputs/analyze-infra-kubernetes.md) |
| 13 | [internal/analyze/infra/terraform.go](../../../internal/analyze/infra/terraform.go) | 大（350行以上） | analyze | 359 | 4882 | [開く](inputs/analyze-infra-terraform.md) |
| 14 | [internal/analyze/sql/schema.go](../../../internal/analyze/sql/schema.go) | 大（350行以上） | analyze | 671 | 10418 | [開く](inputs/analyze-sql-schema.md) |
| 15 | [internal/generate/designdoc/architecture.go](../../../internal/generate/designdoc/architecture.go) | 中（150〜349行） | generate | 297 | 8496 | [開く](inputs/generate-designdoc-architecture.md) |
| 16 | [internal/generate/designdoc/buildsteps.go](../../../internal/generate/designdoc/buildsteps.go) | 中（150〜349行） | generate | 223 | 8094 | [開く](inputs/generate-designdoc-buildsteps.md) |
| 17 | [internal/generate/designdoc/database.go](../../../internal/generate/designdoc/database.go) | 大（350行以上） | generate | 529 | 10612 | [開く](inputs/generate-designdoc-database.md) |
| 18 | [internal/generate/designdoc/designdoc.go](../../../internal/generate/designdoc/designdoc.go) | 小（150行未満） | generate | 80 | 6869 | [開く](inputs/generate-designdoc-designdoc.md) |
| 19 | [internal/generate/designdoc/domain.go](../../../internal/generate/designdoc/domain.go) | 中（150〜349行） | generate | 290 | 8520 | [開く](inputs/generate-designdoc-domain.md) |
| 20 | [internal/generate/designdoc/usageflow.go](../../../internal/generate/designdoc/usageflow.go) | 小（150行未満） | generate | 122 | 7256 | [開く](inputs/generate-designdoc-usageflow.md) |
| 21 | [internal/generate/reference/pages.go](../../../internal/generate/reference/pages.go) | 大（350行以上） | generate | 527 | 6208 | [開く](inputs/generate-reference-pages.md) |
| 22 | [internal/generate/reference/release.go](../../../internal/generate/reference/release.go) | 小（150行未満） | generate | 128 | 2703 | [開く](inputs/generate-reference-release.md) |
| 23 | [internal/generate/reference/targets.go](../../../internal/generate/reference/targets.go) | 小（150行未満） | generate | 113 | 3060 | [開く](inputs/generate-reference-targets.md) |
| 24 | [internal/generate/summarize/api.go](../../../internal/generate/summarize/api.go) | 中（150〜349行） | generate | 167 | 8598 | [開く](inputs/generate-summarize-api.md) |
| 25 | [internal/generate/summarize/glossary.go](../../../internal/generate/summarize/glossary.go)<br>[internal/generate/summarize/infrastructure.go](../../../internal/generate/summarize/infrastructure.go)<br>[internal/generate/summarize/templates.go](../../../internal/generate/summarize/templates.go)<br>[internal/generate/summarize/testdesign.go](../../../internal/generate/summarize/testdesign.go) | 組 | generate | 295 | 10374 | [開く](inputs/generate-summarize-glossary.md) |
| 26 | [internal/generate/summarize/prompt.go](../../../internal/generate/summarize/prompt.go) | 大（350行以上） | generate | 402 | 11075 | [開く](inputs/generate-summarize-prompt.md) |
| 27 | [internal/generate/summarize/usageflow.go](../../../internal/generate/summarize/usageflow.go) | 中（150〜349行） | generate | 242 | 9778 | [開く](inputs/generate-summarize-usageflow.md) |
| 28 | [internal/generate/testdesign/section.go](../../../internal/generate/testdesign/section.go) | 中（150〜349行） | generate | 220 | 3205 | [開く](inputs/generate-testdesign-section.md) |
| 29 | [internal/output/htmlview/htmlview.go](../../../internal/output/htmlview/htmlview.go) | 大（350行以上） | output | 568 | 7990 | [開く](inputs/output-htmlview-htmlview.md) |
| 30 | [internal/output/render/evidence.go](../../../internal/output/render/evidence.go) | 小（150行未満） | output | 117 | 5390 | [開く](inputs/output-render-evidence.md) |
| 31 | [internal/output/render/layout.go](../../../internal/output/render/layout.go)<br>[internal/output/render/pkgsite.go](../../../internal/output/render/pkgsite.go) | 組 | output | 170 | 6236 | [開く](inputs/output-render-layout.md) |
| 32 | [internal/pipeline/analyze.go](../../../internal/pipeline/analyze.go)<br>[internal/pipeline/check.go](../../../internal/pipeline/check.go)<br>[internal/pipeline/pipeline.go](../../../internal/pipeline/pipeline.go) | 組 | pipeline | 206 | 4193 | [開く](inputs/pipeline-analyze.md) |
| 33 | [internal/pipeline/generate.go](../../../internal/pipeline/generate.go) | 大（350行以上） | pipeline | 388 | 6260 | [開く](inputs/pipeline-generate.md) |
| 34 | [internal/platform/config/config.go](../../../internal/platform/config/config.go) | 中（150〜349行） | platform | 282 | 3518 | [開く](inputs/platform-config-config.md) |
| 35 | [internal/platform/i18n/i18n.go](../../../internal/platform/i18n/i18n.go) | 小（150行未満） | platform | 76 | 1474 | [開く](inputs/platform-i18n-i18n.md) |
| 36 | [internal/platform/llm/usage.go](../../../internal/platform/llm/usage.go) | 中（150〜349行） | platform | 159 | 2726 | [開く](inputs/platform-llm-usage.md) |
| 37 | [scripts/acceptance/main.go](../../../scripts/acceptance/main.go) | 中（150〜349行） | scripts | 154 | 2817 | [開く](inputs/scripts-acceptance-main.md) |
| 38 | [scripts/acceptance/run.go](../../../scripts/acceptance/run.go) | 中（150〜349行） | scripts | 258 | 3688 | [開く](inputs/scripts-acceptance-run.md) |
| 39 | [scripts/eval/ddl/main.go](../../../scripts/eval/ddl/main.go) | 中（150〜349行） | scripts | 271 | 4049 | [開く](inputs/scripts-eval-ddl-main.md) |
| 40 | [scripts/mutation/triage.go](../../../scripts/mutation/triage.go) | 小（150行未満） | scripts | 134 | 2167 | [開く](inputs/scripts-mutation-triage.md) |
