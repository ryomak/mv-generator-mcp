package tools

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ryomak/mv-generator-mcp/internal/domain"
	"github.com/ryomak/mv-generator-mcp/internal/errors"
)

type GenerateStoryboardInput struct {
	ProjectID   string   `json:"project_id" jsonschema:"Project ID"`
	Concept     string   `json:"concept,omitempty" jsonschema:"MV concept or theme"`
	StyleHints  []string `json:"style_hints,omitempty" jsonschema:"Style hints (e.g. neon, nature, urban)"`
	CutDuration int      `json:"cut_duration,omitempty" jsonschema:"Target duration for each cut in seconds (4, 6, or 8). Default is 8."`
}

type CutSummary struct {
	ID           string              `json:"id"`
	Index        int                 `json:"index"`
	StartTime    float64             `json:"start_time"`
	EndTime      float64             `json:"end_time"`
	Duration     int                 `json:"duration"`
	SectionName  string              `json:"section_name"`
	BasePrompt   string              `json:"base_prompt"`
	StylePrompt  string              `json:"style_prompt"`
	CameraMotion domain.CameraMotion `json:"camera_motion"`
	Status       string              `json:"status"`
}

type GenerateStoryboardOutput struct {
	StoryboardID      string       `json:"storyboard_id"`
	TotalCuts         int          `json:"total_cuts"`
	EstimatedDuration float64      `json:"estimated_duration"`
	Cuts              []CutSummary `json:"cuts"`
	Message           string       `json:"message"`
}

