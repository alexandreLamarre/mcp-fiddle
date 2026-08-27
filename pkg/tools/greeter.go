package tools

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type GreeterInput struct {
	Name string `json:"name" jsonschema:"the name of the person to greet"`
}

type GreeterOutput struct {
	Greeting string `json:"greeting" jsonschema:"the greeting to tell to the user"`
}

func SayHi(ctx context.Context, req *mcp.CallToolRequest, input GreeterInput) (*mcp.CallToolResult, GreeterOutput, error) {
	// The verified token's subject is available on the request context.
	if info := auth.TokenInfoFromContext(ctx); info != nil {
		log.Printf("greet called by subject %q with scopes %v", info.UserID, info.Scopes)
	}
	return nil, GreeterOutput{Greeting: "Hi " + input.Name}, nil
}

func GreeterTool() (*mcp.Tool, mcp.ToolHandlerFor[GreeterInput, GreeterOutput]) {
	return &mcp.Tool{Name: "greet", Description: "say hi"}, SayHi
}
