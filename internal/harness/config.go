package harness

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config is the whole of mlv-eval.yaml.
type Config struct {
	Target Target  `yaml:"target"`
	Suites []Suite `yaml:"suites"`

	Dir string `yaml:"-"`
}

// Target is the system under evaluation. Exactly one field is set.
type Target struct {
	HTTP    string `yaml:"http"`
	Command string `yaml:"command"`
}

type Suite struct {
	Name    string             `yaml:"name"`
	Type    string             `yaml:"type"`
	Dataset string             `yaml:"dataset"`
	Scorers []string           `yaml:"scorers"`
	Schema  string             `yaml:"schema"`
	RankKey string             `yaml:"rank_key"`
	Gate    map[string]float64 `yaml:"gate"`
}

// UnmarshalYAML accepts both "target: http://host" and "target: {command: ./x}".
func (t *Target) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		t.HTTP = node.Value
		return nil
	}
	type plain Target
	var p plain
	if err := node.Decode(&p); err != nil {
		return err
	}
	*t = Target(p)
	return nil
}

func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	// Command targets run inside the config directory, so relative paths would resolve twice.
	dir, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	if err := LoadDotenv(dir); err != nil {
		return nil, err
	}
	raw, err = expandEnv(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var c Config
	if err := yaml.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	c.Dir = dir
	if err := c.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &c, nil
}

func (c *Config) validate() error {
	switch {
	case c.Target.HTTP == "" && c.Target.Command == "":
		return fmt.Errorf("target: set either an http url or a command")
	case c.Target.HTTP != "" && c.Target.Command != "":
		return fmt.Errorf("target: set http or command, not both")
	case len(c.Suites) == 0:
		return fmt.Errorf("suites: define at least one suite")
	}
	for i := range c.Suites {
		s := &c.Suites[i]
		if s.Dataset == "" {
			return fmt.Errorf("suites[%d]: dataset is required", i)
		}
		if s.Name == "" {
			s.Name = s.Type
		}
		if s.Name == "" {
			s.Name = fmt.Sprintf("suite%d", i+1)
		}
		for metric, v := range s.Gate {
			if v < 0 || v > 1 {
				return fmt.Errorf("suite %s: gate %s is %v, scores run from 0 to 1", s.Name, metric, v)
			}
		}
	}
	return nil
}

// DatasetPath resolves a suite dataset relative to the config file.
func (c *Config) DatasetPath(s Suite) string {
	if filepath.IsAbs(s.Dataset) {
		return s.Dataset
	}
	return filepath.Join(c.Dir, s.Dataset)
}

// SuiteNames is used to make a mistyped -suite flag say what was available.
func (c *Config) SuiteNames() []string {
	out := make([]string, 0, len(c.Suites))
	for _, s := range c.Suites {
		out = append(out, s.Name)
	}
	return out
}
