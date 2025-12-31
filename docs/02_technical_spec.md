# MV Generator MCP Server - 技術仕様書

## 1. システムアーキテクチャ

### 1.1 全体構成

```
┌─────────────────────────────────────────────────────────────────┐
│                        Claude Desktop / IDE                       │
│                         (MCP Client)                              │
└─────────────────────────────────────────────────────────────────┘
                                │
                                │ MCP Protocol (JSON-RPC 2.0)
                                │ via stdio
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                    MV Generator MCP Server                        │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │                      Tool Handlers                           │ │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐       │ │
│  │  │ Project  │ │Storyboard│ │  Image   │ │  Video   │       │ │
│  │  │ Manager  │ │ Generator│ │ Generator│ │ Generator│       │ │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘       │ │
│  └─────────────────────────────────────────────────────────────┘ │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │                     Core Services                            │ │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐       │ │
│  │  │ Session  │ │  State   │ │  Asset   │ │  Export  │       │ │
│  │  │ Manager  │ │ Manager  │ │ Manager  │ │  Manager │       │ │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘       │ │
│  └─────────────────────────────────────────────────────────────┘ │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │                    External Clients                          │ │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐                     │ │
│  │  │ Veo 3    │ │ Imagen 3 │ │  Audio   │                     │ │
│  │  │ Client   │ │ Client   │ │ Analyzer │                     │ │
│  │  └──────────┘ └──────────┘ └──────────┘                     │ │
│  └─────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                                │
                    ┌───────────┴───────────┐
                    ▼                       ▼
        ┌─────────────────┐     ┌─────────────────┐
        │   Google Cloud   │     │   Local File    │
        │   (Vertex AI)    │     │    Storage      │
        └─────────────────┘     └─────────────────┘
```

### 1.2 ディレクトリ構成

```
mv-generator-mcp/
├── cmd/
│   └── server/
│       └── main.go              # エントリーポイント
├── internal/
│   ├── server/
│   │   └── server.go            # MCPサーバー初期化
│   ├── tools/
│   │   ├── project.go           # プロジェクト管理ツール
│   │   ├── storyboard.go        # ストーリーボードツール
│   │   ├── image.go             # 画像生成ツール
│   │   ├── video.go             # 動画生成ツール
│   │   └── export.go            # 出力ツール
│   ├── services/
│   │   ├── veo/
│   │   │   ├── client.go        # Veo 3 APIクライアント
│   │   │   └── types.go         # Veo 3 型定義
│   │   ├── imagen/
│   │   │   └── client.go        # Imagen 3 APIクライアント
│   │   ├── audio/
│   │   │   └── analyzer.go      # 音声分析サービス
│   │   └── prompt/
│   │       └── builder.go       # プロンプト構築サービス
│   ├── domain/
│   │   ├── project.go           # プロジェクトドメイン
│   │   ├── cut.go               # カットドメイン
│   │   └── storyboard.go        # ストーリーボードドメイン
│   ├── storage/
│   │   ├── local.go             # ローカルストレージ
│   │   └── gcs.go               # GCSストレージ
│   └── config/
│       └── config.go            # 設定管理
├── pkg/
│   └── ffmpeg/
│       └── ffmpeg.go            # FFmpegラッパー
├── docs/
│   ├── 01_requirements.md
│   ├── 02_technical_spec.md
│   └── 03_api_design.md
├── go.mod
├── go.sum
└── README.md
```

---

## 2. MCP SDK実装

### 2.1 使用SDK

**公式SDK**: `github.com/modelcontextprotocol/go-sdk`

```bash
go get github.com/modelcontextprotocol/go-sdk
```

### 2.2 サーバー初期化

```go
package server

import (
    "context"
    "github.com/modelcontextprotocol/go-sdk/mcp"
)

func NewMVGeneratorServer() *mcp.Server {
    server := mcp.NewServer(&mcp.Implementation{
        Name:    "mv-generator",
        Version: "1.0.0",
    }, &mcp.ServerOptions{
        Capabilities: &mcp.ServerCapabilities{
            Tools: &mcp.ToolsCapability{},
        },
    })

    // ツール登録
    registerProjectTools(server)
    registerStoryboardTools(server)
    registerImageTools(server)
    registerVideoTools(server)
    registerExportTools(server)

    return server
}

func Run(ctx context.Context) error {
    server := NewMVGeneratorServer()
    return server.Run(ctx, &mcp.StdioTransport{})
}
```

