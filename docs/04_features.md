# MV Generator MCP Server - 独創的機能詳細

## 概要

このドキュメントでは、MV Generator MCPサーバーの独創的な機能について詳細に説明します。これらの機能は、他のMV生成ツールとの差別化要素であり、より高品質で一貫性のあるMV制作を可能にします。

---

## 1. キャラクター顔固定機能（Character Consistency Engine）

### 1.1 機能概要

MV全体で同一キャラクターの外見（特に顔）を一貫して維持する機能です。AI生成動画の課題である「カットごとに顔が変わる問題」を解決します。

### 1.2 実装アプローチ

#### アプローチA: 参照画像 + 詳細プロンプト

```
[参照画像の処理フロー]

1. 顔画像アップロード
   ↓
2. 画像分析（Gemini Vision等）
   - 髪の色・スタイル
   - 目の色・形
   - 肌の色
   - 顔の特徴
   - 服装スタイル
   ↓
3. キャラクタープロンプト自動生成
   ↓
4. 各カットのプロンプトに統合
```

**生成されるプロンプト例:**
```
"young woman, age 20s, long flowing pink hair reaching her waist,
bright blue eyes with gentle expression, fair skin, heart-shaped face,
wearing a white summer dress, anime style illustration"
```

#### アプローチB: Image-to-Video活用

Veo 3のImage-to-Video機能を活用し、キャラクターが映った参照画像を各カットの開始フレームとして使用。

```
[Image-to-Video フロー]

1. キャラクター参照画像を登録
   ↓
2. 各カット用に参照画像を基にした開始画像を生成
   （ポーズ、表情、背景を変更）
   ↓
3. 開始画像からImage-to-Videoで動画生成
```

### 1.3 キャラクター属性定義

```go
type CharacterAttributes struct {
    // 基本情報
    Name        string `json:"name"`
    Role        string `json:"role"` // protagonist, supporting, background

    // 顔の特徴
    FaceShape   string `json:"face_shape"`   // round, oval, heart, square
    EyeColor    string `json:"eye_color"`
    EyeShape    string `json:"eye_shape"`    // almond, round, upturned

    // 髪
    HairColor   string `json:"hair_color"`
    HairLength  string `json:"hair_length"`  // short, medium, long
    HairStyle   string `json:"hair_style"`   // straight, wavy, curly

    // 体型
    SkinTone    string `json:"skin_tone"`    // fair, medium, dark
    BodyType    string `json:"body_type"`    // slim, average, athletic
    Height      string `json:"height"`       // short, average, tall

    // スタイル
    AgeRange    string `json:"age_range"`    // teen, 20s, 30s, etc.
    ClothingStyle string `json:"clothing_style"`

    // 特徴的な要素
    DistinguishingFeatures []string `json:"distinguishing_features"`
    Accessories []string `json:"accessories"`
}
```

### 1.4 表情バリエーション

```go
type ExpressionPreset string

const (
    ExpressionNeutral    ExpressionPreset = "neutral"
    ExpressionHappy      ExpressionPreset = "happy"
    ExpressionSad        ExpressionPreset = "sad"
    ExpressionAngry      ExpressionPreset = "angry"
    ExpressionSurprised  ExpressionPreset = "surprised"
    ExpressionThoughtful ExpressionPreset = "thoughtful"
    ExpressionDetermined ExpressionPreset = "determined"
    ExpressionPlayful    ExpressionPreset = "playful"
)

var ExpressionPrompts = map[ExpressionPreset]string{
    ExpressionNeutral:    "calm neutral expression",
    ExpressionHappy:      "bright smile, joyful expression, eyes sparkling",
    ExpressionSad:        "melancholic expression, slight frown, teary eyes",
    ExpressionAngry:      "fierce expression, furrowed brows, intense gaze",
    ExpressionSurprised:  "wide eyes, open mouth, shocked expression",
    ExpressionThoughtful: "pensive look, gazing into distance, contemplative",
    ExpressionDetermined: "resolute expression, confident gaze, firm jaw",
    ExpressionPlayful:    "mischievous smile, winking, playful demeanor",
}
```

---

## 2. ビートシンク動画生成（Beat-Sync Engine）

### 2.1 機能概要

楽曲のBPMとビートに合わせて動画の動きやカット切り替えを自動同期する機能です。

### 2.2 BPM分析

