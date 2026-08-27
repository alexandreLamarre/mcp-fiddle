package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"

	localauth "github.com/alexandreLamarre/mcp-fiddle/pkg/auth"
	"github.com/alexandreLamarre/mcp-fiddle/pkg/config"
	"github.com/alexandreLamarre/mcp-fiddle/pkg/tools"
	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"github.com/spf13/cobra"
)

func BuildServerCmd() *cobra.Command {
	var configFile string
	cmd := &cobra.Command{
		Use: "server",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.LoadServer(configFile)
			if err != nil {
				return err
			}

			mux, err := setupServer(cfg)
			if err != nil {
				return fmt.Errorf("failed to setup MCP server : %w", err)
			}

			return http.ListenAndServe(cfg.ListenAddress, mux)
		},
	}
	cmd.Flags().StringVarP(&configFile, "config", "f", "server.yaml", "MCP server config file")
	return cmd
}

func setupServer(config *config.ServerConfig) (*http.ServeMux, error) {
	mux := http.NewServeMux()

	resourceURL := config.ResourceURL()
	resourceMetadataURL := config.ResourceMetadataURL()
	metadataURL := strings.TrimRight(config.Issuer, "/") + "/.well-known/oauth-authorization-server"

	ASMeta, err := oauthex.GetAuthServerMeta(context.Background(), metadataURL, config.Issuer, http.DefaultClient)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch authorization server metadata from : %s : %w", metadataURL, err)
	}

	verifier, err := localauth.NewJWTVerifier(ASMeta.JWKSURI, config.Issuer, config.Audience)
	if err != nil {
		return nil, fmt.Errorf("failed to configure JWT verifier: %w", err)
	}
	requireToken := auth.RequireBearerToken(verifier, &auth.RequireBearerTokenOptions{
		Scopes:              []string{"read"},
		ResourceMetadataURL: resourceMetadataURL,
	})

	tool, toolH := tools.GreeterTool()
	server := mcp.NewServer(&mcp.Implementation{Name: "greeter", Version: "v1.0.0"}, nil)
	mcp.AddTool(server, tool, toolH)

	mcpHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, nil)

	resourceMetadata := &oauthex.ProtectedResourceMetadata{
		Resource:               resourceURL,
		AuthorizationServers:   []string{config.Issuer},
		ScopesSupported:        []string{"read"},
		BearerMethodsSupported: []string{"header"},
		ResourceName:           "MCP Fiddle greeter",
	}

	log.Printf("verifying JWT tokens against JWKS %s (audience %s)", ASMeta.JWKSURI, config.Audience)

	mux.Handle("/.well-known/oauth-protected-resource", auth.ProtectedResourceMetadataHandler(resourceMetadata))
	mux.Handle("/mcp", requireToken(mcpHandler))

	log.Printf("MCP server listening on %s (resource %s)", config.ListenAddress, resourceURL)

	return mux, nil
}
