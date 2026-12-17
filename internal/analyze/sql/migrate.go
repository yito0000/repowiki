package sql

import (
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/yito0000/repowiki/internal/graph"
	"github.com/yito0000/repowiki/internal/platform/repofs"
)

var (
	migrateUp   = regexp.MustCompile(`^(\d+)_.+\.up\.sql$`)
	migrateDown = regexp.MustCompile(`^(\d+)_.+\.down\.sql$`)
	gooseFile   = regexp.MustCompile(`^(\d+)_.+\.sql$`)
	gooseUp     = regexp.MustCompile(`(?i)^\s*--\s*\+goose\s+up\b`)
	gooseDown   = regexp.MustCompile(`(?i)^\s*--\s*\+goose\s+down\b`)
	createTable = regexp.MustCompile(`(?i)\bcreate\s+(?:(?:global|local|temporary|temp|unlogged)\s+)*table\b`)
)

// skipDirs は SQL を探すときに降りないディレクトリ。
var skipDirs = map[string]bool{"vendor": true, "testdata": true, "node_modules": true}

// sourceSpec はスキーマの出どころと、適用の順に並べたファイル。
type sourceSpec struct {
	id     string
	origin string
	files  []string
}

type sqlFile struct {
	rel     string
	version string // 番号。スキーマ定義のファイルでは空
	content []byte
}

// findSources は、リポジトリの golang-migrate と goose のマイグレーションのディレクトリを探す。
// マイグレーションが一つもなければ、CREATE TABLE を含むスキーマ定義のファイルを出どころにする。
func findSources(repoRoot, outDir string) ([]sourceSpec, map[string][]byte, error) {
	byDir := map[string][]sqlFile{}
	err := filepath.WalkDir(repoRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrPermission) || (p == repoRoot && errors.Is(err, fs.ErrNotExist)) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			if p == repoRoot {
				return nil
			}
			name := d.Name()
			if skipDirs[name] || strings.HasPrefix(name, ".") || (outDir != "" && samePath(p, outDir)) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.ToLower(filepath.Ext(d.Name())) != ".sql" {
			return nil
		}
		rel, _ := filepath.Rel(repoRoot, p)
		rel = filepath.ToSlash(rel)
		data, err := repofs.ReadFile(repoRoot, rel)
		if errors.Is(err, repofs.ErrOutside) {
			return nil // 外を指すリンクは読まない。警告は cmd/repowiki がまとめて出す
		}
		if err != nil {
			return err
		}
		dir := path.Dir(rel)
		byDir[dir] = append(byDir[dir], sqlFile{rel: rel, content: data})
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	contents := map[string][]byte{}
	var dirs []string
	for dir := range byDir {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)

	var migrations, schemas []sourceSpec
	for _, dir := range dirs {
		files := byDir[dir]
		var ups, goose []sqlFile
		for _, f := range files {
			base := path.Base(f.rel)
			if m := migrateUp.FindStringSubmatch(base); m != nil {
				f.version = m[1]
				ups = append(ups, f)
				continue
			}
			if migrateDown.MatchString(base) {
				continue
			}
			if m := gooseFile.FindStringSubmatch(base); m != nil && hasGooseUp(f.content) {
				f.version = m[1]
				goose = append(goose, f)
			}
		}
		switch {
		case len(ups) > 0:
			migrations = append(migrations, ordered(dir, graph.SchemaMigrate, ups, contents))
		case len(goose) > 0:
			for i := range goose {
				goose[i].content = gooseUpSection(goose[i].content)
			}
			migrations = append(migrations, ordered(dir, graph.SchemaGoose, goose, contents))
		default:
			var defs []sqlFile
			for _, f := range files {
				if createTable.Match(f.content) {
					defs = append(defs, f)
				}
			}
			if len(defs) == 0 {
				continue
			}
			id := dir
			if len(defs) == 1 {
				id = defs[0].rel
			}
			spec := sourceSpec{id: id, origin: graph.SchemaFile}
			sort.Slice(defs, func(i, j int) bool { return defs[i].rel < defs[j].rel })
			for _, f := range defs {
				spec.files = append(spec.files, f.rel)
				contents[f.rel] = f.content
			}
			schemas = append(schemas, spec)
		}
	}
	if len(migrations) > 0 {
		return migrations, contents, nil
	}
	return schemas, contents, nil
}

// ordered はマイグレーションを番号の順に並べる。番号は桁数をそろえずに数として比べる。
func ordered(dir, origin string, files []sqlFile, contents map[string][]byte) sourceSpec {
	sort.Slice(files, func(i, j int) bool {
		a, b := strings.TrimLeft(files[i].version, "0"), strings.TrimLeft(files[j].version, "0")
		if len(a) != len(b) {
			return len(a) < len(b)
		}
		if a != b {
			return a < b
		}
		return files[i].rel < files[j].rel
	})
	spec := sourceSpec{id: dir, origin: origin}
	for _, f := range files {
		spec.files = append(spec.files, f.rel)
		contents[f.rel] = f.content
	}
	return spec
}

func hasGooseUp(data []byte) bool {
	for _, line := range strings.Split(string(data), "\n") {
		if gooseUp.MatchString(line) {
			return true
		}
	}
	return false
}

// gooseUpSection は goose のマイグレーションのうち、-- +goose Up から -- +goose Down の手前までだけを残す。
// 行番号を保つため、ほかの行は空の行にする。
func gooseUpSection(data []byte) []byte {
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	in := false
	for i, line := range lines {
		switch {
		case gooseUp.MatchString(line):
			in = true
			lines[i] = ""
		case gooseDown.MatchString(line):
			in = false
			lines[i] = ""
		case !in:
			lines[i] = ""
		}
	}
	return []byte(strings.Join(lines, "\n"))
}

func samePath(a, b string) bool {
	aa, err1 := filepath.Abs(a)
	bb, err2 := filepath.Abs(b)
	return err1 == nil && err2 == nil && strings.EqualFold(filepath.Clean(aa), filepath.Clean(bb))
}
