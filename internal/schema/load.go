package schema

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func Load(path string) (*Schema, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Schema
	if err := yaml.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	s.ApplyDefaults()
	if len(s.Variables) == 0 {
		return nil, fmt.Errorf("schema has no variables")
	}
	return &s, nil
}
