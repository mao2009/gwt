# gwt

Go言語で書かれた `git worktree` のラッパーツール

## インストール

```bash
go build -o gwt
```

## コマンド

### ワークツリー作成

```bash
gwt create <branch> [base-branch]
```

指定したブランチで新しいワークツリーを作成します。

**例:**
```bash
gwt create feature-xxx          # 現在のブランチから feature-xxx を作成
gwt create feature-xxx develop  # develop ブランチから feature-xxx を作成
```

### ワークツリー削除

```bash
gwt remove <path|branch> [--force]
```

ワークツリーを削除します。

**オプション:**
- `-f, --force` - 未コミットの変更があっても強制削除

**例:**
```bash
gwt remove feature-xxx      # ワークツリーを削除
gwt remove feature-xxx -f   # 強制削除
```

### ワークツリー一覧

```bash
gwt list
```

アクティブなワークツリーの一覧を表示します。

### 管理情報のクリーンアップ

```bash
gwt cleanup [flags]
```

削除されたワークツリーの古い管理情報をリポジトリから整理します。

**オプション:**
- `--dry-run` - 削除対象を表示のみ（実際には削除しない）
- `-v, --verbose` - 詳細な出力を表示
- `--expire <duration>` - 指定した期間より古い管理情報のみを削除（例: `1.week.ago`）

**例:**
```bash
gwt cleanup                  # クリーンアップ実行
gwt cleanup --dry-run        # 削除対象を確認
gwt cleanup --expire 1.week.ago  # 1週間以上前の管理情報を削除
```

## 設定

ワークツリーの作成場所は以下の優先順位で決定されます：

1. 環境変数 `GWT_WORKTREE` に設定されたパス
2. 環境変数 `WT_WORKTREE` に設定されたパス（互換用）
3. デフォルト: `../worktree`

**例:**
```bash
export GWT_WORKTREE=~/worktrees
gwt create feature-xxx  # ~/worktrees/feature-xxx に作成
```
