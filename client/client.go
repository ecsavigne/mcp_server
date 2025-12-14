package main

import (
	"context"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	fmt.Println("111")
	ctx := context.Background()

	// Create a new client, with no features.
	client := mcp.NewClient(&mcp.Implementation{Name: "mcp-client", Version: "v1.0.0"}, nil)
	fmt.Println("2222")

	// Connect to a server over stdin/stdout.
	url := "http://localhost:8080"
	log.Printf("Connecting to MCP server at %s", url)

	sc, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: url}, nil)
	if err != nil {
		log.Fatalf("Could not connect to server: %s", err)
	}
	defer sc.Close()

	log.Printf("Connected to server (session ID: %s)", sc.ID())

	// First, list available tools.
	// log.Println("Listing available tools...")
	// toolsResult, err := sc.ListTools(ctx, nil)
	// if err != nil {
	// 	log.Fatalf("Failed to list tools: %v", err)
	// }

	// for _, tool := range toolsResult.Tools {
	// 	var inputSchema map[string]any = tool.InputSchema.(map[string]any)
	// 	by, _ := json.MarshalIndent(inputSchema, "", " ")
	// 	log.Printf("  - %s: %s\nJsonSchema: %s\n", tool.Name, tool.Description, by)
	// 	// json.Unmarshal(by, &inputSchema)
	// 	log.Println(":", inputSchema["properties"].(map[string]any))
	// }

	return
	cities := []string{"nyc", "sf", "boston"}

	log.Println("Getting time for each city...")
	for _, city := range cities {
		// Call the tool.
		result, err := sc.CallTool(ctx, &mcp.CallToolParams{
			Name: "cityTime",
			Arguments: map[string]any{
				"city": city,
			},
		})
		if err != nil {
			log.Printf("Failed to get time for %s: %v\n", city, err)
			continue
		}

		// Print the result.
		for _, content := range result.Content {
			if textContent, ok := content.(*mcp.TextContent); ok {
				log.Printf("  %s", textContent.Text)
			}
		}
	}

	log.Println("Client completed successfully")
}