```go
type BeatAnalysis struct {
    BPM           float64        `json:"bpm"`
    BeatInterval  time.Duration  `json:"beat_interval"` // 1ビートの間隔
    Beats         []Beat         `json:"beats"`         // ビートのタイムスタンプ
    Downbeats     []Beat         `json:"downbeats"`     // 強拍のタイムスタンプ
    Phrases       []Phrase       `json:"phrases"`       // フレーズ区切り
}

type Beat struct {
    Time     time.Duration `json:"time"`
    Strength float64       `json:"strength"` // 0.0-1.0
    Type     string        `json:"type"`     // downbeat, upbeat
}
```

### 2.3 ビートシンク戦略

#### 戦略1: カット切り替えのビート同期

```
[切り替えルール]

- 強拍（1拍目）でカット切り替え
- 4小節 or 8小節ごとの切り替えを基本
- サビでは2小節ごとの高速切り替え
- ブリッジでは長めのカット維持
```

#### 戦略2: カメラモーションのビート同期

```go
type BeatSyncCameraMotion struct {
    BeatTrigger    string  `json:"beat_trigger"`    // every_beat, every_2beats, downbeat_only
    MotionType     string  `json:"motion_type"`     // pulse_zoom, shake, pan
    Intensity      float64 `json:"intensity"`       // ビート強度に連動
    SyncPrecision  string  `json:"sync_precision"`  // tight, loose
}
```

**プロンプト生成例:**
```
"dynamic camera movement synced to 120 BPM, subtle zoom pulse on each beat,
camera shake on strong beats, rhythmic visual flow"
```

#### 戦略3: 動きのビート同期

```go
type BeatSyncMovement struct {
    ElementType string  `json:"element_type"` // character, object, particle
    MovementType string `json:"movement_type"` // bounce, sway, pulse, step
    BeatAlignment string `json:"beat_alignment"` // on_beat, off_beat, syncopated
}
```

### 2.4 セクション別設定

```go
var SectionBeatSyncPresets = map[string]BeatSyncConfig{
    "intro": {
        CutFrequency:   "8bars",
        CameraMotion:   "slow_zoom",
        MovementEnergy: 0.3,
    },
    "verse": {
        CutFrequency:   "4bars",
        CameraMotion:   "gentle_pan",
        MovementEnergy: 0.5,
    },
    "chorus": {
        CutFrequency:   "2bars",
        CameraMotion:   "dynamic",
        MovementEnergy: 0.9,
    },
    "bridge": {
        CutFrequency:   "8bars",
        CameraMotion:   "static",
        MovementEnergy: 0.4,
    },
    "outro": {
        CutFrequency:   "4bars",
        CameraMotion:   "slow_zoom_out",
        MovementEnergy: 0.3,
    },
}
```

---

## 3. スタイル一貫性エンジン（Style Consistency Engine）

### 3.1 機能概要

MV全体で統一されたビジュアルスタイル（色調、トーン、質感）を維持する機能です。

### 3.2 スタイル定義

```go
type VisualStyle struct {
    // 基本スタイル
    StylePreset     string   `json:"style_preset"`     // cinematic, anime, abstract, etc.
    SubStyle        string   `json:"sub_style"`        // noir, pastel, neon, etc.

    // カラーパレット
    PrimaryColors   []string `json:"primary_colors"`   // メインカラー（HEX）
    AccentColors    []string `json:"accent_colors"`    // アクセントカラー
    ColorMood       string   `json:"color_mood"`       // warm, cool, neutral

    // ライティング
    LightingStyle   string   `json:"lighting_style"`   // natural, dramatic, soft, hard
    TimeOfDay       string   `json:"time_of_day"`      // dawn, day, golden_hour, night

    // 質感
    TextureStyle    string   `json:"texture_style"`    // smooth, grainy, painted
    DetailLevel     string   `json:"detail_level"`     // minimal, medium, high

    // 雰囲気
    Atmosphere      string   `json:"atmosphere"`       // dreamy, gritty, clean, vintage
}
```

### 3.3 スタイルプリセット

```go
var StylePresets = map[string]VisualStyle{
    "cinematic_noir": {
        StylePreset:   "cinematic",
        SubStyle:      "noir",
        ColorMood:     "cool",
        LightingStyle: "dramatic",
        Atmosphere:    "gritty",
        // プロンプト生成: "film noir style, high contrast, dramatic shadows,
        //                 desaturated colors with hints of blue, cinematic
        //                 composition, moody atmosphere"
    },
    "anime_pastel": {
        StylePreset:   "anime",
        SubStyle:      "pastel",
        ColorMood:     "warm",
        LightingStyle: "soft",
        Atmosphere:    "dreamy",
        // プロンプト生成: "anime style, soft pastel colors, gentle lighting,
        //                 dreamy atmosphere, watercolor-like quality,
        //                 Japanese animation aesthetic"
    },
    "cyberpunk_neon": {
        StylePreset:   "futuristic",
        SubStyle:      "cyberpunk",
        ColorMood:     "cool",
        LightingStyle: "hard",
        Atmosphere:    "gritty",
        // プロンプト生成: "cyberpunk aesthetic, neon lights, purple and cyan
        //                 color scheme, rain-soaked streets, holographic
        //                 displays, futuristic technology"
    },
}
```

