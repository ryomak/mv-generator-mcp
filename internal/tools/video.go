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
	"github.com/ryomak/mv-generator-mcp/internal/logger"
	"github.com/ryomak/mv-generator-mcp/internal/services/veo"
)

type GenerateCutVideoInput struct {
	ProjectID string       `json:"project_id" jsonschema:"Project ID"`
	CutID     string       `json:"cut_id" jsonschema:"Cut ID"`
	Params    *VideoParams `json:"params,omitempty" jsonschema:"Video generation parameters"`
}

type VideoParams struct {
	Duration      int    `json:"duration,omitempty" jsonschema:"Video duration in seconds"`
	Model         string `json:"model,omitempty" jsonschema:"Veo model to use"`
	GenerateAudio bool   `json:"generate_audio,omitempty" jsonschema:"Generate audio/sound effects"`
	MotionPrompt  string `json:"motion_prompt,omitempty" jsonschema:"Additional motion instructions"`
}

type GenerateCutVideoOutput struct {
	CutID                string `json:"cut_id"`
	OperationID          string `json:"operation_id"`
	Status               string `json:"status"`
	EstimatedTimeSeconds int    `json:"estimated_time_seconds"`
	Message              string `json:"message"`
}

func (h *Handler) GenerateCutVideo(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[GenerateCutVideoInput]) (*mcp.CallToolResultFor[GenerateCutVideoOutput], error) {
	input := params.Arguments
	logToolCall("mv_generate_cut_video", input)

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

	if cut.Status != domain.CutStatusImageApproved && cut.Status != domain.CutStatusVideoReady {
		return nil, errors.InvalidState(string(cut.Status), string(domain.CutStatusImageApproved))
	}

	var selectedImage *domain.ImageAsset
	for i := range cut.ImageAssets {
		if cut.ImageAssets[i].IsSelected {
			selectedImage = &cut.ImageAssets[i]
			break
		}
	}

	if selectedImage == nil {
		return nil, errors.InvalidInput("No image is selected for this cut.")
	}

	duration := int32(8)
	generateAudio := false
	if input.Params != nil {
		if input.Params.Duration > 0 {
			duration = int32(input.Params.Duration)
		}
		generateAudio = input.Params.GenerateAudio
	}

	cut.Status = domain.CutStatusVideoGenerating
	project.Storyboard.UpdateCut(*cut)
	h.storage.SaveProject(ctx, project)

	operationID := "op_" + uuid.New().String()[:8]
	var videoAsset *domain.VideoAsset

	if h.veoClient != nil {
		// Build prompt with visual style
		prompt := h.promptBuilder.Build(cut, project.Settings.VisualStyle)
		if input.Params != nil && input.Params.MotionPrompt != "" {
			prompt = prompt + ", " + input.Params.MotionPrompt
		}
		logger.Info("[VIDEO] Final prompt for Veo: %s", prompt)

		result, err := h.veoClient.GenerateVideoFromImage(ctx, selectedImage.LocalPath, prompt,
			veo.WithDuration(duration),
			veo.WithResolution(project.Settings.DefaultResolution),
			veo.WithAspectRatio(project.Settings.DefaultAspectRatio),
			veo.WithAudio(generateAudio),
			veo.WithNegativePrompt(h.promptBuilder.GetNegativePrompt(project.Settings.VisualStyle, len(cut.CharacterIDs) > 0)),
		)
		if err != nil {
			cut.Status = domain.CutStatusImageApproved
			project.Storyboard.UpdateCut(*cut)
			h.storage.SaveProject(ctx, project)
			return nil, errors.VideoGenerationFailed(err)
		}

		videoID := fmt.Sprintf("vid_%s", uuid.New().String()[:6])
		filename := videoID + ".mp4"
		localPath, err := h.storage.SaveVideo(ctx, input.ProjectID, input.CutID, result.VideoBytes, filename)
		if err != nil {
			cut.Status = domain.CutStatusImageApproved
			project.Storyboard.UpdateCut(*cut)
			h.storage.SaveProject(ctx, project)
			return nil, err
		}

		version := 1
		if cut.VideoAsset != nil {
			version = cut.VideoAsset.Version + 1
		}

		videoAsset = &domain.VideoAsset{
			ID:          videoID,
			LocalPath:   localPath,
			URL:         result.VideoURL,
			Duration:    time.Duration(duration) * time.Second,
			Resolution:  project.Settings.DefaultResolution,
			IsApproved:  false,
			GeneratedAt: time.Now(),
			Version:     version,
		}
	} else {
		videoID := fmt.Sprintf("vid_%s", uuid.New().String()[:6])
		filename := videoID + ".mp4"
		localPath := filepath.Join(h.storage.GetCutDir(input.ProjectID, input.CutID), "video", filename)

		version := 1
		if cut.VideoAsset != nil {
			version = cut.VideoAsset.Version + 1
		}

		videoAsset = &domain.VideoAsset{
			ID:          videoID,
			LocalPath:   localPath,
			Duration:    time.Duration(duration) * time.Second,
			Resolution:  project.Settings.DefaultResolution,
			IsApproved:  false,
			GeneratedAt: time.Now(),
			Version:     version,
		}
	}

	cut.VideoAsset = videoAsset
	cut.Status = domain.CutStatusVideoReady
	project.Storyboard.UpdateCut(*cut)

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	return newResult(GenerateCutVideoOutput{
		CutID:                input.CutID,
		OperationID:          operationID,
		Status:               string(cut.Status),
		EstimatedTimeSeconds: 120,
		Message:              "Video generated. Use mv_approve_video to approve it or mv_generate_cut_video to regenerate.",
	}), nil
}

