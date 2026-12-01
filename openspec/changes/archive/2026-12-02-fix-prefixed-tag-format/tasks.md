# Tasks

## 1. バージョニングの節

- [x] 1.1 `internal/designdoc/release.go` に、タグを四つの形に分類する関数を足す。完了の判定：1.4 のテストが通る
- [x] 1.2 `internal/designdoc/release.go` のバージョニングの節を更新し、形ごとの件数と、接頭辞のないタグの新しい順の一覧を書く。完了の判定：1.4 のテストが通る
- [x] 1.3 `internal/designdoc/release.go` のバージョニングの節を更新し、接頭辞ごとの件数、最新のタグ、対応するモジュールの表を書く。完了の判定：1.4 のテストが通る
- [x] 1.4 `internal/designdoc/release_test.go` にテストを足す。完了の判定：`go test ./internal/designdoc/...` が通る
  - issue 4 のタグで、`v1.2.3` の形が 1 件、接頭辞付きが 3 件になり、`app` と `worker` の行が載る
  - `v1.0.0`、`1.1.0`、`v1`、`nightly` が、1 件、1 件、そのほか 2 件になる
  - `v1.0.0+build` と `v1.0.0-rc.1` が `v1.2.3` の形に入る
  - `tools/v1.2.0` の行に `tools/` のモジュールのパスが載る
  - `tools/1.2.0` だけなら、`tools/` にモジュールがあってもモジュールの列が空になる
  - `a/b/v1.0.0` の接頭辞が `a/b` になる
  - `release/summer` がそのほかに入る
  - 接頭辞付きのタグだけのリポジトリで、新しい順の一覧を書かない
  - 既存の `TestRelease_Versioning` の文言が変わらない
- [x] 1.5 `README.md` の「モジュールごとの分割」に、判定に使うタグの形を足す。完了の判定：目視

## 2. テストの確認

- [x] 2.1 `go vet ./...` を実行する。完了の判定：何も報告されない
- [x] 2.2 `go test ./...` を実行する。完了の判定：すべてのパッケージが `ok` になる
- [x] 2.3 issue 4 の再現手順のリポジトリで `generate --no-llm` を実行する。完了の判定：`design/release.md` が issue の期待する結果と合う
- [x] 2.4 `go run ./cmd/repowiki generate . --out <一時ディレクトリ> --no-llm` で自分自身を生成する。完了の判定：終了コード 0
