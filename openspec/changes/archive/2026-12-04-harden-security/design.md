# Design

## Context

閲覧用の HTML の本文は `internal/htmlview/inline.go` の `inline` が Markdown のインラインを HTML にする。
リンクの宛先は `Options.Link` が書き換え、スキームを持つ宛先は（`javascript:` も含めて）そのまま返す。
その後 `html.EscapeString` を通すが、`javascript:alert(1)` にはエスケープされる文字がないので、そのまま `href` に入る。
本文には、LLM の応答と、リポジトリの Markdown から引いた節の文章が入る。

解析は `filepath.WalkDir` でファイルを集めてから `os.ReadFile` で読む。
`WalkDir` はシンボリックリンクのディレクトリには入らないが、シンボリックリンクのファイルは `os.ReadFile` が辿る。
`os.ReadFile` を直接呼んでいる箇所は、docs、sql、infra（2 箇所）、ci（2 箇所）、apidef、reference の例、要約に渡すソース、テーブル駆動テストの読み取りの 10 箇所である。

ワークフローは `actions/checkout@v4`、`actions/setup-go@v5`、`goreleaser/goreleaser-action@v6` をタグで参照している。
release.yml は `contents: write` で動き、goreleaser 本体の版は `~> v2` で範囲指定になっている。

## Goals / Non-Goals

**Goals:**

- 信頼できないリポジトリを解析して HTML を公開しても、閲覧者のブラウザで任意のスクリプトが動かない
- 信頼できないリポジトリを解析しても、リポジトリの外のファイルの内容が外に出ない
- リリースのワークフローで動くコードが、レビューした版から変わらない

**Non-Goals:**

- proposal の Non-goals のとおり

## Decisions

### 1. 安全でないリンクの扱い

**選択肢:**

- (a) 許すスキームの一覧（`http`、`https`、`mailto`）を持ち、それ以外のスキームはリンクにしない ← 採用 —
  Pros: 未知のスキーム（`data:`、`vbscript:`、将来のもの）にも安全側に倒れる / Cons: 正当な `ftp:` などもリンクにならない
- (b) 禁じるスキームの一覧（`javascript:`、`data:`、`vbscript:`）を持つ — Pros: 影響が小さい / Cons: 一覧の漏れがそのまま穴になる
- (c) Content-Security-Policy の `<meta>` で inline スクリプトを禁じる — Pros: 多層の守りになる /
  Cons: 同梱の viewer.js と Mermaid の動作確認が要り、`file://` で開いたときの挙動もブラウザで異なる。今回の穴を単独では塞げない

**採用: (a)**。理由: 許す一覧の方式は、判定の漏れが「リンクにならない」という無害な結果になる。
wiki が出すリンクは、ページ間とソースへの相対リンク、pkg.go.dev と `--source-url` の `https` のリンクだけで、ほかのスキームは要らない。
(c) は別の change で検討する。

判定は `Options.Link` で行い、許さないスキームなら空の文字列を返す。`inline` は宛先が空ならリンクにせず、元の `[text](target)` を文字として出す。
判定の前に、宛先の前後の空白と、制御文字（タブや改行を含む）を取り除く。ブラウザはスキームの中の改行やタブを無視するので、`java\tscript:` もここで捕まえる。

### 2. リポジトリの外を読まない仕組み

**選択肢:**

- (a) 共通の関数 `repofs.ReadFile(root, rel)` を作り、`filepath.EvalSymlinks` で実体のパスを求めて、ルートの実体のパスの中になければ `ErrOutside` を返す ← 採用 —
  Pros: 読む箇所を一つの関数に集められ、テストもそこに集中できる / Cons: 読むたびに `EvalSymlinks` の分だけ遅くなる
- (b) `WalkDir` の段階でシンボリックリンクをすべて除く — Pros: 単純 / Cons: リポジトリの中を指す正当なリンクも読めなくなる。`WalkDir` を経ずに読む箇所（reference の例、要約のソース）を塞げない
- (c) `os.Root`（Go 1.24 以降）で開く — Pros: 標準ライブラリがルートの外への脱出を防ぐ / Cons: ルートの中を指す絶対パスのシンボリックリンクも拒むので、(b) と同じく正当なリンクを読めないことがある

**採用: (a)**。理由: 「実体がルートの中か」という判定を一箇所で正しく実装でき、ルートの中を指すリンクは今までどおり読める。
`EvalSymlinks` の費用は、解析で読むファイルの数（数百から数千）では問題にならない。
ルート自体の実体のパスは、呼び出しのたびではなく最初に一度だけ求めてキャッシュする。

警告は読む箇所ごとには出さない。解析の冒頭で `repofs.OutsideLinks(root)` がリポジトリを一度走査し（`.git` と `--out` の出力先は除く）、外を指すリンクのパスを返す。
`cmd/repowiki` がそれを一件ずつ警告する。読む箇所は `ErrOutside` のファイルを飛ばす。外を指すリンクで解析を止めると、リンクを一つ置くだけで生成が失敗するからである。ほかの読み取りの誤りは今までどおり解析を止める。要約に渡すソースの本文（`readSource`）は、外のファイルなら空にする。
警告にはリンク先のパスを含めない。リンク先は利用者の手元のパスで、ログを共有したときに漏れるからである。

### 3. ワークフローの固定

- 各 action は、今の major 版の最新のコミット SHA で固定し、行末に `# v4.4.0` のように版を書く。
  major 版を上げると挙動が変わりうるので、固定と更新を分ける。上げるのは Dependabot の提案を受けてからにする
