package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/circleyu/outline-mcp/internal/config"
	"github.com/circleyu/outline-mcp/internal/logger"
	"github.com/circleyu/outline-mcp/internal/mcp"
	"github.com/circleyu/outline-mcp/internal/outline"
)

var (
	Version   = "dev"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

func main() {
	cfg, err := config.Load()
	// Load() currently always returns nil error; branch kept for future file/env sources.
	if err != nil {
		logger.Init("error") // ensure logger exists for fatal
		logger.GetLogger().Fatal(err)
	}

	// Initialize logger
	logger.Init(cfg.LogLevel)

	// Validate required settings
	if cfg.OutlineAPIKey == "" {
		logger.GetLogger().Fatal("OUTLINE_API_KEY environment variable is required")
	}

	// Create Outline API client
	outlineClient := outline.NewClient(cfg.OutlineBaseURL, cfg.OutlineAPIKey)
	outlineClient.MaxRetries = cfg.OutlineMaxRetries

	// Create MCP Server
	server := mcp.NewServer()
	server.SetOutlineClient(outlineClient)

	// Register tools and resources
	server.RegisterTools()
	server.RegisterResources()

	// Start MCP Server (ctx cancelled on SIGINT/SIGTERM for graceful shutdown)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := server.Run(ctx, os.Stdin, os.Stdout); err != nil && err != ctx.Err() {
		logger.GetLogger().Fatal(err)
	}
}
