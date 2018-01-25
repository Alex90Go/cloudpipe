// Package config loads and validates pipe.yaml.
package config

import (
	"fmt"
	"io/ioutil"

	"gopkg.in/yaml.v2"
)

// Pipe is one pipeline definition.
type Pipe struct {
	Name string            `yaml:"name"`
	Jobs []Job             `yaml:"jobs"`
	Env  map[string]string `yaml:"env,omitempty"`
}

// Job is a single step. Script runs in `sh`; Deps
// lists jobs that must finish first.
type Job struct {
	Name    string   `yaml:"name"`
	Script  string   `yaml:"script"`
	Depends []string `yaml:"deps,omitempty"`
	Timeout string   `yaml:"timeout,omitempty"` // "30m"
}

// Load reads a pipe file and checks the minimum
// invariants. Validation is strict on purpose: a
// typo here costs a deploy, not a test.
func Load(path string) (*Pipe, error) {
	raw, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p Pipe
	if err := yaml.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	if p.Name == "" {
		p.Name = "pipe"
	}
	seen := map[string]bool{}
	for _, j := range p.Jobs {
		if j.Script == "" {
			return nil, fmt.Errorf("job %q: script is empty", j.Name)
		}
		if seen[j.Name] {
			return nil, fmt.Errorf("job %q: duplicate name", j.Name)
		}
		seen[j.Name] = true
	}
	return &p, nil
}
