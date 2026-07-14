# OpenSSF Scorecard Demo

[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/hhasebe/openssf-demo/badge)](https://scorecard.dev/viewer/?uri=github.com/hhasebe/openssf-demo)
[![CI](https://github.com/hhasebe/openssf-demo/actions/workflows/ci.yml/badge.svg)](https://github.com/hhasebe/openssf-demo/actions/workflows/ci.yml)

OpenSSF Scorecard の動作確認用デモプロジェクトです。Go で書かれたシンプルな Web API サーバーに、Scorecard で高スコアを取るためのベストプラクティスを適用しています。

## API エンドポイント

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | ヘルスチェック |
| POST | `/api/greet` | 挨拶メッセージを返す |

### 使用例

```bash
# ヘルスチェック
curl http://localhost:8080/health

# 挨拶
curl -X POST http://localhost:8080/api/greet \
  -H "Content-Type: application/json" \
  -d '{"name": "World"}'
```

## ローカル開発

```bash
# テスト実行
go test -v ./...

# ビルド & 実行
go build -o server .
./server

# Docker
docker build -t openssf-demo .
docker run -p 8080:8080 openssf-demo
```

## OpenSSF Scorecard について

[OpenSSF Scorecard](https://scorecard.dev/) はオープンソースプロジェクトのセキュリティプラクティスを自動評価するツールです。

### このプロジェクトで対応しているチェック項目

| チェック | 対応内容 |
|---------|---------|
| Security-Policy | `SECURITY.md` で脆弱性報告ポリシーを定義 |
| License | Apache License 2.0 |
| Token-Permissions | 全ワークフローで最小権限の `permissions` を設定 |
| Pinned-Dependencies | GitHub Actions をコミットハッシュで固定 |
| CI-Tests | PR / push 時にテスト・lint を自動実行 |
| SAST | CodeQL による静的解析 |
| Dependency-Update-Tool | Dependabot で依存関係を自動更新 |
| Dangerous-Workflow | 危険なワークフローパターンを回避 |
| Binary-Artifacts | バイナリファイルをリポジトリに含めない |

### GitHub で設定が必要な項目

以下の項目はリポジトリの Settings から手動で設定する必要があります。

#### Branch Protection (推奨設定)

1. Settings > Branches > Add branch protection rule
2. Branch name pattern: `main`
3. 以下を有効化:
   - **Require a pull request before merging**
     - Require approvals: 1
   - **Require status checks to pass before merging**
     - Status checks: `test`, `lint`, `Analyze`
   - **Require conversation resolution before merging**
   - **Do not allow bypassing the above settings**

## スコアの確認方法

1. **GitHub Security タブ**: リポジトリの Security > Code scanning alerts で Scorecard の結果を確認
2. **Scorecard Viewer**: https://scorecard.dev/viewer/?uri=github.com/hhasebe/openssf-demo
3. **CLI**: `scorecard --repo=github.com/hhasebe/openssf-demo`

## License

[Apache License 2.0](LICENSE)