// UploadCutVideoInput defines the input for uploading a user-provided video
type UploadCutVideoInput struct {
	ProjectID   string `json:"project_id" jsonschema:"Project ID"`
	CutID       string `json:"cut_id" jsonschema:"Cut ID"`
	VideoPath   string `json:"video_path" jsonschema:"Path to the video file"`
	Duration    int    `json:"duration,omitempty" jsonschema:"Video duration in seconds (auto-detected if not provided)"`
	AutoApprove bool   `json:"auto_approve,omitempty" jsonschema:"Automatically approve the video"`
}

// UploadCutVideoOutput defines the output for uploading a video
type UploadCutVideoOutput struct {
	CutID   string    `json:"cut_id"`
	Video   VideoInfo `json:"video"`
	Status  string    `json:"status"`
	Message string    `json:"message"`
}

// UploadCutVideo uploads a user-provided video for a cut
func (h *Handler) UploadCutVideo(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[UploadCutVideoInput]) (*mcp.CallToolResultFor[UploadCutVideoOutput], error) {
	input := params.Arguments
	logToolCall("mv_upload_cut_video", input)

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

	// Check if video file exists
	fileInfo, err := os.Stat(input.VideoPath)
	if err != nil {
		return nil, errors.FileNotFound(input.VideoPath)
	}

	// Read video file
	videoData, err := os.ReadFile(input.VideoPath)
	if err != nil {
		return nil, errors.Wrap(errors.ErrFileNotFound, "failed to read video file", err)
	}

	// Generate video ID and save
	videoID := fmt.Sprintf("vid_user_%s", uuid.New().String()[:6])
	ext := filepath.Ext(input.VideoPath)
	if ext == "" {
		ext = ".mp4"
	}
	filename := videoID + ext

	localPath, err := h.storage.SaveVideo(ctx, input.ProjectID, input.CutID, videoData, filename)
	if err != nil {
		return nil, err
	}

	// Determine duration
	duration := input.Duration
	if duration == 0 {
		// Default to 8 seconds if not provided
		duration = 8
	}

	// Determine version
	version := 1
	if cut.VideoAsset != nil {
		version = cut.VideoAsset.Version + 1
	}

	videoAsset := &domain.VideoAsset{
		ID:          videoID,
		LocalPath:   localPath,
		Duration:    time.Duration(duration) * time.Second,
		Resolution:  project.Settings.DefaultResolution,
		IsApproved:  input.AutoApprove,
		GeneratedAt: time.Now(),
		Version:     version,
	}

	cut.VideoAsset = videoAsset

	// Update status based on auto_approve
	if input.AutoApprove {
		cut.Status = domain.CutStatusCompleted
	} else {
		cut.Status = domain.CutStatusVideoReady
	}

	project.Storyboard.UpdateCut(*cut)

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	message := "Video uploaded successfully."
	if input.AutoApprove {
		message = "Video uploaded and approved. This cut is now complete."
	} else {
		message = "Video uploaded. Use mv_approve_video to approve it."
	}

	logger.Info("[VIDEO] User video uploaded for cut %s: %s (size: %d bytes)", input.CutID, localPath, fileInfo.Size())

	return newResult(UploadCutVideoOutput{
		CutID: input.CutID,
		Video: VideoInfo{
			ID:         videoAsset.ID,
			LocalPath:  videoAsset.LocalPath,
			Duration:   int(videoAsset.Duration.Seconds()),
			Resolution: videoAsset.Resolution,
		},
		Status:  string(cut.Status),
		Message: message,
	}), nil
}

