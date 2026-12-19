# example.com/httpapi/gen

Module [example.com/httpapi](../../index.md), directory [gen](../../../../../../gen)

Package gen holds the mocks of the API. #2: the body passes a string and an http.Handler to one call, as gomock does, but registers no endpoint.

## Public API

| Declaration | Kind | Overview |
| --- | --- | --- |
| [`type Controller struct`](../../../../../../gen/mock_api.go#L13) | Type | Controller stands in for gomock.Controller. |
| [`func (*Controller) Call(receiver any, method string, args ...any) []any`](../../../../../../gen/mock_api.go#L15) | Method |  |
| [`func (*Controller) RecordCallWithMethodType(receiver any, method string, methodType reflect.Type, args ...any) any`](../../../../../../gen/mock_api.go#L16) | Method |  |
| [`type MockHandler struct`](../../../../../../gen/mock_api.go#L21) | Type | MockHandler is a mock of http.Handler. |
| [`func (m *MockHandler) EXPECT() *MockHandlerMockRecorder`](../../../../../../gen/mock_api.go#L37) | Method | EXPECT returns the recorder. |
| [`func (m *MockHandler) ServeHTTP(arg0 http.ResponseWriter, arg1 *http.Request)`](../../../../../../gen/mock_api.go#L40) | Method | ServeHTTP mocks the base method. |
| [`type MockHandlerMockRecorder struct`](../../../../../../gen/mock_api.go#L27) | Type | MockHandlerMockRecorder is the mock recorder for MockHandler. |
| [`func (mr *MockHandlerMockRecorder) ServeHTTP(arg0, arg1 any) any`](../../../../../../gen/mock_api.go#L45) | Method | ServeHTTP indicates an expected call of ServeHTTP. |
| [`func NewMockHandler(ctrl *Controller) *MockHandler`](../../../../../../gen/mock_api.go#L30) | Function | NewMockHandler creates a new mock instance. |

## Imported packages

| Package | Origin |
| --- | --- |
| `net/http` | Standard library |
| `reflect` | Standard library |

## Files

| File | Lines | Declarations | Remarks |
| --- | --- | --- | --- |
| [mock_api.go](../../../../../../gen/mock_api.go#L1) | 47 | 9 | Generated code |

## Generated code

| File | Tool | Generated from | Regenerate with |
| --- | --- | --- | --- |
| [mock_api.go](../../../../../../gen/mock_api.go#L1) | `MockGen` |  |  |
