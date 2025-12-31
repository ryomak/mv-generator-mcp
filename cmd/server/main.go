package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/ryomak/mv-generator-mcp/internal/config"
	"github.com/ryomak/mv-generator-mcp/internal/logger"
	"github.com/ryomak/mv-generator-mcp/internal/server"
)

func main() {
	// コマンドライン引数の定義
	projectID := flag.String("project", "", "Google Cloud Project ID (or set GOOGLE_CLOUD_PROJECT env)")
	location := flag.String("location", "", "Google Cloud Location (default: us-central1, or set GOOGLE_CLOUD_LOCATION env)")
	veoModel := flag.String("veo-model", "", "Veo model to use (default: veo-3.0-generate-001, or set VEO_MODEL env)")
	storagePath := flag.String("storage-path", "", "Local storage path (default: ./output, or set STORAGE_LOCAL_PATH env)")
	transport := flag.String("transport", "stdio", "Transport type: stdio or sse")
	port := flag.Int("port", 8080, "Port for SSE transport (only used when -transport=sse)")
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		cancel()
	}()

	cfg, err := config.Load(config.Options{
		ProjectID:   *projectID,
		Location:    *location,
		VeoModel:    *veoModel,
		StoragePath: *storagePath,
	})
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	logPath := filepath.Join(cfg.Storage.LocalPath, "development.log")
	if err := logger.Init(logPath); err != nil {
		log.Printf("Warning: Failed to initialize logger: %v", err)
	}
	defer logger.Close()

	logger.Info("MV Generator MCP Server starting...")
	logger.Info("Config: Project=%s, Location=%s, VeoModel=%s, StoragePath=%s",
		cfg.Google.ProjectID, cfg.Google.Location, cfg.Google.VeoModel, cfg.Storage.LocalPath)

	srv, err := server.NewMVGeneratorServer(ctx, cfg)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}
	defer srv.Close()

	switch *transport {
	case "stdio":
		log.Println("Starting MCP server with stdio transport...")
		if err := srv.RunStdio(ctx); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	case "sse":
		addr := fmt.Sprintf(":%d", *port)
		log.Printf("Starting MCP server with SSE transport on %s...\n", addr)
		if err := srv.RunSSE(ctx, addr); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	default:
		log.Fatalf("Unknown transport type: %s (use 'stdio' or 'sse')", *transport)
	}
}
