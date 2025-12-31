package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ryomak/mv-generator-mcp/internal/domain"
	"github.com/ryomak/mv-generator-mcp/internal/errors"
	"github.com/ryomak/mv-generator-mcp/internal/services/imagen"
)

type GenerateCutImageInput struct {
	ProjectID        string `json:"project_id" jsonschema:"Project ID"`
	CutID            string `json:"cut_id" jsonschema:"Cut ID"`
	Count            int    `json:"count,omitempty" jsonschema:"Number of images to generate (1-4, default 1)"`
	AdditionalPrompt string `json:"additional_prompt,omitempty" jsonschema:"Additional prompt instructions"`
	AutoApprove      bool   `json:"auto_approve,omitempty" jsonschema:"Automatically approve the generated image (only when count=1)"`
}

type GeneratedImageInfo struct {
	ID            string    `json:"id"`
	LocalPath     string    `json:"local_path"`
	ThumbnailPath string    `json:"thumbnail_path,omitempty"`
	PromptUsed    string    `json:"prompt_used"`
	GeneratedAt   time.Time `json:"generated_at"`
}

type GenerateCutImageOutput struct {
	CutID   string               `json:"cut_id"`
	Images  []GeneratedImageInfo `json:"images"`
	Status  string               `json:"status"`
	Message string               `json:"message"`
}

