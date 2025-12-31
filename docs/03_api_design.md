# MV Generator MCP Server - API/ツール設計書

## 1. ツール一覧

| カテゴリ | ツール名 | 説明 |
|----------|----------|------|
| プロジェクト | `mv_create_project` | 新規プロジェクト作成 |
| プロジェクト | `mv_load_project` | プロジェクト読み込み |
| プロジェクト | `mv_save_project` | プロジェクト保存 |
| プロジェクト | `mv_list_projects` | プロジェクト一覧取得 |
| ストーリーボード | `mv_analyze_music` | 楽曲分析 |
| ストーリーボード | `mv_generate_storyboard` | ストーリーボード自動生成 |
| ストーリーボード | `mv_edit_cut` | カット編集 |
| ストーリーボード | `mv_add_cut` | カット追加 |
| ストーリーボード | `mv_remove_cut` | カット削除 |
| ストーリーボード | `mv_reorder_cuts` | カット並び替え |
| 画像 | `mv_generate_cut_image` | カット用画像生成 |
| 画像 | `mv_upload_cut_image` | ユーザー画像アップロード |
| 画像 | `mv_select_image` | 生成画像の選択 |
| 画像 | `mv_approve_image` | 画像承認 |
| 動画 | `mv_generate_cut_video` | カット動画生成 |
| 動画 | `mv_approve_video` | 動画承認 |
| 動画 | `mv_set_video_params` | 動画パラメータ設定 |
| キャラクター | `mv_register_character` | キャラクター登録 |
| キャラクター | `mv_list_characters` | キャラクター一覧 |
| キャラクター | `mv_assign_character_to_cut` | キャラクター割り当て |
| 出力 | `mv_preview_full` | 全体プレビュー生成 |
| 出力 | `mv_export_final` | 最終動画出力 |
| ユーティリティ | `mv_get_status` | ステータス確認 |
| ユーティリティ | `mv_list_cuts` | カット一覧取得 |

---

## 2. プロジェクト管理ツール

### 2.1 mv_create_project

新しいMVプロジェクトを作成します。

**入力パラメータ**
```json
{
  "name": {
    "type": "string",
    "required": true,
    "description": "プロジェクト名"
  },
  "description": {
    "type": "string",
    "required": false,
    "description": "プロジェクトの説明"
  },
  "music_file_path": {
    "type": "string",
    "required": false,
    "description": "楽曲ファイルのパス（後から設定可）"
  },
  "settings": {
    "type": "object",
    "required": false,
    "description": "プロジェクト設定",
    "properties": {
      "resolution": {
        "type": "string",
        "enum": ["720p", "1080p"],
        "default": "1080p"
      },
      "aspect_ratio": {
        "type": "string",
        "enum": ["16:9", "9:16"],
        "default": "16:9"
      },
      "style_preset": {
        "type": "string",
        "enum": ["cinematic", "anime", "abstract", "retro", "custom"],
        "default": "cinematic"
      }
    }
  }
}
```

**出力**
```json
{
  "project_id": "proj_abc123",
  "name": "My MV Project",
  "status": "created",
  "created_at": "2025-12-30T12:00:00Z",
  "settings": {
    "resolution": "1080p",
    "aspect_ratio": "16:9",
    "style_preset": "cinematic"
  }
}
```

### 2.2 mv_load_project

既存のプロジェクトを読み込みます。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true,
    "description": "プロジェクトID"
  }
}
```

**出力**
```json
{
  "project": {
    "id": "proj_abc123",
    "name": "My MV Project",
    "description": "...",
    "music_info": { ... },
    "storyboard": { ... },
    "characters": [ ... ],
    "settings": { ... },
    "status": "in_progress",
    "created_at": "...",
    "updated_at": "..."
  }
}
```

### 2.3 mv_list_projects

プロジェクト一覧を取得します。

**入力パラメータ**
```json
{
  "status_filter": {
    "type": "string",
    "required": false,
    "enum": ["all", "draft", "in_progress", "completed"],
    "default": "all"
  },
  "limit": {
    "type": "integer",
    "required": false,
    "default": 20
  }
}
```

**出力**
```json
{
  "projects": [
    {
      "id": "proj_abc123",
      "name": "My MV Project",
      "status": "in_progress",
      "progress": 45,
      "created_at": "...",
      "updated_at": "..."
    }
  ],
  "total": 5
}
```

---

## 3. ストーリーボードツール

### 3.1 mv_analyze_music

楽曲を分析し、BPM、セクション、ムードを検出します。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "music_file_path": {
    "type": "string",
    "required": true,
    "description": "楽曲ファイルのパス"
  },
  "lyrics": {
    "type": "string",
    "required": false,
    "description": "歌詞テキスト（オプション）"
  }
}
```

