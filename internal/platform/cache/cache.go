// Package cache は要約の結果を、入力から計算したキーで解析対象のリポジトリの .repowiki/cache/ に保存する。
// 呼び出しごとに一つのファイルに書くので、生成が途中で止まっても書き込み済みの要約は壊れない。
package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/yito0000/repowiki/internal/platform/llm"
	"github.com/yito0000/repowiki/internal/platform/workspace"
)

// Missing は、欠けた要約を入力にしたことを表すキーの値。
const Missing = "missing"

// Key は部品を順に並べてハッシュを取り、16 進のキーを返す。部品の境界があいまいにならないよう長さも入れる。
func Key(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		var n [8]byte
		l := len(p)
		for i := range n {
			n[i] = byte(l >> (8 * i))
		}
		h.Write(n[:])
		h.Write([]byte(p))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Entry はキャッシュに保存する一つの要約。
type Entry struct {
	Blocks []llm.Block `json:"blocks"`
	Cost   float64     `json:"cost,omitempty"`
	// Raw は、ブロックの配列でない形（llm.Request の Schema）で返させた呼び出しの応答。
	Raw json.RawMessage `json:"raw,omitempty"`
}

// Store は .repowiki/cache/ を読み書きする。
type Store struct {
	// Repo は解析対象のリポジトリのルート。
	Repo string
}

func (s *Store) path(key string) string {
	return filepath.Join(workspace.CachePath(s.Repo), key[:2], key+".json")
}

// Get はキーの要約を読む。なければ ok は false。
func (s *Store) Get(key string) (Entry, bool, error) {
	var e Entry
	data, err := os.ReadFile(s.path(key))
	if errors.Is(err, os.ErrNotExist) {
		return e, false, nil
	}
	if err != nil {
		return e, false, err
	}
	if err := json.Unmarshal(data, &e); err != nil {
		return e, false, nil // 壊れたものはないものとして作り直す
	}
	return e, true, nil
}

// Has はキーの要約があるかを返す。
func (s *Store) Has(key string) bool {
	_, err := os.Stat(s.path(key))
	return err == nil
}

// Put はキーの要約を保存する。一時ファイルに書いてから置き換えるので、途中で止まっても壊れない。
func (s *Store) Put(key string, e Entry) error {
	if err := workspace.EnsureGitignore(s.Repo); err != nil {
		return err
	}
	p := s.path(key)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), ".tmp-")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), p)
}

// Manifest は前回の生成で使ったキーの記録。設定やモデルの変更でキャッシュが使えなくなった呼び出しを数えるのに使う。
type Manifest struct {
	// Common は全キーに共通の部品のハッシュ。
	Common string `json:"common"`
	// Tasks は呼び出しの識別子ごとの、共通の部品を除いた入力のハッシュ。
	Tasks map[string]string `json:"tasks"`
}

const manifestName = "manifest.json"

// ReadManifest は前回の記録を読む。なければ nil を返す。
func (s *Store) ReadManifest() *Manifest {
	data, err := os.ReadFile(filepath.Join(workspace.CachePath(s.Repo), manifestName))
	if err != nil {
		return nil
	}
	var m Manifest
	if json.Unmarshal(data, &m) != nil {
		return nil
	}
	return &m
}

// WriteManifest は今回の記録を書く。
func (s *Store) WriteManifest(m *Manifest) error {
	if err := workspace.EnsureGitignore(s.Repo); err != nil {
		return err
	}
	p := filepath.Join(workspace.CachePath(s.Repo), manifestName)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}