### 2.3 ツール定義パターン

```go
// 型安全な入力定義
type GenerateCutImageInput struct {
    ProjectID string `json:"project_id" jsonschema:"required,description=プロジェクトID"`
    CutID     string `json:"cut_id" jsonschema:"required,description=カットID"`
    Prompt    string `json:"prompt" jsonschema:"description=追加プロンプト（オプション）"`
    Count     int    `json:"count" jsonschema:"default=2,description=生成枚数（1-4）"`
}

type GenerateCutImageOutput struct {
    Images []GeneratedImage `json:"images"`
    CutID  string           `json:"cut_id"`
}

type GeneratedImage struct {
    ID       string `json:"id"`
    URL      string `json:"url"`
    LocalPath string `json:"local_path"`
}

func GenerateCutImage(ctx context.Context, req *mcp.CallToolRequest, input GenerateCutImageInput) (*mcp.CallToolResult, GenerateCutImageOutput, error) {
    // 実装
    output := GenerateCutImageOutput{
        CutID: input.CutID,
        Images: []GeneratedImage{
            {ID: "img_001", URL: "...", LocalPath: "..."},
        },
    }
    return nil, output, nil
}

// サーバーへの登録
func registerImageTools(server *mcp.Server) {
    mcp.AddTool(server, &mcp.Tool{
        Name:        "mv_generate_cut_image",
        Description: "指定カットの画像を生成します。複数候補を生成し、ユーザーに選択させることができます。",
    }, GenerateCutImage)
}
```

---

## 3. Veo 3 統合

### 3.1 クライアント実装

```go
package veo

import (
    "context"
    "time"

    "google.golang.org/genai"
)

type Client struct {
    genaiClient *genai.Client
    model       string
}

type Config struct {
    ProjectID string
    Location  string
    Model     string // "veo-3.0-generate-001" or "veo-3.0-fast-generate-001"
}

func NewClient(ctx context.Context, cfg Config) (*Client, error) {
    client, err := genai.NewClient(ctx, &genai.ClientConfig{
        Project:  cfg.ProjectID,
        Location: cfg.Location,
        Backend:  genai.BackendVertexAI,
    })
    if err != nil {
        return nil, err
    }

    model := cfg.Model
    if model == "" {
        model = "veo-3.0-generate-001" // デフォルト
    }

    return &Client{
        genaiClient: client,
        model:       model,
    }, nil
}

type GenerateVideoRequest struct {
    Prompt          string
    Image           []byte // Image-to-Video用（nil可）
    DurationSeconds int32  // 4, 6, 8
    AspectRatio     string // "16:9", "9:16"
    Resolution      string // "720p", "1080p"
    GenerateAudio   bool
    NegativePrompt  string
    Seed            *uint32
}

type GenerateVideoResult struct {
    VideoURL   string
    VideoBytes []byte
    Duration   time.Duration
}

func (c *Client) GenerateVideo(ctx context.Context, req GenerateVideoRequest) (*GenerateVideoResult, error) {
    // デフォルト値設定
    if req.DurationSeconds == 0 {
        req.DurationSeconds = 8
    }
    if req.AspectRatio == "" {
        req.AspectRatio = "16:9"
    }
    if req.Resolution == "" {
        req.Resolution = "1080p"
    }

    config := &genai.GenerateVideosConfig{
        NumberOfVideos:  genai.Ptr[int32](1),
        DurationSeconds: genai.Ptr(req.DurationSeconds),
        AspectRatio:     req.AspectRatio,
        Resolution:      req.Resolution,
        GenerateAudio:   genai.Ptr(req.GenerateAudio),
    }

    if req.NegativePrompt != "" {
        config.NegativePrompt = req.NegativePrompt
    }
    if req.Seed != nil {
        config.Seed = req.Seed
    }

    var image *genai.Image
    if req.Image != nil {
        image = &genai.Image{
            ImageBytes: req.Image,
        }
    }

    // 動画生成開始
    operation, err := c.genaiClient.Models.GenerateVideos(ctx, c.model, req.Prompt, image, config)
    if err != nil {
        return nil, err
    }

    // 完了まで待機
    result, err := c.waitForCompletion(ctx, operation)
    if err != nil {
        return nil, err
    }

    return result, nil
}

func (c *Client) waitForCompletion(ctx context.Context, op *genai.GenerateVideosOperation) (*GenerateVideoResult, error) {
    ticker := time.NewTicker(10 * time.Second)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return nil, ctx.Err()
        case <-ticker.C:
            op, err := c.genaiClient.Operations.GetVideosOperation(ctx, op, nil)
            if err != nil {
                return nil, err
            }

            if op.Done {
                if len(op.Response.GeneratedVideos) == 0 {
                    return nil, fmt.Errorf("no videos generated")
                }

                video := op.Response.GeneratedVideos[0]

                // 動画をダウンロード
                videoBytes, err := c.genaiClient.Files.Download(ctx,
                    genai.NewDownloadURIFromGeneratedVideo(video),
                    nil,
                )
                if err != nil {
                    return nil, err
                }

                return &GenerateVideoResult{
                    VideoURL:   video.Video.URI,
                    VideoBytes: videoBytes,
                }, nil
            }
        }
    }
}

func (c *Client) Close() error {
    return c.genaiClient.Close()
}
```

