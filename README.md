# MV Generator MCP Server

ミュージックビデオ（MV）を生成するためのMCPサーバー。Google Veo 3による動画生成とImagen 3による画像生成を活用し、AIアシスタントと対話しながらMVを制作できます。

## 特徴

- **インタラクティブワークフロー**: カットごとに画像生成→確認→動画生成の段階的制作
- **キャラクター顔固定**: 参照画像からキャラクターの一貫性を維持
- **ユーザー画像対応**: AI生成だけでなくユーザー提供画像からの動画生成も可能
- **スタイルプリセット**: cinematic, anime, abstract, retro, cyberpunk, fantasy

## インストール

```bash
# ビルド
go build -o mv-generator ./cmd/server

# または
go install ./cmd/server
```

## 使用方法

### コマンドライン引数

```bash
./mv-generator -project your-project-id -location us-central1
```

### すべてのオプション

```bash
./mv-generator \
  -project your-project-id \
  -location us-central1 \
  -veo-model veo-3.0-generate-001 \
  -storage-path ./output \
  -transport stdio

# SSEモード（HTTPサーバー）で起動する場合
./mv-generator \
  -project your-project-id \
  -transport sse \
  -port 8080
```

### オプション一覧

| フラグ | 環境変数 | デフォルト | 説明 |
|--------|----------|-----------|------|
| `-project` | `GOOGLE_CLOUD_PROJECT` | (必須) | Google Cloud Project ID |
| `-location` | `GOOGLE_CLOUD_LOCATION` | `us-central1` | Google Cloud Location |
| `-veo-model` | `VEO_MODEL` | `veo-3.0-generate-001` | Veo モデル |
| `-storage-path` | `STORAGE_LOCAL_PATH` | `./output` | ローカルストレージパス |
| `-transport` | - | `stdio` | トランスポートタイプ (`stdio` または `sse`) |
| `-port` | - | `8080` | SSEモード時のポート番号 |

**優先順位**: コマンドライン引数 > 環境変数 > デフォルト値

### 環境変数での設定

```bash
export GOOGLE_CLOUD_PROJECT=your-project-id
export GOOGLE_CLOUD_LOCATION=us-central1
export VEO_MODEL=veo-3.0-generate-001
export STORAGE_LOCAL_PATH=./output

./mv-generator
```

## MCPクライアント設定

### Google Cloud 認証

以下のいずれかの方法で認証してください:

**方法1: ローカル認証（推奨）**

```bash
gcloud auth application-default login
```

この方法なら `GOOGLE_APPLICATION_CREDENTIALS` 環境変数の設定は不要です。

**方法2: サービスアカウント**

サービスアカウントを使用する場合は、MCPクライアント設定で `env` を指定:

```json
{
  "mcpServers": {
    "mv-generator": {
      "command": "/path/to/mv-generator",
      "args": ["-project", "your-project-id"],
      "env": {
        "GOOGLE_APPLICATION_CREDENTIALS": "/path/to/service-account.json"
      }
    }
  }
}
```

### Claude Desktop

`claude_desktop_config.json` に以下を追加:

```json
{
  "mcpServers": {
    "mv-generator": {
      "command": "/path/to/mv-generator",
      "args": [
        "-project", "your-project-id",
        "-location", "us-central1"
      ]
    }
  }
}
```

設定ファイルの場所:
- macOS: `~/Library/Application Support/Claude/claude_desktop_config.json`
- Windows: `%APPDATA%\Claude\claude_desktop_config.json`

### Claude Code

Claude Codeの場合、プロジェクトの `.mcp.json` に以下を追加:

```json
{
  "mcpServers": {
    "mv-generator": {
      "command": "/path/to/mv-generator",
      "args": [
        "-project", "your-project-id",
        "-location", "us-central1"
      ]
    }
  }
}
```

### SSEモード（HTTPクライアント用）

HTTPベースのMCPクライアントを使用する場合:

```bash
# サーバー起動
./mv-generator -project your-project-id -transport sse -port 8080
```

クライアント設定（SSE対応クライアント用）:
```json
{
  "mcpServers": {
    "mv-generator": {
      "url": "http://localhost:8080/sse"
    }
  }
}
```

## MCP ツール一覧

### プロジェクト管理

| ツール | 説明 |
|--------|------|
| `mv_create_project` | 新規MVプロジェクトを作成 |
| `mv_load_project` | 既存プロジェクトを読み込み |
| `mv_list_projects` | プロジェクト一覧を取得 |
| `mv_save_project` | プロジェクトを保存 |

### ストーリーボード

| ツール | 説明 |
|--------|------|
| `mv_analyze_music` | 楽曲を解析（BPM、セクション、ムード検出） |
| `mv_generate_storyboard` | 楽曲解析に基づきストーリーボードを生成 |
| `mv_edit_cut` | カットのプロパティを編集 |
| `mv_add_cut` | 新規カットを追加 |
| `mv_remove_cut` | カットを削除 |

### 画像生成

| ツール | 説明 |
|--------|------|
| `mv_generate_cut_image` | AIで画像を生成（複数候補） |
| `mv_upload_cut_image` | ユーザー画像をアップロード |
| `mv_select_image` | 候補から画像を選択 |
| `mv_approve_image` | 画像を承認し動画生成へ |

### 動画生成

| ツール | 説明 |
|--------|------|
| `mv_generate_cut_video` | 承認済み画像から動画を生成 |
| `mv_approve_video` | 動画を承認 |

### キャラクター管理

| ツール | 説明 |
|--------|------|
| `mv_register_character` | キャラクターを登録（顔参照画像付き） |
| `mv_list_characters` | 登録キャラクター一覧 |
| `mv_assign_character_to_cut` | カットにキャラクターを割り当て |

### ステータス・出力

| ツール | 説明 |
|--------|------|
| `mv_get_status` | プロジェクト/カットのステータス取得 |
| `mv_list_cuts` | カット一覧を取得 |
| `mv_preview_full` | 完了済みカットでプレビュー生成 |
| `mv_export_final` | 最終MVをエクスポート |

## ワークフロー例

```
1. mv_create_project でプロジェクト作成
2. mv_analyze_music で楽曲解析
3. mv_generate_storyboard でストーリーボード生成
4. 各カットに対して:
   a. mv_generate_cut_image で画像生成
   b. mv_select_image で画像選択
   c. mv_approve_image で承認
   d. mv_generate_cut_video で動画生成
   e. mv_approve_video で承認
5. mv_preview_full でプレビュー確認
6. mv_export_final で最終出力
```

## プロジェクト構成

```
mv-generator-mcp/
├── cmd/server/main.go          # エントリーポイント
├── internal/
│   ├── config/                 # 設定管理
│   ├── domain/                 # ドメインモデル
│   ├── errors/                 # エラー定義
│   ├── server/                 # MCPサーバー
│   ├── services/
│   │   ├── veo/                # Veo 3 クライアント
│   │   ├── imagen/             # Imagen 3 クライアント
│   │   └── prompt/             # プロンプトビルダー
│   ├── storage/                # ストレージ層
│   └── tools/                  # MCPツール実装
└── docs/                       # 仕様書
```

## 必要条件

- Go 1.23+
- Google Cloud Project（Vertex AI API 有効化済み）
- Veo 3 / Imagen 3 へのアクセス権限

## ライセンス

MIT
# mv-generator-mcp
