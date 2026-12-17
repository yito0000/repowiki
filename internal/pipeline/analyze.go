package pipeline

import (
	"context"

	"github.com/yito0000/repowiki/internal/analyze/apidef"
	"github.com/yito0000/repowiki/internal/analyze/ci"
	"github.com/yito0000/repowiki/internal/analyze/docs"
	"github.com/yito0000/repowiki/internal/analyze/golang"
	"github.com/yito0000/repowiki/internal/analyze/infra"
	sqlanalyze "github.com/yito0000/repowiki/internal/analyze/sql"
	vcsanalyze "github.com/yito0000/repowiki/internal/analyze/vcs"
	"github.com/yito0000/repowiki/internal/platform/config"
	"github.com/yito0000/repowiki/internal/platform/repofs"
)

// analysis は解析の結果。構造グラフは Result.Graph にまとめて入る。
type analysis struct {
	*golang.Result
	// Schema はテーブルを組み立てたスキーマの出どころ。
	Schema sqlanalyze.Result
}

// analyze は工程 1（解析）である。generate と check で共通の規則でリポジトリを読み、構造グラフを作る。
func analyze(ctx context.Context, repo, out string, cfg config.Config, cg golang.CallGraphMode, warn func(string)) (*analysis, error) {
	// 実体がリポジトリの外にあるファイルは、どの解析も読まない（repofs.ReadFile）。ここで一度だけ警告する。
	// リンク先は利用者の手元のパスなので、警告には含めない
	links, err := repofs.OutsideLinks(repo, []string{out})
	if err != nil {
		return nil, err
	}
	for _, l := range links {
		warn(l + " is a symbolic link to outside the repository; it is not read")
	}
	gres, err := golang.Analyze(ctx, golang.Options{RepoRoot: repo, OutDir: out, GOOS: cfg.GOOS, GOARCH: cfg.GOARCH, Warn: warn, CallGraph: cg})
	if err != nil {
		return nil, err
	}
	res := &analysis{Result: gres}
	if err := ci.Analyze(repo, res.Graph, warn); err != nil {
		return nil, err
	}
	if _, err := vcsanalyze.Analyze(ctx, repo, res.Graph, warn); err != nil {
		return nil, err
	}
	if err := docs.Analyze(repo, out, res.Graph); err != nil {
		return nil, err
	}
	if err := infra.Analyze(repo, out, res.Graph, warn); err != nil {
		return nil, err
	}
	// API 定義はエンドポイントと gRPC のサービスに結ぶので、Go の解析の後に読む
	if err := apidef.Analyze(repo, out, res.Graph, warn); err != nil {
		return nil, err
	}
	// テーブルは Go の型を読んだ後に組み立てる。ORM のモデルと sqlc の生成型を結ぶため
	if res.Schema, err = sqlanalyze.Analyze(sqlanalyze.Options{RepoRoot: repo, OutDir: out}, res.Graph); err != nil {
		return nil, err
	}
	return res, nil
}
