# 同梱物

`repowiki html` は、このディレクトリのファイルを `go:embed` で埋め込み、HTML の出力先の `assets/` に書き出す（この README は書き出さない）。
閲覧時にネットワークへ出ないよう、外部の資源はすべてここに置く。

| ファイル | 取得元 | 版 | SHA-256 |
| --- | --- | --- | --- |
| `mermaid.min.js` | `npm pack mermaid@11.17.2` で取得した tarball の `package/dist/mermaid.min.js` | 11.17.2 | `581ed7d74bd9048d0e3a91363927d72ef22942d7722546b27f7cc29e35390eb8` |
| `LICENSE.mermaid` | 同じ tarball の `package/LICENSE`（MIT） | 11.17.2 | `ec9fb67dcb25eccc416ed56e1aab819222c805a2a4bfe4cb19e7556bf2ffde80` |
| `viewer.js`、`viewer.css` | このリポジトリで書いたもの | — | — |

tarball（`https://registry.npmjs.org/mermaid/-/mermaid-11.17.2.tgz`）の integrity は
`sha512-V6K3C8EBdEsPFZXSKMJe6ppQOENxuHARr9GvHX4hh47lAbhMRD9qf4oEK7LoaRQxULMa80/qt5gHO73aCleBBg==` で、npm のメタデータと一致することを確かめた。

`.gitattributes` で、同梱物を改行の変換の対象から外している。
変換されると SHA-256 が変わり、書き出す HTML の資源のバイト列が環境によって変わるためである。

## 版を上げるとき

`viewer.js` の `findNodeElements`（図の中の名前から SVG の要素を探す規則）は Mermaid の SVG の構造に依存する。
版を上げたら、表の版と SHA-256 を書き換え、次の操作をブラウザで確かめる。

1. `go run ./cmd/repowiki generate . --out <一時ディレクトリ>/wiki --no-llm` と `go run ./cmd/repowiki html . --out <一時ディレクトリ>/wiki --dest <一時ディレクトリ>/site` を実行する
2. ネットワークを切った状態で、`site/index.html` を `file://` で開く
3. `design/architecture.html` の図で、ホイールでの拡大縮小、ドラッグでの移動、「元の表示に戻す」が動く
4. パッケージのノードをクリックすると、ソースとパッケージのページへのリンクが出て、両方が開く
5. 「1 辺の近傍」「2 辺の近傍」で図が描き直され、「全体の図に戻す」で元の図に戻る
6. `design/build-deploy.html` と `design/usecases.html` の図が描かれ、シーケンス図には近傍の操作が出ない
7. 開発者ツールのネットワークの記録に、出力先の外への読み込みがない
