# muse-dev-flow-trial

Museによる開発フロー構築と開発試行のためのリポジトリです。

AI伴走で開発フローを構築し、その成果物と課題を検証します。最初の題材は、曖昧な依頼から実装可能なIssue案を作る「Issue作成支援SKILL」です。SKILL本体はMarkdown、必須項目の検証コードはGoで置きます。

## 構成

- `skills/issue-creation/SKILL.md` — Issue作成支援SKILL
- `skills/issue-creation/examples/` — 入力例と出力例
- `cmd/skillcheck/` — SKILLの必須項目を検査するコマンド
- `cmd/check/` — ローカルとCIで共通のチェック入口
- `internal/skillcheck/` — 検証ロジックとテスト
- `SPEC.md` — Walking Skeletonの仕様と受け入れ基準
- `AGENTS.md` — 人間ゲートと作業ルール
- `.github/pull_request_template.md` — PRテンプレート
- `.github/workflows/ci.yml` — CI（UbuntuとWindows）

## セットアップ

Go 1.23.4を使います。外部依存関係はありません。`go run ./cmd/check`はGoバージョンが1.23.4でない場合に失敗します。

## チェック

ローカルとCIでは、同じ入口を使います。リポジトリのルートで実行してください。

```sh
go run ./cmd/check
```

このコマンドは次を順に実行し、1つでも失敗すれば非ゼロで終了します。

1. `gofmt -l .`（未整形ファイルがあれば失敗）
2. `go vet ./...`
3. `go test -count=1 ./...`
4. `go run ./cmd/skillcheck ./skills/issue-creation/SKILL.md`

Windows PowerShellでも同じコマンドです。

```powershell
go run ./cmd/check
```

SKILL検証だけを実行する場合は次を使います。

```sh
go run ./cmd/skillcheck ./skills/issue-creation/SKILL.md
```

## クリーンなcloneからの再現

```sh
git clone https://github.com/tkhstty/muse-dev-flow-trial.git
cd muse-dev-flow-trial
go version
go run ./cmd/check
```

`go version`が1.23.4であることを確認してください。チェックがすべて成功すれば、セットアップと検証を再現できています。

## 開発フロー

- `main`へ直接pushせず、作業ブランチからPRを作ります。
- AIの自走範囲はPR作成とCI通過までです。
- 方針、破壊的操作、外部書き込み、「対応しない」判断は人間ゲートです。
- 最終確認とSquash and Mergeは人間が行います。
- CI失敗時の自動修正は最大3ラウンドまでです。

詳細は`AGENTS.md`と`SPEC.md`を参照してください。

## ライセンス

MIT Licenseです。`LICENSE`を参照してください。
