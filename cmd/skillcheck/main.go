package main

import (
	"fmt"
	"os"

	"github.com/tkhstty/muse-dev-flow-trial/internal/skillcheck"
)

func main() {
	path := "skills/issue-creation/SKILL.md"
	if len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "usage: skillcheck [path/to/SKILL.md]")
		os.Exit(2)
	}
	if len(os.Args) == 2 {
		path = os.Args[1]
	}

	content, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "skillcheck: read %s: %v\n", path, err)
		os.Exit(1)
	}

	missing := skillcheck.Validate(string(content))
	if len(missing) > 0 {
		fmt.Fprintf(os.Stderr, "skillcheck: %s is missing required items:\n", path)
		for _, name := range missing {
			fmt.Fprintf(os.Stderr, "- %s\n", name)
		}
		os.Exit(1)
	}

	fmt.Printf("skillcheck: %s OK\n", path)
}
