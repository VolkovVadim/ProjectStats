package utils

import (
	"fmt"

	"github.com/pkg/errors"
)

type ProjectCollector struct {
	Stats []ProjectStats
}

func NewProjectCollector() *ProjectCollector {
	return &ProjectCollector{
		Stats: make([]ProjectStats, 0),
	}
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
			fmt.Printf("WARNING : unable to collect project stats <%s>", path)
		}

		collector.Stats = append(collector.Stats, stats)
	}

	return nil
}

func (collector *ProjectCollector) Collect(projectPath string) (ProjectStats, error) {
	collected := NewProjectStats(projectPath)

	return collected, nil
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
