package render

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/platform/i18n"
)

// EvidenceFileName は出力先の直下に置く根拠の一覧のファイル名。
const EvidenceFileName = ".evidence.json"

// Evidence は .evidence.json の内容。
type Evidence struct {
	Version   int    `json:"version"`
	Repowiki  string `json:"repowiki"`
	GoVersion string `json:"goVersion"`
	// Language はページの固定の文言の言語（ja か en）。空なら、言語を記録していなかった版が日本語で書いたもの。
	Language string          `json:"language,omitempty"`
	Blocks   []EvidenceBlock `json:"blocks"`
}

// Lang はページの固定の文言の言語を返す。
func (e *Evidence) Lang() i18n.Lang {
	if e.Language == "" {
		return i18n.Ja
	}
	return i18n.Of(e.Language)
}

// EvidenceBlock は一つのブロックの記録。ページのパスと本文のハッシュで識別する。
type EvidenceBlock struct {
	Page     string `json:"page"`
	Hash     string `json:"hash"`
	Basis    string `json:"basis,omitempty"`
	Evidence []Ref  `json:"evidence,omitempty"`
}

// Ref は根拠のノードと、生成時の版と位置。
type Ref struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
}

// Marshal は決定的なバイト列に直列化する。ブロックはページのパス、本文のハッシュの順に並べる。
func (e *Evidence) Marshal() ([]byte, error) {
	blocks := append([]EvidenceBlock(nil), e.Blocks...)
	keys := make([]string, len(blocks))
	for i, b := range blocks {
		k, _ := json.Marshal(b)
		keys[i] = string(k)
	}
	idx := make([]int, len(blocks))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(i, j int) bool {
		a, b := blocks[idx[i]], blocks[idx[j]]
		if a.Page != b.Page {
			return a.Page < b.Page
		}
		if a.Hash != b.Hash {
			return a.Hash < b.Hash
		}
		return keys[idx[i]] < keys[idx[j]]
	})
	sorted := make([]EvidenceBlock, len(blocks))
	for i, k := range idx {
		sorted[i] = blocks[k]
	}
	c := *e
	c.Blocks = sorted
	if c.Blocks == nil {
		c.Blocks = []EvidenceBlock{}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(&c); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Pages は記録されているページのパスを返す。
func (e *Evidence) Pages() []string {
	seen := map[string]bool{}
	var out []string
	for _, b := range e.Blocks {
		if !seen[b.Page] && strings.HasSuffix(b.Page, ".md") {
			seen[b.Page] = true
			out = append(out, b.Page)
		}
	}
	sort.Strings(out)
	return out
}

// ReadEvidence は .evidence.json を読む。ファイルがなければ os.ErrNotExist を包んだエラーを返す。
func ReadEvidence(path string) (*Evidence, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var ev Evidence
	if err := json.Unmarshal(data, &ev); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &ev, nil
}