### 3.4 カラーパレット統一

```go
type ColorPalette struct {
    Name        string     `json:"name"`
    Colors      []Color    `json:"colors"`
    Ratios      []float64  `json:"ratios"`      // 各色の使用比率
    Harmony     string     `json:"harmony"`      // complementary, analogous, triadic
}

type Color struct {
    Name    string `json:"name"`
    Hex     string `json:"hex"`
    Role    string `json:"role"` // primary, secondary, accent, background
}

// カラーパレットからプロンプト修飾子を生成
func (p *ColorPalette) ToPromptModifier() string {
    colorDescs := []string{}
    for _, c := range p.Colors {
        colorDescs = append(colorDescs, fmt.Sprintf("%s %s tones", c.Name, c.Role))
    }
    return fmt.Sprintf("color palette featuring %s, %s color harmony",
        strings.Join(colorDescs, ", "), p.Harmony)
}
```

---

## 4. 歌詞ビジュアライザー（Lyrics Visualizer）

### 4.1 機能概要

歌詞の内容を解析し、対応するビジュアルシーンを自動提案・生成する機能です。

### 4.2 歌詞解析パイプライン

```
[歌詞解析フロー]

1. 歌詞テキスト入力
   ↓
2. セクション分割（Aメロ、Bメロ、サビ等）
   ↓
3. キーワード・キーフレーズ抽出
   ↓
4. 感情分析（ポジティブ/ネガティブ/ニュートラル）
   ↓
5. メタファー・比喩の検出
   ↓
6. ビジュアル要素への変換
   ↓
7. シーンプロンプト生成
```

### 4.3 メタファーのビジュアル化

```go
type MetaphorMapping struct {
    Phrase      string   `json:"phrase"`
    Literal     string   `json:"literal"`      // 文字通りの意味
    Visual      string   `json:"visual"`       // ビジュアル表現
    Mood        string   `json:"mood"`
    Elements    []string `json:"elements"`     // 具体的な視覚要素
}

var CommonMetaphors = map[string]MetaphorMapping{
    "heart broken": {
        Phrase:   "heart broken",
        Literal:  "emotional pain from loss",
        Visual:   "glass heart shattering, falling pieces catching light",
        Mood:     "melancholic",
        Elements: []string{"broken glass", "fragments", "dim lighting", "slow motion"},
    },
    "flying high": {
        Phrase:   "flying high",
        Literal:  "feeling of freedom and joy",
        Visual:   "soaring through clouds, sun rays breaking through",
        Mood:     "euphoric",
        Elements: []string{"clouds", "sky", "sunlight", "wind effects"},
    },
    "drowning": {
        Phrase:   "drowning",
        Literal:  "overwhelmed by emotions",
        Visual:   "sinking in deep blue water, light fading above",
        Mood:     "desperate",
        Elements: []string{"underwater", "bubbles", "fading light", "floating fabric"},
    },
    "fire inside": {
        Phrase:   "fire inside",
        Literal:  "passion and determination",
        Visual:   "flames emanating from chest, warm orange glow",
        Mood:     "passionate",
        Elements: []string{"fire", "warm colors", "glowing effects", "intensity"},
    },
}
```

### 4.4 感情-色彩マッピング

```go
var EmotionColorMap = map[string]ColorScheme{
    "joy": {
        Primary:   "#FFD700", // Gold
        Secondary: "#FFA500", // Orange
        Accent:    "#FFFF00", // Yellow
        Lighting:  "bright, warm",
    },
    "sadness": {
        Primary:   "#4169E1", // Royal Blue
        Secondary: "#6A5ACD", // Slate Blue
        Accent:    "#B0C4DE", // Light Steel Blue
        Lighting:  "dim, cool",
    },
    "anger": {
        Primary:   "#DC143C", // Crimson
        Secondary: "#FF4500", // Orange Red
        Accent:    "#8B0000", // Dark Red
        Lighting:  "harsh, dramatic",
    },
    "fear": {
        Primary:   "#2F4F4F", // Dark Slate Gray
        Secondary: "#696969", // Dim Gray
        Accent:    "#000000", // Black
        Lighting:  "shadowy, flickering",
    },
    "love": {
        Primary:   "#FF69B4", // Hot Pink
        Secondary: "#FFB6C1", // Light Pink
        Accent:    "#FF1493", // Deep Pink
        Lighting:  "soft, rosy",
    },
    "hope": {
        Primary:   "#87CEEB", // Sky Blue
        Secondary: "#E0FFFF", // Light Cyan
        Accent:    "#FFFACD", // Lemon Chiffon
        Lighting:  "golden hour, hopeful",
    },
}
```

