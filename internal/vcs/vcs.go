// Package vcs は解析したコミットについて、git から最小限の情報を読む。
package vcs

import (
	"context"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Info は解析したコミットの情報。git のリポジトリでなければ空になる。
type Info struct {
	// Tags は HEAD に付いたタグ。
	Tags []string
	// Commit は HEAD のコミットのハッシュ。
	Commit string
	// CommitTime は HEAD のコミット日時（UTC）。
	CommitTime time.Time
}

// Read は dir を含む git のリポジトリから HEAD の情報を読む。読めなければ空の Info を返す。
func Read(ctx context.Context, dir string) Info {
	var info Info
	if out, err := git(ctx, dir, "tag", "--points-at", "HEAD"); err == nil {
		for _, t := range strings.Fields(out) {
			info.Tags = append(info.Tags, t)
		}
		sort.Strings(info.Tags)
	}
	if out, err := git(ctx, dir, "log", "-1", "--format=%H %ct"); err == nil {
		if hash, ts, ok := strings.Cut(strings.TrimSpace(out), " "); ok {
			if sec, err := strconv.ParseInt(ts, 10, 64); err == nil {
				info.Commit = hash
				info.CommitTime = time.Unix(sec, 0).UTC()
			}
		}
	}
	return info
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.Output()
	return string(out), err
}

// HasTags はクローンにタグが一つでもあるかを返す。git のリポジトリでなければ false を返す。
func HasTags(ctx context.Context, dir string) bool {
	out, err := git(ctx, dir, "tag", "--list")
	return err == nil && strings.TrimSpace(out) != ""
}
