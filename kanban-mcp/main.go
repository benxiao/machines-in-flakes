// kanban-mcp gives Claude Code the shared kanban board through its JSON API.
package main

import (
	"log"
	"os"

	"github.com/mark3labs/mcp-go/server"
)

func main() {
	base := os.Getenv("KANBAN_URL")
	if base == "" {
		base = "http://athena:10092"
	}
	s := server.NewMCPServer("kanban", "2.0.0")
	registerTools(s, &tools{c: newClient(base), stamp: stampFromEnv()})
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
