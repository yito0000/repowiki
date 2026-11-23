package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Postgres はコンテナの中の PostgreSQL を psql で操作する。
type Postgres struct {
	Engine    string // podman か docker
	Container string
}

// Start は使い捨てのコンテナを起動し、接続できるまで待つ。
func (p *Postgres) Start(ctx context.Context, image string) error {
	out, err := exec.CommandContext(ctx, p.Engine, "run", "-d", "--rm", "--name", p.Container,
		"-e", "POSTGRES_HOST_AUTH_METHOD=trust", image).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s run: %v\n%s", p.Engine, err, out)
	}
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		// pg_isready は初期化の途中の一時的なサーバでも成功するので、実際に問い合わせて確かめる
		if _, err := p.psql(ctx, "postgres", "SELECT 1", nil); err == nil {
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("PostgreSQL in %s did not become ready", p.Container)
}

// Stop はコンテナを止める（--rm で消える）。
func (p *Postgres) Stop() {
	exec.Command(p.Engine, "stop", "-t", "2", p.Container).Run()
}

// psql は SQL を実行し、標準出力を返す。stdin を渡せば -f - で流し込む。最初のエラーで止める。
func (p *Postgres) psql(ctx context.Context, db, command string, stdin []byte) (string, error) {
	return p.run(ctx, db, command, stdin, false)
}