---

## 5. インタラクティブプロンプトビルダー

### 5.1 機能概要

ユーザーがステップバイステップで高品質なプロンプトを作成できるガイド機能です。

### 5.2 プロンプト構造

```
[最終プロンプト構造]

{シーン説明} + {キャラクター情報} + {スタイル修飾子} +
{カメラ/動き} + {ライティング} + {品質修飾子} + {ネガティブプロンプト}
```

### 5.3 ガイド付き入力フロー

```go
type PromptBuildingSteps struct {
    Steps []PromptStep `json:"steps"`
}

var DefaultPromptSteps = []PromptStep{
    {
        Name:        "scene",
        Question:    "何を描写しますか？（場所、状況、アクション）",
        Examples:    []string{"森の中を歩く少女", "夕日に照らされた海岸", "未来都市の高層ビル"},
        Required:    true,
    },
    {
        Name:        "subject_detail",
        Question:    "主要な被写体の詳細は？",
        Examples:    []string{"長い黒髪、白いワンピース", "錆びた金属、蔦が絡まる"},
        Required:    false,
    },
    {
        Name:        "mood",
        Question:    "どんな雰囲気にしますか？",
        Options:     []string{"明るい", "暗い", "ノスタルジック", "未来的", "ロマンチック"},
        Required:    true,
    },
    {
        Name:        "camera",
        Question:    "カメラワークは？",
        Options:     []string{"静止", "パン", "ズームイン", "ズームアウト", "追跡"},
        Required:    false,
    },
    {
        Name:        "time_of_day",
        Question:    "時間帯は？",
        Options:     []string{"朝", "昼", "夕方", "夜", "深夜"},
        Required:    false,
    },
}
```

### 5.4 プロンプト品質スコアリング

```go
type PromptQualityScore struct {
    Overall        float64            `json:"overall"`         // 0-100
    Specificity    float64            `json:"specificity"`     // 具体性
    Clarity        float64            `json:"clarity"`         // 明確さ
    Creativity     float64            `json:"creativity"`      // 創造性
    Consistency    float64            `json:"consistency"`     // 一貫性
    Suggestions    []string           `json:"suggestions"`     // 改善提案
}

func ScorePrompt(prompt string, style VisualStyle) PromptQualityScore {
    score := PromptQualityScore{}

    // 具体性チェック
    score.Specificity = checkSpecificity(prompt)

    // 明確さチェック（曖昧な表現の検出）
    score.Clarity = checkClarity(prompt)

    // 創造性チェック（ユニークな表現の検出）
    score.Creativity = checkCreativity(prompt)

    // スタイルとの一貫性チェック
    score.Consistency = checkStyleConsistency(prompt, style)

    // 総合スコア
    score.Overall = (score.Specificity + score.Clarity +
                     score.Creativity + score.Consistency) / 4

    // 改善提案の生成
    score.Suggestions = generateSuggestions(score)

    return score
}
```

---

## 6. ムードボード連携

### 6.1 機能概要

ユーザーがアップロードした参考画像からスタイルを抽出し、MV全体に適用する機能です。

### 6.2 スタイル抽出

```go
type MoodboardAnalysis struct {
    Images          []MoodboardImage `json:"images"`
    ExtractedStyle  VisualStyle      `json:"extracted_style"`
    CommonElements  []string         `json:"common_elements"`
    ColorAnalysis   ColorAnalysis    `json:"color_analysis"`
    StylePrompt     string           `json:"style_prompt"`
}

type MoodboardImage struct {
    Path            string           `json:"path"`
    DominantColors  []string         `json:"dominant_colors"`
    Mood            string           `json:"mood"`
    StyleElements   []string         `json:"style_elements"`
    Weight          float64          `json:"weight"` // 影響度
}

// 複数画像からスタイルを統合
func AnalyzeMoodboard(images []string) (*MoodboardAnalysis, error) {
    analysis := &MoodboardAnalysis{}

    for _, imgPath := range images {
        // 各画像を分析
        imgAnalysis := analyzeImage(imgPath)
        analysis.Images = append(analysis.Images, imgAnalysis)
    }

    // 共通要素の抽出
    analysis.CommonElements = extractCommonElements(analysis.Images)

    // カラー分析の統合
    analysis.ColorAnalysis = mergeColorAnalysis(analysis.Images)

    // スタイルプロンプトの生成
    analysis.StylePrompt = generateStylePromptFromMoodboard(analysis)

    return analysis, nil
}
```

