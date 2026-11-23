// Package store は、設定ではないデータを汎用の読み込み関数で読む。
package store

import (
	"encoding/json"
	"os"
)

// Entry はキャッシュの一件。設定ではない。
type Entry struct {
	Blocks []string `json:"blocks"`
	Cost   float64  `json:"cost"`
}

// AppSettings はアプリケーションの設定。汎用の読み込み関数で読むが、名前から設定とわかる。
type AppSettings struct {
	Theme string `json:"theme"`
}

// Read はキャッシュと設定を読む。
func Read(path string) (Entry, AppSettings, error) {
	var e Entry
	var s AppSettings
	data, err := os.ReadFile(path)
	if err != nil {
		return e, s, err
	}
	if err := json.Unmarshal(data, &e); err != nil {
		return e, s, err
	}
	err = json.Unmarshal(data, &s)
	return e, s, err
}
