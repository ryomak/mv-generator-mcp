package veo

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/genai"

	"github.com/ryomak/mv-generator-mcp/internal/errors"
	"github.com/ryomak/mv-generator-mcp/internal/logger"
)

type Client struct {
	genaiClient *genai.Client
	gcsClient   *storage.Client
	model       string
}

func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		Project:  cfg.ProjectID,
		Location: cfg.Location,
		Backend:  genai.BackendVertexAI,
	})
	if err != nil {
		return nil, errors.Wrap(errors.ErrAPIError, "failed to create genai client", err)
	}

	gcsClient, err := storage.NewClient(ctx)
	if err != nil {
		return nil, errors.Wrap(errors.ErrAPIError, "failed to create GCS client", err)
	}

	model := cfg.Model
	if model == "" {
		model = "veo-3.0-generate-001"
	}

	return &Client{
		genaiClient: client,
		gcsClient:   gcsClient,
		model:       model,
	}, nil
}

func (c *Client) GenerateVideo(ctx context.Context, req GenerateVideoRequest) (*GenerateVideoResult, error) {
	logger.Info("[VEO] Starting video generation: model=%s, prompt=%s, hasImage=%v, mimeType=%s",
		c.model, req.Prompt[:min(50, len(req.Prompt))], req.Image != nil, req.ImageMIMEType)

	if req.DurationSeconds == 0 {
		req.DurationSeconds = 8
	}
	if req.AspectRatio == "" {
		req.AspectRatio = "16:9"
	}

	config := &genai.GenerateVideosConfig{
		AspectRatio:      req.AspectRatio,
		PersonGeneration: "allow_adult",
		EnhancePrompt:    false,
	}

	if req.NegativePrompt != "" {
		config.NegativePrompt = req.NegativePrompt
	}

	var image *genai.Image
	if req.Image != nil {
		image = &genai.Image{
			ImageBytes: req.Image,
			MIMEType:   req.ImageMIMEType,
		}
		logger.Debug("[VEO] Image size: %d bytes", len(req.Image))
	}

	logger.Info("[VEO] Calling GenerateVideos API...")
	operation, err := c.genaiClient.Models.GenerateVideos(ctx, c.model, req.Prompt, image, config)
	if err != nil {
		logger.Error("[VEO] GenerateVideos failed: %v", err)
		return nil, errors.VideoGenerationFailed(err)
	}
	logger.Info("[VEO] Operation started, waiting for completion...")

	result, err := c.waitForCompletion(ctx, operation)
	if err != nil {
		return nil, errors.VideoGenerationFailed(err)
	}

	return result, nil
}

func (c *Client) GenerateVideoFromImage(ctx context.Context, imagePath string, prompt string, opts ...VideoOption) (*GenerateVideoResult, error) {
	imageBytes, err := os.ReadFile(imagePath)
	if err != nil {
		return nil, errors.Wrap(errors.ErrFileNotFound, "failed to read image", err)
	}

	mimeType := detectMIMEType(imagePath, imageBytes)

	req := GenerateVideoRequest{
		Prompt:        prompt,
		Image:         imageBytes,
		ImageMIMEType: mimeType,
	}

	for _, opt := range opts {
		opt(&req)
	}

	return c.GenerateVideo(ctx, req)
}

func detectMIMEType(filePath string, data []byte) string {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	}
	return http.DetectContentType(data)
}

func (c *Client) GenerateVideoFromText(ctx context.Context, prompt string, opts ...VideoOption) (*GenerateVideoResult, error) {
	req := GenerateVideoRequest{
		Prompt: prompt,
	}

	for _, opt := range opts {
		opt(&req)
	}

	return c.GenerateVideo(ctx, req)
}

