package main

import (
	"context"
	"fmt"
	"log"
	"mcp/tools"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func addTools(server *mcp.Server) {
	// Add the cityTime tool.
	mcp.AddTool(server, &mcp.Tool{
		Name:        "cityTime",
		Description: "Get the current time in NYC, San Francisco, or Boston",
	}, tools.GetTime)

	// tools greet
	mcp.AddTool(server, &mcp.Tool{Name: "greet", Description: "say hi"}, tools.SayHi)
}

func main() {
	// Create a server with a single tool.
	server := mcp.NewServer(&mcp.Implementation{Name: "greeter", Version: "v1.0.0"}, &mcp.ServerOptions{
		InitializedHandler: func(ctx context.Context, ss *mcp.InitializedRequest) {
			fmt.Println("🔌 Cliente iniciando conexión...")
			fmt.Printf("   Cliente ID: %s\n", ss.Session.ID())
		},
	})

	// Add MCP-level logging middleware.
	// server.AddReceivingMiddleware(createLoggingMiddleware())

	// Create the streamable HTTP handler.
	handler := mcp.NewStreamableHTTPHandler(func(req *http.Request) *mcp.Server {
		return server
	}, nil)

	addTools(server)

	// Start the server.
	url := "localhost:8080"

	log.Printf("MCP server listening on %s", url)

	// Start the HTTP server.
	if err := http.ListenAndServe(url, handler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
