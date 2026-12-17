// Package pipeline は generate と check の手順を、処理の流れ（docs/design/pipeline.md）の工程の順に呼ぶ。
// フラグの読み取りと、結果や警告の表示は cmd/repowiki が受け持つ。
package pipeline

import (
	"errors"
	"path/filepath"
)

// フラグを指定せず、設定ファイルにも書かれていないときの値。
const (
	DefaultConcurrency = 4
	DefaultUsageLimit  = 50
	DefaultCallGraph   = "vta"
)

// UsageError は、入力（フラグ、設定ファイル、.repowiki/ の一覧）の誤りで始められなかったことを表す。
type UsageError struct {
	// Flag は誤ったフラグの名前。フラグの誤りでなければ空。
	Flag string
	Err  error
}

func (e *UsageError) Error() string {
	if e.Flag != "" {
		return "--" + e.Flag + ": " + e.Err.Error()
	}
	return e.Err.Error()
}

func (e *UsageError) Unwrap() error { return e.Err }

// 理由を Warn で伝え終えてから止まったことを表す。呼び出し側はこれ以上の文を出さない。
var (
	// ErrUsageLimit は、LLM の利用上限で止まったこと。ページは書き出していない。
	ErrUsageLimit = errors.New("stopped at the usage limit")
	// ErrLLMFailed は、LLM の工程が失敗して、ページを書き出せなかったこと。
	ErrLLMFailed = errors.New("the LLM stage failed")
)

// absPaths は、利用者が指定したリポジトリと出力先のパスを絶対パスにする。
func absPaths(repo, out string) (string, string, error) {
	r, err := filepath.Abs(repo)
	if err != nil {
		return "", "", err
	}
	o, err := filepath.Abs(out)
	if err != nil {
		return "", "", err
	}
	return r, o, nil
}
