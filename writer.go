package routesmaker

import (
	"os"
	"path/filepath"
)

// WriteFiles creates parent directories and writes generated files to disk.
func WriteFiles(files []File) error {
	for _, file := range files {
		if err := os.MkdirAll(filepath.Dir(file.Path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(file.Path, file.Content, 0o644); err != nil {
			return err
		}
	}
	return nil
}
