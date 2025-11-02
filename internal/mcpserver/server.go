package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/mark3labs/mcp-go/mcp"
	mcpsrv "github.com/mark3labs/mcp-go/server"

	"github.com/mem-mcp/mem-mcp/internal/memory"
)

const (
	toolStoreMemory  = "store_memory"
	toolGetMemory    = "get_memory"
	toolSearchMemory = "search_memory"
)

// storeMemoryArgs describes the expected arguments for the store_memory tool.
type storeMemoryArgs struct {
	UserID   string         `json:"user_id" jsonschema:"required" jsonschema_description:"Identifier of the user that owns the memory"`
	Title    string         `json:"title,omitempty" jsonschema_description:"Optional human readable title for the memory"`
	Content  string         `json:"content" jsonschema:"required" jsonschema_description:"Plain text content of the memory"`
	Metadata map[string]any `json:"metadata,omitempty" jsonschema_description:"Arbitrary key-value metadata to associate with the memory"`
}

// getMemoryArgs describes the expected arguments for the get_memory tool.
type getMemoryArgs struct {
	UserID   string `json:"user_id" jsonschema:"required" jsonschema_description:"Identifier of the user that owns the memory"`
	MemoryID int64  `json:"memory_id" jsonschema:"required" jsonschema:"minimum=1" jsonschema_description:"Numeric identifier returned from store_memory"`
}

// searchMemoriesArgs describes the expected arguments for the search_memory tool.
type searchMemoriesArgs struct {
	UserID string `json:"user_id" jsonschema:"required" jsonschema_description:"Identifier of the user whose memories should be searched"`
	Query  string `json:"query" jsonschema:"required" jsonschema_description:"Natural language search query"`
	Limit  int    `json:"limit,omitempty" jsonschema:"minimum=1,maximum=200,default=20" jsonschema_description:"Maximum number of memories to return (defaults to 20)"`
}

// searchMemoriesResult is returned by the search_memory tool.
type searchMemoriesResult struct {
	Query    string          `json:"query" jsonschema_description:"Search query that was executed"`
	Limit    int             `json:"limit" jsonschema_description:"Maximum number of results requested"`
	Count    int             `json:"count" jsonschema_description:"Number of memories matching the query"`
	Memories []memory.Memory `json:"memories" jsonschema_description:"Matching memories"`
}

// New creates an MCP server that exposes memory tools backed by the provided service.
func New(service *memory.Service, logger *log.Logger) *mcpsrv.MCPServer {
	if service == nil {
		panic("mcpserver: service must not be nil")
	}

	serverOptions := []mcpsrv.ServerOption{
		mcpsrv.WithToolCapabilities(false),
		mcpsrv.WithInstructions("Expose tools for storing, retrieving, and searching personal memories."),
	}

	mcpServer := mcpsrv.NewMCPServer(
		"mem-mcp",
		"1.0.0",
		serverOptions...,
	)

	registerStoreMemoryTool(mcpServer, service, logger)
	registerGetMemoryTool(mcpServer, service, logger)
	registerSearchMemoryTool(mcpServer, service, logger)

	return mcpServer
}

func registerStoreMemoryTool(mcpServer *mcpsrv.MCPServer, service *memory.Service, logger *log.Logger) {
	tool := mcp.NewTool(
		toolStoreMemory,
		mcp.WithDescription("Store a new memory entry for a user."),
		mcp.WithInputSchema[storeMemoryArgs](),
		mcp.WithOutputSchema[memory.Memory](),
		mcp.WithTitleAnnotation("Store Memory"),
	)

	handler := func(ctx context.Context, _ mcp.CallToolRequest, args storeMemoryArgs) (*mcp.CallToolResult, error) {
		memoryRecord, err := service.CreateMemory(ctx, memory.CreateMemoryInput{
			UserID:   args.UserID,
			Title:    args.Title,
			Content:  args.Content,
			Metadata: args.Metadata,
		})
		if err != nil {
			return handleServiceError(logger, "store memory", err), nil
		}

		fallback := fmt.Sprintf("Stored memory %d for user %s.", memoryRecord.ID, memoryRecord.UserID)
		return mcp.NewToolResultStructured(memoryRecord, fallback), nil
	}

	mcpServer.AddTool(tool, mcp.NewTypedToolHandler(handler))
}

func registerGetMemoryTool(mcpServer *mcpsrv.MCPServer, service *memory.Service, logger *log.Logger) {
	tool := mcp.NewTool(
		toolGetMemory,
		mcp.WithDescription("Retrieve a single memory for a user by its identifier."),
		mcp.WithInputSchema[getMemoryArgs](),
		mcp.WithOutputSchema[memory.Memory](),
		mcp.WithTitleAnnotation("Get Memory"),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithIdempotentHintAnnotation(true),
	)

	handler := func(ctx context.Context, _ mcp.CallToolRequest, args getMemoryArgs) (*mcp.CallToolResult, error) {
		memoryRecord, err := service.GetMemory(ctx, args.MemoryID, args.UserID)
		if err != nil {
			return handleServiceError(logger, "get memory", err), nil
		}

		fallback := fmt.Sprintf("Retrieved memory %d for user %s.", memoryRecord.ID, memoryRecord.UserID)
		return mcp.NewToolResultStructured(memoryRecord, fallback), nil
	}

	mcpServer.AddTool(tool, mcp.NewTypedToolHandler(handler))
}

func registerSearchMemoryTool(mcpServer *mcpsrv.MCPServer, service *memory.Service, logger *log.Logger) {
	tool := mcp.NewTool(
		toolSearchMemory,
		mcp.WithDescription("Search memories for a user with a text query."),
		mcp.WithInputSchema[searchMemoriesArgs](),
		mcp.WithOutputSchema[searchMemoriesResult](),
		mcp.WithTitleAnnotation("Search Memories"),
		mcp.WithReadOnlyHintAnnotation(true),
	)

	handler := func(ctx context.Context, _ mcp.CallToolRequest, args searchMemoriesArgs) (*mcp.CallToolResult, error) {
		result, err := service.SearchMemories(ctx, memory.SearchMemoriesInput{
			UserID: args.UserID,
			Query:  args.Query,
			Limit:  args.Limit,
		})
		if err != nil {
			return handleServiceError(logger, "search memories", err), nil
		}

		response := searchMemoriesResult{
			Query:    args.Query,
			Limit:    result.Limit,
			Count:    len(result.Memories),
			Memories: result.Memories,
		}

		fallback := fmt.Sprintf("Found %d memories for user %s.", response.Count, args.UserID)
		return mcp.NewToolResultStructured(response, fallback), nil
	}

	mcpServer.AddTool(tool, mcp.NewTypedToolHandler(handler))
}

func handleServiceError(logger *log.Logger, action string, err error) *mcp.CallToolResult {
	if logger != nil {
		logger.Printf("%s failed: %v", action, err)
	}

	switch {
	case errors.Is(err, memory.ErrInvalidInput):
		return mcp.NewToolResultError(err.Error())
	case errors.Is(err, memory.ErrNotFound):
		return mcp.NewToolResultError("memory not found")
	case errors.Is(err, context.Canceled):
		return mcp.NewToolResultError("request cancelled")
	case errors.Is(err, context.DeadlineExceeded):
		return mcp.NewToolResultError("request deadline exceeded")
	default:
		return mcp.NewToolResultError(fmt.Sprintf("unexpected error: %v", err))
	}
}
