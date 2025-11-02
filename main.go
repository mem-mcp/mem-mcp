package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	_ "github.com/jackc/pgx/v5/stdlib"
	mcptransport "github.com/mark3labs/mcp-go/server"

	"github.com/mem-mcp/mem-mcp/internal/config"
	"github.com/mem-mcp/mem-mcp/internal/db"
	"github.com/mem-mcp/mem-mcp/internal/mcpserver"
	"github.com/mem-mcp/mem-mcp/internal/memory"
)

func main() {
	logger := log.New(os.Stdout, "mem-mcp ", log.LstdFlags|log.Lmicroseconds)
	cfg := config.FromEnv(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	database, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Fatalf("connect to database: %v", err)
	}
	defer database.Close()

	if err := db.RunMigrations(ctx, database); err != nil {
		logger.Fatalf("run migrations: %v", err)
	}

	repo := memory.NewRepository(database)
	service := memory.NewService(repo)
	mcpServer := mcpserver.New(service, logger)

	switch transport := strings.ToLower(strings.TrimSpace(cfg.Transport)); transport {
	case "", "stdio":
		logger.Println("serving MCP over stdio")
		if err := mcptransport.ServeStdio(mcpServer, mcptransport.WithErrorLogger(logger)); err != nil {
			logger.Fatalf("serve stdio: %v", err)
		}
	case "http", "streamable-http":
		logger.Printf("serving MCP over streamable HTTP on %s", cfg.ListenAddr)
		httpServer := mcptransport.NewStreamableHTTPServer(mcpServer)

		go func() {
			if err := httpServer.Start(cfg.ListenAddr); err != nil && !errors.Is(err, http.ErrServerClosed) {
				logger.Fatalf("serve http: %v", err)
			}
		}()

		<-ctx.Done()
		logger.Println("shutdown signal received")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownPeriod)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			logger.Printf("streamable HTTP shutdown error: %v", err)
		}
	default:
		logger.Fatalf("unsupported MCP transport %q", cfg.Transport)
	}

	logger.Println("server stopped")
}