func (h *Handler) GenerateCutImage(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[GenerateCutImageInput]) (*mcp.CallToolResultFor[GenerateCutImageOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.Storyboard == nil {
		return nil, errors.InvalidInput("No storyboard exists.")
	}

	cut := project.Storyboard.GetCut(input.CutID)
	if cut == nil {
		return nil, errors.CutNotFound(input.CutID)
	}

	count := input.Count
	if count == 0 {
		count = 1
	}
	if count > 4 {
		count = 4
	}

	// Build prompt with visual style
	prompt := h.promptBuilder.Build(cut, project.Settings.VisualStyle)
	if input.AdditionalPrompt != "" {
		prompt = prompt + ", " + input.AdditionalPrompt
	}

	cut.Status = domain.CutStatusImageGenerating
	project.Storyboard.UpdateCut(*cut)
	h.storage.SaveProject(ctx, project)

	var generatedImages []GeneratedImageInfo

	if h.imagenClient != nil {
		result, err := h.imagenClient.GenerateImages(ctx, imagen.GenerateImageRequest{
			Prompt:         prompt,
			Count:          int32(count),
			AspectRatio:    project.Settings.DefaultAspectRatio,
			NegativePrompt: h.promptBuilder.GetNegativePrompt(project.Settings.VisualStyle, len(cut.CharacterIDs) > 0),
		})
		if err != nil {
			cut.Status = domain.CutStatusPending
			project.Storyboard.UpdateCut(*cut)
			h.storage.SaveProject(ctx, project)
			return nil, errors.ImageGenerationFailed(err)
		}

		for i, img := range result.Images {
			imageID := fmt.Sprintf("img_%s_%d", uuid.New().String()[:6], i+1)
			ext := ".png"
			if img.MimeType == "image/jpeg" {
				ext = ".jpg"
			}
			filename := imageID + ext

			localPath, err := h.storage.SaveImage(ctx, input.ProjectID, input.CutID, img.ImageBytes, filename)
			if err != nil {
				continue
			}

			imageAsset := domain.ImageAsset{
				ID:          imageID,
				LocalPath:   localPath,
				PromptUsed:  prompt,
				IsSelected:  false,
				GeneratedAt: time.Now(),
			}
			cut.ImageAssets = append(cut.ImageAssets, imageAsset)

			generatedImages = append(generatedImages, GeneratedImageInfo{
				ID:          imageID,
				LocalPath:   localPath,
				PromptUsed:  prompt,
				GeneratedAt: imageAsset.GeneratedAt,
			})
		}
	} else {
		for i := 0; i < count; i++ {
			imageID := fmt.Sprintf("img_%s_%d", uuid.New().String()[:6], i+1)
			filename := imageID + ".png"
			localPath := filepath.Join(h.storage.GetCutDir(input.ProjectID, input.CutID), "images", filename)

			imageAsset := domain.ImageAsset{
				ID:          imageID,
				LocalPath:   localPath,
				PromptUsed:  prompt,
				IsSelected:  false,
				GeneratedAt: time.Now(),
			}
			cut.ImageAssets = append(cut.ImageAssets, imageAsset)

			generatedImages = append(generatedImages, GeneratedImageInfo{
				ID:          imageID,
				LocalPath:   localPath,
				PromptUsed:  prompt,
				GeneratedAt: imageAsset.GeneratedAt,
			})
		}
	}

	// Auto-select if only 1 image was generated
	if len(cut.ImageAssets) == 1 {
		cut.ImageAssets[0].IsSelected = true
	}

	// Determine status and message based on count and auto_approve
	var message string
	if len(generatedImages) == 1 {
		if input.AutoApprove {
			cut.Status = domain.CutStatusImageApproved
			message = "Image generated and approved. Ready for video generation with mv_generate_cut_video."
		} else {
			cut.Status = domain.CutStatusImageReady
			message = "Image generated and selected. Use mv_approve_image to approve, then mv_generate_cut_video."
		}
	} else {
		cut.Status = domain.CutStatusImageReady
		message = fmt.Sprintf("%d images generated. Use mv_select_image to choose one.", len(generatedImages))
	}

	project.Storyboard.UpdateCut(*cut)

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	return newResult(GenerateCutImageOutput{
		CutID:   input.CutID,
		Images:  generatedImages,
		Status:  string(cut.Status),
		Message: message,
	}), nil
}

type UploadCutImageInput struct {
	ProjectID   string `json:"project_id" jsonschema:"Project ID"`
	CutID       string `json:"cut_id" jsonschema:"Cut ID"`
	ImagePath   string `json:"image_path" jsonschema:"Path to the image file"`
	AutoApprove bool   `json:"auto_approve,omitempty" jsonschema:"Automatically approve the image"`
}

type UploadCutImageOutput struct {
	CutID   string             `json:"cut_id"`
	Image   GeneratedImageInfo `json:"image"`
	Status  string             `json:"status"`
	Message string             `json:"message"`
}

func (h *Handler) UploadCutImage(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[UploadCutImageInput]) (*mcp.CallToolResultFor[UploadCutImageOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.Storyboard == nil {
		return nil, errors.InvalidInput("No storyboard exists.")
	}

	cut := project.Storyboard.GetCut(input.CutID)
	if cut == nil {
		return nil, errors.CutNotFound(input.CutID)
	}

	imageData, err := os.ReadFile(input.ImagePath)
	if err != nil {
		return nil, errors.FileNotFound(input.ImagePath)
	}

	imageID := fmt.Sprintf("img_user_%s", uuid.New().String()[:6])
	ext := filepath.Ext(input.ImagePath)
	if ext == "" {
		ext = ".png"
	}
	filename := imageID + ext

	localPath, err := h.storage.SaveImage(ctx, input.ProjectID, input.CutID, imageData, filename)
	if err != nil {
		return nil, err
	}

	imageAsset := domain.ImageAsset{
		ID:             imageID,
		LocalPath:      localPath,
		IsSelected:     true,
		IsUserProvided: true,
		GeneratedAt:    time.Now(),
	}
	cut.ImageAssets = append(cut.ImageAssets, imageAsset)

	for i := range cut.ImageAssets {
		if cut.ImageAssets[i].ID != imageID {
			cut.ImageAssets[i].IsSelected = false
		}
	}

	if input.AutoApprove {
		cut.Status = domain.CutStatusImageApproved
	} else {
		cut.Status = domain.CutStatusImageReady
	}

	project.Storyboard.UpdateCut(*cut)

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	message := "Image uploaded and selected."
	if input.AutoApprove {
		message = "Image uploaded, selected, and approved. Ready for video generation."
	}

	return newResult(UploadCutImageOutput{
		CutID: input.CutID,
		Image: GeneratedImageInfo{
			ID:          imageID,
			LocalPath:   localPath,
			GeneratedAt: imageAsset.GeneratedAt,
		},
		Status:  string(cut.Status),
		Message: message,
	}), nil
}

type SelectImageInput struct {
	ProjectID string `json:"project_id" jsonschema:"Project ID"`
	CutID     string `json:"cut_id" jsonschema:"Cut ID"`
	ImageID   string `json:"image_id" jsonschema:"Image ID to select"`
}

type SelectImageOutput struct {
	CutID         string             `json:"cut_id"`
	SelectedImage GeneratedImageInfo `json:"selected_image"`
	Message       string             `json:"message"`
}

func (h *Handler) SelectImage(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[SelectImageInput]) (*mcp.CallToolResultFor[SelectImageOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.Storyboard == nil {
		return nil, errors.InvalidInput("No storyboard exists.")
	}

	cut := project.Storyboard.GetCut(input.CutID)
	if cut == nil {
		return nil, errors.CutNotFound(input.CutID)
	}

	var selectedImage *domain.ImageAsset
	for i := range cut.ImageAssets {
		if cut.ImageAssets[i].ID == input.ImageID {
			cut.ImageAssets[i].IsSelected = true
			selectedImage = &cut.ImageAssets[i]
		} else {
			cut.ImageAssets[i].IsSelected = false
		}
	}

	if selectedImage == nil {
		return nil, errors.ImageNotFound(input.ImageID)
	}

	project.Storyboard.UpdateCut(*cut)

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	return newResult(SelectImageOutput{
		CutID: input.CutID,
		SelectedImage: GeneratedImageInfo{
			ID:          selectedImage.ID,
			LocalPath:   selectedImage.LocalPath,
			PromptUsed:  selectedImage.PromptUsed,
			GeneratedAt: selectedImage.GeneratedAt,
		},
		Message: "Image selected. Use mv_approve_image to approve it.",
	}), nil
}

type ApproveImageInput struct {
	ProjectID string `json:"project_id" jsonschema:"Project ID"`
	CutID     string `json:"cut_id" jsonschema:"Cut ID"`
}

type ApproveImageOutput struct {
	CutID         string             `json:"cut_id"`
	Status        string             `json:"status"`
	ApprovedImage GeneratedImageInfo `json:"approved_image"`
	Message       string             `json:"message"`
}

func (h *Handler) ApproveImage(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[ApproveImageInput]) (*mcp.CallToolResultFor[ApproveImageOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.Storyboard == nil {
		return nil, errors.InvalidInput("No storyboard exists.")
	}

	cut := project.Storyboard.GetCut(input.CutID)
	if cut == nil {
		return nil, errors.CutNotFound(input.CutID)
	}

	var selectedImage *domain.ImageAsset
	for i := range cut.ImageAssets {
		if cut.ImageAssets[i].IsSelected {
			selectedImage = &cut.ImageAssets[i]
			break
		}
	}

	if selectedImage == nil {
		return nil, errors.InvalidInput("No image is selected. Use mv_select_image first.")
	}

	cut.Status = domain.CutStatusImageApproved
	project.Storyboard.UpdateCut(*cut)

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	return newResult(ApproveImageOutput{
		CutID:  input.CutID,
		Status: string(cut.Status),
		ApprovedImage: GeneratedImageInfo{
			ID:          selectedImage.ID,
			LocalPath:   selectedImage.LocalPath,
			PromptUsed:  selectedImage.PromptUsed,
			GeneratedAt: selectedImage.GeneratedAt,
		},
		Message: "Image approved. Use mv_generate_cut_video to generate video.",
	}), nil
}
