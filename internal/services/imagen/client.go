package imagen

import (
	"context"
	"fmt"
	"strings"
	"time"

	"google.golang.org/genai"

	"github.com/ryomak/mv-generator-mcp/internal/errors"
	"github.com/ryomak/mv-generator-mcp/internal/logger"
)

type Client struct {
	genaiClient *genai.Client
	model       string
}

type Config struct {
	ProjectID string
	Location  string
	Model     string
}

type GenerateImageRequest struct {
	Prompt         string
	Count          int32
	AspectRatio    string
	NegativePrompt string
	Seed           *int32
}

type GeneratedImage struct {
	ImageBytes []byte
	MimeType   string
}

type GenerateImageResult struct {
	Images []GeneratedImage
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

	model := cfg.Model
	if model == "" {
		model = "imagen-3.0-generate-002"
	}

	return &Client{
		genaiClient: client,
		model:       model,
	}, nil
}

func (c *Client) GenerateImages(ctx context.Context, req GenerateImageRequest) (*GenerateImageResult, error) {
	if req.Count == 0 {
		req.Count = 1
	}
	if req.Count > 4 {
		req.Count = 4
	}
	if req.AspectRatio == "" {
		req.AspectRatio = "16:9"
	}

	config := &genai.GenerateImagesConfig{
		NumberOfImages:    int32(req.Count),
		AspectRatio:       req.AspectRatio,
		SafetyFilterLevel: genai.SafetyFilterLevelBlockOnlyHigh,
		PersonGeneration:  genai.PersonGenerationAllowAdult,
		IncludeRAIReason:  true,
		EnhancePrompt:     true,
	}

	if req.NegativePrompt != "" {
		config.NegativePrompt = req.NegativePrompt
	}

	// Log the request
	promptPreview := req.Prompt
	if len(promptPreview) > 100 {
		promptPreview = promptPreview[:100] + "..."
	}
	logger.Info("[IMAGEN] Generating %d image(s), aspect: %s, prompt: %s", req.Count, req.AspectRatio, promptPreview)

	// Retry logic for transient errors
	var response *genai.GenerateImagesResponse
	var lastErr error
	maxRetries := 3

	for attempt := 1; attempt <= maxRetries; attempt++ {
		var err error
		response, err = c.genaiClient.Models.GenerateImages(ctx, c.model, req.Prompt, config)
		if err == nil {
			break
		}

		lastErr = err
		errStr := err.Error()

		// Log detailed error
		logger.Error("[IMAGEN] Attempt %d/%d failed: %v", attempt, maxRetries, err)

		// Check for non-retryable errors
		if strings.Contains(errStr, "SAFETY") ||
			strings.Contains(errStr, "blocked") ||
			strings.Contains(errStr, "policy") ||
			strings.Contains(errStr, "RAI") {
			return nil, errors.Wrap(errors.ErrAPIError, fmt.Sprintf("image blocked by safety filter: %s", errStr), err)
		}

		if strings.Contains(errStr, "INVALID_ARGUMENT") ||
			strings.Contains(errStr, "invalid") {
			return nil, errors.Wrap(errors.ErrInvalidInput, fmt.Sprintf("invalid request: %s", errStr), err)
		}

		// For retryable errors, wait and retry
		if attempt < maxRetries {
			waitTime := time.Duration(attempt) * 2 * time.Second
			logger.Info("[IMAGEN] Retrying in %v...", waitTime)
			select {
			case <-ctx.Done():
				return nil, errors.Wrap(errors.ErrAPIError, "request cancelled", ctx.Err())
			case <-time.After(waitTime):
			}
		}
	}

	if response == nil {
		logger.Error("[IMAGEN] All %d attempts failed", maxRetries)
		return nil, errors.Wrap(errors.ErrAPIError, fmt.Sprintf("image generation failed after %d attempts", maxRetries), lastErr)
	}

	// Check for RAI reasons in response
	if len(response.GeneratedImages) == 0 {
		logger.Error("[IMAGEN] No images generated")
		return nil, errors.Wrap(errors.ErrAPIError, "no images generated. Try modifying the prompt.", nil)
	}

	// Check each generated image for RAI filtering or missing data
	var validImages []GeneratedImage
	var raiReasons []string

	for _, img := range response.GeneratedImages {
		if img.RAIFilteredReason != "" {
			raiReasons = append(raiReasons, img.RAIFilteredReason)
			logger.Warn("[IMAGEN] Image filtered: %s", img.RAIFilteredReason)
			continue
		}
		if img.Image == nil || len(img.Image.ImageBytes) == 0 {
			logger.Warn("[IMAGEN] Image has no data")
			continue
		}
		validImages = append(validImages, GeneratedImage{
			ImageBytes: img.Image.ImageBytes,
			MimeType:   img.Image.MIMEType,
		})
	}

	if len(validImages) == 0 {
		raiMsg := "content filtered"
		if len(raiReasons) > 0 {
			raiMsg = strings.Join(raiReasons, "; ")
		}
		logger.Error("[IMAGEN] All images filtered: %s", raiMsg)
		return nil, errors.Wrap(errors.ErrAPIError, fmt.Sprintf("all images filtered by safety policy: %s. Try modifying the prompt.", raiMsg), nil)
	}

	logger.Info("[IMAGEN] Successfully generated %d image(s)", len(validImages))

	result := &GenerateImageResult{
		Images: validImages,
	}

	return result, nil
}

func (c *Client) Close() error {
	return nil
}

type ImageOption func(*GenerateImageRequest)

func WithCount(count int32) ImageOption {
	return func(r *GenerateImageRequest) {
		r.Count = count
	}
}

func WithImageAspectRatio(ratio string) ImageOption {
	return func(r *GenerateImageRequest) {
		r.AspectRatio = ratio
	}
}

func WithImageNegativePrompt(prompt string) ImageOption {
	return func(r *GenerateImageRequest) {
		r.NegativePrompt = prompt
	}
}

func WithImageSeed(seed int32) ImageOption {
	return func(r *GenerateImageRequest) {
		r.Seed = &seed
	}
}

func (c *Client) Generate(ctx context.Context, prompt string, opts ...ImageOption) (*GenerateImageResult, error) {
	req := GenerateImageRequest{
		Prompt: prompt,
	}

	for _, opt := range opts {
		opt(&req)
	}

	return c.GenerateImages(ctx, req)
}
