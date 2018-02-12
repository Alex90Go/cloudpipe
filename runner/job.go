// Package runner executes jobs in dependency order.
package runner

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/eriknovak98/cloudpipe/config"
)

// Run executes all jobs of the pipeline. Jobs whose
// deps are met run in parallel; a failing job stops
// the pipeline (dependents never start).
func Run(p *config.Pipe, out io.Writer) error {
	done := map[string]bool{}
	pending := make([]config.Job, len(p.Jobs))
	copy(pending, p.Jobs)

	for len(pending) > 0 {
		ready := []config.Job{}
		for _, j := range pending {
			if depsMet(j, done) {
				ready = append(ready, j)
			}
		}
		if len(ready) == 0 {
			return fmt.Errorf("dependency cycle among jobs")
		}

		var wg sync.WaitGroup
		errs := make(chan error, len(ready))
		for _, j := range ready {
			wg.Add(1)
			go func(job config.Job) {
				defer wg.Done()
				t := 10 * time.Minute
				if job.Timeout != "" {
					if d, err := time.ParseDuration(job.Timeout); err == nil {
						t = d
					}
				}
				fmt.Fprintf(out, ">> %s\n", job.Name)
				if err := runScript(job.Script, t); err != nil {
					fmt.Fprintf(out, "!! %s: %v\n", job.Name, err)
					errs <- err
					return
				}
				fmt.Fprintf(out, "<< %s ok\n", job.Name)
				done[job.Name] = true
			}(j)
		}
		wg.Wait()
		close(errs)
		if len(errs) > 0 {
			return <-errs
		}
		pending = subtract(pending, ready)
	}
	return nil
}

func depsMet(j config.Job, done map[string]bool) bool {
	for _, d := range j.Depends {
		if !done[d] {
			return false
		}
	}
	return true
}

func subtract(pending, ready []config.Job) []config.Job {
	finished := map[string]bool{}
	for _, j := range ready {
		finished[j.Name] = true
	}
	out := []config.Job{}
	for _, j := range pending {
		if !finished[j.Name] {
			out = append(out, j)
		}
	}
	return out
}

func runScript(script string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", script)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("timeout after %s", timeout)
		}
		return err
	}
	return nil
}
