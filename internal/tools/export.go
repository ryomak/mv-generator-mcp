package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ryomak/mv-generator-mcp/internal/domain"
	"github.com/ryomak/mv-generator-mcp/internal/errors"
	"github.com/ryomak/mv-generator-mcp/internal/logger"
)

type PreviewFullInput struct {
	ProjectID    string `json:"project_id" jsonschema:"Project ID"`
	IncludeMusic bool   `json:"include_music,omitempty" jsonschema:"Include music track in preview"`
	Quality      string `json:"quality,omitempty" jsonschema:"Preview quality"`
}

type PreviewInfo struct {
	ID            string `json:"id"`
	LocalPath     string `json:"local_path"`
	Duration      int    `json:"duration"`
	Resolution    string `json:"resolution"`
	IncludesMusic bool   `json:"includes_music"`
	CutCount      int    `json:"cut_count"`
}

type PreviewFullOutput struct {
	Preview        PreviewInfo `json:"preview"`
	IncompleteCuts []string    `json:"incomplete_cuts"`
	Message        string      `json:"message"`
}

func (h *Handler) PreviewFull(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[PreviewFullInput]) (*mcp.CallToolResultFor[PreviewFullOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.Storyboard == nil || len(project.Storyboard.Cuts) == 0 {
		return nil, errors.InvalidInput("No storyboard exists or no cuts available.")
	}

	var completedCuts []domain.Cut
	var incompleteCuts []string

	for _, cut := range project.Storyboard.Cuts {
		if cut.VideoAsset != nil && cut.VideoAsset.IsApproved {
			completedCuts = append(completedCuts, cut)
		} else {
			incompleteCuts = append(incompleteCuts, cut.ID)
		}
	}

	if len(completedCuts) == 0 {
		return nil, errors.InvalidInput("No completed cuts available for preview. Complete at least one cut.")
	}

	// Sort by index
	sort.Slice(completedCuts, func(i, j int) bool {
		return completedCuts[i].Index < completedCuts[j].Index
	})

	previewID := "preview_" + uuid.New().String()[:6]
	resolution := "720p"
	if input.Quality == "final" {
		resolution = project.Settings.DefaultResolution
	}

	var totalDuration time.Duration
	for _, cut := range completedCuts {
		if cut.VideoAsset != nil {
			totalDuration += cut.VideoAsset.Duration
		}
	}

	previewDir := filepath.Join(h.storage.GetProjectDir(input.ProjectID), "preview")
	if err := os.MkdirAll(previewDir, 0755); err != nil {
		return nil, errors.Wrap(errors.ErrFileNotFound, "failed to create preview directory", err)
	}

	previewPath := filepath.Join(previewDir, previewID+".mp4")

	// Concatenate videos using FFmpeg
	logger.Info("[PREVIEW] Concatenating %d videos...", len(completedCuts))
	concatResult, err := h.concatenateVideos(ctx, completedCuts, previewPath, project.MusicInfo, input.IncludeMusic)
	if err != nil {
		logger.Error("[PREVIEW] Failed to concatenate videos: %v", err)
		return nil, errors.Wrap(errors.ErrAPIError, "failed to concatenate videos", err)
	}
	logger.Info("[PREVIEW] Preview created: %s", previewPath)

	preview := PreviewInfo{
		ID:            previewID,
		LocalPath:     previewPath,
		Duration:      int(totalDuration.Seconds()),
		Resolution:    resolution,
		IncludesMusic: concatResult.MusicIncluded,
		CutCount:      len(completedCuts),
	}

	message := fmt.Sprintf("Preview generated with %d cuts.", len(completedCuts))
	if len(incompleteCuts) > 0 {
		message += fmt.Sprintf(" %d cuts are incomplete and not included.", len(incompleteCuts))
	}
	if concatResult.MusicSkipped {
		message += fmt.Sprintf(" Note: Music was not included - %s", concatResult.SkipReason)
	} else if concatResult.MusicIncluded {
		message += " Music track included."
	}

	return newResult(PreviewFullOutput{
		Preview:        preview,
		IncompleteCuts: incompleteCuts,
		Message:        message,
	}), nil
}

// concatenateVideosResult contains the result of video concatenation
type concatenateVideosResult struct {
	MusicIncluded bool
	MusicSkipped  bool
	SkipReason    string
}

func (h *Handler) concatenateVideos(ctx context.Context, cuts []domain.Cut, outputPath string, musicInfo *domain.MusicInfo, includeMusic bool) (*concatenateVideosResult, error) {
	result := &concatenateVideosResult{}
	// Create a temporary file list for FFmpeg concat
	listFile := filepath.Join(filepath.Dir(outputPath), "concat_list.txt")
	f, err := os.Create(listFile)
	if err != nil {
		return nil, fmt.Errorf("failed to create concat list: %w", err)
	}

	for _, cut := range cuts {
		if cut.VideoAsset != nil {
			// FFmpeg concat requires escaping single quotes
			escapedPath := cut.VideoAsset.LocalPath
			fmt.Fprintf(f, "file '%s'\n", escapedPath)
		}
	}
	f.Close()
	defer os.Remove(listFile)

	// Build FFmpeg command
	args := []string{
		"-f", "concat",
		"-safe", "0",
		"-i", listFile,
	}

	// Check if music file exists before trying to use it
	useMusicFile := false
	if includeMusic {
		if musicInfo == nil {
			result.MusicSkipped = true
			result.SkipReason = "no music info set for project"
			logger.Info("[FFMPEG] Music requested but no music info set")
		} else if musicInfo.FilePath == "" {
			result.MusicSkipped = true
			result.SkipReason = "music file path not set (use mv_set_music_file to set a local path)"
			logger.Info("[FFMPEG] Music requested but file path not set")
		} else if _, err := os.Stat(musicInfo.FilePath); err != nil {
			result.MusicSkipped = true
			result.SkipReason = fmt.Sprintf("music file not found at path: %s", musicInfo.FilePath)
			logger.Info("[FFMPEG] Music file not found, skipping: %s", musicInfo.FilePath)
		} else {
			useMusicFile = true
			result.MusicIncluded = true
			logger.Info("[FFMPEG] Including music: %s", musicInfo.FilePath)
		}
	}

	// Add music if requested and file exists
	if useMusicFile {
		args = append(args,
			"-i", musicInfo.FilePath,
			"-c:v", "copy",
			"-c:a", "aac",
			"-map", "0:v:0",
			"-map", "1:a:0",
			"-shortest",
		)
	} else {
		args = append(args, "-c", "copy")
	}

	args = append(args, "-y", outputPath)

	logger.Debug("[FFMPEG] Command: ffmpeg %v", args)

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		logger.Error("[FFMPEG] Error: %s", string(output))
		return nil, fmt.Errorf("ffmpeg failed: %w, output: %s", err, string(output))
	}

	return result, nil
}

