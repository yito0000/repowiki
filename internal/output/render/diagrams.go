package render

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"sort"

	"github.com/yito0000/repowiki/internal/output/render/mermaid"
)

// DiagramsFileName は図の補助データの、出力先からのパス。
const DiagramsFileName = ".diagrams.json"

// Diagrams は .diagrams.json の中身。図のブロックごとの記録を持つ。
// Markdown のページと .evidence.json は変えず、閲覧用の HTML が図のノードとノード ID を結ぶためだけに使う。
type Diagrams struct {
	Version  int             `json:"version"`
	Diagrams []DiagramRecord `json:"diagrams"`
}

// DiagramRecord は一つの図のブロックの記録。Hash は .evidence.json と同じ、正規化後の本文のハッシュ。
type DiagramRecord struct {
	Page string `json:"page"`
	Hash string `json:"hash"`
	mermaid.Diagram
}

// Marshal は、ページのパスとハッシュの順に並べて決定的に直列化する。図がなければ空の一覧を書く。
func (d *Diagrams) Marshal() ([]byte, error) {
	out := Diagrams{Version: d.Version, Diagrams: append([]DiagramRecord{}, d.Diagrams...)}
	sort.SliceStable(out.Diagrams, func(i, j int) bool {
		if out.Diagrams[i].Page != out.Diagrams[j].Page {
			return out.Diagrams[i].Page < out.Diagrams[j].Page
		}
		return out.Diagrams[i].Hash < out.Diagrams[j].Hash
	})
	for i := range out.Diagrams {
		if out.Diagrams[i].Nodes == nil {
			out.Diagrams[i].Nodes = []mermaid.DiagramNode{}
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ReadDiagrams は出力先の .diagrams.json を読む。ファイルがなければ nil を返す。
func ReadDiagrams(outDir string) (*Diagrams, error) {
	data, err := os.ReadFile(outDir + string(os.PathSeparator) + DiagramsFileName)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var d Diagrams
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, err
	}
	return &d, nil
}

// Find はページとハッシュから図の記録を引く。
func (d *Diagrams) Find(page, hash string) (DiagramRecord, bool) {
	if d == nil {
		return DiagramRecord{}, false
	}
	for _, r := range d.Diagrams {
		if r.Page == page && r.Hash == hash {
			return r, true
		}
	}
	return DiagramRecord{}, false
}

// Full は記録のすべての行から図の記述を組み立てる。ページの図のコードブロックの中身（末尾の改行を除く）と一致する。
func (r DiagramRecord) Full() string {
	if len(r.Lines) == 0 {
		return ""
	}
	return trimNewline(mermaid.Join(r.Lines))
}

// Neighborhood は、残す図の中の名前の集合から近傍の記述を組み立てる。viewer.js の近傍の描き直しの規則の基準。
func (r DiagramRecord) Neighborhood(keep map[string]bool) string {
	lines := r.Select(keep)
	if len(lines) == 0 {
		return ""
	}
	return trimNewline(mermaid.Join(lines))
}

func trimNewline(s string) string {
	for len(s) > 0 && s[len(s)-1] == '\n' {
		s = s[:len(s)-1]
	}
	return s
}
