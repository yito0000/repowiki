# ビジネスロジック

ユースケースの途中で適用される規則。ドメインの型のメソッドと、ドメインの型を引数に取る関数のうち、分岐か検証を持つものから LLM が選んだ。

## order.Order.Validate

明細のない注文は受け付けない。

根拠の関数 [`Order.Validate`](order/order.go)

### この規則を通るユースケース

- [POST /orders](design/usecases.md#post-orders)

- [PUT /orders/{id}](design/usecases.md#put-ordersid)
