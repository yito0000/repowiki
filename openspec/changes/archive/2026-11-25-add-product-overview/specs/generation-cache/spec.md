# Spec Delta

## ADDED Requirements

### Requirement: プロダクト概要のキー

プロダクト概要のキャッシュキーは、モジュール要約のキー、機能の一覧、設計書のキーから計算しなければならない（SHALL）。

#### Scenario: 設計書が一つ作り直される

- **WHEN** DB 設計のページが作り直される
- **THEN** プロダクト概要も作り直される