### 3.2 Image-to-Video対応

```go
func (c *Client) GenerateVideoFromImage(ctx context.Context, imagePath string, prompt string, opts ...VideoOption) (*GenerateVideoResult, error) {
    imageBytes, err := os.ReadFile(imagePath)
    if err != nil {
        return nil, fmt.Errorf("failed to read image: %w", err)
    }

    req := GenerateVideoRequest{
        Prompt: prompt,
        Image:  imageBytes,
    }

    for _, opt := range opts {
        opt(&req)
    }

    return c.GenerateVideo(ctx, req)
}

// オプションパターン
type VideoOption func(*GenerateVideoRequest)

func WithDuration(seconds int32) VideoOption {
    return func(r *GenerateVideoRequest) {
        r.DurationSeconds = seconds
    }
}

func WithResolution(resolution string) VideoOption {
    return func(r *GenerateVideoRequest) {
        r.Resolution = resolution
    }
}

func WithAspectRatio(ratio string) VideoOption {
    return func(r *GenerateVideoRequest) {
        r.AspectRatio = ratio
    }
}

func WithAudio(enable bool) VideoOption {
    return func(r *GenerateVideoRequest) {
        r.GenerateAudio = enable
    }
}
```

---

## 4. ドメインモデル

### 4.1 プロジェクト

```go
package domain

import (
    "time"
)

type Project struct {
    ID          string            `json:"id"`
    Name        string            `json:"name"`
    Description string            `json:"description"`
    MusicInfo   *MusicInfo        `json:"music_info,omitempty"`
    Storyboard  *Storyboard       `json:"storyboard,omitempty"`
    Settings    ProjectSettings   `json:"settings"`
    Status      ProjectStatus     `json:"status"`
    CreatedAt   time.Time         `json:"created_at"`
    UpdatedAt   time.Time         `json:"updated_at"`
}

type MusicInfo struct {
    FilePath    string        `json:"file_path"`
    Title       string        `json:"title"`
    Artist      string        `json:"artist"`
    Duration    time.Duration `json:"duration"`
    BPM         float64       `json:"bpm"`
    Sections    []Section     `json:"sections"`
    Lyrics      string        `json:"lyrics,omitempty"`
}

type Section struct {
    Name      string        `json:"name"`      // "intro", "verse", "chorus", etc.
    StartTime time.Duration `json:"start_time"`
    EndTime   time.Duration `json:"end_time"`
    Mood      string        `json:"mood,omitempty"`
}

type ProjectSettings struct {
    DefaultResolution  string `json:"default_resolution"`  // "720p", "1080p"
    DefaultAspectRatio string `json:"default_aspect_ratio"` // "16:9", "9:16"
    StylePreset        string `json:"style_preset,omitempty"`
    ColorPalette       []string `json:"color_palette,omitempty"`
}

type ProjectStatus string

const (
    ProjectStatusDraft      ProjectStatus = "draft"
    ProjectStatusInProgress ProjectStatus = "in_progress"
    ProjectStatusCompleted  ProjectStatus = "completed"
)
```

### 4.2 ストーリーボード・カット

