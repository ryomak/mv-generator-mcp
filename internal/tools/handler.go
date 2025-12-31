package tools

import (
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ryomak/mv-generator-mcp/internal/config"
	"github.com/ryomak/mv-generator-mcp/internal/logger"
	"github.com/ryomak/mv-generator-mcp/internal/services/imagen"
	"github.com/ryomak/mv-generator-mcp/internal/services/prompt"
	"github.com/ryomak/mv-generator-mcp/internal/services/veo"
	"github.com/ryomak/mv-generator-mcp/internal/storage"
)

type Handler struct {
	storage       *storage.LocalStorage
	veoClient     *veo.Client
	imagenClient  *imagen.Client
	promptBuilder *prompt.Builder
	config        *config.Config
}

func NewHandler(
	storage *storage.LocalStorage,
	veoClient *veo.Client,
	imagenClient *imagen.Client,
	promptBuilder *prompt.Builder,
	cfg *config.Config,
) *Handler {
	return &Handler{
		storage:       storage,
		veoClient:     veoClient,
		imagenClient:  imagenClient,
		promptBuilder: promptBuilder,
		config:        cfg,
	}
}

// newResult creates a CallToolResultFor with both Content and StructuredContent
func newResult[Out any](output Out) *mcp.CallToolResultFor[Out] {
	jsonBytes, _ := json.MarshalIndent(output, "", "  ")
	text := "Operation completed successfully.\n\nResult:\n" + string(jsonBytes)
	logger.Debug("Tool response: %s", string(jsonBytes))
	return &mcp.CallToolResultFor[Out]{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
		StructuredContent: output,
	}
}

// logToolCall logs the tool invocation
func logToolCall(toolName string, input interface{}) {
	inputJSON, _ := json.Marshal(input)
	logger.Info("[TOOL CALL] %s: %s", toolName, string(inputJSON))
}

// logToolError logs tool errors
func logToolError(toolName string, err error) {
	logger.Error("[TOOL ERROR] %s: %v", toolName, err)
}