**出力**
```json
{
  "music_info": {
    "title": "Song Title",
    "duration_seconds": 210,
    "bpm": 120,
    "key": "C major",
    "sections": [
      {
        "name": "intro",
        "start_time": 0,
        "end_time": 15,
        "mood": "calm",
        "suggested_cuts": 2
      },
      {
        "name": "verse1",
        "start_time": 15,
        "end_time": 45,
        "mood": "building",
        "lyrics_excerpt": "...",
        "suggested_cuts": 4
      },
      {
        "name": "chorus1",
        "start_time": 45,
        "end_time": 75,
        "mood": "energetic",
        "lyrics_excerpt": "...",
        "suggested_cuts": 4
      }
    ]
  }
}
```

### 3.2 mv_generate_storyboard

楽曲分析結果に基づいてストーリーボードを自動生成します。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "concept": {
    "type": "string",
    "required": false,
    "description": "MVのコンセプト・テーマ（オプション）"
  },
  "style_hints": {
    "type": "array",
    "items": { "type": "string" },
    "required": false,
    "description": "スタイルヒント（例: 'neon', 'nature', 'urban'）"
  },
  "cut_duration": {
    "type": "integer",
    "required": false,
    "default": 8,
    "description": "各カットの目標秒数（4, 6, 8）"
  }
}
```

**出力**
```json
{
  "storyboard_id": "sb_xyz789",
  "total_cuts": 25,
  "estimated_duration": 200,
  "cuts": [
    {
      "id": "cut_001",
      "index": 0,
      "start_time": 0,
      "end_time": 8,
      "duration": 8,
      "section_name": "intro",
      "base_prompt": "A vast cosmic landscape, stars forming slowly, nebula colors",
      "style_prompt": "cinematic, 8K, dramatic lighting",
      "camera_motion": {
        "type": "zoom_out",
        "speed": "slow"
      },
      "status": "pending"
    }
  ],
  "message": "ストーリーボードが生成されました。各カットの確認・編集後、画像生成に進んでください。"
}
```

### 3.3 mv_edit_cut

個別のカットを編集します。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "cut_id": {
    "type": "string",
    "required": true
  },
  "updates": {
    "type": "object",
    "required": true,
    "properties": {
      "base_prompt": { "type": "string" },
      "style_prompt": { "type": "string" },
      "negative_prompt": { "type": "string" },
      "camera_motion": {
        "type": "object",
        "properties": {
          "type": { "type": "string" },
          "speed": { "type": "string" }
        }
      },
      "duration": { "type": "integer" },
      "character_ids": {
        "type": "array",
        "items": { "type": "string" },
        "description": "このカットに登場するキャラクターID"
      }
    }
  }
}
```

**出力**
```json
{
  "cut": {
    "id": "cut_001",
    "index": 0,
    "base_prompt": "Updated prompt...",
    "final_prompt": "Combined final prompt with style and character info...",
    "status": "pending",
    "updated_at": "..."
  },
  "message": "カットが更新されました。"
}
```

### 3.4 mv_add_cut

新しいカットを追加します。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "insert_after": {
    "type": "string",
    "required": false,
    "description": "挿入位置（カットID）。指定なしの場合は末尾に追加"
  },
  "cut_data": {
    "type": "object",
    "required": true,
    "properties": {
      "base_prompt": { "type": "string", "required": true },
      "duration": { "type": "integer", "default": 8 },
      "camera_motion": { "type": "object" }
    }
  }
}
```

---

## 4. 画像生成ツール

### 4.1 mv_generate_cut_image

指定カットの画像を生成します。ユーザー確認用に複数候補を生成。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "cut_id": {
    "type": "string",
    "required": true
  },
  "count": {
    "type": "integer",
    "required": false,
    "default": 2,
    "minimum": 1,
    "maximum": 4,
    "description": "生成する画像の枚数"
  },
  "additional_prompt": {
    "type": "string",
    "required": false,
    "description": "追加のプロンプト指示"
  }
}
```