// run は psql を呼ぶ。tx が真なら、流し込む SQL 全体を一つのトランザクションで実行する（-1）。
func (p *Postgres) run(ctx context.Context, db, command string, stdin []byte, tx bool) (string, error) {
	args := []string{"exec", "-i", p.Container, "psql", "-U", "postgres", "-d", db, "-v", "ON_ERROR_STOP=1", "-X", "-q", "-At"}
	if tx {
		args = append(args, "-1")
	}
	if stdin != nil {
		args = append(args, "-f", "-")
	} else {
		args = append(args, "-c", command)
	}
	cmd := exec.CommandContext(ctx, p.Engine, args...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// ApplyError は、マイグレーションを PostgreSQL に適用できなかったこと。正解が作れないので、その出どころは割合から外す。
type ApplyError struct {
	File string
	Err  error
}

func (e *ApplyError) Error() string { return e.File + ": " + e.Err.Error() }

// Truth は新しいデータベースにファイルを順に適用し、カタログからテーブルの形を読む。終わったらデータベースを消す。
// マイグレーションのツールと同じく、各ファイルを一つのトランザクションで適用する。noTx にあるファイル（goose の NO TRANSACTION）だけは、トランザクションの外で適用する。
func (p *Postgres) Truth(ctx context.Context, db string, files []string, contents map[string][]byte, noTx map[string]bool) (map[string]Table, error) {
	if _, err := p.psql(ctx, "postgres", "DROP DATABASE IF EXISTS "+db, nil); err != nil {
		return nil, err
	}
	if _, err := p.psql(ctx, "postgres", "CREATE DATABASE "+db, nil); err != nil {
		return nil, err
	}
	defer p.psql(context.Background(), "postgres", "DROP DATABASE IF EXISTS "+db+" WITH (FORCE)", nil)
	for _, f := range files {
		if _, err := p.run(ctx, db, "", contents[f], !noTx[f]); err != nil {
			return nil, &ApplyError{File: f, Err: err}
		}
	}
	out, err := p.psql(ctx, db, catalogQuery, nil)
	if err != nil {
		return nil, err
	}
	return parseCatalog([]byte(out))
}

// catalogQuery は、ユーザーのスキーマのテーブルの列、制約、制約に属さないインデックスを一つの JSON で返す。
// 正解は pg_dump の出力ではなくカタログから読む。pg_dump の SQL を読み直すと、評価の対象のパーサを正解にも使うことになるため。
const catalogQuery = `
WITH t AS (
  SELECT c.oid, n.nspname || '.' || c.relname AS name
  FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
  WHERE c.relkind IN ('r', 'p') AND NOT c.relispartition
    AND n.nspname NOT IN ('pg_catalog', 'information_schema') AND n.nspname NOT LIKE 'pg_toast%'
)
SELECT json_build_object(
  'columns', (SELECT coalesce(json_agg(json_build_object(
      'table', t.name, 'name', a.attname, 'type', format_type(a.atttypid, a.atttypmod),
      'notnull', a.attnotnull, 'default', coalesce(pg_get_expr(d.adbin, d.adrelid), ''), 'generated', a.attgenerated <> ''
    ) ORDER BY t.name, a.attnum), '[]')
    FROM t JOIN pg_attribute a ON a.attrelid = t.oid
    LEFT JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
    WHERE a.attnum > 0 AND NOT a.attisdropped),
  'constraints', (SELECT coalesce(json_agg(json_build_object(
      'table', t.name, 'kind', con.contype,
      'columns', (SELECT json_agg(att.attname ORDER BY k.ord) FROM unnest(con.conkey) WITH ORDINALITY k(attnum, ord)
                  JOIN pg_attribute att ON att.attrelid = con.conrelid AND att.attnum = k.attnum),
      'ref', (SELECT rn.nspname || '.' || rc.relname FROM pg_class rc JOIN pg_namespace rn ON rn.oid = rc.relnamespace WHERE rc.oid = con.confrelid)
    )), '[]')
    FROM t JOIN pg_constraint con ON con.conrelid = t.oid
    WHERE con.contype IN ('p', 'u', 'f', 'c')),
  'indexes', (SELECT coalesce(json_agg(json_build_object(
      'table', t.name, 'unique', i.indisunique,
      'columns', (SELECT json_agg(coalesce(att.attname, '(expr)') ORDER BY k.ord) FROM unnest(i.indkey::int2[]) WITH ORDINALITY k(attnum, ord)
                  LEFT JOIN pg_attribute att ON att.attrelid = i.indrelid AND att.attnum = k.attnum AND k.attnum > 0)
    )), '[]')
    FROM t JOIN pg_index i ON i.indrelid = t.oid
    WHERE NOT EXISTS (SELECT 1 FROM pg_constraint x WHERE x.conindid = i.indexrelid AND x.contype IN ('p', 'u', 'x')))
)`

type catalog struct {
	Columns []struct {
		Table, Name, Type, Default string
		NotNull                    bool `json:"notnull"`
		// Generated は生成列であることを示す。生成の式は pg_attrdef に入るが既定値ではないので、既定値として比べない。
		Generated bool
	}
	Constraints []struct {
		Table, Kind, Ref string
		Columns          []string
	}
	Indexes []struct {
		Table   string
		Unique  bool
		Columns []string
	}
}

var nextvalLike = regexp.MustCompile(`^nextval\(`)

func parseCatalog(data []byte) (map[string]Table, error) {
	var c catalog
	if err := json.Unmarshal(bytes.TrimSpace(data), &c); err != nil {
		return nil, fmt.Errorf("reading the catalog: %v", err)
	}
	out := map[string]Table{}
	get := func(name string) Table {
		t, ok := out[name]
		if !ok {
			t = Table{Name: name}
		}
		return t
	}
	for _, col := range c.Columns {
		t := get(col.Table)
		// 識別列（GENERATED ... AS IDENTITY）は既定値を持たないので、ここでは空のまま比べる
		def := NormalizeDefault(col.Default)
		if col.Generated {
			def = ""
		} else if nextvalLike.MatchString(strings.ToLower(col.Default)) {
			def = "nextval"
		}
		t.Columns = append(t.Columns, Column{Name: col.Name, Type: NormalizeType(col.Type), NotNull: col.NotNull, Default: def})
		out[col.Table] = t
	}
	for _, con := range c.Constraints {
		t := get(con.Table)
		cols := strings.Join(con.Columns, ",")
		switch con.Kind {
		case "p":
			t.PrimaryKey = con.Columns
		case "u":
			t.Unique = append(t.Unique, cols)
		case "f":
			t.Foreign = append(t.Foreign, cols+"->"+con.Ref)
		case "c":
			t.Checks++
		}
		out[con.Table] = t
	}
	for _, ix := range c.Indexes {
		t := get(ix.Table)
		t.Indexes = append(t.Indexes, indexSig(ix.Columns, ix.Unique))
		out[ix.Table] = t
	}
	for name, t := range out {
		sort.Strings(t.Unique)
		sort.Strings(t.Foreign)
		sort.Strings(t.Indexes)
		out[name] = t
	}
	return out, nil
}