```go
type Storyboard struct {
    ID        string    `json:"id"`
    ProjectID string    `json:"project_id"`
    Cuts      []Cut     `json:"cuts"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type Cut struct {
    ID           string        `json:"id"`
    Index        int           `json:"index"`
    StartTime    time.Duration `json:"start_time"`
    EndTime      time.Duration `json:"end_time"`
    Duration     time.Duration `json:"duration"`

    // プロンプト関連
    BasePrompt   string        `json:"base_prompt"`
    StylePrompt  string        `json:"style_prompt,omitempty"`
    FinalPrompt  string        `json:"final_prompt"`
    NegativePrompt string      `json:"negative_prompt,omitempty"`

    // カメラワーク
    CameraMotion CameraMotion  `json:"camera_motion,omitempty"`

    // 生成結果
    ImageAssets  []ImageAsset  `json:"image_assets,omitempty"`
    VideoAsset   *VideoAsset   `json:"video_asset,omitempty"`

    // 状態
    Status       CutStatus     `json:"status"`

    // メタデータ
    SectionName  string        `json:"section_name,omitempty"` // 対応する楽曲セクション
    Lyrics       string        `json:"lyrics,omitempty"`       // このカットに対応する歌詞
}

type CameraMotion struct {
    Type      string  `json:"type"`      // "static", "pan_left", "pan_right", "zoom_in", "zoom_out", "tilt_up", "tilt_down"
    Speed     string  `json:"speed"`     // "slow", "medium", "fast"
    Intensity float64 `json:"intensity"` // 0.0 - 1.0
}

type ImageAsset struct {
    ID         string    `json:"id"`
    LocalPath  string    `json:"local_path"`
    URL        string    `json:"url,omitempty"`
    IsSelected bool      `json:"is_selected"`
    IsUserProvided bool  `json:"is_user_provided"`
    GeneratedAt time.Time `json:"generated_at"`
}

type VideoAsset struct {
    ID          string        `json:"id"`
    LocalPath   string        `json:"local_path"`
    URL         string        `json:"url,omitempty"`
    Duration    time.Duration `json:"duration"`
    Resolution  string        `json:"resolution"`
    IsApproved  bool          `json:"is_approved"`
    GeneratedAt time.Time     `json:"generated_at"`
    Version     int           `json:"version"`
}

type CutStatus string

const (
    CutStatusPending         CutStatus = "pending"
    CutStatusImageGenerating CutStatus = "image_generating"
    CutStatusImageReady      CutStatus = "image_ready"
    CutStatusImageApproved   CutStatus = "image_approved"
    CutStatusVideoGenerating CutStatus = "video_generating"
    CutStatusVideoReady      CutStatus = "video_ready"
    CutStatusVideoApproved   CutStatus = "video_approved"
    CutStatusCompleted       CutStatus = "completed"
)
```

---

## 5. プロンプト最適化システム

### 5.1 プロンプトビルダー

```go
package prompt

type Builder struct {
    templates map[string]Template
}

type Template struct {
    Name        string
    BasePrompt  string
    StyleHints  []string
    Quality     []string
    Negative    []string
}

// MVジャンル別テンプレート
var GenreTemplates = map[string]Template{
    "cinematic": {
        Name:       "Cinematic",
        BasePrompt: "cinematic shot, professional filmmaking",
        StyleHints: []string{"dramatic lighting", "depth of field", "film grain"},
        Quality:    []string{"8K resolution", "HDR", "photorealistic"},
        Negative:   []string{"amateur", "blurry", "overexposed"},
    },
    "anime": {
        Name:       "Anime Style",
        BasePrompt: "anime style animation, japanese animation",
        StyleHints: []string{"vibrant colors", "cel shading", "expressive"},
        Quality:    []string{"high quality anime", "detailed background"},
        Negative:   []string{"3D render", "realistic", "western cartoon"},
    },
    "abstract": {
        Name:       "Abstract Visual",
        BasePrompt: "abstract art, motion graphics",
        StyleHints: []string{"geometric shapes", "fluid motion", "color gradients"},
        Quality:    []string{"smooth animation", "visual rhythm"},
        Negative:   []string{"realistic", "figurative", "static"},
    },
    "retro": {
        Name:       "Retro/Vintage",
        BasePrompt: "retro aesthetic, vintage style",
        StyleHints: []string{"VHS effect", "80s neon", "synthwave"},
        Quality:    []string{"nostalgic feel", "period accurate"},
        Negative:   []string{"modern", "clean", "minimalist"},
    },
}

func (b *Builder) Build(cut *domain.Cut, style string) string {
    template := b.templates[style]

    parts := []string{
        cut.BasePrompt,
        template.BasePrompt,
    }

    // スタイルヒント追加
    parts = append(parts, template.StyleHints...)

    // 品質修飾子追加
    parts = append(parts, template.Quality...)

    // カメラモーション追加
    if cut.CameraMotion.Type != "" {
        parts = append(parts, formatCameraMotion(cut.CameraMotion))
    }

    return strings.Join(parts, ", ")
}

