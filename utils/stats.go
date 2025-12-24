package utils

import (
	"path/filepath"
)

type ProjectStats struct {
	Name string
	Path string

	// Counters
	Files uint64
	Dirs  uint64
	Lines uint64
}

func NewProjectStats(path string) ProjectStats {
	projectDirectory := filepath.Base(path)

	return ProjectStats{
		Name: projectDirectory,
		Path: path,
	}
}
