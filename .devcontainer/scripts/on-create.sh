#!/usr/bin/env bash
# DevContainer 初回作成時のみ実行される（onCreateCommand）
set -euo pipefail

WORKSPACE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

# ホストとコンテナで UID が異なる場合の Git 警告を回避
git config --global --add safe.directory "${WORKSPACE_DIR}"

# gopls はベースイメージに同梱されていないため追加する（コードジャンプ/参照検索/補完用）
# gopls v0.24.0 以降は go 1.27 を要求するため、go 1.26 で動く最新版に固定している
GOPLS_VERSION="v0.23.0"
go install "golang.org/x/tools/gopls@${GOPLS_VERSION}"

# 依存モジュールを取得しておく（gopls の初回インデックスと定義ジャンプ用）
cd "${WORKSPACE_DIR}"
go mod download

echo "--- tool versions ---"
go version
gopls version
golangci-lint --version
