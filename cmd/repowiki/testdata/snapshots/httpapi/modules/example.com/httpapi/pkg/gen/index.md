# example.com/httpapi/gen

モジュール [example.com/httpapi](../../index.md)、ディレクトリ [gen](../../../../../../gen)

Package gen holds the mocks of the API. #2: the body passes a string and an http.Handler to one call, as gomock does, but registers no endpoint.

## 公開 API

| 宣言 | 種類 | 概要 |
| --- | --- | --- |
| [`type Controller struct`](../../../../../../gen/mock_api.go#L13) | 型 | Controller stands in for gomock.Controller. |
| [`func (*Controller) Call(receiver any, method string, args ...any) []any`](../../../../../../gen/mock_api.go#L15) | メソッド |  |
| [`func (*Controller) RecordCallWithMethodType(receiver any, method string, methodType reflect.Type, args ...any) any`](../../../../../../gen/mock_api.go#L16) | メソッド |  |
| [`type MockHandler struct`](../../../../../../gen/mock_api.go#L21) | 型 | MockHandler is a mock of http.Handler. |
| [`func (m *MockHandler) EXPECT() *MockHandlerMockRecorder`](../../../../../../gen/mock_api.go#L37) | メソッド | EXPECT returns the recorder. |
| [`func (m *MockHandler) ServeHTTP(arg0 http.ResponseWriter, arg1 *http.Request)`](../../../../../../gen/mock_api.go#L40) | メソッド | ServeHTTP mocks the base method. |
| [`type MockHandlerMockRecorder struct`](../../../../../../gen/mock_api.go#L27) | 型 | MockHandlerMockRecorder is the mock recorder for MockHandler. |
| [`func (mr *MockHandlerMockRecorder) ServeHTTP(arg0, arg1 any) any`](../../../../../../gen/mock_api.go#L45) | メソッド | ServeHTTP indicates an expected call of ServeHTTP. |
| [`func NewMockHandler(ctrl *Controller) *MockHandler`](../../../../../../gen/mock_api.go#L30) | 関数 | NewMockHandler creates a new mock instance. |

## 依存先のパッケージ

| パッケージ | 種別 |
| --- | --- |
| `net/http` | 標準ライブラリ |
| `reflect` | 標準ライブラリ |

## ファイル

| ファイル | 行数 | 宣言 | 備考 |
| --- | --- | --- | --- |
| [mock_api.go](../../../../../../gen/mock_api.go#L1) | 47 | 9 | 生成コード |

## 生成コード

| ファイル | ツール | 生成の入力 | 再生成 |
| --- | --- | --- | --- |
| [mock_api.go](../../../../../../gen/mock_api.go#L1) | `MockGen` |  |  |