// SyncCutAssetsInput defines the input for syncing assets from the file system
type SyncCutAssetsInput struct {
	ProjectID   string `json:"project_id" jsonschema:"Project ID"`
	CutID       string `json:"cut_id,omitempty" jsonschema:"Specific cut ID to sync (if empty, syncs all cuts)"`
	AutoApprove bool   `json:"auto_approve,omitempty" jsonschema:"Automatically approve found videos"`
}

// SyncedAsset represents a synced asset
type SyncedAsset struct {
	CutID     string `json:"cut_id"`
	AssetType string `json:"asset_type"` // "image" or "video"
	FilePath  string `json:"file_path"`
	Status    string `json:"status"`
}

// SyncCutAssetsOutput defines the output for syncing assets
type SyncCutAssetsOutput struct {
	SyncedAssets []SyncedAsset `json:"synced_assets"`
	TotalSynced  int           `json:"total_synced"`
	Message      string        `json:"message"`
}

// SyncCutAssets scans the project directory for manually placed video/image files and imports them
func (h *Handler) SyncCutAssets(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[SyncCutAssetsInput]) (*mcp.CallToolResultFor[SyncCutAssetsOutput], error) {
	input := params.Arguments
	logToolCall("mv_sync_cut_assets", input)

	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.Storyboard == nil {
		return nil, errors.InvalidInput("No storyboard exists.")
	}

	var syncedAssets []SyncedAsset
	cutsToSync := project.Storyboard.Cuts

	// If specific cut ID provided, only sync that cut
	if input.CutID != "" {
		cut := project.Storyboard.GetCut(input.CutID)
		if cut == nil {
			return nil, errors.CutNotFound(input.CutID)
		}
		cutsToSync = []domain.Cut{*cut}
	}

	for _, cut := range cutsToSync {
		cutDir := h.storage.GetCutDir(input.ProjectID, cut.ID)

		// Check for video files in cut directory
		videoDir := filepath.Join(cutDir, "video")
		if entries, err := os.ReadDir(videoDir); err == nil {
			for _, entry := range entries {
				if entry.IsDir() {
					continue
				}

				ext := filepath.Ext(entry.Name())
				if ext != ".mp4" && ext != ".mov" && ext != ".webm" && ext != ".avi" {
					continue
				}

				videoPath := filepath.Join(videoDir, entry.Name())

				// Check if this video is already registered
				if cut.VideoAsset != nil && cut.VideoAsset.LocalPath == videoPath {
					continue
				}

				// Register this video
				fileInfo, _ := entry.Info()
				version := 1
				if cut.VideoAsset != nil {
					version = cut.VideoAsset.Version + 1
				}

				videoID := fmt.Sprintf("vid_sync_%s", uuid.New().String()[:6])
				videoAsset := &domain.VideoAsset{
					ID:          videoID,
					LocalPath:   videoPath,
					Duration:    8 * time.Second, // Default duration
					Resolution:  project.Settings.DefaultResolution,
					IsApproved:  input.AutoApprove,
					GeneratedAt: time.Now(),
					Version:     version,
				}

				// Update cut in storyboard
				cutPtr := project.Storyboard.GetCut(cut.ID)
				if cutPtr != nil {
					cutPtr.VideoAsset = videoAsset
					if input.AutoApprove {
						cutPtr.Status = domain.CutStatusCompleted
					} else {
						cutPtr.Status = domain.CutStatusVideoReady
					}
					project.Storyboard.UpdateCut(*cutPtr)
				}

				syncedAssets = append(syncedAssets, SyncedAsset{
					CutID:     cut.ID,
					AssetType: "video",
					FilePath:  videoPath,
					Status:    "synced",
				})

				logger.Info("[SYNC] Found video for cut %s: %s (size: %d bytes)", cut.ID, videoPath, fileInfo.Size())
			}
		}

		// Check for image files in cut directory
		imageDir := filepath.Join(cutDir, "images")
		if entries, err := os.ReadDir(imageDir); err == nil {
			for _, entry := range entries {
				if entry.IsDir() {
					continue
				}

				ext := filepath.Ext(entry.Name())
				if ext != ".png" && ext != ".jpg" && ext != ".jpeg" && ext != ".webp" {
					continue
				}

				imagePath := filepath.Join(imageDir, entry.Name())

				// Check if this image is already registered
				alreadyRegistered := false
				for _, img := range cut.ImageAssets {
					if img.LocalPath == imagePath {
						alreadyRegistered = true
						break
					}
				}
				if alreadyRegistered {
					continue
				}

				// Register this image
				imageID := fmt.Sprintf("img_sync_%s", uuid.New().String()[:6])
				imageAsset := domain.ImageAsset{
					ID:             imageID,
					LocalPath:      imagePath,
					IsSelected:     len(cut.ImageAssets) == 0, // Auto-select if first image
					IsUserProvided: true,
					GeneratedAt:    time.Now(),
				}

				// Update cut in storyboard
				cutPtr := project.Storyboard.GetCut(cut.ID)
				if cutPtr != nil {
					cutPtr.ImageAssets = append(cutPtr.ImageAssets, imageAsset)
					if cutPtr.Status == domain.CutStatusPending {
						cutPtr.Status = domain.CutStatusImageReady
					}
					project.Storyboard.UpdateCut(*cutPtr)
				}

				syncedAssets = append(syncedAssets, SyncedAsset{
					CutID:     cut.ID,
					AssetType: "image",
					FilePath:  imagePath,
					Status:    "synced",
				})

				logger.Info("[SYNC] Found image for cut %s: %s", cut.ID, imagePath)
			}
		}
	}

	// Save project if any assets were synced
	if len(syncedAssets) > 0 {
		if err := h.storage.SaveProject(ctx, project); err != nil {
			return nil, err
		}
	}

	message := fmt.Sprintf("Synced %d assets from file system.", len(syncedAssets))
	if len(syncedAssets) == 0 {
		message = "No new assets found to sync. Place video files in [project]/cuts/[cut_id]/video/ and image files in [project]/cuts/[cut_id]/images/"
	}

	return newResult(SyncCutAssetsOutput{
		SyncedAssets: syncedAssets,
		TotalSynced:  len(syncedAssets),
		Message:      message,
	}), nil
}