func formatCameraMotion(cm domain.CameraMotion) string {
    motionMap := map[string]string{
        "pan_left":   "camera panning left",
        "pan_right":  "camera panning right",
        "zoom_in":    "camera slowly zooming in",
        "zoom_out":   "camera slowly zooming out",
        "tilt_up":    "camera tilting upward",
        "tilt_down":  "camera tilting downward",
        "dolly":      "dolly camera movement",
        "static":     "static camera shot",
    }

    motion := motionMap[cm.Type]
    if cm.Speed == "slow" {
        motion = "very slow " + motion
    } else if cm.Speed == "fast" {
        motion = "dynamic fast " + motion
    }

    return motion
}
```

### 5.2 歌詞からのプロンプト生成

```go
type LyricsToPromptConverter struct {
    // LLMを使用して歌詞を視覚的なプロンプトに変換
}

func (c *LyricsToPromptConverter) Convert(lyrics string, mood string, style string) (string, error) {
    // 歌詞のキーワード抽出
    keywords := extractKeywords(lyrics)

    // メタファーの視覚化
    visualElements := visualizeMetaphors(keywords)

    // 感情に基づく色彩・雰囲気の追加
    atmosphere := moodToAtmosphere(mood)

    return buildPrompt(visualElements, atmosphere, style), nil
}

func moodToAtmosphere(mood string) string {
    moodMap := map[string]string{
        "happy":      "bright, warm lighting, vibrant colors, joyful atmosphere",
        "sad":        "blue tones, soft shadows, melancholic atmosphere, rain",
        "energetic":  "dynamic lighting, bold colors, high contrast, movement",
        "romantic":   "soft pink hues, golden hour lighting, dreamy bokeh",
        "dark":       "low key lighting, deep shadows, noir style, mysterious",
        "peaceful":   "natural light, pastel colors, serene landscape",
    }
    return moodMap[mood]
}
```

---

## 6. ワークフロー状態管理

### 6.1 状態遷移図

```
[Project Created]
        │
        ▼
[Music Analyzed] ────► [Storyboard Generated]
                              │
                              ▼
                     ┌────────────────────┐
                     │   For Each Cut:    │
                     │                    │
                     │  [Pending]         │
                     │      │             │
                     │      ▼             │
                     │  ┌───┴───┐         │
                     │  │       │         │
                     │  ▼       ▼         │
                     │[AI Gen] [User      │
                     │         Upload]    │
                     │  │       │         │
                     │  └───┬───┘         │
                     │      ▼             │
                     │ [Image Ready]      │
                     │      │             │
                     │      ▼             │
                     │ [Image Approved]   │
                     │      │             │
                     │      ▼             │
                     │ [Video Generating] │
                     │      │             │
                     │      ▼             │
                     │ [Video Ready]      │
                     │      │             │
                     │      ▼             │
                     │ [Video Approved]   │
                     │      │             │
                     │      ▼             │
                     │ [Completed]        │
                     └────────────────────┘
                              │
                              ▼
                     [All Cuts Completed]
                              │
                              ▼
                     [Final Export]
```

### 6.2 状態管理実装

```go
package services

type WorkflowManager struct {
    projectRepo ProjectRepository
    cutRepo     CutRepository
    veoClient   *veo.Client
}

func (m *WorkflowManager) ProcessCutImage(ctx context.Context, cutID string, action ImageAction) error {
    cut, err := m.cutRepo.Get(ctx, cutID)
    if err != nil {
        return err
    }

    switch action.Type {
    case "generate":
        return m.generateImage(ctx, cut, action.Count)
    case "upload":
        return m.uploadImage(ctx, cut, action.ImagePath)
    case "select":
        return m.selectImage(ctx, cut, action.ImageID)
    case "approve":
        return m.approveImage(ctx, cut)
    case "regenerate":
        return m.generateImage(ctx, cut, action.Count)
    }

    return nil
}

func (m *WorkflowManager) generateImage(ctx context.Context, cut *domain.Cut, count int) error {
    cut.Status = domain.CutStatusImageGenerating
    m.cutRepo.Update(ctx, cut)

    // 画像生成（Imagen 3等を使用）
    images, err := m.imagenClient.Generate(ctx, cut.FinalPrompt, count)
    if err != nil {
        return err
    }

    for _, img := range images {
        cut.ImageAssets = append(cut.ImageAssets, domain.ImageAsset{
            ID:         generateID(),
            LocalPath:  img.LocalPath,
            GeneratedAt: time.Now(),
        })
    }

    cut.Status = domain.CutStatusImageReady
    return m.cutRepo.Update(ctx, cut)
}
```

---

## 7. 設定管理

### 7.1 設定ファイル

```go
package config

