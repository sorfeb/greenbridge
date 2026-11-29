// Command gen writes Claude Code's skill pointers from .agents/skills. Run it
// through go generate, which starts it in internal/agentskills:
//
//	go generate ./internal/agentskills
package main

import (
	"fmt"
	"os"

	"github.com/sorfeb/greenbridge/internal/agentskills"
)

func main() {
	if err := agentskills.Sync("../.."); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
