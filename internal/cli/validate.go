package cli

import (
	"fmt"
	"os"
	"path/filepath"
)

// ConfigFilePath holds the parsed path information
type ConfigFilePath struct {
	ParentDir string
	FileName  string
	Path      string
}

func ConfigFileComponents(path string) (*ConfigFilePath, error) {
	err := validateConfigFilePath(path)
	if err != nil {
		return nil, err
	}
	return extractPathComponents(path), nil

}

// extractPathComponents extracts parent directory and filename from a path.
// It does NOT check whether the path exists.
func extractPathComponents(path string) *ConfigFilePath {
	cleanPath := filepath.Clean(path)

	dir := filepath.Dir(cleanPath)
	base := filepath.Base(cleanPath)

	// If path resolves to "." or "..", no file component
	if base == "." || base == ".." {
		return &ConfigFilePath{
			ParentDir: cleanPath,
			FileName:  "",
			Path:      path,
		}
	}

	return &ConfigFilePath{
		ParentDir: dir,
		FileName:  base,
		Path:      path,
	}
}

// validateConfigFilePath validates that the path exists and is a file.
func validateConfigFilePath(path string) error {
	if path == "" {
		return fmt.Errorf("config path is required")
	}

	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("config file does not exist: %s", path)
		}
		return err
	}

	if info.IsDir() {
		return fmt.Errorf("config path is a directory, expected file: %s", path)
	}

	return nil
}
