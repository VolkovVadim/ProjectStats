package utils

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pkg/errors"
)

type EntryDesc struct {
	Path  string
	Entry os.DirEntry
}

type ProjectCollector struct {
	Stats   []ProjectStats
	Ignored map[string]bool
}

func NewProjectCollector() *ProjectCollector {
	statsCollector := &ProjectCollector{
		Stats:   make([]ProjectStats, 0),
		Ignored: make(map[string]bool),
	}

	ignoredDirectories := []string{
		".git",
		"vendor",
	}

	for _, dirName := range ignoredDirectories {
		statsCollector.Ignored[dirName] = true
	}

	return statsCollector
}

func (collector *ProjectCollector) Run(root string) error {
	collector.Stats = make([]ProjectStats, 0)

	finder := NewProjectFinder()

	paths, err := finder.Find(root)
	if err != nil {
		return errors.Wrapf(err, "unable to find projects : root <%s>", root)
	}

	for _, path := range paths {
		stats, err := collector.Collect(path)
		if err != nil {
			fmt.Printf("WARNING : unable to collect project stats <%s> : %v\n", path, err)
		}

		collector.Stats = append(collector.Stats, stats)
	}

	return nil
}

func (collector *ProjectCollector) Collect(projectPath string) (ProjectStats, error) {
	collected := NewProjectStats(projectPath)

	stat, err := os.Stat(projectPath)
	if err != nil {
		return collected, errors.Wrapf(err, "unable to check path <%s>", projectPath)
	}

	if !stat.IsDir() {
		return collected, errors.Errorf("not a directory : %s", projectPath)
	}

	files, err := os.ReadDir(projectPath)
	if err != nil {
		return collected, errors.Wrapf(err, "unable to read directory <%s>", projectPath)
	}

	currFiles := map[string][]os.DirEntry{
		projectPath: files,
	}

	for len(currFiles) > 0 {
		nextFiles := map[string][]os.DirEntry{}

		for path, entries := range currFiles {
			for _, entry := range entries {
				if entry.IsDir() {
					if exists, ignored := collector.Ignored[entry.Name()]; exists && ignored {
						continue
					}

					dirPath := filepath.Join(path, entry.Name())
					files, err := os.ReadDir(dirPath)
					if err != nil {
						fmt.Printf("WARNING : unable to read directory <%s> : %v\n", dirPath, err)
						continue
					}

					nextFiles[dirPath] = files
				}

				if err := collector.CheckEntry(entry, &collected); err != nil {
					return collected, errors.Wrapf(err, "unable to check entry <%s>", entry.Name())
				}
			}
		}

		currFiles = nextFiles
	}

	return collected, nil
}

func (collector *ProjectCollector) CheckEntry(entry os.DirEntry, stats *ProjectStats) error {
	if entry.IsDir() {
		if err := collector.CheckDir(entry, stats); err != nil {
			return errors.Wrapf(err, "unble to check directory : %s", entry.Name())
		}

		return nil
	}

	if entry.Type().IsRegular() {
		if err := collector.CheckFile(entry, stats); err != nil {
			return errors.Wrapf(err, "unble to check file : %s", entry.Name())
		}

		return nil
	}

	return errors.Errorf("unknown file type : %s (%v)", entry.Name(), entry.Type())
}

func (collector *ProjectCollector) CheckFile(file os.DirEntry, stats *ProjectStats) error {
	stats.Files += 1

	return nil
}

func (collector *ProjectCollector) CheckDir(directory os.DirEntry, stats *ProjectStats) error {
	stats.Dirs += 1

	return nil
}

func (collector *ProjectCollector) Show() {
	fmt.Printf("Projects count : %d\n", len(collector.Stats))

	for projectIndex, stats := range collector.Stats {
		fmt.Printf("Project [%d]  : %s\n", projectIndex, stats.Name)
		fmt.Printf("    Path     : %s\n", stats.Path)
		fmt.Printf("    Counters :\n")
		fmt.Printf("        Files : %d\n", stats.Files)
		fmt.Printf("        Dirs  : %d\n", stats.Dirs)
		fmt.Println()
	}

	fmt.Println()
}