**出力**
```json
{
  "cut_id": "cut_001",
  "images": [
    {
      "id": "img_001",
      "local_path": "/output/proj_abc123/cuts/cut_001/images/img_001.png",
      "thumbnail_path": "/output/proj_abc123/cuts/cut_001/images/img_001_thumb.png",
      "prompt_used": "...",
      "generated_at": "..."
    },
    {
      "id": "img_002",
      "local_path": "/output/proj_abc123/cuts/cut_001/images/img_002.png",
      "thumbnail_path": "/output/proj_abc123/cuts/cut_001/images/img_002_thumb.png",
      "prompt_used": "...",
      "generated_at": "..."
    }
  ],
  "status": "image_ready",
  "message": "2枚の画像が生成されました。mv_select_imageで使用する画像を選択してください。"
}
```

### 4.2 mv_upload_cut_image

ユーザーが用意した画像をカットに設定します。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "cut_id": {
    "type": "string",
    "required": true
  },
  "image_path": {
    "type": "string",
    "required": true,
    "description": "アップロードする画像のファイルパス"
  },
  "auto_approve": {
    "type": "boolean",
    "required": false,
    "default": false,
    "description": "trueの場合、自動的に画像を承認"
  }
}
```

**出力**
```json
{
  "cut_id": "cut_001",
  "image": {
    "id": "img_user_001",
    "local_path": "/output/proj_abc123/cuts/cut_001/images/img_user_001.png",
    "is_user_provided": true,
    "is_selected": true
  },
  "status": "image_ready",
  "message": "画像がアップロードされました。mv_approve_imageで承認後、動画生成に進めます。"
}
```

### 4.3 mv_select_image

生成された複数画像から使用する画像を選択します。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "cut_id": {
    "type": "string",
    "required": true
  },
  "image_id": {
    "type": "string",
    "required": true,
    "description": "選択する画像のID"
  }
}
```

**出力**
```json
{
  "cut_id": "cut_001",
  "selected_image": {
    "id": "img_002",
    "local_path": "..."
  },
  "message": "画像が選択されました。mv_approve_imageで承認してください。"
}
```

### 4.4 mv_approve_image

選択した画像を承認し、動画生成の準備完了状態にします。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "cut_id": {
    "type": "string",
    "required": true
  }
}
```

**出力**
```json
{
  "cut_id": "cut_001",
  "status": "image_approved",
  "approved_image": {
    "id": "img_002",
    "local_path": "..."
  },
  "message": "画像が承認されました。mv_generate_cut_videoで動画を生成できます。"
}
```

---

## 5. 動画生成ツール

### 5.1 mv_generate_cut_video

承認済み画像から動画を生成します（Image-to-Video）。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "cut_id": {
    "type": "string",
    "required": true
  },
  "params": {
    "type": "object",
    "required": false,
    "properties": {
      "duration": {
        "type": "integer",
        "enum": [4, 6, 8],
        "default": 8
      },
      "model": {
        "type": "string",
        "enum": ["veo-3.0-generate-001", "veo-3.0-fast-generate-001"],
        "default": "veo-3.0-generate-001"
      },
      "generate_audio": {
        "type": "boolean",
        "default": false,
        "description": "環境音・効果音を生成するか"
      },
      "motion_prompt": {
        "type": "string",
        "description": "動きに関する追加指示"
      }
    }
  }
}
```

**出力**
```json
{
  "cut_id": "cut_001",
  "operation_id": "op_video_001",
  "status": "video_generating",
  "estimated_time_seconds": 120,
  "message": "動画生成を開始しました。mv_get_statusでステータスを確認できます。"
}
```

### 5.2 mv_approve_video