- goreleaser 本体は `version: "v2.20.4"` のように完全な版で固定する
- `.github/dependabot.yml` で `github-actions` と `gomod` を週に一度確かめる。Dependabot は SHA で固定した action の更新も、版のコメントごと提案する
- release.yml の `actions/checkout` に `persist-credentials: false` を付ける。goreleaser は `GITHUB_TOKEN` を環境変数で受け取るので、`.git/config` にトークンを残す必要はない
- release.yml の権限は、ジョブの単位で `contents: write`、`id-token: write`、`attestations: write` にする。後ろの二つは attestation に要る

### 4. 脆弱性の検査

**選択肢:**

- (a) `golang/govulncheck-action` を使う — Pros: 一行で済む / Cons: action を一つ増やし、その中で Go を入れ直す
- (b) `govulncheck` を `go tool` で版を固定し、ci.yml で `go tool govulncheck ./...` を実行する ← 採用 —
  Pros: gitleaks と同じ管理のしかたで、手元でも同じ版で動く / Cons: go.mod の `require` に間接の依存が増える

**採用: (b)**。理由: 既存の gitleaks と揃い、Dependabot の `gomod` で版の更新も届く。
`tool` の依存は、`go install github.com/yito0000/repowiki/cmd/repowiki@latest` で入れる利用者のビルドには入らない。

ci.yml の Go は今のまま go.mod の版（1.27.0）を使う。`govulncheck` は標準ライブラリの脆弱性も報告するので、1.27.0 の既知の脆弱性で CI が落ちる。
これを避けるため、`govulncheck` のジョブだけは release.yml と同じく `1.27.x` の最新でビルドする。
ここで見たいのは、配布するバイナリと同じ条件での依存の脆弱性だからである。

### 5. 変更ごとの検査と定期の検査

| 検査 | 変更ごと（push、PR） | 定期（週に一度） | 見つけるもの |
| --- | --- | --- | --- |
| `govulncheck` | ci.yml | ci.yml の `schedule` | 依存と標準ライブラリの既知の脆弱性のうち、実際に呼んでいるもの |
| gitleaks | ci.yml | なし | コミットに入ったシークレットとメールアドレス |
| CodeQL | codeql.yml | codeql.yml の `schedule` | コードの脆弱性のパターン（パスの走査、コマンドの組み立てなど）と、ワークフローの危険な書き方 |
| Dependabot | なし | dependabot.yml | 依存と action の新しい版 |

定期の検査が要るのは、コードを変えなくても新しい脆弱性が公表されるからである。
`govulncheck` は公表済みの脆弱性のデータベースと照らすので、データベースが更新されれば、同じコードでも結果が変わる。
CodeQL もクエリが更新されるので、週に一度走らせる。gitleaks はコミットの内容だけを見るので、定期に走らせても結果は変わらない。

**gitleaks の CI の選択肢:**

- (a) `gitleaks/gitleaks-action` を使う — Pros: 一行で済む / Cons: 組織のアカウントではライセンスキーが要る。action を一つ増やす
- (b) `go tool gitleaks git` を ci.yml で実行する ← 採用 — Pros: pre-commit フックと同じ版と設定で動く / Cons: なし

**採用: (b)**。PR では `--log-opts` で PR のコミットの範囲だけを、push では push されたコミットの範囲だけを検査する。
共有の `.gitleaks.toml` を使う。個人固有のルール（`.gitleaks.local.toml`）は gitignore 済みで CI にはないので、手元のフックで守る。

**CodeQL:** public のリポジトリでは無料で使える。言語は `go` と `actions`（ワークフローの検査）にする。
ビルドは `build-mode: autobuild` で足りる。結果は Security タブの Code scanning に出て、PR には新しく入った警告だけが注釈で付く。

**通知:** 定期の検査が落ちたときは、GitHub の既定の通知（ワークフローの失敗のメール）で知る。Slack などへの通知は足さない。

### 6. build provenance の attestation

release.yml の goreleaser の後に `actions/attest-build-provenance` を置き、`dist/*.tar.gz`、`dist/*.zip`、`dist/checksums.txt` を対象にする。
利用者は `gh attestation verify <アーカイブ> --repo yito0000/repowiki` で、アーカイブがこのワークフローで作られたことを確かめられる。
README の Releases の説明にこの検証のコマンドを足す。

### LLM の呼び出し回数と費用への影響

- 外を指すシンボリックリンクがないリポジトリでは、呼び出しも入力もキャッシュキーも変わらない
- 外を指すシンボリックリンクがあるリポジトリでは、その文書の節やファイルの内容が入力から消えるので、関係する要約のキーが変わって作り直される

## Risks / Trade-offs

- [正当な `ftp:` などのリンクが HTML でリンクにならない] → 文字として残るので内容は失われない。必要になれば許す一覧に足す
- [リポジトリをシンボリックリンク経由で置いている（ルート自体がリンク）と、すべてが外と判定される] → ルートも `EvalSymlinks` で実体に直してから比べる。テストのケースに入れる
- [Windows ではシンボリックリンクの作成に権限が要り、テストが作れない] → リンクを作れなければ `t.Skip` する。CI の ubuntu で必ず動く
- [`govulncheck` が依存の新しい脆弱性で CI を突然落とす] → 落ちたら依存を上げる。それが検査の目的なので、許容する
- [SHA で固定した action が古くなる] → Dependabot の提案を週に一度受ける