type ApproveVideoInput struct {
	ProjectID string `json:"project_id" jsonschema:"Project ID"`
	CutID     string `json:"cut_id" jsonschema:"Cut ID"`
}

type VideoInfo struct {
	ID         string `json:"id"`
	LocalPath  string `json:"local_path"`
	Duration   int    `json:"duration"`
	Resolution string `json:"resolution"`
}

type ApproveVideoOutput struct {
	CutID   string    `json:"cut_id"`
	Status  string    `json:"status"`
	Video   VideoInfo `json:"video"`
	Message string    `json:"message"`
}

func (h *Handler) ApproveVideo(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[ApproveVideoInput]) (*mcp.CallToolResultFor[ApproveVideoOutput], error) {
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

	if cut.VideoAsset == nil {
		return nil, errors.InvalidInput("No video exists for this cut. Use mv_generate_cut_video first.")
	}

	if cut.Status != domain.CutStatusVideoReady {
		return nil, errors.InvalidState(string(cut.Status), string(domain.CutStatusVideoReady))
	}

	cut.VideoAsset.IsApproved = true
	cut.Status = domain.CutStatusCompleted
	project.Storyboard.UpdateCut(*cut)

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	return newResult(ApproveVideoOutput{
		CutID:  input.CutID,
		Status: string(cut.Status),
		Video: VideoInfo{
			ID:         cut.VideoAsset.ID,
			LocalPath:  cut.VideoAsset.LocalPath,
			Duration:   int(cut.VideoAsset.Duration.Seconds()),
			Resolution: cut.VideoAsset.Resolution,
		},
		Message: "Video approved. This cut is now complete. Proceed to the next cut or use mv_preview_full when all cuts are done.",
	}), nil
}