生成された動画を承認します。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "cut_id": {
    "type": "string",
    "required": true
  }
}
```

**出力**
```json
{
  "cut_id": "cut_001",
  "status": "completed",
  "video": {
    "id": "vid_001",
    "local_path": "/output/proj_abc123/cuts/cut_001/video/vid_001.mp4",
    "duration": 8,
    "resolution": "1080p"
  },
  "message": "動画が承認されました。次のカットの処理に進めます。"
}
```

---

## 6. キャラクター管理ツール

### 6.1 mv_register_character

プロジェクトにキャラクターを登録します。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "name": {
    "type": "string",
    "required": true,
    "description": "キャラクター名"
  },
  "face_image_path": {
    "type": "string",
    "required": true,
    "description": "顔参照画像のパス"
  },
  "description": {
    "type": "string",
    "required": false,
    "description": "キャラクターの詳細説明（髪色、目の色、特徴など）"
  },
  "role": {
    "type": "string",
    "required": false,
    "enum": ["protagonist", "supporting", "background"],
    "default": "protagonist",
    "description": "キャラクターの役割"
  },
  "style_attributes": {
    "type": "object",
    "required": false,
    "properties": {
      "hair_color": { "type": "string" },
      "hair_style": { "type": "string" },
      "eye_color": { "type": "string" },
      "skin_tone": { "type": "string" },
      "clothing_style": { "type": "string" },
      "age_appearance": { "type": "string" },
      "distinguishing_features": {
        "type": "array",
        "items": { "type": "string" }
      }
    }
  }
}
```

**出力**
```json
{
  "character": {
    "id": "char_001",
    "name": "Sakura",
    "face_image_path": "/output/proj_abc123/characters/char_001_face.png",
    "description": "Young woman with long pink hair and blue eyes",
    "role": "protagonist",
    "style_attributes": {
      "hair_color": "pink",
      "hair_style": "long, flowing",
      "eye_color": "blue"
    },
    "generated_prompt": "young woman, long flowing pink hair, bright blue eyes, anime style"
  },
  "message": "キャラクター「Sakura」が登録されました。mv_assign_character_to_cutでカットに割り当てできます。"
}
```

### 6.2 mv_list_characters

プロジェクトに登録されているキャラクター一覧を取得します。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  }
}
```

**出力**
```json
{
  "characters": [
    {
      "id": "char_001",
      "name": "Sakura",
      "role": "protagonist",
      "face_image_thumbnail": "...",
      "assigned_cuts": ["cut_001", "cut_003", "cut_005"]
    },
    {
      "id": "char_002",
      "name": "Kai",
      "role": "supporting",
      "face_image_thumbnail": "...",
      "assigned_cuts": ["cut_002", "cut_004"]
    }
  ]
}
```

### 6.3 mv_assign_character_to_cut

キャラクターをカットに割り当てます。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "cut_id": {
    "type": "string",
    "required": true
  },
  "character_ids": {
    "type": "array",
    "items": { "type": "string" },
    "required": true,
    "description": "割り当てるキャラクターIDの配列"
  },
  "expressions": {
    "type": "object",
    "required": false,
    "description": "キャラクターごとの表情指定",
    "additionalProperties": {
      "type": "string",
      "enum": ["neutral", "happy", "sad", "angry", "surprised", "thoughtful"]
    }
  }
}
```

**出力**
```json
{
  "cut_id": "cut_001",
  "assigned_characters": [
    {
      "character_id": "char_001",
      "name": "Sakura",
      "expression": "happy"
    }
  ],
  "updated_prompt": "young woman with long flowing pink hair and bright blue eyes, happy expression, [original scene prompt]...",
  "message": "キャラクターがカットに割り当てられました。プロンプトが更新されました。"
}
```

---

## 7. 出力ツール

### 7.1 mv_preview_full

全カットを結合したプレビュー動画を生成します。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "include_music": {
    "type": "boolean",
    "required": false,
    "default": true
  },
  "quality": {
    "type": "string",
    "required": false,
    "enum": ["draft", "final"],
    "default": "draft",
    "description": "draftは低解像度で高速生成"
  }
}
```

**出力**
```json
{
  "preview": {
    "id": "preview_001",
    "local_path": "/output/proj_abc123/preview/preview_001.mp4",
    "duration": 180,
    "resolution": "720p",
    "includes_music": true,
    "cut_count": 20
  },
  "incomplete_cuts": [],
  "message": "プレビュー動画が生成されました。"
}
```

### 7.2 mv_export_final

最終動画を出力します。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "output_path": {
    "type": "string",
    "required": false,
    "description": "出力先パス（指定なしの場合はデフォルト）"
  },
  "resolution": {
    "type": "string",
    "required": false,
    "enum": ["720p", "1080p"],
    "default": "1080p"
  },
  "format": {
    "type": "string",
    "required": false,
    "enum": ["mp4", "mov"],
    "default": "mp4"
  },
  "include_music": {
    "type": "boolean",
    "required": false,
    "default": true
  }
}
```