func (c *Client) waitForCompletion(ctx context.Context, op *genai.GenerateVideosOperation) (*GenerateVideoResult, error) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	timeout := time.After(10 * time.Minute)

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-timeout:
			return nil, fmt.Errorf("video generation timed out")
		case <-ticker.C:
			updatedOp, err := c.genaiClient.Operations.GetVideosOperation(ctx, op, nil)
			if err != nil {
				return nil, fmt.Errorf("failed to get operation status: %w", err)
			}

			if updatedOp.Done {
				logger.Info("[VEO] Operation completed")

				// Check for error first
				if updatedOp.Error != nil {
					errMsg, _ := updatedOp.Error["message"].(string)
					if errMsg == "" {
						errMsg = fmt.Sprintf("%v", updatedOp.Error)
					}
					logger.Error("[VEO] Operation error: %s", errMsg)
					return nil, fmt.Errorf("video generation failed: %s", errMsg)
				}

				if updatedOp.Response == nil {
					logger.Error("[VEO] No response in completed operation")
					return nil, fmt.Errorf("no response in completed operation")
				}

				logger.Debug("[VEO] Response keys: %v", getMapKeys(updatedOp.Response))

				// Check for RAI filtered content
				raiFilteredCount := 0
				if raiCount, ok := updatedOp.Response["raiMediaFilteredCount"]; ok {
					if count, ok := raiCount.(float64); ok {
						raiFilteredCount = int(count)
					}
					logger.Info("[VEO] RAI filter count: %v", raiCount)
				}

				// Try different response formats
				var gcsURI string

				// Format 1: generatedVideos array
				if generatedVideos, ok := updatedOp.Response["generatedVideos"]; ok {
					logger.Debug("[VEO] Found generatedVideos key")
					videos, ok := generatedVideos.([]interface{})
					if ok && len(videos) > 0 {
						firstVideo, ok := videos[0].(map[string]interface{})
						if ok {
							logger.Debug("[VEO] generatedVideos[0] keys: %v", getMapKeys(firstVideo))
							if videoData, ok := firstVideo["video"].(map[string]interface{}); ok {
								logger.Debug("[VEO] video keys: %v", getMapKeys(videoData))
								gcsURI, _ = videoData["uri"].(string)
								if gcsURI == "" {
									gcsURI, _ = videoData["gcsUri"].(string)
								}
							}
						}
					}
				}

				// Format 2: videos array directly (may contain base64 or URI)
				var videoBytes []byte
				if gcsURI == "" {
					if videos, ok := updatedOp.Response["videos"]; ok {
						logger.Debug("[VEO] Found videos key, type: %T", videos)
						videoList, ok := videos.([]interface{})
						if ok && len(videoList) > 0 {
							logger.Debug("[VEO] videos array length: %d", len(videoList))
							firstVideo, ok := videoList[0].(map[string]interface{})
							if ok {
								logger.Debug("[VEO] videos[0] keys: %v", getMapKeys(firstVideo))

								// Try base64 encoded video first
								if base64Data, ok := firstVideo["bytesBase64Encoded"].(string); ok && base64Data != "" {
									logger.Info("[VEO] Found base64 encoded video data")
									decoded, err := base64.StdEncoding.DecodeString(base64Data)
									if err != nil {
										logger.Error("[VEO] Failed to decode base64 video: %v", err)
									} else {
										videoBytes = decoded
										logger.Info("[VEO] Decoded video: %d bytes", len(videoBytes))
									}
								}

								// Try URI if no base64 data
								if len(videoBytes) == 0 {
									gcsURI, _ = firstVideo["uri"].(string)
									if gcsURI == "" {
										gcsURI, _ = firstVideo["gcsUri"].(string)
									}
								}
							} else {
								logger.Debug("[VEO] videos[0] type: %T", videoList[0])
							}
						} else if !ok {
							logger.Debug("[VEO] videos is not []interface{}, actual type: %T", videos)
						}
					}
				}

				// If we have neither base64 data nor GCS URI, error
				if len(videoBytes) == 0 && gcsURI == "" {
					// Only error on RAI filter if count > 0
					if raiFilteredCount > 0 {
						logger.Error("[VEO] Video blocked by Responsible AI filter (count: %d)", raiFilteredCount)
						return nil, fmt.Errorf("video generation blocked by Responsible AI (RAI) content filter. Try modifying the prompt or image to avoid sensitive content")
					}
					logger.Error("[VEO] No videos generated, response keys: %v", getMapKeys(updatedOp.Response))
					return nil, fmt.Errorf("no videos generated, response keys: %v", getMapKeys(updatedOp.Response))
				}

				// Download from GCS if we have a URI but no bytes yet
				if len(videoBytes) == 0 && gcsURI != "" {
					logger.Info("[VEO] Video URI: %s", gcsURI)
					logger.Info("[VEO] Downloading video from GCS...")
					var err error
					videoBytes, err = c.downloadFromGCS(ctx, gcsURI)
					if err != nil {
						logger.Error("[VEO] Failed to download video: %v", err)
						return nil, fmt.Errorf("failed to download video: %w", err)
					}
					logger.Info("[VEO] Downloaded video: %d bytes", len(videoBytes))
				}

				return &GenerateVideoResult{
					VideoURL:   gcsURI,
					VideoBytes: videoBytes,
				}, nil
			}
		}
	}
}

func getMapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func (c *Client) Close() error {
	if c.gcsClient != nil {
		return c.gcsClient.Close()
	}
	return nil
}

// downloadFromGCS downloads video bytes from a GCS URI (gs://bucket/path)
func (c *Client) downloadFromGCS(ctx context.Context, gcsURI string) ([]byte, error) {
	// Parse gs://bucket/object format
	if !strings.HasPrefix(gcsURI, "gs://") {
		return nil, fmt.Errorf("invalid GCS URI: %s", gcsURI)
	}

	path := strings.TrimPrefix(gcsURI, "gs://")
	parts := strings.SplitN(path, "/", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid GCS URI format: %s", gcsURI)
	}

	bucket := parts[0]
	object := parts[1]

	reader, err := c.gcsClient.Bucket(bucket).Object(object).NewReader(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to read from GCS: %w", err)
	}
	defer reader.Close()

	return io.ReadAll(reader)
}

func Ptr[T any](v T) *T {
	return &v
}
