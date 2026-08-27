package main

import (
	"github.com/alexandreLamarre/mcp-fiddle/cmd/server"
	"github.com/spf13/cobra"
)

func main() {
	root := BuildRootCmd()
	root.AddCommand(server.BuildServerCmd())

	_ = root.Execute()

}

func BuildRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "mcp",
	}
	return cmd
}
