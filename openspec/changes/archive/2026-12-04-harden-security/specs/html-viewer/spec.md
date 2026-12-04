# Spec Delta

## ADDED Requirements

### Requirement: 安全でないスキームのリンクを作らない

本文中のリンクのうち、宛先がスキームを持ち、そのスキームが `http`、`https`、`mailto` のいずれでもないものは、
HTML のリンクにしてはならず（MUST NOT）、リンクの文字と宛先を文字として出さなければならない（SHALL）。
スキームの判定は大文字と小文字を区別せず、宛先の前後の空白や制御文字を取り除いてから行わなければならない（SHALL）。

#### Scenario: javascript のスキーム

- **WHEN** wiki のページの本文に `[docs](javascript:alert(1))` がある
- **THEN** HTML のそのページに `href="javascript:` を持つ要素はなく、`[docs](javascript:alert(1))` が文字として表示される

#### Scenario: 大文字と空白で偽装したスキーム

- **WHEN** 本文に `[x]( JavaScript:alert(1))` や `[x](data:text/html,...)` がある
- **THEN** どちらもリンクにならない

#### Scenario: 許すスキーム

- **WHEN** 本文に `[site](https://example.com)` と `[mail](mailto:a@example.com)` がある
- **THEN** どちらも元の宛先を指すリンクになる
