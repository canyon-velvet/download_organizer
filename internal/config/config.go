package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Config map[string][]string

func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var config Config

	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if err := ValidateConfig(config); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return config, nil
}

func ValidateConfig(config Config) error {
	if len(config) == 0 {
		return fmt.Errorf("at least one category is required")
	}

	extensionOwners := make(map[string]string)
	for category, extensions := range config {
		if strings.TrimSpace(category) == "" {
			return fmt.Errorf("category name cannot be empty")
		}

		if len(extensions) == 0 {
			return fmt.Errorf("category %q has no extensions", category)
		}

		for _, ext := range extensions {
			ext := strings.ToLower(strings.TrimSpace(ext))

			if !strings.HasPrefix(ext, ".") || ext == "." {
				return fmt.Errorf(
					"invalid extension %q in category %q",
					ext, category,
				)
			}

			if owner, exists := extensionOwners[ext]; exists {
				return fmt.Errorf(
					"duplicate extension %q in categories %q and %q",
					ext, owner, category,
				)
			}
			extensionOwners[ext] = category
		}
	}
	return nil
}

func BuildExtensionMap(config Config) map[string]string {
	extensionMap := make(map[string]string)

	for category, extensions := range config {
		for _, extension := range extensions {
			extensionMap[strings.ToLower(strings.TrimSpace(extension))] = category
		}
	}
	return extensionMap
}
