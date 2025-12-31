package tools

import (
	"context"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ryomak/mv-generator-mcp/internal/domain"
)

// SetProjectStyleInput defines the input for setting project visual style
type SetProjectStyleInput struct {
	ProjectID   string              `json:"project_id" jsonschema:"Project ID"`
	VisualStyle *domain.VisualStyle `json:"visual_style,omitempty" jsonschema:"Visual style settings. If not provided, use style_preset."`
	StylePreset string              `json:"style_preset,omitempty" jsonschema:"Use a preset style (cinematic_noir, anime_pastel, cyberpunk_neon, fantasy_ethereal, retro_pop)"`
}

// SetProjectStyleOutput defines the output for setting project visual style
type SetProjectStyleOutput struct {
	ProjectID   string              `json:"project_id"`
	VisualStyle *domain.VisualStyle `json:"visual_style"`
	Message     string              `json:"message"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

// SetProjectStyle sets or updates the visual style for a project
func (h *Handler) SetProjectStyle(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[SetProjectStyleInput]) (*mcp.CallToolResultFor[SetProjectStyleOutput], error) {
	input := params.Arguments
	logToolCall("mv_set_project_style", input)

	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	// Priority: StylePreset > VisualStyle
	if input.StylePreset != "" {
		preset := domain.GetStylePreset(input.StylePreset)
		if preset != nil {
			project.Settings.VisualStyle = preset
		} else {
			// If preset not found, create a basic style with the preset name
			project.Settings.VisualStyle = &domain.VisualStyle{
				StylePreset: input.StylePreset,
			}
		}
	} else if input.VisualStyle != nil {
		project.Settings.VisualStyle = input.VisualStyle
	}

	project.UpdatedAt = time.Now()

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	return newResult(SetProjectStyleOutput{
		ProjectID:   project.ID,
		VisualStyle: project.Settings.VisualStyle,
		Message:     "Visual style updated successfully. All future image/video generations will use this style.",
		UpdatedAt:   project.UpdatedAt,
	}), nil
}

// GetStylePresetsInput defines the input for getting available style presets
type GetStylePresetsInput struct{}

// StylePresetInfo contains information about a style preset
type StylePresetInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	StylePreset string `json:"style_preset"`
	SubStyle    string `json:"sub_style"`
	ColorMood   string `json:"color_mood"`
	Atmosphere  string `json:"atmosphere"`
}

// GetStylePresetsOutput defines the output for getting available style presets
type GetStylePresetsOutput struct {
	Presets []StylePresetInfo `json:"presets"`
	Message string            `json:"message"`
}

// GetStylePresets returns a list of available style presets
func (h *Handler) GetStylePresets(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[GetStylePresetsInput]) (*mcp.CallToolResultFor[GetStylePresetsOutput], error) {
	logToolCall("mv_get_style_presets", nil)

	presets := []StylePresetInfo{
		{
			Name:        "Cinematic Noir",
			Description: "Film noir style with dramatic shadows and high contrast. Cool color palette with gritty atmosphere.",
			StylePreset: "cinematic",
			SubStyle:    "noir",
			ColorMood:   "cool",
			Atmosphere:  "gritty",
		},
		{
			Name:        "Anime Pastel",
			Description: "Soft anime style with pastel colors and dreamy atmosphere. Perfect for romantic or lighthearted MVs.",
			StylePreset: "anime",
			SubStyle:    "pastel",
			ColorMood:   "warm",
			Atmosphere:  "dreamy",
		},
		{
			Name:        "Cyberpunk Neon",
			Description: "Futuristic cyberpunk aesthetic with neon lights and gritty urban feel. High contrast with cool colors.",
			StylePreset: "cyberpunk",
			SubStyle:    "neon",
			ColorMood:   "cool",
			Atmosphere:  "gritty",
		},
		{
			Name:        "Fantasy Ethereal",
			Description: "Magical fantasy style with ethereal lighting and vibrant colors. Perfect for epic or mystical themes.",
			StylePreset: "fantasy",
			SubStyle:    "minimal",
			ColorMood:   "vibrant",
			Atmosphere:  "ethereal",
		},
		{
			Name:        "Retro Pop",
			Description: "Vintage retro style with pop art influences. Vibrant colors with nostalgic film grain texture.",
			StylePreset: "retro",
			SubStyle:    "pop",
			ColorMood:   "vibrant",
			Atmosphere:  "vintage",
		},
	}

	return newResult(GetStylePresetsOutput{
		Presets: presets,
		Message: "Use mv_set_project_style with style_preset parameter to apply a preset. Available presets: cinematic_noir, anime_pastel, cyberpunk_neon, fantasy_ethereal, retro_pop",
	}), nil
}

// GetProjectStyleInput defines the input for getting current project style
type GetProjectStyleInput struct {
	ProjectID string `json:"project_id" jsonschema:"Project ID"`
}

// GetProjectStyleOutput defines the output for getting current project style
type GetProjectStyleOutput struct {
	ProjectID    string              `json:"project_id"`
	VisualStyle  *domain.VisualStyle `json:"visual_style"`
	StylePrompt  string              `json:"style_prompt"`
	Message      string              `json:"message"`
}

// GetProjectStyle returns the current visual style for a project
func (h *Handler) GetProjectStyle(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[GetProjectStyleInput]) (*mcp.CallToolResultFor[GetProjectStyleOutput], error) {
	input := params.Arguments
	logToolCall("mv_get_project_style", input)

	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	var stylePrompt string
	if project.Settings.VisualStyle != nil {
		stylePrompt = project.Settings.VisualStyle.ToPrompt()
	}

	return newResult(GetProjectStyleOutput{
		ProjectID:   project.ID,
		VisualStyle: project.Settings.VisualStyle,
		StylePrompt: stylePrompt,
		Message:     "This style will be automatically applied to all image and video generations.",
	}), nil
}
