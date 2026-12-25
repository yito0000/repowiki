// Command filesummary は、ファイル要約（KindFile）の品質を評価する。
//
// 使い方（リポジトリのルートで流す）：
//
//	go run ./scripts/eval/filesummary cases -commit <sha> [-n 40] [-seed 1]  # 入力を選び、一覧を書く（LLM は呼ばない）
//	go run ./scripts/eval/filesummary selftest                              # 判定役が、仕込んだ誤りを見つけるかを確かめる
//	go run ./scripts/eval/filesummary run [-variant v1 -model <モデル>] [-reps 2] [-only <id>,...]
//	go run ./scripts/eval/filesummary stability [-variant v1]                # 保存した要約を採点し直し、判定の揺れを見る
//	go run ./scripts/eval/filesummary summary baseline v1                   # 集計と、baseline との差
//
// 結果は .claude/hillclimb/filesummary/<variant>/ に書く。途中で止まっても、同じコマンドで続きから流せる。
// 手元の claude のログインを使う。go test からは呼ばれない。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"github.com/yito0000/repowiki/internal/platform/config"
)

const (
	casesFile = "scripts/eval/filesummary/cases.json"
	flowDir   = ".claude/hillclimb/filesummary"
)

const usage = "usage: go run ./scripts/eval/filesummary cases|selftest|run|stability|summary [flags]"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	args := os.Args[2:]
	if os.Args[1] == teeCommand && len(args) > 0 {
		os.Exit(runTee(args[0], args[1:]))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var err error
	switch os.Args[1] {
	case "cases":
		err = runCases(ctx, args)
	case "selftest":
		err = runSelftest(ctx, args)
	case "stability":
		err = runStability(ctx, args)
	case "run":
		err = runEval(ctx, args)
	case "summary":
		err = runSummary(args)
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runCases(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("cases", flag.ExitOnError)
	commit := fs.String("commit", "", "full SHA of the commit whose sources are summarized")
	n := fs.Int("n", 40, "number of cases")
	seed := fs.Uint64("seed", 1, "seed of the random selection")
	fs.Parse(args)
	if len(*commit) != 40 {
		return fmt.Errorf("-commit must be a full SHA")
	}
	src, err := os.MkdirTemp("", "filesummary-src-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(src)
	if err := checkout(ctx, ".", *commit, src); err != nil {
		return err
	}
	store, err := os.MkdirTemp("", "filesummary-store-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(store)
	reqs, err := Capture(ctx, src, config.DefaultSummaryModel, "en", store)
	if err != nil {
		return err
	}
	if *n > len(reqs) {
		return fmt.Errorf("-n %d is more than the %d calls", *n, len(reqs))
	}
	cs := CaseSet{Commit: *commit, Language: "en", Seed: *seed, Cases: selectCases(reqs, *n, *seed)}
	if err := writeCases(casesFile, cs); err != nil {
		return err
	}
	if err := writeInputs(flowDir, "../../..", cs, reqs); err != nil {
		return err
	}
	fmt.Printf("%d of %d calls selected\n", len(cs.Cases), len(reqs))
	return nil
}