---

## 7. バージョン管理・比較

### 7.1 機能概要

各カットの生成履歴を保存し、異なるバージョン間で比較・ロールバックできる機能です。

### 7.2 バージョン構造

```go
type CutVersion struct {
    ID              string          `json:"id"`
    CutID           string          `json:"cut_id"`
    Version         int             `json:"version"`

    // 入力パラメータ
    Prompt          string          `json:"prompt"`
    NegativePrompt  string          `json:"negative_prompt"`
    Parameters      VideoParams     `json:"parameters"`

    // 生成結果
    ImageAsset      *ImageAsset     `json:"image_asset"`
    VideoAsset      *VideoAsset     `json:"video_asset"`

    // メタデータ
    CreatedAt       time.Time       `json:"created_at"`
    Notes           string          `json:"notes"`
    IsSelected      bool            `json:"is_selected"`
}

type VersionComparison struct {
    VersionA        *CutVersion     `json:"version_a"`
    VersionB        *CutVersion     `json:"version_b"`
    PromptDiff      []DiffLine      `json:"prompt_diff"`
    ParamDiff       map[string]any  `json:"param_diff"`
}
```

### 7.3 ロールバック機能

```go
func (m *VersionManager) Rollback(cutID string, targetVersion int) error {
    // 1. 対象バージョンを取得
    version, err := m.getVersion(cutID, targetVersion)
    if err != nil {
        return err
    }

    // 2. 現在の状態を新バージョンとして保存（ロールバック前）
    m.saveCurrentAsVersion(cutID)

    // 3. 対象バージョンの状態を復元
    cut, _ := m.cutRepo.Get(cutID)
    cut.FinalPrompt = version.Prompt
    cut.ImageAssets = []ImageAsset{*version.ImageAsset}
    cut.VideoAsset = version.VideoAsset

    return m.cutRepo.Update(cut)
}
```

---

## 8. 出力品質最適化

### 8.1 プロンプト最適化ルール

```go
var QualityOptimizationRules = []OptimizationRule{
    {
        Name:        "add_quality_modifiers",
        Condition:   "missing quality terms",
        Additions:   []string{"8K resolution", "high detail", "professional quality"},
    },
    {
        Name:        "add_motion_clarity",
        Condition:   "video generation",
        Additions:   []string{"smooth motion", "natural movement", "consistent lighting"},
    },
    {
        Name:        "add_style_consistency",
        Condition:   "multi-cut project",
        Additions:   []string{"consistent style", "unified color palette"},
    },
    {
        Name:        "remove_conflicting_terms",
        Condition:   "contradictory modifiers detected",
        Action:      "resolve conflicts based on priority",
    },
}
```

### 8.2 ネガティブプロンプトのベストプラクティス

```go
var DefaultNegativePrompts = map[string][]string{
    "general": {
        "blurry", "low quality", "pixelated", "artifacts",
        "distorted", "deformed", "ugly", "amateur",
    },
    "character": {
        "extra limbs", "missing limbs", "disfigured face",
        "asymmetrical eyes", "bad anatomy", "unnatural pose",
    },
    "video": {
        "flickering", "frame drops", "inconsistent lighting",
        "sudden jumps", "temporal artifacts",
    },
    "style_anime": {
        "3D render", "photorealistic", "western cartoon",
        "sketch", "unfinished",
    },
    "style_realistic": {
        "cartoon", "anime", "illustration", "painting",
        "artificial", "CGI obvious",
    },
}
```

---

## まとめ

これらの独創的機能により、MV Generator MCPサーバーは以下を実現します：

1. **一貫性**: キャラクターの顔、スタイル、色彩がMV全体で統一
2. **同期性**: 音楽のビートと映像が自然に同期
3. **創造性**: 歌詞からの自動ビジュアル化で創造的な映像を生成
4. **使いやすさ**: ガイド付きプロンプトビルダーで初心者でも高品質なプロンプトを作成
5. **柔軟性**: バージョン管理により試行錯誤を容易に
6. **品質**: 出力最適化により常に高品質な結果を出力
