package file

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func CreateProject(projectName string) (string, error) {
	if projectName == "" {
		return "", fmt.Errorf("project name is empty")
	}

	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}

	projectPath := filepath.Join(cwd, projectName)

	if err := os.MkdirAll(projectPath, 0o755); err != nil {
		return "", fmt.Errorf("create project dir %q: %w", projectPath, err)
	}

	for _, sub := range []string{"css", "js", "imgs"} {
		if err := os.MkdirAll(filepath.Join(projectPath, sub), 0o755); err != nil {
			return "", fmt.Errorf("create %s dir: %w", sub, err)
		}
	}

	indexPath := filepath.Join(projectPath, "index.html")
	f, err := os.OpenFile(indexPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			// index.html already exists; keep it
			return projectPath, nil
		}
		return "", fmt.Errorf("create index.html: %w", err)
	}
	_ = f.Close()

	return projectPath, nil
}