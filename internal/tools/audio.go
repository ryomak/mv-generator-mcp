package tools

import (
	"context"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ryomak/mv-generator-mcp/internal/domain"
	"github.com/ryomak/mv-generator-mcp/internal/errors"
	"github.com/ryomak/mv-generator-mcp/internal/services/audio"
)

// AnalyzeMusicInput defines the input for music analysis
type AnalyzeMusicInput struct {
	ProjectID      string `json:"project_id" jsonschema:"Project ID"`
	AudioPath      string `json:"audio_path" jsonschema:"Path to the audio file (MP3, WAV, etc.)"`
	ApplyStyle     bool   `json:"apply_style,omitempty" jsonschema:"Automatically apply suggested visual style based on music mood"`
	GenerateSections bool `json:"generate_sections,omitempty" jsonschema:"Generate sections for storyboard"`
}

// SectionInfo contains section information for output
type SectionInfo struct {
	Name      string  `json:"name"`
	StartTime float64 `json:"start_time_seconds"`
	EndTime   float64 `json:"end_time_seconds"`
	Mood      string  `json:"mood"`
}

// AnalyzeMusicOutput defines the output for music analysis
type AnalyzeMusicOutput struct {
	ProjectID      string              `json:"project_id"`
	Duration       float64             `json:"duration_seconds"`
	BPM            float64             `json:"bpm"`
	Mood           string              `json:"mood"`
	Energy         float64             `json:"energy"`
	Sections       []SectionInfo       `json:"sections"`
	SuggestedStyle *domain.VisualStyle `json:"suggested_style,omitempty"`
	StyleApplied   bool                `json:"style_applied"`
	Message        string              `json:"message"`
}

// AnalyzeMusic analyzes an audio file and extracts BPM, mood, and sections
func (h *Handler) AnalyzeMusic(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[AnalyzeMusicInput]) (*mcp.CallToolResultFor[AnalyzeMusicOutput], error) {
	input := params.Arguments
	logToolCall("mv_analyze_music", input)

	// Check if file exists
	if _, err := os.Stat(input.AudioPath); os.IsNotExist(err) {
		return nil, errors.FileNotFound(input.AudioPath)
	}

	// Get project
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	// Create analyzer and analyze
	analyzer := audio.NewAnalyzer()
	result, err := analyzer.Analyze(ctx, input.AudioPath)
	if err != nil {
		return nil, errors.Wrap(errors.ErrAPIError, "failed to analyze audio", err)
	}

	// Convert sections to output format
	sections := make([]SectionInfo, len(result.Sections))
	for i, s := range result.Sections {
		sections[i] = SectionInfo{
			Name:      s.Name,
			StartTime: s.StartTime.Seconds(),
			EndTime:   s.EndTime.Seconds(),
			Mood:      s.Mood,
		}
	}

	// Get suggested style
	suggestedStyle := analyzer.SuggestVisualStyle(result)

	// Apply style if requested
	styleApplied := false
	if input.ApplyStyle && suggestedStyle != nil {
		project.Settings.VisualStyle = suggestedStyle
		styleApplied = true
	}

	// Update project music info
	project.MusicInfo = &domain.MusicInfo{
		FilePath: input.AudioPath,
		Duration: result.Duration,
		BPM:      result.BPM,
		Sections: result.Sections,
	}

	project.UpdatedAt = time.Now()

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	message := "Music analyzed successfully. "
	if styleApplied {
		message += "Visual style has been automatically applied based on music mood. "
	} else {
		message += "Use mv_set_project_style to apply the suggested style. "
	}
	if input.GenerateSections {
		message += "Sections have been saved for storyboard generation. "
	}
	message += "Use mv_generate_storyboard to create cuts based on music structure."

	return newResult(AnalyzeMusicOutput{
		ProjectID:      project.ID,
		Duration:       result.Duration.Seconds(),
		BPM:            result.BPM,
		Mood:           result.Mood,
		Energy:         result.Energy,
		Sections:       sections,
		SuggestedStyle: suggestedStyle,
		StyleApplied:   styleApplied,
		Message:        message,
	}), nil
}

// SetMusicInfoInput defines the input for setting music info manually
type SetMusicInfoInput struct {
	ProjectID string   `json:"project_id" jsonschema:"Project ID"`
	FilePath  string   `json:"file_path,omitempty" jsonschema:"Path to the music file"`
	Title     string   `json:"title,omitempty" jsonschema:"Song title"`
	Artist    string   `json:"artist,omitempty" jsonschema:"Artist name"`
	Duration  float64  `json:"duration,omitempty" jsonschema:"Duration in seconds"`
	BPM       float64  `json:"bpm,omitempty" jsonschema:"Beats per minute"`
	Lyrics    string   `json:"lyrics,omitempty" jsonschema:"Song lyrics"`
}

// SetMusicInfoOutput defines the output for setting music info
type SetMusicInfoOutput struct {
	ProjectID string            `json:"project_id"`
	MusicInfo *domain.MusicInfo `json:"music_info"`
	Message   string            `json:"message"`
}

// SetMusicInfo sets or updates music information for a project
func (h *Handler) SetMusicInfo(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[SetMusicInfoInput]) (*mcp.CallToolResultFor[SetMusicInfoOutput], error) {
	input := params.Arguments
	logToolCall("mv_set_music_info", input)

	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.MusicInfo == nil {
		project.MusicInfo = &domain.MusicInfo{}
	}

	if input.FilePath != "" {
		project.MusicInfo.FilePath = input.FilePath
	}
	if input.Title != "" {
		project.MusicInfo.Title = input.Title
	}
	if input.Artist != "" {
		project.MusicInfo.Artist = input.Artist
	}
	if input.Duration > 0 {
		project.MusicInfo.Duration = time.Duration(input.Duration) * time.Second
	}
	if input.BPM > 0 {
		project.MusicInfo.BPM = input.BPM
	}
	if input.Lyrics != "" {
		project.MusicInfo.Lyrics = input.Lyrics
	}

	project.UpdatedAt = time.Now()

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	return newResult(SetMusicInfoOutput{
		ProjectID: project.ID,
		MusicInfo: project.MusicInfo,
		Message:   "Music info updated. Use mv_analyze_music to auto-detect BPM and sections, or mv_generate_storyboard to create cuts.",
	}), nil
}