func (h *Handler) GenerateStoryboard(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[GenerateStoryboardInput]) (*mcp.CallToolResultFor[GenerateStoryboardOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.MusicInfo == nil {
		return nil, errors.InvalidInput("Music must be analyzed before generating storyboard. Use mv_analyze_music first.")
	}

	cutDuration := input.CutDuration
	if cutDuration == 0 {
		cutDuration = 8
	}

	storyboardID := "sb_" + uuid.New().String()[:8]
	storyboard := domain.NewStoryboard(storyboardID, project.ID)

	visualStyle := project.Settings.VisualStyle
	cutIndex := 0
	var currentTime time.Duration

	for _, section := range project.MusicInfo.Sections {
		sectionDuration := section.EndTime - section.StartTime
		numCuts := int(sectionDuration.Seconds()) / cutDuration
		if numCuts < 1 {
			numCuts = 1
		}

		for i := 0; i < numCuts; i++ {
			cutID := fmt.Sprintf("cut_%03d", cutIndex+1)
			cutStart := currentTime
			cutEnd := cutStart + time.Duration(cutDuration)*time.Second
			if cutEnd > section.EndTime {
				cutEnd = section.EndTime
			}

			basePrompt := generateBasePrompt(section, i, input.Concept)
			cameraMotion := getCameraMotionForSection(section.Name, i)

			cut := domain.Cut{
				ID:           cutID,
				Index:        cutIndex,
				StartTime:    cutStart,
				EndTime:      cutEnd,
				Duration:     cutEnd - cutStart,
				BasePrompt:   basePrompt,
				StylePrompt:  h.promptBuilder.GetMoodAtmosphere(section.Mood),
				FinalPrompt:  h.promptBuilder.Build(&domain.Cut{BasePrompt: basePrompt, CameraMotion: cameraMotion}, visualStyle),
				CameraMotion: cameraMotion,
				Status:       domain.CutStatusPending,
				SectionName:  section.Name,
			}

			storyboard.AddCut(cut)
			cutIndex++
			currentTime = cutEnd
		}
	}

	project.SetStoryboard(storyboard)
	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	cuts := make([]CutSummary, len(storyboard.Cuts))
	for i, cut := range storyboard.Cuts {
		cuts[i] = CutSummary{
			ID:           cut.ID,
			Index:        cut.Index,
			StartTime:    cut.StartTime.Seconds(),
			EndTime:      cut.EndTime.Seconds(),
			Duration:     int(cut.Duration.Seconds()),
			SectionName:  cut.SectionName,
			BasePrompt:   cut.BasePrompt,
			StylePrompt:  cut.StylePrompt,
			CameraMotion: cut.CameraMotion,
			Status:       string(cut.Status),
		}
	}

	return newResult(GenerateStoryboardOutput{
		StoryboardID:      storyboardID,
		TotalCuts:         len(storyboard.Cuts),
		EstimatedDuration: storyboard.TotalDuration().Seconds(),
		Cuts:              cuts,
		Message:           "Storyboard generated. Review and edit cuts, then proceed with image generation using mv_generate_cut_image.",
	}), nil
}

type EditCutInput struct {
	ProjectID string      `json:"project_id" jsonschema:"Project ID"`
	CutID     string      `json:"cut_id" jsonschema:"Cut ID to edit"`
	Updates   *CutUpdates `json:"updates" jsonschema:"Fields to update"`
}

type CutUpdates struct {
	BasePrompt     string               `json:"base_prompt,omitempty" jsonschema:"New base prompt"`
	StylePrompt    string               `json:"style_prompt,omitempty" jsonschema:"New style prompt"`
	NegativePrompt string               `json:"negative_prompt,omitempty" jsonschema:"Negative prompt"`
	CameraMotion   *domain.CameraMotion `json:"camera_motion,omitempty" jsonschema:"Camera motion settings"`
	Duration       int                  `json:"duration,omitempty" jsonschema:"Duration in seconds"`
	CharacterIDs   []string             `json:"character_ids,omitempty" jsonschema:"Character IDs to assign"`
}

type EditCutOutput struct {
	Cut     CutSummary `json:"cut"`
	Message string     `json:"message"`
}

func (h *Handler) EditCut(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[EditCutInput]) (*mcp.CallToolResultFor[EditCutOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.Storyboard == nil {
		return nil, errors.InvalidInput("No storyboard exists. Generate one first using mv_generate_storyboard.")
	}

	cut := project.Storyboard.GetCut(input.CutID)
	if cut == nil {
		return nil, errors.CutNotFound(input.CutID)
	}

	if input.Updates.BasePrompt != "" {
		cut.BasePrompt = input.Updates.BasePrompt
	}
	if input.Updates.StylePrompt != "" {
		cut.StylePrompt = input.Updates.StylePrompt
	}
	if input.Updates.NegativePrompt != "" {
		cut.NegativePrompt = input.Updates.NegativePrompt
	}
	if input.Updates.CameraMotion != nil {
		cut.CameraMotion = *input.Updates.CameraMotion
	}
	if input.Updates.Duration > 0 {
		cut.Duration = time.Duration(input.Updates.Duration) * time.Second
	}
	if input.Updates.CharacterIDs != nil {
		cut.CharacterIDs = input.Updates.CharacterIDs
	}

	cut.FinalPrompt = h.promptBuilder.Build(cut, project.Settings.VisualStyle)

	project.Storyboard.UpdateCut(*cut)
	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	return newResult(EditCutOutput{
		Cut: CutSummary{
			ID:           cut.ID,
			Index:        cut.Index,
			StartTime:    cut.StartTime.Seconds(),
			EndTime:      cut.EndTime.Seconds(),
			Duration:     int(cut.Duration.Seconds()),
			SectionName:  cut.SectionName,
			BasePrompt:   cut.BasePrompt,
			StylePrompt:  cut.StylePrompt,
			CameraMotion: cut.CameraMotion,
			Status:       string(cut.Status),
		},
		Message: "Cut updated successfully.",
	}), nil
}

type AddCutInput struct {
	ProjectID   string      `json:"project_id" jsonschema:"Project ID"`
	InsertAfter string      `json:"insert_after,omitempty" jsonschema:"Cut ID to insert after. If empty, appends to end."`
	CutData     *AddCutData `json:"cut_data" jsonschema:"Cut data"`
}

type AddCutData struct {
	BasePrompt   string               `json:"base_prompt" jsonschema:"Base prompt for the cut"`
	Duration     int                  `json:"duration,omitempty" jsonschema:"Duration in seconds (default 8)"`
	CameraMotion *domain.CameraMotion `json:"camera_motion,omitempty" jsonschema:"Camera motion settings"`
}

type AddCutOutput struct {
	Cut     CutSummary `json:"cut"`
	Message string     `json:"message"`
}

func (h *Handler) AddCut(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[AddCutInput]) (*mcp.CallToolResultFor[AddCutOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.Storyboard == nil {
		storyboardID := "sb_" + uuid.New().String()[:8]
		project.Storyboard = domain.NewStoryboard(storyboardID, project.ID)
	}

	duration := input.CutData.Duration
	if duration == 0 {
		duration = 8
	}

	cutID := fmt.Sprintf("cut_%03d", len(project.Storyboard.Cuts)+1)
	cut := domain.Cut{
		ID:         cutID,
		BasePrompt: input.CutData.BasePrompt,
		Duration:   time.Duration(duration) * time.Second,
		Status:     domain.CutStatusPending,
	}

	if input.CutData.CameraMotion != nil {
		cut.CameraMotion = *input.CutData.CameraMotion
	}

	cut.FinalPrompt = h.promptBuilder.Build(&cut, project.Settings.VisualStyle)
	project.Storyboard.AddCut(cut)

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	return newResult(AddCutOutput{
		Cut: CutSummary{
			ID:           cut.ID,
			Index:        cut.Index,
			StartTime:    cut.StartTime.Seconds(),
			EndTime:      cut.EndTime.Seconds(),
			Duration:     int(cut.Duration.Seconds()),
			SectionName:  cut.SectionName,
			BasePrompt:   cut.BasePrompt,
			StylePrompt:  cut.StylePrompt,
			CameraMotion: cut.CameraMotion,
			Status:       string(cut.Status),
		},
		Message: "Cut added successfully.",
	}), nil
}

type RemoveCutInput struct {
	ProjectID string `json:"project_id" jsonschema:"Project ID"`
	CutID     string `json:"cut_id" jsonschema:"Cut ID to remove"`
}

type RemoveCutOutput struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	Remaining int    `json:"remaining"`
}

func (h *Handler) RemoveCut(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[RemoveCutInput]) (*mcp.CallToolResultFor[RemoveCutOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.Storyboard == nil {
		return nil, errors.InvalidInput("No storyboard exists.")
	}

	if !project.Storyboard.RemoveCut(input.CutID) {
		return nil, errors.CutNotFound(input.CutID)
	}

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	return newResult(RemoveCutOutput{
		Success:   true,
		Message:   "Cut removed successfully.",
		Remaining: len(project.Storyboard.Cuts),
	}), nil
}

// MoveCutInput defines the input for moving a cut to a new position
type MoveCutInput struct {
	ProjectID string `json:"project_id" jsonschema:"Project ID"`
	CutID     string `json:"cut_id" jsonschema:"Cut ID to move"`
	NewIndex  int    `json:"new_index" jsonschema:"New position index (0-based)"`
}

// MoveCutOutput defines the output for moving a cut
type MoveCutOutput struct {
	Success  bool         `json:"success"`
	Cut      CutSummary   `json:"cut"`
	NewOrder []CutSummary `json:"new_order"`
	Message  string       `json:"message"`
}

// MoveCut moves a cut to a new position in the storyboard
func (h *Handler) MoveCut(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[MoveCutInput]) (*mcp.CallToolResultFor[MoveCutOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.Storyboard == nil {
		return nil, errors.InvalidInput("No storyboard exists.")
	}

	if input.NewIndex < 0 || input.NewIndex >= len(project.Storyboard.Cuts) {
		return nil, errors.InvalidInput(fmt.Sprintf("Invalid new_index: must be between 0 and %d", len(project.Storyboard.Cuts)-1))
	}

	if !project.Storyboard.MoveCut(input.CutID, input.NewIndex) {
		return nil, errors.CutNotFound(input.CutID)
	}

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	// Get updated cut
	cut := project.Storyboard.GetCut(input.CutID)

	// Build new order summary
	newOrder := make([]CutSummary, len(project.Storyboard.Cuts))
	for i, c := range project.Storyboard.Cuts {
		newOrder[i] = CutSummary{
			ID:          c.ID,
			Index:       c.Index,
			Duration:    int(c.Duration.Seconds()),
			SectionName: c.SectionName,
			Status:      string(c.Status),
		}
	}

	return newResult(MoveCutOutput{
		Success: true,
		Cut: CutSummary{
			ID:           cut.ID,
			Index:        cut.Index,
			StartTime:    cut.StartTime.Seconds(),
			EndTime:      cut.EndTime.Seconds(),
			Duration:     int(cut.Duration.Seconds()),
			SectionName:  cut.SectionName,
			BasePrompt:   cut.BasePrompt,
			StylePrompt:  cut.StylePrompt,
			CameraMotion: cut.CameraMotion,
			Status:       string(cut.Status),
		},
		NewOrder: newOrder,
		Message:  fmt.Sprintf("Cut %s moved to position %d.", input.CutID, input.NewIndex),
	}), nil
}

// SwapCutsInput defines the input for swapping two cuts
type SwapCutsInput struct {
	ProjectID string `json:"project_id" jsonschema:"Project ID"`
	CutID1    string `json:"cut_id_1" jsonschema:"First cut ID"`
	CutID2    string `json:"cut_id_2" jsonschema:"Second cut ID"`
}

// SwapCutsOutput defines the output for swapping cuts
type SwapCutsOutput struct {
	Success  bool         `json:"success"`
	NewOrder []CutSummary `json:"new_order"`
	Message  string       `json:"message"`
}

// SwapCuts swaps the positions of two cuts
func (h *Handler) SwapCuts(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[SwapCutsInput]) (*mcp.CallToolResultFor[SwapCutsOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.Storyboard == nil {
		return nil, errors.InvalidInput("No storyboard exists.")
	}

	if !project.Storyboard.SwapCuts(input.CutID1, input.CutID2) {
		return nil, errors.InvalidInput("One or both cut IDs not found.")
	}

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	// Build new order summary
	newOrder := make([]CutSummary, len(project.Storyboard.Cuts))
	for i, c := range project.Storyboard.Cuts {
		newOrder[i] = CutSummary{
			ID:          c.ID,
			Index:       c.Index,
			Duration:    int(c.Duration.Seconds()),
			SectionName: c.SectionName,
			Status:      string(c.Status),
		}
	}

	return newResult(SwapCutsOutput{
		Success:  true,
		NewOrder: newOrder,
		Message:  fmt.Sprintf("Swapped %s and %s.", input.CutID1, input.CutID2),
	}), nil
}

// ReorderCutsInput defines the input for reordering all cuts
type ReorderCutsInput struct {
	ProjectID string   `json:"project_id" jsonschema:"Project ID"`
	CutIDs    []string `json:"cut_ids" jsonschema:"Array of cut IDs in the desired order"`
}

// ReorderCutsOutput defines the output for reordering cuts
type ReorderCutsOutput struct {
	Success  bool         `json:"success"`
	NewOrder []CutSummary `json:"new_order"`
	Message  string       `json:"message"`
}

// ReorderCuts reorders all cuts based on the provided order
func (h *Handler) ReorderCuts(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[ReorderCutsInput]) (*mcp.CallToolResultFor[ReorderCutsOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	if project.Storyboard == nil {
		return nil, errors.InvalidInput("No storyboard exists.")
	}

	if len(input.CutIDs) != len(project.Storyboard.Cuts) {
		return nil, errors.InvalidInput(fmt.Sprintf("cut_ids must contain exactly %d cut IDs (got %d)", len(project.Storyboard.Cuts), len(input.CutIDs)))
	}

	if !project.Storyboard.ReorderCuts(input.CutIDs) {
		return nil, errors.InvalidInput("Invalid cut IDs provided. All cuts must be included exactly once.")
	}

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	// Build new order summary
	newOrder := make([]CutSummary, len(project.Storyboard.Cuts))
	for i, c := range project.Storyboard.Cuts {
		newOrder[i] = CutSummary{
			ID:          c.ID,
			Index:       c.Index,
			Duration:    int(c.Duration.Seconds()),
			SectionName: c.SectionName,
			Status:      string(c.Status),
		}
	}

	return newResult(ReorderCutsOutput{
		Success:  true,
		NewOrder: newOrder,
		Message:  "Cuts reordered successfully.",
	}), nil
}

func generateBasePrompt(section domain.Section, index int, concept string) string {
	basePrompts := map[string][]string{
		"intro": {
			"A vast cosmic landscape, stars forming slowly, nebula colors",
			"Opening scene with mysterious atmosphere, light emerging from darkness",
		},
		"verse1": {
			"Character walking through city streets at night, neon reflections",
			"Contemplative moment, looking at horizon, soft lighting",
		},
		"chorus1": {
			"Energetic movement, vibrant colors, dynamic lighting",
			"Triumphant moment, rising action, powerful imagery",
		},
		"verse2": {
			"Emotional scene, memories flashing, artistic transitions",
			"Journey continues, new landscapes unfold, personal growth",
		},
		"chorus2": {
			"Peak energy, all elements coming together, spectacular visuals",
			"Celebration of themes, maximum impact, memorable imagery",
		},
		"bridge": {
			"Quiet reflection, stripped back visuals, intimate moment",
			"Transition scene, building anticipation, subtle changes",
		},
		"outro": {
			"Resolution scene, peaceful ending, fading lights",
			"Final moments, satisfying conclusion, hopeful imagery",
		},
	}

	prompts, ok := basePrompts[section.Name]
	if !ok {
		return "Abstract visual, flowing motion, atmospheric lighting"
	}

	promptIndex := index % len(prompts)
	prompt := prompts[promptIndex]

	if concept != "" {
		prompt = fmt.Sprintf("%s, %s theme", prompt, concept)
	}

	return prompt
}

func getCameraMotionForSection(sectionName string, index int) domain.CameraMotion {
	motions := map[string][]domain.CameraMotion{
		"intro": {
			{Type: "zoom_out", Speed: "slow", Intensity: 0.3},
			{Type: "static", Speed: "slow", Intensity: 0.2},
		},
		"verse1": {
			{Type: "pan_right", Speed: "slow", Intensity: 0.4},
			{Type: "dolly", Speed: "medium", Intensity: 0.5},
		},
		"chorus1": {
			{Type: "zoom_in", Speed: "medium", Intensity: 0.7},
			{Type: "tracking", Speed: "medium", Intensity: 0.6},
		},
		"verse2": {
			{Type: "pan_left", Speed: "slow", Intensity: 0.4},
			{Type: "tilt_up", Speed: "medium", Intensity: 0.5},
		},
		"chorus2": {
			{Type: "orbit", Speed: "medium", Intensity: 0.8},
			{Type: "crane", Speed: "medium", Intensity: 0.7},
		},
		"bridge": {
			{Type: "static", Speed: "slow", Intensity: 0.2},
			{Type: "zoom_in", Speed: "slow", Intensity: 0.3},
		},
		"outro": {
			{Type: "zoom_out", Speed: "slow", Intensity: 0.4},
			{Type: "static", Speed: "slow", Intensity: 0.2},
		},
	}

	sectionMotions, ok := motions[sectionName]
	if !ok {
		return domain.CameraMotion{Type: "static", Speed: "slow", Intensity: 0.3}
	}

	return sectionMotions[index%len(sectionMotions)]
}

type SetMusicFileInput struct {
	ProjectID     string `json:"project_id" jsonschema:"Project ID"`
	MusicFilePath string `json:"music_file_path" jsonschema:"Local path to the music file (must be accessible from the server)"`
}

type SetMusicFileOutput struct {
	Success  bool   `json:"success"`
	FilePath string `json:"file_path"`
	Message  string `json:"message"`
}

func (h *Handler) SetMusicFile(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[SetMusicFileInput]) (*mcp.CallToolResultFor[SetMusicFileOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	// Validate file exists
	if _, err := os.Stat(input.MusicFilePath); err != nil {
		return nil, errors.FileNotFound(input.MusicFilePath)
	}

	if project.MusicInfo == nil {
		project.MusicInfo = &domain.MusicInfo{}
	}

	project.MusicInfo.FilePath = input.MusicFilePath

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	return newResult(SetMusicFileOutput{
		Success:  true,
		FilePath: input.MusicFilePath,
		Message:  "Music file path updated successfully. The file will be included when generating preview/export.",
	}), nil
}
