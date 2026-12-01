// Package sql はマイグレーション、スキーマ定義、ORM のモデルからテーブルの構造を組み立て、構造グラフに入れる。
// DDL は DDLParser の裏で読み、パーサを差し替えてもテーブルを組み立てる側を変えずに済むようにする。
package sql

// DDLParser は DDL の文の列を読む。解釈できない文は skipped に入れて飛ばす。
// 行番号は src の中の 1 から数えた行。
type DDLParser interface {
	Parse(src []byte) (stmts []Stmt, skipped []Skipped)
}

// Stmt は repowiki がテーブルを組み立てるのに使う文。
type Stmt interface {
	StmtLine() int
}

// QName はスキーマで修飾した名前。スキーマを書いていなければ Schema は空。
type QName struct {
	Schema, Name string
}

// ColumnDef は列の定義。
type ColumnDef struct {
	Name    string
	Type    string
	NotNull bool
	Default string
	// HasDefault は DEFAULT が書かれていることを示す（DEFAULT ” を区別する）。
	HasDefault bool
	PrimaryKey bool
	Unique     bool
	// References は列の制約の REFERENCES。
	References *Reference
	Check      string
	// Comment は列の定義に書かれたコメント（MySQL）。
	Comment string
	// First と After は、ALTER TABLE で足すか変える列の位置（MySQL）。
	First bool
	After string
}

// IndexDef はテーブル定義の中のインデックス（MySQL の KEY）。
type IndexDef struct {
	Name    string
	Columns []string
	Unique  bool
	Method  string
}

// Reference は外部キーの参照先。
type Reference struct {
	Table    QName
	Columns  []string
	OnDelete string
}

// Constraint はテーブルの制約。Kind は primary-key、unique、foreign-key、check のいずれか。
type Constraint struct {
	Kind       string
	Name       string
	Columns    []string
	References *Reference
	Expr       string
}

// CreateTable は CREATE TABLE。
type CreateTable struct {
	Line        int
	Table       QName
	IfNotExists bool
	Columns     []ColumnDef
	Constraints []Constraint
	// Indexes と Comment は、テーブル定義の中のインデックスとテーブルのコメント（MySQL）。
	Indexes []IndexDef
	Comment string
}

// AlterKind は ALTER TABLE の操作の種類。
type AlterKind int

const (
	AddColumn AlterKind = iota
	DropColumn
	SetNotNull
	DropNotNull
	SetDefault
	DropDefault
	SetType
	AddConstraint
	DropConstraint
	RenameColumn
	RenameTable
	// 以下は MySQL の操作。
	ModifyColumn
	AddTableIndex
	DropTableIndex
	RenameTableIndex
	DropPrimaryKey
	SetTableComment
)

// AlterAction は ALTER TABLE の一つの操作。
type AlterAction struct {
	Kind AlterKind
	// Column は AddColumn と ModifyColumn の列の定義。
	Column ColumnDef
	// Name は対象の列か制約の名前。NewName は RENAME の新しい名前。
	Name, NewName string
	// Value は SetDefault の式、SetType の型、SetTableComment の文言。
	Value      string
	Constraint Constraint
	Index      IndexDef
}

// AlterTable は ALTER TABLE。
type AlterTable struct {
	Line    int
	Table   QName
	Actions []AlterAction
}

// CreateIndex は CREATE INDEX。
type CreateIndex struct {
	Line    int
	Name    string
	Table   QName
	Columns []string
	Unique  bool
	Method  string
	Where   string
}

// DropTable は DROP TABLE。
type DropTable struct {
	Line   int
	Tables []QName
}

// DropIndex は DROP INDEX。
type DropIndex struct {
	Line  int
	Names []QName
}

// Comment は COMMENT ON TABLE と COMMENT ON COLUMN。Column が空ならテーブルのコメント。Text が空ならコメントを消す。
type Comment struct {
	Line   int
	Table  QName
	Column string
	Text   string
}

func (s *CreateTable) StmtLine() int { return s.Line }
func (s *AlterTable) StmtLine() int  { return s.Line }
func (s *CreateIndex) StmtLine() int { return s.Line }
func (s *DropTable) StmtLine() int   { return s.Line }
func (s *DropIndex) StmtLine() int   { return s.Line }
func (s *Comment) StmtLine() int     { return s.Line }

// Skipped は解釈できずに飛ばした文。
type Skipped struct {
	Line int
	// Text は文の先頭（60 文字まで）。
	Text string
}
