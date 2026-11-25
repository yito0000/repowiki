# Spec Delta

## MODIFIED Requirements

### Requirement: struct タグの設定のキー

設定の読み込みに使われる struct タグ（`yaml`、`json`、`toml`、`env`、`envconfig`）を持つ構造体のフィールドを、設定のキーのノードにしなければならない（SHALL）。
ID は `config:<設定構造体の宣言の ID> <キーのパス>` とし、入れ子の構造体のキーは `.` でつながなければならない（SHALL）。
フィールドの型と、タグに書かれた既定値を属性に持たせなければならない（SHALL）。
設定を読み込むためのライブラリ（viper、envconfig など）に渡した構造体は、名前によらず設定構造体としなければならない（SHALL）。
汎用の読み込み関数（`encoding/json`、yaml、toml の読み込みなど）に渡した構造体は、型の名前かパッケージの名前が設定を表すもの（`Config`、`Settings`、`Options`、パッケージ `config` など）に限り、設定構造体としなければならない（SHALL）。

#### Scenario: 入れ子の設定構造体

- **WHEN** `config#Config` が `yaml:"server"` のフィールドを持ち、その構造体が `yaml:"port"` の `int` のフィールドを持つ
- **THEN** ID `config:example.com/mod/internal/config#Config server.port` のノードができ、型 `int` を属性に持つ

#### Scenario: 汎用の読み込み関数で読むキャッシュ

- **WHEN** パッケージ `store` の型 `Entry` が `json:"blocks"` のフィールドを持ち、`json.Unmarshal` でキャッシュのファイルから読まれる
- **THEN** `Entry` のフィールドは設定のキーのノードにならない
