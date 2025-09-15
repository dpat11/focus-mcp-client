package focus

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type FocusMCPInput struct {
	AccountID string `json:"account_id" jsonschema:"the unique identifier for the account"`
	MinCost   int64  `json:"min_cost" jsonschema:"the minimum cost threshold"`
}

func TestClient() {

	endpoint := "http://localhost:8080"

	parentCtx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	parentCtx, stop := signal.NotifyContext(parentCtx, os.Interrupt)
	defer stop()

	client := mcp.NewClient(&mcp.Implementation{Name: "focus-mcp-client", Version: "v1.0.0"}, nil)
	cs, err := client.Connect(parentCtx, &mcp.StreamableClientTransport{Endpoint: endpoint}, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer cs.Close()

	fmt.Printf("Connected to MCP server at [%s]\n", endpoint)

	toolName := "accountBilledCost"
	input := FocusMCPInput{AccountID: "12345"}
	callToolParams := &mcp.CallToolParams{
		Name:      "AccountBilledCost",
		Arguments: input,
	}

	result, err := cs.CallTool(parentCtx, callToolParams)
	if err != nil {
		log.Fatalf("Call to tool %s failed: %v", toolName, err)
	}
	fmt.Printf("Tool call result: %v\n", result)

}
