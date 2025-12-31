package tools

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ryomak/mv-generator-mcp/internal/domain"
	"github.com/ryomak/mv-generator-mcp/internal/storage"
)

type CreateProjectInput struct {
	Name        string                `json:"name" jsonschema:"Project name"`
	Description string                `json:"description,omitempty" jsonschema:"Project description"`
	Settings    *ProjectSettingsInput `json:"settings,omitempty" jsonschema:"Project settings"`
}

type ProjectSettingsInput struct {
	Resolution  string              `json:"resolution,omitempty" jsonschema:"Video resolution (720p or 1080p)"`
	AspectRatio string              `json:"aspect_ratio,omitempty" jsonschema:"Video aspect ratio (16:9 or 9:16)"`
	VisualStyle *domain.VisualStyle `json:"visual_style,omitempty" jsonschema:"Visual style settings for the entire MV"`
	StylePreset string              `json:"style_preset,omitempty" jsonschema:"Use a preset style (cinematic_noir, anime_pastel, cyberpunk_neon, fantasy_ethereal, retro_pop). If set, visual_style is ignored."`
}

type CreateProjectOutput struct {
	ProjectID string                 `json:"project_id"`
	Name      string                 `json:"name"`
	Status    string                 `json:"status"`
	CreatedAt time.Time              `json:"created_at"`
	Settings  domain.ProjectSettings `json:"settings"`
}

func (h *Handler) CreateProject(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[CreateProjectInput]) (*mcp.CallToolResultFor[CreateProjectOutput], error) {
	input := params.Arguments
	logToolCall("mv_create_project", input)

	projectID := "proj_" + uuid.New().String()[:8]

	settings := domain.ProjectSettings{
		DefaultResolution:  "1080p",
		DefaultAspectRatio: "16:9",
		VisualStyle:        domain.GetStylePreset("cinematic_noir"), // Default style
	}

	if input.Settings != nil {
		if input.Settings.Resolution != "" {
			settings.DefaultResolution = input.Settings.Resolution
		}
		if input.Settings.AspectRatio != "" {
			settings.DefaultAspectRatio = input.Settings.AspectRatio
		}
		// Priority: StylePreset > VisualStyle
		if input.Settings.StylePreset != "" {
			preset := domain.GetStylePreset(input.Settings.StylePreset)
			if preset != nil {
				settings.VisualStyle = preset
			}
		} else if input.Settings.VisualStyle != nil {
			settings.VisualStyle = input.Settings.VisualStyle
		}
	}

	project := domain.NewProject(projectID, input.Name, settings)
	project.Description = input.Description

	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	output := CreateProjectOutput{
		ProjectID: project.ID,
		Name:      project.Name,
		Status:    string(project.Status),
		CreatedAt: project.CreatedAt,
		Settings:  project.Settings,
	}

	return newResult(output), nil
}

type LoadProjectInput struct {
	ProjectID string `json:"project_id" jsonschema:"Project ID to load"`
}

type LoadProjectOutput struct {
	Project *domain.Project `json:"project"`
}

func (h *Handler) LoadProject(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[LoadProjectInput]) (*mcp.CallToolResultFor[LoadProjectOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	return newResult(LoadProjectOutput{Project: project}), nil
}

type ListProjectsInput struct {
	StatusFilter string `json:"status_filter,omitempty" jsonschema:"Filter by project status (all, draft, in_progress, completed)"`
	Limit        int    `json:"limit,omitempty" jsonschema:"Maximum number of projects to return (default 20)"`
}

type ProjectSummary struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	Progress  int       `json:"progress"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ListProjectsOutput struct {
	Projects []ProjectSummary `json:"projects"`
	Total    int              `json:"total"`
}

func (h *Handler) ListProjects(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[ListProjectsInput]) (*mcp.CallToolResultFor[ListProjectsOutput], error) {
	input := params.Arguments
	filter := storage.ProjectFilter{
		Status: input.StatusFilter,
		Limit:  input.Limit,
	}

	if filter.Limit == 0 {
		filter.Limit = 20
	}

	projects, err := h.storage.ListProjects(ctx, filter)
	if err != nil {
		return nil, err
	}

	summaries := make([]ProjectSummary, len(projects))
	for i, p := range projects {
		progress := calculateProgress(p)
		summaries[i] = ProjectSummary{
			ID:        p.ID,
			Name:      p.Name,
			Status:    string(p.Status),
			Progress:  progress,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		}
	}

	return newResult(ListProjectsOutput{
		Projects: summaries,
		Total:    len(summaries),
	}), nil
}

type SaveProjectInput struct {
	ProjectID string `json:"project_id" jsonschema:"Project ID to save"`
}

type SaveProjectOutput struct {
	Success bool      `json:"success"`
	Message string    `json:"message"`
	SavedAt time.Time `json:"saved_at"`
}

func (h *Handler) SaveProject(ctx context.Context, ss *mcp.ServerSession, params *mcp.CallToolParamsFor[SaveProjectInput]) (*mcp.CallToolResultFor[SaveProjectOutput], error) {
	input := params.Arguments
	project, err := h.storage.GetProject(ctx, input.ProjectID)
	if err != nil {
		return nil, err
	}

	project.UpdatedAt = time.Now()
	if err := h.storage.SaveProject(ctx, project); err != nil {
		return nil, err
	}

	return newResult(SaveProjectOutput{
		Success: true,
		Message: "Project saved successfully",
		SavedAt: project.UpdatedAt,
	}), nil
}

func calculateProgress(p *domain.Project) int {
	if p.Storyboard == nil || len(p.Storyboard.Cuts) == 0 {
		return 0
	}

	completed := 0
	for _, cut := range p.Storyboard.Cuts {
		if cut.Status == domain.CutStatusCompleted {
			completed++
		}
	}

	return (completed * 100) / len(p.Storyboard.Cuts)
}
