package utils

import (
	"bufio"
	"os"
	"strings"

	"github.com/pkg/errors"
)

type IFilter interface {
	Process(path string, stats *ProjectStats) error
}

type FileCountFilter struct {
}

func NewFileCountFilter() FileCountFilter {
	return FileCountFilter{}
}

func (filter FileCountFilter) Process(path string, stats *ProjectStats) error {
	stats.Files += 1
	return nil
}

type FileLinesCountFilter struct {
	Supported map[string]bool
}

func NewFileLinesCountFilter() FileLinesCountFilter {
	extensions := []string{
		"txt", "py", "go", "sh",
	}

	supported := make(map[string]bool, 0)

	for _, ext := range extensions {
		supported[ext] = true
	}

	return FileLinesCountFilter{
		Supported: supported,
	}
}

func (filter FileLinesCountFilter) IsTextFile(path string) bool {
	parts := strings.Split(path, ".")
	if len(parts) <= 1 {
		return false
	}

	ext := parts[len(parts)-1]

	return filter.Supported[ext]
}

func (filter FileLinesCountFilter) CountLines(path string) (uint64, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineCount := uint64(0)

	for scanner.Scan() {
		lineCount++
	}

	if err := scanner.Err(); err != nil {
		return 0, err
	}

	return lineCount, nil
}

func (filter FileLinesCountFilter) Process(path string, stats *ProjectStats) error {
	if !filter.IsTextFile(path) {
		return nil
	}

	linesCount, err := filter.CountLines(path)
	if err != nil {
		return errors.Wrapf(err, "unable to count file <%s> lines", path)
	}

	stats.Lines += linesCount

	return nil
}

type DirCountFilter struct {
}

func NewDirCountFilter() DirCountFilter {
	return DirCountFilter{}
}

func (filter DirCountFilter) Process(path string, stats *ProjectStats) error {
	stats.Dirs += 1
	return nil
}
