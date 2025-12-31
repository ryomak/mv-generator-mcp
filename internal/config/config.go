package config

import (
	"os"
)

type Config struct {
	Server   ServerConfig   `json:"server"`
	Google   GoogleConfig   `json:"google"`
	Storage  StorageConfig  `json:"storage"`
	Defaults DefaultsConfig `json:"defaults"`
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
	Type      string `json:"type"`
	LocalPath string `json:"local_path,omitempty"`
	GCSBucket string `json:"gcs_bucket,omitempty"`
}

type DefaultsConfig struct {
	Resolution    string `json:"resolution"`
	AspectRatio   string `json:"aspect_ratio"`
	VideoDuration int    `json:"video_duration"`
	GenerateAudio bool   `json:"generate_audio"`
	ImageCount    int    `json:"image_count"`
}

// Options はコマンドライン引数から渡される設定
type Options struct {
	ProjectID   string
	Location    string
	VeoModel    string
	StoragePath string
}

func Load(opts Options) (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Name:    "mv-generator",
			Version: "1.0.0",
		},
		Google: GoogleConfig{
			ProjectID: getValueWithPriority(opts.ProjectID, "GOOGLE_CLOUD_PROJECT", ""),
			Location:  getValueWithPriority(opts.Location, "GOOGLE_CLOUD_LOCATION", "us-central1"),
			VeoModel:  getValueWithPriority(opts.VeoModel, "VEO_MODEL", "veo-3.0-generate-001"),
		},
		Storage: StorageConfig{
			Type:      getEnvOrDefault("STORAGE_TYPE", "local"),
			LocalPath: getValueWithPriority(opts.StoragePath, "STORAGE_LOCAL_PATH", "./output"),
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

// getValueWithPriority はコマンドライン引数 > 環境変数 > デフォルト値の優先順位で値を取得
func getValueWithPriority(cmdArg, envKey, defaultValue string) string {
	// コマンドライン引数が指定されていればそれを使用
	if cmdArg != "" {
		return cmdArg
	}
	// 環境変数が設定されていればそれを使用
	if value := os.Getenv(envKey); value != "" {
		return value
	}
	// デフォルト値を返す
	return defaultValue
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
