package utils

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func EnsureParentExists(path string) error {
	return os.MkdirAll(filepath.Dir(path), 0777)
}

func PathStem(path string) string {
	pathBase := filepath.Base(path)
	dotIdx := strings.LastIndexByte(pathBase, '.')
	if dotIdx < 0 {
		return pathBase
	}
	return pathBase[:dotIdx]
}

func Glob(dir string, pattern string) ([]string, error) {
	dirFS := os.DirFS(dir)
	paths, err := fs.Glob(dirFS, pattern)
	if err != nil {
		return paths, err
	}

	resultPaths := make([]string, len(paths))
	for i, path := range paths {
		resultPaths[i] = filepath.Join(dir, path)
	}
	return resultPaths, nil
}
