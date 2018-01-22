// cloudpipe — tiny CI/CD runner (2018).
// Reads a pipe.yaml, runs jobs in dependency order,
// parallel where possible. No daemon: one process per run.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/eriknovak98/cloudpipe/config"
	"github.com/eriknovak98/cloudpipe/runner"
)

func main() {
	path := "pipe.yaml"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	pipe, err := config.Load(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cloudpipe:", err)
		os.Exit(2)
	}

	fmt.Printf("pipeline %q: %d jobs\n", pipe.Name, len(pipe.Jobs))
	start := time.Now()
	if err := runner.Run(pipe, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "cloudpipe:", err)
		os.Exit(1)
	}
	fmt.Printf("done in %s\n", time.Since(start).Round(time.Millisecond))
}