type GetStatusInput struct {
	ProjectID string `json:"project_id" jsonschema:"Project ID"`
	CutID     string `json:"cut_id,omitempty" jsonschema:"Optional cut ID for specific cut status"`
}

type ProgressInfo struct {
	TotalCuts       int `json:"total_cuts"`
	Pending         int `json:"pending"`
	ImageReady      int `json:"image_ready"`
	ImageApproved   int `json:"image_approved"`
	VideoGenerating int `json:"video_generating"`
	VideoReady      int `json:"video_ready"`
	Completed       int `json:"completed"`
}

type CurrentOperation struct {
	CutID                     string `json:"cut_id"`
	Operation                 string `json:"operation"`
	ProgressPercent           int    `json:"progress_percent"`
	EstimatedRemainingSeconds int    `json:"estimated_remaining_seconds"`
}

type GetStatusOutput struct {
	ProjectID         string             `json:"project_id"`
	ProjectStatus     string             `json:"project_status"`
	Progress          *ProgressInfo      `json:"progress,omitempty"`
	CurrentOperations []CurrentOperation `json:"current_operations,omitempty"`
	CutStatus         *CutStatusInfo     `json:"cut_status,omitempty"`
}

type CutStatusInfo struct {
	CutID      string     `json:"cut_id"`
	Status     string     `json:"status"`
	Image      *ImageInfo `json:"image,omitempty"`
	Video      *VideoInfo `json:"video,omitempty"`
	Characters []string   `json:"characters,omitempty"`
}

type ImageInfo struct {
	ID         string `json:"id"`
	IsApproved bool   `json:"is_approved"`
}

