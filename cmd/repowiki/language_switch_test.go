package main

import (
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestLanguageSwitch は、生成済みの wiki の language を変えて生成し直すと、初めからその言語で生成したものと同じになり、
// 前の言語の文言がページにも HTML にも残らないことを確かめる。
func TestLanguageSwitch(t *testing.T) {
	fakeLLM(t, nil)
	repo := serviceRepo(t)
	out, site := filepath.Join(repo, "wiki"), filepath.Join(repo, "site")
	run := func(args ...string) {
		t.Helper()
		if code, stdout, stderr := runCLI(args...); code != 0 {
			t.Fatalf("%v: exit %d: %s%s", args, code, stdout, stderr)
		}
	}
	generate := func(language string) map[string]string {
		t.Helper()
		writeFiles(t, repo, map[string]string{".repowiki/config.yaml": "language: " + language + "\n"})
		run("generate", repo, "--out", out)
		run("check", repo, "--out", out)
		run("html", repo, "--out", out, "--dest", site)
		return snapshot(t, out)
	}
	ja := generate("ja")

	en := generate("en")
	reportJapanese(t, "wiki", en)
	pages := map[string]string{}
	for name, text := range snapshot(t, site) {
		if path.Ext(name) == ".html" || path.Base(name) == ".repowiki-html" {
			pages[name] = text
		}
	}
	reportJapanese(t, "site", pages)
	if err := os.RemoveAll(out); err != nil {
		t.Fatal(err)
	}
	reportDifference(t, "switched to en", en, generate("en"))

	reportDifference(t, "switched back to ja", generate("ja"), ja)
}

func reportDifference(t *testing.T, name string, got, want map[string]string) {
	t.Helper()
	if maps.Equal(got, want) {
		return
	}
	for _, p := range sortedKeys(want) {
		if got[p] != want[p] {
			t.Errorf("%s: %s differs from a fresh wiki:\n%s\nwant:\n%s", name, p, got[p], want[p])
		}
	}
	for _, p := range sortedKeys(got) {
		if _, ok := want[p]; !ok {
			t.Errorf("%s: %s is left over", name, p)
		}
	}
}

var (
	hrefAttr = regexp.MustCompile(`href="([^"#:]*)#([^"]+)"`)
	idAttr   = regexp.MustCompile(` id="([^"]+)"`)
)

// TestLanguageAnchors は、見出しから作るアンカーへのリンクが、どちらの言語でも、あるページのある見出しを指すことを確かめる。
func TestLanguageAnchors(t *testing.T) {
	for _, lang := range []string{"ja", "en"} {
		t.Run(lang, func(t *testing.T) {
			fakeLLM(t, nil)
			repo := serviceRepo(t)
			writeFiles(t, repo, map[string]string{".repowiki/config.yaml": "language: " + lang + "\n"})
			out, site := filepath.Join(repo, "wiki"), filepath.Join(repo, "site")
			for _, args := range [][]string{{"generate", repo, "--out", out}, {"html", repo, "--out", out, "--dest", site}} {
				if code, _, stderr := runCLI(args...); code != 0 {
					t.Fatalf("%v: exit %d: %s", args, code, stderr)
				}
			}
			files := snapshot(t, site)
			ids := map[string]bool{}
			for name, html := range files {
				for _, m := range idAttr.FindAllStringSubmatch(html, -1) {
					ids[name+"#"+m[1]] = true
				}
			}
			across := 0
			for name, html := range files {
				if path.Ext(name) != ".html" {
					continue
				}
				for _, m := range hrefAttr.FindAllStringSubmatch(html, -1) {
					target := name
					if m[1] != "" {
						target = path.Join(path.Dir(name), m[1])
					}
					if strings.HasPrefix(target, "..") || path.Ext(target) != ".html" {
						continue // ソースの行へのリンク
					}
					if target != name {
						across++
					}
					if !ids[target+"#"+m[2]] {
						t.Errorf("%s links to %s#%s, which does not exist", name, target, m[2])
					}
				}
			}
			if across == 0 {
				t.Error("no link to a heading of another page was checked")
			}
		})
	}
}
