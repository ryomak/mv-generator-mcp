# MV Generator MCP Server

## プロジェクト概要
ミュージックビデオ（MV）を生成するためのMCPサーバー。AIによる動画生成技術（Google Veo 3）を活用し、クリエイターが効率的にMVを制作できる環境を提供する。

## 技術スタック
- 言語: Go
- MCP SDK: github.com/modelcontextprotocol/go-sdk
- 動画生成: Google Veo 3 / Veo 3.1
- 画像生成: Google Imagen 3（オプション）

## ドキュメント構成
開発を進める前に必ず以下のドキュメントを確認すること：

1. `docs/01_requirements.md` - 要件定義書
   - 機能要件、非機能要件、ユーザーストーリー
   - インタラクティブワークフロー（カットごとの確認フロー）

2. `docs/02_technical_spec.md` - 技術仕様書
   - システムアーキテクチャ
   - MCP SDK実装パターン
   - Veo 3統合方法
   - ドメインモデル

3. `docs/03_api_design.md` - API/ツール設計書
   - MCPツール一覧と詳細仕様
   - リクエスト/レスポンス形式

4. `docs/04_features.md` - 独創的機能詳細
   - キャラクター顔固定機能（Character Consistency）
   - ビートシンク機能
   - スタイル統一エンジン
   - 歌詞ビジュアライザー
   - プロンプトビルダー

## 主要機能
- **インタラクティブワークフロー**: カットごとに画像生成→確認→動画生成の段階的制作
- **キャラクター顔固定**: 参照画像からキャラクターの一貫性を維持
- **ユーザー画像対応**: AI生成だけでなくユーザー提供画像からの動画生成も可能
- **ビートシンク**: 楽曲のBPMに合わせたカット切り替えとカメラワーク

## 開発ルール
- コードを書く前に必ずdocsフォルダの仕様を確認する
- 新機能追加時は先にdocsを更新してから実装する
- テストを書く

## コマンド
```bash
# ビルド
go build -o mv-generator ./cmd/server

# 実行
./mv-generator

# テスト
go test ./...
```

## 環境変数
```bash
GOOGLE_CLOUD_PROJECT=your-project-id
GOOGLE_CLOUD_LOCATION=us-central1
VEO_MODEL=veo-3.0-generate-001
STORAGE_TYPE=local
STORAGE_LOCAL_PATH=./output
```
