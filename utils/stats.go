package utils

import (
	"path/filepath"
)

type ProjectStats struct {
	Name string `json:"name"`
	Path string `json:"path"`

	// Counters
	Files uint64 `json:"files"`
	Dirs  uint64 `json:"dirs"`
	Lines uint64 `json:"lines"`
}

func NewProjectStats(path string) ProjectStats {
	projectDirectory := filepath.Base(path)

	return ProjectStats{
		Name: projectDirectory,
		Path: path,
	}
}
