package golang

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"

	"github.com/yito0000/repowiki/internal/analyze/golang/entry"
)

// listDeps は go list -deps でモジュールのパッケージと、その推移的な依存のディレクトリ、ファイル、import を読む。
func listDeps(ctx context.Context, dir string, env []string) (map[string]*entry.Dep, error) {
	cmd := exec.CommandContext(ctx, "go", "list", "-deps", "-json=ImportPath,Dir,GoFiles,Imports,Standard,Module", "./...")
	cmd.Dir = dir
	cmd.Env = env
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return nil, fmt.Errorf("go list -deps: %s", strings.TrimSpace(stderr.String()))
		}
		return nil, err
	}
	deps := map[string]*entry.Dep{}
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p struct {
			ImportPath string
			Dir        string
			GoFiles    []string
			Imports    []string
			Standard   bool
			Module     *struct {
				Path    string
				Version string
				Replace *struct{ Version string }
			}
		}
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}
		d := &entry.Dep{ImportPath: p.ImportPath, Dir: p.Dir, GoFiles: p.GoFiles, Imports: p.Imports, Standard: p.Standard}
		if p.Module != nil {
			d.ModulePath, d.Version = p.Module.Path, p.Module.Version
			if d.Version == "" && p.Module.Replace != nil {
				d.Version = p.Module.Replace.Version
			}
		}
		deps[p.ImportPath] = d
	}
	return deps, nil
}
