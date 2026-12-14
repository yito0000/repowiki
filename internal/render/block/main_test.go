package block

import (
	"fmt"
	"os"
	"runtime/metrics"
	"testing"
	"time"
)

// heapLimit は、このパッケージのテストが使ってよいヒープの上限。テストの入力は小さいので、超えたら暴走とみなす。
const heapLimit = 1 << 30

// TestMain は、ヒープが heapLimit を超えたらテストを失敗で終わらせる。
// ミューテーションテストで splitRow の i++ を i-- に変えると、ループが終わらずに文字列を書き足し続け、
// 数十秒でマシンのメモリを使い切って、同時に流している他のテストのビルドまで落とす。
// Gremlins のメモリの上限（--test-memory-limit）は Windows では効かないので、テストの側で止める。
func TestMain(m *testing.M) {
	go watchHeap()
	os.Exit(m.Run())
}

func watchHeap() {
	s := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	for range time.Tick(10 * time.Millisecond) {
		metrics.Read(s)
		if used := s[0].Value.Uint64(); used > heapLimit {
			fmt.Fprintf(os.Stderr, "heap reached %d bytes (limit %d); a test is probably stuck in a loop\n", used, heapLimit)
			os.Exit(1)
		}
	}
}
