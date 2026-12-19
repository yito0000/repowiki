package pipeline

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/generate/reference"
	"github.com/yito0000/repowiki/internal/output/render"
	"github.com/yito0000/repowiki/internal/output/verify"
	"github.com/yito0000/repowiki/internal/platform/config"
	"github.com/yito0000/repowiki/internal/platform/vcs"
)

// CheckRequest は check の入力である。
type CheckRequest struct {
	// Repo と Out は、利用者が指定したままのリポジトリと wiki の出力先のパス。
	Repo, Out string
	// GOOS と GOARCH は、指定されていれば設定ファイルの値より優先する。nil は指定なし。
	GOOS, GOARCH *string
	Warn         func(string)
}

// Validate はフラグの値を確かめる。
func (r CheckRequest) Validate() error {
	for _, v := range []struct {
		flag     string
		val      *string
		validate func(string) error
	}{{"goos", r.GOOS, config.ValidateGOOS}, {"goarch", r.GOARCH, config.ValidateGOARCH}} {
		if v.val == nil {
			continue
		}
		if err := v.validate(*v.val); err != nil {
			return &UsageError{Flag: v.flag, Err: err}
		}
	}
	return nil
}

// Check は工程 11（根拠検査）である。生成済みの wiki を、今のリポジトリを解析した構造グラフに照らして検査する。
func Check(ctx context.Context, req CheckRequest) (*verify.Result, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	repo, out, err := absPaths(req.Repo, req.Out)
	if err != nil {
		return nil, err
	}
	ev, err := render.ReadEvidence(filepath.Join(out, render.EvidenceFileName))
	if errors.Is(err, os.ErrNotExist) {
		return nil, &UsageError{Err: fmt.Errorf("%s has no %s; run repowiki generate first", req.Out, render.EvidenceFileName)}
	}
	if err != nil {
		return nil, &UsageError{Err: err}
	}
	cfg, warns, err := config.Load(repo)
	if err != nil {
		return nil, &UsageError{Err: err}
	}
	for _, w := range warns {
		req.Warn(w)
	}
	if req.GOOS != nil {
		cfg.GOOS = *req.GOOS
	}
	if req.GOARCH != nil {
		cfg.GOARCH = *req.GOARCH
	}
	res, err := analyze(ctx, repo, out, cfg, golang.CallGraphVTA, req.Warn)
	if err != nil {
		return nil, err
	}
	pages := map[string]string{}
	for _, p := range ev.Pages() {
		if data, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(p))); err == nil {
			pages[p] = string(data)
		}
	}
	feats, err := reference.Load(repo)
	if err != nil {
		return nil, &UsageError{Err: err}
	}
	excluded := reference.Expand(res.Graph, feats).Excluded
	result, err := verify.Check(verify.Input{Evidence: ev, Pages: pages, Graph: res.Graph, GoVersion: res.GoVersion, HasTags: vcs.HasTags(ctx, repo), Excluded: excluded})
	if err != nil {
		return nil, err
	}
	return result, nil
}