**出力**
```json
{
  "export": {
    "id": "export_001",
    "local_path": "/output/proj_abc123/final/my_mv_final.mp4",
    "duration": 180,
    "resolution": "1080p",
    "file_size_mb": 250,
    "format": "mp4"
  },
  "message": "最終動画が出力されました。"
}
```

---

## 8. ユーティリティツール

### 8.1 mv_get_status

プロジェクトまたは特定カットのステータスを確認します。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "cut_id": {
    "type": "string",
    "required": false,
    "description": "特定カットのステータスを取得（指定なしの場合はプロジェクト全体）"
  }
}
```

**出力（プロジェクト全体）**
```json
{
  "project_id": "proj_abc123",
  "project_status": "in_progress",
  "progress": {
    "total_cuts": 25,
    "pending": 10,
    "image_ready": 5,
    "image_approved": 3,
    "video_generating": 2,
    "video_ready": 3,
    "completed": 2
  },
  "current_operations": [
    {
      "cut_id": "cut_005",
      "operation": "video_generating",
      "progress_percent": 60,
      "estimated_remaining_seconds": 48
    }
  ]
}
```

**出力（特定カット）**
```json
{
  "cut_id": "cut_001",
  "status": "video_ready",
  "image": {
    "id": "img_002",
    "is_approved": true
  },
  "video": {
    "id": "vid_001",
    "is_approved": false,
    "duration": 8
  },
  "characters": ["char_001"],
  "versions": [
    {
      "version": 1,
      "video_id": "vid_001",
      "created_at": "..."
    }
  ]
}
```

### 8.2 mv_list_cuts

プロジェクトの全カット一覧を取得します。

**入力パラメータ**
```json
{
  "project_id": {
    "type": "string",
    "required": true
  },
  "status_filter": {
    "type": "string",
    "required": false,
    "enum": ["all", "pending", "image_ready", "video_ready", "completed"],
    "default": "all"
  }
}
```

**出力**
```json
{
  "cuts": [
    {
      "id": "cut_001",
      "index": 0,
      "start_time": 0,
      "end_time": 8,
      "status": "completed",
      "base_prompt": "...",
      "has_image": true,
      "has_video": true,
      "characters": ["char_001"]
    }
  ],
  "total": 25,
  "summary": {
    "completed": 2,
    "in_progress": 5,
    "pending": 18
  }
}
```

---

## 9. ワークフロー例

### 9.1 基本的なMV作成フロー

```
1. mv_create_project
   └─> プロジェクト作成

2. mv_register_character (必要に応じて)
   └─> キャラクター登録

3. mv_analyze_music
   └─> 楽曲分析

4. mv_generate_storyboard
   └─> ストーリーボード自動生成

5. For each cut:
   a. mv_edit_cut (必要に応じてプロンプト修正)
   b. mv_assign_character_to_cut (キャラクター割り当て)
   c. mv_generate_cut_image
      └─> 画像生成（複数候補）
   d. mv_select_image
      └─> 使用画像を選択
   e. mv_approve_image
      └─> 画像承認
   f. mv_generate_cut_video
      └─> 動画生成
   g. mv_approve_video
      └─> 動画承認

6. mv_preview_full
   └─> 全体プレビュー確認

7. mv_export_final
   └─> 最終出力
```

### 9.2 ユーザー画像を使用するフロー

```
1. mv_create_project
2. mv_generate_storyboard

3. For specific cut:
   a. mv_upload_cut_image
      └─> ユーザー画像をアップロード
   b. mv_approve_image
   c. mv_generate_cut_video
   d. mv_approve_video
```

---

## 10. エラーコード

| コード | 説明 |
|--------|------|
| `PROJECT_NOT_FOUND` | プロジェクトが見つからない |
| `CUT_NOT_FOUND` | カットが見つからない |
| `CHARACTER_NOT_FOUND` | キャラクターが見つからない |
| `IMAGE_NOT_FOUND` | 画像が見つからない |
| `INVALID_STATE` | 現在の状態では実行できない操作 |
| `IMAGE_GENERATION_FAILED` | 画像生成に失敗 |
| `VIDEO_GENERATION_FAILED` | 動画生成に失敗 |
| `QUOTA_EXCEEDED` | APIクォータ超過 |
| `INVALID_INPUT` | 入力パラメータが不正 |
| `FILE_NOT_FOUND` | ファイルが見つからない |
| `UNSUPPORTED_FORMAT` | 非対応のファイル形式 |
