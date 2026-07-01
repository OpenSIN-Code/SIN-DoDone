package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type DoDConfig struct {
	RequireTests      bool     `yaml:"require_tests"`
	RequireLinting    bool     `yaml:"require_linting"`
	ForbiddenPatterns []string `yaml:"forbidden_patterns"`
	RequiredFiles     []string `yaml:"required_files"`
}

type Config struct {
	Version          string    `yaml:"version"`
	ProjectName      string    `yaml:"project_name"`
	DefinitionOfDone DoDConfig `yaml:"definition_of_done"`
}

func LoadConfig(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	err = yaml.Unmarshal(file, &cfg)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}
