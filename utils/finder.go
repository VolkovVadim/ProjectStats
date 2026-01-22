package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pkg/errors"
)

type ProjectFinder struct {
}

func NewProjectFinder() *ProjectFinder {
	return &ProjectFinder{}
}

func (f ProjectFinder) IsProjectDir(path string) (bool, error) {
	stat, err := os.Stat(path)
	if err != nil {
		return false, errors.Wrapf(err, "unable to check path <%s>", path)
	}

	if stat.IsDir() {
		entries, err := os.ReadDir(path)
		if err != nil {
			return false, errors.Wrapf(err, "unable to check directory <%s>", path)
		}

		for _, entry := range entries {
			if entry.IsDir() {
				// Git repository
				if strings.HasPrefix(entry.Name(), ".git") {
					return true, nil
				}
			} else {
				// ReadMe file
				filename := strings.ToLower(entry.Name())
				if strings.HasPrefix(filename, "readme") {
					return true, nil
				}
			}
		}
	}

	return false, nil
}

func (f ProjectFinder) Find(root string) ([]string, error) {
	ProjectPaths := make([]string, 0)

	entries, err := os.ReadDir(root)
	if err != nil {
		return ProjectPaths, errors.Wrapf(err, "unable to read directory <%s>", root)
	}

	if isProject, _ := f.IsProjectDir(root); isProject {
		return append(ProjectPaths, root), nil
	}

	directories := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			path := filepath.Join(root, entry.Name())

			isProject, err := f.IsProjectDir(path)

			if err != nil {
				fmt.Printf("WARNING : unable to check directory <%s>\n", path)
				continue
			}

			if isProject {
				ProjectPaths = append(ProjectPaths, path)
				continue
			}

			directories = append(directories, path)
		}
	}

	for len(directories) > 0 {
		findedDirs := make([]string, 0)

		for _, directory := range directories {
			entries, err := os.ReadDir(directory)
			if err != nil {
				fmt.Printf("WARNING : unable to read directory <%s>\n", directory)
				continue
			}

			for _, entry := range entries {
				path := filepath.Join(directory, entry.Name())

				if entry.IsDir() {
					isProject, err := f.IsProjectDir(path)
					if err != nil {
						fmt.Printf("WARNING : unable to check directory <%s> : %v\n", path, err)
						continue
					}

					if isProject {
						ProjectPaths = append(ProjectPaths, path)
						continue
					}

					findedDirs = append(findedDirs, path)
				}
			}
		}

		directories = findedDirs
	}

	return ProjectPaths, nil
}
