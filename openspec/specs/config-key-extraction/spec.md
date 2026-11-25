# config-key-extraction Specification

## Purpose
アプリケーションの設定のキーを検出し、構造グラフのノードとして入れる。
キーの名前、型、既定値を事実として取り出し、機能別リファレンスの設定項目の表の根拠にする。

## Requirements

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

### Requirement: 環境変数の読み取り

`os.Getenv` と `os.LookupEnv` の引数が文字列定数であれば、`config:env:<名前>` のノードにし、読み取っている関数からの辺を持たせなければならない（SHALL）。
同じ名前を読む関数が複数あれば、ノードは一つにし、辺を複数持たせなければならない（SHALL）。

#### Scenario: 二か所で PORT を読む

- **WHEN** `cmd/api#main` と `cmd/admin#main` がどちらも `os.Getenv("PORT")` を呼ぶ
- **THEN** `config:env:PORT` のノードは一つで、二つの関数からの読み取りの辺を持つ

### Requirement: viper のキー

viper の取得と既定値の設定の関数（`GetString`、`SetDefault` など）の引数が文字列定数であれば、`config:viper:<キー>` のノードにしなければならない（SHALL）。
`SetDefault` で定数の既定値が設定されていれば、属性に持たせなければならない（SHALL）。

#### Scenario: 既定値のあるキー

- **WHEN** `viper.SetDefault("server.port", 8080)` と `viper.GetInt("server.port")` がある
- **THEN** `config:viper:server.port` のノードができ、既定値 `8080` を属性に持つ

### Requirement: 静的に特定できないキー

設定の取得の引数が定数でない場合は、ノードを作らず、パッケージごとにその数を数えて属性に持たせなければならない（SHALL）。

#### Scenario: 変数でキーを渡す

- **WHEN** パッケージの中に `viper.GetString(key)` が二か所ある
- **THEN** そのパッケージのノードは、静的に特定できないキーの数 2 を属性に持つ