type ExportFinalInput struct {
	ProjectID    string `json:"project_id" jsonschema:"Project ID"`
	OutputPath   string `json:"output_path,omitempty" jsonschema:"Custom output path"`
	Resolution   string `json:"resolution,omitempty" jsonschema:"Export resolution"`
	Format       string `json:"format,omitempty" jsonschema:"Export format"`
	IncludeMusic bool   `json:"include_music,omitempty" jsonschema:"Include music track"`
}

type ExportInfo struct {
	ID         string `json:"id"`
	LocalPath  string `json:"local_path"`
	Duration   int    `json:"duration"`
	Resolution string `json:"resolution"`
	FileSizeMB int    `json:"file_size_mb"`
	Format     string `json:"format"`
}

type ExportFinalOutput struct {
	Export  ExportInfo `json:"export"`
	Message string     `json:"message"`
}

func (h *Handler) ExportFinal(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[ExportFinalInput]) (*mcp.CallToolResultFor[ExportFinalOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.Storyboard == nil || len(project.Storyboard.Cuts) == 0 {
		return nil, errors.InvalidInput("No storyboard exists or no cuts available.")
	}

	var completedCuts []domain.Cut
	var incompleteCuts []string
	for _, cut := range project.Storyboard.Cuts {
		if cut.VideoAsset == nil || !cut.VideoAsset.IsApproved {
			incompleteCuts = append(incompleteCuts, cut.ID)
		} else {
			completedCuts = append(completedCuts, cut)
		}
	}

	if len(incompleteCuts) > 0 {
		return nil, errors.InvalidInput(fmt.Sprintf("Cannot export: %d cuts are incomplete. Complete all cuts first.", len(incompleteCuts)))
	}

	// Sort by index
	sort.Slice(completedCuts, func(i, j int) bool {
		return completedCuts[i].Index < completedCuts[j].Index
	})

	resolution := input.Resolution
	if resolution == "" {
		resolution = project.Settings.DefaultResolution
	}

	format := input.Format
	if format == "" {
		format = "mp4"
	}

	exportID := "export_" + uuid.New().String()[:6]

	finalDir := filepath.Join(h.storage.GetProjectDir(input.ProjectID), "final")
	if err := os.MkdirAll(finalDir, 0755); err != nil {
		return nil, errors.Wrap(errors.ErrFileNotFound, "failed to create final directory", err)
	}

	var outputPath string
	if input.OutputPath != "" {
		outputPath = input.OutputPath
	} else {
		outputPath = filepath.Join(finalDir, fmt.Sprintf("%s_final.%s", project.Name, format))
	}

	var totalDuration time.Duration
	for _, cut := range project.Storyboard.Cuts {
		if cut.VideoAsset != nil {
			totalDuration += cut.VideoAsset.Duration
		}
	}

	// Concatenate videos using FFmpeg
	logger.Info("[EXPORT] Exporting %d videos...", len(completedCuts))
	concatResult, err := h.concatenateVideos(ctx, completedCuts, outputPath, project.MusicInfo, input.IncludeMusic)
	if err != nil {
		logger.Error("[EXPORT] Failed to concatenate videos: %v", err)
		return nil, errors.Wrap(errors.ErrAPIError, "failed to export videos", err)
	}
	logger.Info("[EXPORT] Final export created: %s", outputPath)

	// Get actual file size
	fileInfo, err := os.Stat(outputPath)
	fileSizeMB := 0
	if err == nil {
		fileSizeMB = int(fileInfo.Size() / (1024 * 1024))
	}

	project.Status = domain.ProjectStatusCompleted
	project.UpdatedAt = time.Now()
	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	message := "Final MV exported successfully."
	if concatResult.MusicSkipped {
		message += fmt.Sprintf(" Note: Music was not included - %s", concatResult.SkipReason)
	} else if concatResult.MusicIncluded {
		message += " Music track included."
	}

	return newResult(ExportFinalOutput{
		Export: ExportInfo{
			ID:         exportID,
			LocalPath:  outputPath,
			Duration:   int(totalDuration.Seconds()),
			Resolution: resolution,
			FileSizeMB: fileSizeMB,
			Format:     format,
		},
		Message: message,
	}), nil
}
