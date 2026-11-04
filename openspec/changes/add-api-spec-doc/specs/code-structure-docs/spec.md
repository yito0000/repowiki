# Spec Delta

## ADDED Requirements

### Requirement: 公開されない import による登録の注意点

公開されていないと判定された import による登録のエンドポイントがあれば、その外部パッケージを import しているパッケージのページの注意点の節に、登録されるがこのサーバでは公開されないことを、登録元のパッケージの doc コメントを根拠にして書かなければならない（SHALL）。

#### Scenario: 独自の ServeMux だけを使う

- **WHEN** `cmd/app` が `net/http/pprof` を import しているが、サーバには独自の `ServeMux` だけを渡している
- **THEN** `cmd/app` のパッケージのページの注意点に、`/debug/pprof/` が登録されるが公開されないことが書かれる
