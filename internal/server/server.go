package server

import (
	"context"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ryomak/mv-generator-mcp/internal/config"
	"github.com/ryomak/mv-generator-mcp/internal/services/imagen"
	"github.com/ryomak/mv-generator-mcp/internal/services/prompt"
	"github.com/ryomak/mv-generator-mcp/internal/services/veo"
	"github.com/ryomak/mv-generator-mcp/internal/storage"
	"github.com/ryomak/mv-generator-mcp/internal/tools"
)

type MVGeneratorServer struct {
	server        *mcp.Server
	config        *config.Config
	storage       *storage.LocalStorage
	veoClient     *veo.Client
	imagenClient  *imagen.Client
	promptBuilder *prompt.Builder
}

func NewMVGeneratorServer(ctx context.Context, cfg *config.Config) (*MVGeneratorServer, error) {
	localStorage, err := storage.NewLocalStorage(cfg.Storage.LocalPath)
	if err != nil {
		return nil, err
	}

	var veoClient *veo.Client
	if cfg.Google.ProjectID != "" {
		veoClient, err = veo.NewClient(ctx, veo.Config{
			ProjectID: cfg.Google.ProjectID,
			Location:  cfg.Google.Location,
			Model:     cfg.Google.VeoModel,
		})
		if err != nil {
			veoClient = nil
		}
	}

	var imagenClient *imagen.Client
	if cfg.Google.ProjectID != "" {
		imagenClient, err = imagen.NewClient(ctx, imagen.Config{
			ProjectID: cfg.Google.ProjectID,
			Location:  cfg.Google.Location,
		})
		if err != nil {
			imagenClient = nil
		}
	}

	promptBuilder := prompt.NewBuilder()

	server := mcp.NewServer(&mcp.Implementation{
		Name:    cfg.Server.Name,
		Version: cfg.Server.Version,
	}, nil)

	mvServer := &MVGeneratorServer{
		server:        server,
		config:        cfg,
		storage:       localStorage,
		veoClient:     veoClient,
		imagenClient:  imagenClient,
		promptBuilder: promptBuilder,
	}

	mvServer.registerTools()

	return mvServer, nil
}

func (s *MVGeneratorServer) registerTools() {
	toolHandler := tools.NewHandler(s.storage, s.veoClient, s.imagenClient, s.promptBuilder, s.config)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_create_project",
		Description: "Create a new MV project. Returns the project ID and initial settings.",
	}, toolHandler.CreateProject)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_load_project",
		Description: "Load an existing project by ID.",
	}, toolHandler.LoadProject)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_list_projects",
		Description: "List all projects with optional status filter.",
	}, toolHandler.ListProjects)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_save_project",
		Description: "Save the current project state.",
	}, toolHandler.SaveProject)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_analyze_music",
		Description: "Analyze a music file to detect BPM, sections, and mood.",
	}, toolHandler.AnalyzeMusic)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_set_music_file",
		Description: "Set or update the music file path. Use this to set a local path that the server can access for preview/export.",
	}, toolHandler.SetMusicFile)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_generate_storyboard",
		Description: "Generate a storyboard based on music analysis. Creates cuts with prompts for each section.",
	}, toolHandler.GenerateStoryboard)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_edit_cut",
		Description: "Edit a specific cut's properties (prompt, camera motion, duration, etc.).",
	}, toolHandler.EditCut)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_add_cut",
		Description: "Add a new cut to the storyboard.",
	}, toolHandler.AddCut)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_remove_cut",
		Description: "Remove a cut from the storyboard.",
	}, toolHandler.RemoveCut)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_move_cut",
		Description: "Move a cut to a new position in the storyboard. Specify the new index (0-based).",
	}, toolHandler.MoveCut)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_swap_cuts",
		Description: "Swap the positions of two cuts in the storyboard.",
	}, toolHandler.SwapCuts)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_reorder_cuts",
		Description: "Reorder all cuts in the storyboard. Provide an array of all cut IDs in the desired order.",
	}, toolHandler.ReorderCuts)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_generate_cut_image",
		Description: "Generate images for a specific cut using AI. Returns multiple candidates for selection.",
	}, toolHandler.GenerateCutImage)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_upload_cut_image",
		Description: "Upload a user-provided image for a cut.",
	}, toolHandler.UploadCutImage)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_select_image",
		Description: "Select an image from generated candidates for a cut.",
	}, toolHandler.SelectImage)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_approve_image",
		Description: "Approve the selected image and proceed to video generation.",
	}, toolHandler.ApproveImage)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_generate_cut_video",
		Description: "Generate video for a cut using the approved image (Image-to-Video).",
	}, toolHandler.GenerateCutVideo)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_upload_cut_video",
		Description: "Upload a user-provided video for a cut. Supports mp4, mov, webm, avi formats.",
	}, toolHandler.UploadCutVideo)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_sync_cut_assets",
		Description: "Scan project directories for manually placed video/image files and import them. Place files in [project]/cuts/[cut_id]/video/ or /images/",
	}, toolHandler.SyncCutAssets)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_approve_video",
		Description: "Approve the generated video for a cut.",
	}, toolHandler.ApproveVideo)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_set_project_style",
		Description: "Set or update the visual style for the entire MV project. All future image/video generations will use this style.",
	}, toolHandler.SetProjectStyle)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_get_project_style",
		Description: "Get the current visual style settings for a project.",
	}, toolHandler.GetProjectStyle)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_get_style_presets",
		Description: "Get a list of available visual style presets with descriptions.",
	}, toolHandler.GetStylePresets)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_set_music_info",
		Description: "Set or update music information (title, artist, lyrics, BPM) manually.",
	}, toolHandler.SetMusicInfo)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_register_character",
		Description: "Register a character with face reference image for consistency across cuts.",
	}, toolHandler.RegisterCharacter)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_list_characters",
		Description: "List all registered characters in the project.",
	}, toolHandler.ListCharacters)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_assign_character_to_cut",
		Description: "Assign characters to a cut with optional expression settings.",
	}, toolHandler.AssignCharacterToCut)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_get_status",
		Description: "Get the status of a project or specific cut.",
	}, toolHandler.GetStatus)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_list_cuts",
		Description: "List all cuts in the project with optional status filter.",
	}, toolHandler.ListCuts)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_preview_full",
		Description: "Generate a full preview by combining all completed cuts.",
	}, toolHandler.PreviewFull)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mv_export_final",
		Description: "Export the final MV video with music.",
	}, toolHandler.ExportFinal)
}

// RunStdio runs the server with stdio transport
func (s *MVGeneratorServer) RunStdio(ctx context.Context) error {
	return s.server.Run(ctx, mcp.NewStdioTransport())
}

// RunSSE runs the server with SSE (Server-Sent Events) transport over HTTP
func (s *MVGeneratorServer) RunSSE(ctx context.Context, addr string) error {
	handler := mcp.NewSSEHandler(func(request *http.Request) *mcp.Server {
		return s.server
	})

	httpServer := &http.Server{
		Addr:    addr,
		Handler: handler,
	}

	go func() {
		<-ctx.Done()
		httpServer.Close()
	}()

	return httpServer.ListenAndServe()
}

func (s *MVGeneratorServer) Close() error {
	if s.veoClient != nil {
		s.veoClient.Close()
	}
	if s.imagenClient != nil {
		s.imagenClient.Close()
	}
	return nil
}
