package ci

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/repofs"
)

// skipDirs は、ビルドの設定と文書を探すときに降りないディレクトリ。
var skipDirs = map[string]bool{"vendor": true, "testdata": true, "node_modules": true}

// SkipDir は、リポジトリを歩くときに降りないディレクトリかを返す。隠しディレクトリ、vendor、testdata、node_modules。
func SkipDir(name string) bool {
	return skipDirs[name] || (strings.HasPrefix(name, ".") && name != ".")
}

// buildFiles はリポジトリから読んだビルドの設定。
type buildFiles struct {
	// makefiles は Makefile のあるディレクトリ（ルートは "."）ごとの Makefile。
	makefiles   map[string]*makefile
	dockerfiles map[string]*dockerfile
	// releases は GoReleaser の設定のパス。
	releases []string
}

// analyzeBuild はリポジトリの Makefile、Dockerfile、GoReleaser の設定を読み、g にノードと辺を足す。
func analyzeBuild(repoRoot string, g *graph.Graph, warn func(string)) (*buildFiles, error) {
	bf := &buildFiles{makefiles: map[string]*makefile{}, dockerfiles: map[string]*dockerfile{}}
	var rels []string
	err := filepath.WalkDir(repoRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrPermission) || (p == repoRoot && errors.Is(err, fs.ErrNotExist)) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			if p != repoRoot && SkipDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		if isMakefile(name) || isDockerfile(name) || isGoReleaserConfig(name) {
			rel, _ := filepath.Rel(repoRoot, p)
			rels = append(rels, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(rels)
	for _, rel := range rels {
		data, err := repofs.ReadFile(repoRoot, rel)
		if errors.Is(err, repofs.ErrOutside) {
			continue // 外を指すリンクは読まない。警告は cmd/repowiki がまとめて出す
		}
		if err != nil {
			return nil, err
		}
		name := path.Base(rel)
		switch {
		case isMakefile(name):
			dir := path.Dir(rel)
			if _, dup := bf.makefiles[dir]; dup {
				continue // make は GNUmakefile、makefile、Makefile の順に最初の一つだけを読む
			}
			mf := parseMakefile(rel, data)
			if err := addAll(g, mf.targets, mf.edges); err != nil {
				return nil, err
			}
			bf.makefiles[dir] = mf
		case isDockerfile(name):
			df := parseDockerfile(rel, data)
			if len(df.stages) == 0 {
				continue
			}
			if err := addAll(g, df.stages, df.edges); err != nil {
				return nil, err
			}
			bf.dockerfiles[rel] = df
		case isGoReleaserConfig(name):
			n, err := parseGoReleaser(rel, data)
			if err != nil {
				warn(fmt.Sprintf("%s: %v; the GoReleaser configuration is skipped", rel, err))
				continue
			}
			if err := g.AddNode(n); err != nil {
				return nil, err
			}
			bf.releases = append(bf.releases, rel)
		}
	}
	return bf, nil
}

func addAll(g *graph.Graph, nodes []graph.Node, edges []graph.Edge) error {
	for _, n := range nodes {
		if err := g.AddNode(n); err != nil {
			return err
		}
	}
	for _, e := range edges {
		g.AddEdge(e)
	}
	return nil
}

// linkSteps は、ステップから、そのステップが呼ぶ Makefile のターゲット、Dockerfile のステージ、GoReleaser の設定への辺を張る。
func (bf *buildFiles) linkSteps(g *graph.Graph) {
	for _, s := range g.NodesOfKind(graph.KindStep) {
		sd, ok := graph.Data[*graph.StepData](s)
		if !ok {
			continue
		}
		for _, to := range bf.invoked(sd) {
			g.AddEdge(graph.Edge{From: s.ID, To: to, Kind: graph.EdgeInvokes})
		}
	}
}

// invoked はステップが呼ぶビルドの設定のノード ID を返す。
func (bf *buildFiles) invoked(sd *graph.StepData) []string {
	var out []string
	switch sd.Uses {
	case "goreleaser/goreleaser-action":
		if r := bf.release(configFlag(strings.Fields(sd.With["args"]))); r != "" {
			out = append(out, r)
		}
	case "docker/build-push-action":
		ctx := sd.With["context"]
		if ctx == "" || strings.Contains(ctx, "${{") {
			ctx = "."
		}
		file := sd.With["file"]
		if file == "" {
			file = path.Join(ctx, "Dockerfile")
		}
		if id := bf.stage(file, sd.With["target"]); id != "" {
			out = append(out, id)
		}
	}
	for _, c := range ParseCommands(sd.Run) {
		switch c.Tool {
		case "make":
			mf := bf.makefiles[path.Clean(c.Dir)]
			if c.File != "" {
				mf = nil
				for _, m := range bf.makefiles {
					if m.rel == path.Clean(path.Join(c.Dir, c.File)) {
						mf = m
					}
				}
			}
			if mf == nil {
				continue
			}
			targets := c.Targets
			if len(targets) == 0 && len(mf.targets) > 0 {
				targets = []string{mf.targets[0].Name} // 引数なしの make は最初のターゲットを作る
			}
			for _, t := range targets {
				if mf.names[t] {
					out = append(out, graph.MakeTargetID(mf.rel, t))
				}
			}
		case "docker":
			if id := bf.stage(c.File, c.Target); id != "" {
				out = append(out, id)
			}
		case GoReleaser:
			if r := bf.release(c.File); r != "" {
				out = append(out, r)
			}
		}
	}
	return out
}

// stage は Dockerfile のステージの ID を返す。target が空なら最終ステージ。
func (bf *buildFiles) stage(file, target string) string {
	df := bf.dockerfiles[path.Clean(strings.TrimPrefix(file, "./"))]
	if df == nil {
		return ""
	}
	if target == "" {
		return df.final
	}
	return df.byName[target]
}

// release は GoReleaser の設定の ID を返す。config が空なら、ルートの既定の名前の設定。
func (bf *buildFiles) release(config string) string {
	if config != "" {
		c := path.Clean(strings.TrimPrefix(config, "./"))
		if contains(bf.releases, c) {
			return graph.ReleaseTargetID(c)
		}
		return ""
	}
	for _, name := range goreleaserFiles {
		if contains(bf.releases, name) {
			return graph.ReleaseTargetID(name)
		}
	}
	return ""
}

// Command はステップの run から読み取った、ビルドの道具の呼び出し。
type Command struct {
	// Tool は make、docker、goreleaser のいずれか。
	Tool string
	// Text は呼び出しの行（前後の空白を除く）。
	Text string
	// Dir は make の -C で移るディレクトリ（ルートは "."）。
	Dir string
	// File は make の -f、docker build の -f（なければ文脈のディレクトリの Dockerfile）、goreleaser の --config。
	File string
	// Targets は make のターゲット。Unresolved は変数を含み、特定できなかったターゲット。
	Targets    []string
	Unresolved []string
	// Target は docker build の --target。
	Target string
}

// ParseCommands はシェルのコマンドの列から、make、docker build、goreleaser の呼び出しを取り出す。
// 変数の展開はせず、$ を含む引数は特定できないものとして扱う。
func ParseCommands(run string) []Command {
	var out []Command
	run = strings.ReplaceAll(run, "\\\n", " ")
	for _, line := range strings.Split(run, "\n") {
		for _, part := range splitShell(line) {
			f := strings.Fields(part)
			// 先頭の環境変数の代入と、sudo などの前置きを飛ばす
			for len(f) > 0 && (strings.Contains(f[0], "=") && !strings.HasPrefix(f[0], "-") || f[0] == "sudo" || f[0] == "time" || f[0] == "exec") {
				f = f[1:]
			}
			if len(f) == 0 {
				continue
			}
			text := strings.Join(f, " ")
			switch path.Base(f[0]) {
			case "make", "gmake":
				out = append(out, parseMake(text, f[1:]))
			case "docker":
				args := f[1:]
				if len(args) > 0 && args[0] == "buildx" {
					args = args[1:]
				}
				if len(args) > 0 && args[0] == "build" {
					out = append(out, parseDockerBuild(text, args[1:]))
				}
			case GoReleaser:
				out = append(out, Command{Tool: GoReleaser, Text: text, File: configFlag(f[1:])})
			}
		}
	}
	return out
}

// splitShell は一行を ;、&&、||、| で区切る。引用符の中は区切らない。
func splitShell(line string) []string {
	var out []string
	var cur strings.Builder
	quote := byte(0)
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
			cur.WriteByte(c)
		case c == '\'' || c == '"':
			quote = c
			cur.WriteByte(c)
		case c == '$' && i+1 < len(line) && (line[i+1] == '(' || line[i+1] == '{'):
			// $(...) と ${...} は一つの引数として残す
			open, closing := line[i+1], byte(')')
			if open == '{' {
				closing = '}'
			}
			depth := 0
			for ; i < len(line); i++ {
				cur.WriteByte(line[i])
				if line[i] == open {
					depth++
				} else if line[i] == closing {
					depth--
					if depth == 0 {
						break
					}
				}
			}
		case c == '#' && (i == 0 || line[i-1] == ' '):
			i = len(line)
		case c == ';' || c == '|' || c == '&' || c == '(' || c == ')':
			out = append(out, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	return append(out, cur.String())
}

func parseMake(text string, args []string) Command {
	c := Command{Tool: "make", Text: text, Dir: "."}
	for i := 0; i < len(args); i++ {
		a := args[i]
		value := func() string {
			if i+1 < len(args) {
				i++
				return args[i]
			}
			return ""
		}
		switch {
		case a == "-C" || a == "--directory":
			c.Dir = path.Join(c.Dir, value())
		case strings.HasPrefix(a, "--directory="):
			c.Dir = path.Join(c.Dir, strings.TrimPrefix(a, "--directory="))
		case strings.HasPrefix(a, "-C"):
			c.Dir = path.Join(c.Dir, a[2:])
		case a == "-f" || a == "--file" || a == "--makefile":
			c.File = value()
		case strings.HasPrefix(a, "--file=") || strings.HasPrefix(a, "--makefile="):
			_, c.File, _ = strings.Cut(a, "=")
		case a == "-j" || a == "-l":
			if i+1 < len(args) && args[i+1] != "" && args[i+1][0] >= '0' && args[i+1][0] <= '9' {
				i++
			}
		case a == "-o" || a == "-W" || a == "-I":
			value()
		case strings.HasPrefix(a, "-"):
		case strings.Contains(a, "="):
			// 変数の代入
		case strings.ContainsAny(a, "$`"):
			c.Unresolved = append(c.Unresolved, a)
		default:
			c.Targets = append(c.Targets, a)
		}
	}
	return c
}

// dockerValueFlags は値を取る docker build のフラグ。
var dockerValueFlags = map[string]bool{
	"-t": true, "--tag": true, "--build-arg": true, "--platform": true, "--label": true, "--secret": true, "--ssh": true,
	"--cache-from": true, "--cache-to": true, "--output": true, "-o": true, "--progress": true, "--network": true,
	"--build-context": true, "--iidfile": true, "--metadata-file": true, "--add-host": true, "--shm-size": true,
}

func parseDockerBuild(text string, args []string) Command {
	c := Command{Tool: "docker", Text: text}
	ctx := ""
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, val, hasVal := strings.Cut(a, "=")
		switch {
		case name == "-f" || name == "--file":
			if hasVal {
				c.File = val
			} else if i+1 < len(args) {
				i++
				c.File = args[i]
			}
		case name == "--target":
			if hasVal {
				c.Target = val
			} else if i+1 < len(args) {
				i++
				c.Target = args[i]
			}
		case dockerValueFlags[name]:
			if !hasVal {
				i++
			}
		case strings.HasPrefix(a, "-"):
		default:
			if ctx == "" {
				ctx = a
			}
		}
	}
	if c.File == "" && ctx != "" && !strings.Contains(ctx, "://") && ctx != "-" {
		c.File = path.Join(ctx, "Dockerfile")
	}
	if strings.ContainsAny(c.File, "$`") {
		c.File = ""
	}
	if c.File != "" {
		c.File = path.Clean(c.File)
	}
	return c
}

// configFlag は goreleaser の --config（-f）の値を返す。
func configFlag(args []string) string {
	for i, a := range args {
		if a == "--config" || a == "-f" {
			if i+1 < len(args) {
				return args[i+1]
			}
		}
		if v, ok := strings.CutPrefix(a, "--config="); ok {
			return v
		}
	}
	return ""
}