type Config struct {
    Server    ServerConfig    `json:"server"`
    Google    GoogleConfig    `json:"google"`
    Storage   StorageConfig   `json:"storage"`
    Defaults  DefaultsConfig  `json:"defaults"`
}

type ServerConfig struct {
    Name    string `json:"name"`
    Version string `json:"version"`
}

type GoogleConfig struct {
    ProjectID string `json:"project_id"`
    Location  string `json:"location"`
    VeoModel  string `json:"veo_model"`
}

type StorageConfig struct {
    Type      string `json:"type"` // "local" or "gcs"
    LocalPath string `json:"local_path,omitempty"`
    GCSBucket string `json:"gcs_bucket,omitempty"`
}

type DefaultsConfig struct {
    Resolution     string `json:"resolution"`
    AspectRatio    string `json:"aspect_ratio"`
    VideoDuration  int    `json:"video_duration"`
    GenerateAudio  bool   `json:"generate_audio"`
    ImageCount     int    `json:"image_count"`
}

func Load() (*Config, error) {
    // 環境変数またはファイルから設定を読み込み
    cfg := &Config{
        Server: ServerConfig{
            Name:    "mv-generator",
            Version: "1.0.0",
        },
        Google: GoogleConfig{
            ProjectID: os.Getenv("GOOGLE_CLOUD_PROJECT"),
            Location:  getEnvOrDefault("GOOGLE_CLOUD_LOCATION", "us-central1"),
            VeoModel:  getEnvOrDefault("VEO_MODEL", "veo-3.0-generate-001"),
        },
        Storage: StorageConfig{
            Type:      getEnvOrDefault("STORAGE_TYPE", "local"),
            LocalPath: getEnvOrDefault("STORAGE_LOCAL_PATH", "./output"),
        },
        Defaults: DefaultsConfig{
            Resolution:    "1080p",
            AspectRatio:   "16:9",
            VideoDuration: 8,
            GenerateAudio: true,
            ImageCount:    2,
        },
    }

    return cfg, nil
}
```

---

## 8. エラーハンドリング

### 8.1 カスタムエラー型

```go
package errors

type MVError struct {
    Code    ErrorCode
    Message string
    Cause   error
}

type ErrorCode string

const (
    ErrProjectNotFound     ErrorCode = "PROJECT_NOT_FOUND"
    ErrCutNotFound         ErrorCode = "CUT_NOT_FOUND"
    ErrImageGenerationFail ErrorCode = "IMAGE_GENERATION_FAILED"
    ErrVideoGenerationFail ErrorCode = "VIDEO_GENERATION_FAILED"
    ErrInvalidState        ErrorCode = "INVALID_STATE"
    ErrQuotaExceeded       ErrorCode = "QUOTA_EXCEEDED"
    ErrInvalidInput        ErrorCode = "INVALID_INPUT"
)

func (e *MVError) Error() string {
    if e.Cause != nil {
        return fmt.Sprintf("%s: %s (cause: %v)", e.Code, e.Message, e.Cause)
    }
    return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// MCP向けエラーレスポンス生成
func ToMCPError(err error) *mcp.CallToolResult {
    if mvErr, ok := err.(*MVError); ok {
        return &mcp.CallToolResult{
            IsError: true,
            Content: []mcp.Content{
                mcp.TextContent{
                    Type: "text",
                    Text: fmt.Sprintf("Error [%s]: %s", mvErr.Code, mvErr.Message),
                },
            },
        }
    }
    return &mcp.CallToolResult{
        IsError: true,
        Content: []mcp.Content{
            mcp.TextContent{Type: "text", Text: err.Error()},
        },
    }
}
```

---

## 9. 依存関係

### 9.1 go.mod

```go
module github.com/ryomak/mv-generator-mcp

go 1.22

require (
    github.com/modelcontextprotocol/go-sdk v1.2.0
    google.golang.org/genai v0.x.x
    github.com/google/uuid v1.6.0
)
```

### 9.2 必要な外部ツール

- **FFmpeg**: 動画結合・変換に使用
- **gcloud CLI**: 認証に使用（ADC）