func (h *Handler) GetStatus(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[GetStatusInput]) (*mcp.CallToolResultFor[GetStatusOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	output := GetStatusOutput{
		ProjectID:     project.ID,
		ProjectStatus: string(project.Status),
	}

	if project.Storyboard == nil {
		return newResult(output), nil
	}

	if input.CutID != "" {
		cut := project.Storyboard.GetCut(input.CutID)
		if cut == nil {
			return nil, errors.CutNotFound(input.CutID)
		}

		cutStatus := &CutStatusInfo{
			CutID:      cut.ID,
			Status:     string(cut.Status),
			Characters: cut.CharacterIDs,
		}

		for _, img := range cut.ImageAssets {
			if img.IsSelected {
				cutStatus.Image = &ImageInfo{
					ID:         img.ID,
					IsApproved: cut.Status == domain.CutStatusImageApproved || cut.Status == domain.CutStatusVideoGenerating || cut.Status == domain.CutStatusVideoReady || cut.Status == domain.CutStatusCompleted,
				}
				break
			}
		}

		if cut.VideoAsset != nil {
			cutStatus.Video = &VideoInfo{
				ID:         cut.VideoAsset.ID,
				LocalPath:  cut.VideoAsset.LocalPath,
				Duration:   int(cut.VideoAsset.Duration.Seconds()),
				Resolution: cut.VideoAsset.Resolution,
			}
		}

		output.CutStatus = cutStatus
	} else {
		progress := &ProgressInfo{
			TotalCuts: len(project.Storyboard.Cuts),
		}

		for _, cut := range project.Storyboard.Cuts {
			switch cut.Status {
			case domain.CutStatusPending:
				progress.Pending++
			case domain.CutStatusImageGenerating, domain.CutStatusImageReady:
				progress.ImageReady++
			case domain.CutStatusImageApproved:
				progress.ImageApproved++
			case domain.CutStatusVideoGenerating:
				progress.VideoGenerating++
			case domain.CutStatusVideoReady:
				progress.VideoReady++
			case domain.CutStatusCompleted:
				progress.Completed++
			}
		}

		output.Progress = progress
	}

	return newResult(output), nil
}

type ListCutsInput struct {
	ProjectID    string `json:"project_id" jsonschema:"Project ID"`
	StatusFilter string `json:"status_filter,omitempty" jsonschema:"Filter by cut status"`
}

type CutInfo struct {
	ID         string   `json:"id"`
	Index      int      `json:"index"`
	StartTime  float64  `json:"start_time"`
	EndTime    float64  `json:"end_time"`
	Status     string   `json:"status"`
	BasePrompt string   `json:"base_prompt"`
	HasImage   bool     `json:"has_image"`
	HasVideo   bool     `json:"has_video"`
	Characters []string `json:"characters,omitempty"`
}

type CutsSummary struct {
	Completed  int `json:"completed"`
	InProgress int `json:"in_progress"`
	Pending    int `json:"pending"`
}

type ListCutsOutput struct {
	Cuts    []CutInfo   `json:"cuts"`
	Total   int         `json:"total"`
	Summary CutsSummary `json:"summary"`
}

func (h *Handler) ListCuts(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[ListCutsInput]) (*mcp.CallToolResultFor[ListCutsOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.Storyboard == nil {
		return newResult(ListCutsOutput{
			Cuts:  []CutInfo{},
			Total: 0,
		}), nil
	}

	var cuts []CutInfo
	summary := CutsSummary{}

	for _, cut := range project.Storyboard.Cuts {
		if input.StatusFilter != "" && input.StatusFilter != "all" {
			if !matchesStatusFilter(cut.Status, input.StatusFilter) {
				continue
			}
		}

		hasImage := false
		for _, img := range cut.ImageAssets {
			if img.IsSelected {
				hasImage = true
				break
			}
		}

		cuts = append(cuts, CutInfo{
			ID:         cut.ID,
			Index:      cut.Index,
			StartTime:  cut.StartTime.Seconds(),
			EndTime:    cut.EndTime.Seconds(),
			Status:     string(cut.Status),
			BasePrompt: cut.BasePrompt,
			HasImage:   hasImage,
			HasVideo:   cut.VideoAsset != nil,
			Characters: cut.CharacterIDs,
		})

		switch cut.Status {
		case domain.CutStatusCompleted:
			summary.Completed++
		case domain.CutStatusPending:
			summary.Pending++
		default:
			summary.InProgress++
		}
	}

	return newResult(ListCutsOutput{
		Cuts:    cuts,
		Total:   len(cuts),
		Summary: summary,
	}), nil
}

func matchesStatusFilter(status domain.CutStatus, filter string) bool {
	switch filter {
	case "pending":
		return status == domain.CutStatusPending
	case "image_ready":
		return status == domain.CutStatusImageReady || status == domain.CutStatusImageApproved
	case "video_ready":
		return status == domain.CutStatusVideoReady
	case "completed":
		return status == domain.CutStatusCompleted
	default:
		return true
	}
}
