package file

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func CreateProject(name string) (*os.Root, error) {
	if !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." {
		return nil, fmt.Errorf("invalid project name %q", name)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	parent, err := os.OpenRoot(cwd)
	if err != nil {
		return nil, err
	}
	defer func() { _ = parent.Close() }()

	if err := parent.Mkdir(name, 0o755); err != nil && !errors.Is(err, os.ErrExist) {
		return nil, err
	}
	info, err := parent.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("project path %q must be a directory", name)
	}
	return parent.OpenRoot(name)
}

// Write replaces a project file only after its full contents have been written.
func Write(root *os.Root, name string, write func(io.Writer) error) error {
	dir := filepath.Dir(name)
	if err := root.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	temp := filepath.Join(dir, ".go-clone-"+rand.Text())
	f, err := root.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer func() { _ = root.Remove(temp) }()
	if err := errors.Join(write(f), f.Close()); err != nil {
		return err
	}
	return root.Rename(temp, name)
}
