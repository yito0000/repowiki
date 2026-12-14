# ユースケース

入口（HTTP のエンドポイント、CLI のコマンド、gRPC のメソッド、ほかの入口を持たない main）ごとに、静的な呼び出しグラフを辿った処理の流れ。点線の矢印は、インターフェースや関数の値を通した呼び出しで、実際に呼ばれるかを断定できない候補である。

## main（cmd/seed）

```mermaid
sequenceDiagram
  participant p0 as main（cmd/seed）
  participant p1 as seed.main
  participant p2 as context.Background
  participant p3 as sql.Open
  participant p4 as seed.Seeder.Run
  participant p5 as seed.Quiet.Helper
  participant p6 as seed.Quiet.Logf
  participant p7 as seed.T.Helper
  participant p8 as seed.T.Logf
  participant p9 as store.Store.AddCustomer
  participant p10 as sql.DB.ExecContext
  participant p11 as store.Store.AddOrder
  participant p12 as log.Fatal
  participant p13 as os.Getenv
  p0->>p1: main
  p1->>p2: Background
  p1->>p3: Open
  p1->>p4: Run
  p4-->>p5: Helper
  p4-->>p6: Logf
  p4-->>p7: Helper
  p4-->>p8: Logf
  p4->>p9: AddCustomer
  p9->>p10: ExecContext
  p4->>p11: AddOrder
  p11->>p10: ExecContext
  p1->>p12: Fatal
  p1->>p13: Getenv
```
