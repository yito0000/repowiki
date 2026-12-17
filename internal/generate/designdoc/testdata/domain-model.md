# ドメインモデル

ドメインの中心となる型と、型のあいだの参照の関係。型は、静的に絞った候補から LLM が選び、`.repowiki/domain.yaml` に固定している。

## クラス図

```mermaid
classDiagram
  class c0["Customer"]
  class c1["Order"]
  c1 --> c0 : Customer
```

実線の矢印はフィールド、ひし形は埋め込み、点線の矢印はメソッドの引数か戻り値での参照を表す。

## 型

### Customer

パッケージ `example.com/shop/order`、定義 [order/order.go](order/order.go)

### Order

パッケージ `example.com/shop/order`、定義 [order/order.go](order/order.go)

顧客が出した一回の注文。

- 参照する型：`Customer`

- 対応するテーブル：[`public.orders`](design/database.md)
