package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/pkg/errors"
)

type FileType uint32

const (
	File      FileType = 1
	Directory FileType = 2
)

type EntryDesc struct {
	Path  string
	Entry os.DirEntry
}

type ProjectCollector struct {
	Stats   []ProjectStats
	Ignored map[string]bool
	Filters map[FileType][]IFilter

	statsDirName string
}

func NewProjectCollector() *ProjectCollector {
	statsCollector := &ProjectCollector{
		Stats:        make([]ProjectStats, 0),
		Ignored:      make(map[string]bool),
		Filters:      make(map[FileType][]IFilter),
		statsDirName: ".prstats",
	}

	ignoredDirectories := []string{
		".git",
		"vendor",
	}

	for _, dirName := range ignoredDirectories {
		statsCollector.Ignored[dirName] = true
	}

	filesCountFilter := NewFileCountFilter()
	linesCountFilter := NewFileLinesCountFilter()

	dirsCountFilter := NewDirCountFilter()

	statsCollector.Filters[File] = append(statsCollector.Filters[File], filesCountFilter)
	statsCollector.Filters[File] = append(statsCollector.Filters[File], linesCountFilter)

	statsCollector.Filters[Directory] = append(statsCollector.Filters[Directory], dirsCountFilter)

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

	if err := collector.Save(); err != nil {
		fmt.Printf("WARNING : unable to save results : %v\n", err)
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

				if err := collector.CheckEntry(path, entry, &collected); err != nil {
					return collected, errors.Wrapf(err, "unable to check entry <%s>", entry.Name())
				}
			}
		}

		currFiles = nextFiles
	}

	return collected, nil
}

func (collector *ProjectCollector) CheckEntry(path string, entry os.DirEntry, stats *ProjectStats) error {
	if entry.IsDir() {
		if err := collector.CheckDir(path, entry, stats); err != nil {
			return errors.Wrapf(err, "unble to check directory : %s", entry.Name())
		}

		return nil
	}

	if entry.Type().IsRegular() {
		if err := collector.CheckFile(path, entry, stats); err != nil {
			return errors.Wrapf(err, "unble to check file : %s", entry.Name())
		}

		return nil
	}

	return errors.Errorf("unknown file type : %s (%v)", entry.Name(), entry.Type())
}

func (collector *ProjectCollector) CheckFile(path string, file os.DirEntry, stats *ProjectStats) error {
	for _, filter := range collector.Filters[File] {
		filename := filepath.Join(path, file.Name())
		if err := filter.Process(filename, stats); err != nil {
			return errors.Wrapf(err, "unable to check file <%s>", file.Name())
		}
	}

	return nil
}

func (collector *ProjectCollector) CheckDir(path string, directory os.DirEntry, stats *ProjectStats) error {
	for _, filter := range collector.Filters[Directory] {
		if err := filter.Process(path, stats); err != nil {
			return errors.Wrapf(err, "unable to check directory <%s>", directory.Name())
		}
	}

	return nil
}

func (collector *ProjectCollector) Show() {
	// Load stats from previous checks
	loaded, err := collector.Load()
	if err != nil {
		fmt.Printf("Error : unable to load previous checks : %v\n", err)
	}

	fmt.Printf("Projects count : %d\n", len(collector.Stats))

	for projectIndex, stats := range collector.Stats {
		filesDiff, dirsDiff, linesDiff := 0, 0, 0
		if loaded != nil {
			if loadedStats, exists := loaded[stats.Path]; exists {
				filesDiff = int(stats.Files) - int(loadedStats.Files)
				dirsDiff = int(stats.Dirs) - int(loadedStats.Dirs)
				linesDiff = int(stats.Lines) - int(loadedStats.Lines)
			}
		}

		fmt.Printf("Project [%d]  : %s\n", projectIndex, stats.Name)
		fmt.Printf("    Path     : %s\n", stats.Path)
		fmt.Printf("    Counters :\n")

		countersInfo := ""

		countersInfo += fmt.Sprintf("        Files : %d", stats.Files)
		sign := ""

		if filesDiff != 0 {
			if filesDiff > 0 {
				sign = "+"
			}

			countersInfo += fmt.Sprintf(" ( %s%d )", sign, filesDiff)
		}

		countersInfo += "\n"

		countersInfo += fmt.Sprintf("        Dirs  : %d", stats.Dirs)
		if dirsDiff != 0 {
			if dirsDiff > 0 {
				sign = "+"
			}

			countersInfo += fmt.Sprintf(" ( %s%d )", sign, dirsDiff)
		}

		countersInfo += "\n"

		countersInfo += fmt.Sprintf("        Lines : %d", stats.Lines)
		if linesDiff != 0 {
			if linesDiff > 0 {
				sign = "+"
			}

			countersInfo += fmt.Sprintf(" ( %s%d )", sign, linesDiff)
		}

		countersInfo += "\n"

		fmt.Println(countersInfo)
	}

	fmt.Println()
}

func (collector *ProjectCollector) Save() error {
	// Collector directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return errors.Wrap(err, "unable to save stats")
	}

	statsDir := filepath.Join(homeDir, collector.statsDirName)

	_, err = os.Stat(statsDir)
	if err != nil {
		if os.IsNotExist(err) {
			if err := os.Mkdir(statsDir, 0755); err != nil {
				return errors.Wrapf(err, "unable to save stats : unable to create <%s>", statsDir)
			}
		} else {
			return errors.Wrapf(err, "unable to save stats : unable to stat directory <%s>", statsDir)
		}
	}

	// Directory for current date
	currentDate := time.Now().Format("02.01.2006")
	checkpointDirName := fmt.Sprintf("checkpoints_%s", currentDate)
	checkpointDirPath := filepath.Join(statsDir, checkpointDirName)

	_, err = os.Stat(checkpointDirPath)
	if err != nil {
		if os.IsNotExist(err) {
			if err := os.Mkdir(checkpointDirPath, 0755); err != nil {
				return errors.Wrapf(err, "unable to save stats : unable to create <%s>", checkpointDirPath)
			}
		} else {
			return errors.Wrapf(err, "unable to save stats : unable to stat directory <%s>", checkpointDirPath)
		}
	}

	// Filename for current check
	entries, err := os.ReadDir(checkpointDirPath)
	if err != nil {
		return errors.Wrapf(err, "unable to save stats : unable to read directory <%s>", checkpointDirPath)
	}

	baseName, fileExt := "check_", ".json"

	maxNumber := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			filename := entry.Name()
			if strings.HasPrefix(filename, baseName) {
				parts := strings.Split(filename, "_")
				if len(parts) == 2 {
					partFilename := parts[1]
					numStr := partFilename[:len(partFilename)-len(fileExt)]
					if num, err := strconv.Atoi(numStr); err == nil && num > maxNumber {
						maxNumber = num
					}
				}
			}
		}
	}

	filename := fmt.Sprintf("%s%d%s", baseName, maxNumber+1, fileExt)
	filePath := filepath.Join(checkpointDirPath, filename)

	// Save stats to file
	jsonData, err := json.MarshalIndent(collector.Stats, "", "    ")
	if err != nil {
		return errors.Wrap(err, "unable to save stats : unable to mmarshal data")
	}

	err = os.WriteFile(filePath, jsonData, 0644)
	if err != nil {
		return errors.Wrapf(err, "unable to save stats : unable to save data to file <%s>", filePath)
	}

	return nil
}

func (collector *ProjectCollector) Load() (map[string]ProjectStats, error) {
	// Collector directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, errors.Wrap(err, "unable to load stats")
	}

	statsDir := filepath.Join(homeDir, collector.statsDirName)

	_, err = os.Stat(statsDir)
	if err != nil {
		return nil, errors.Wrapf(err, "unable to load stats : unable to stat directory <%s>", statsDir)
	}

	// Load stats from previous checks
	// Directory for current date
	loadedStats := map[string]ProjectStats{}

	currentDate := time.Now().Format("02.01.2006")
	checkpointDirName := fmt.Sprintf("checkpoints_%s", currentDate)
	checkpointDirPath := filepath.Join(statsDir, checkpointDirName)

	_, err = os.Stat(checkpointDirPath)
	if err != nil {
		return loadedStats, nil
	}

	// Check results for current date
	entries, err := os.ReadDir(checkpointDirPath)
	if err != nil {
		return nil, errors.Wrapf(err, "unable to load stats : unable to read directory <%s>", checkpointDirPath)
	}

	fileExt := "json"

	statsChecks := map[string]int{}

	for _, entry := range entries {
		// Skip not json files
		if entry.IsDir() {
			continue
		}

		splitted := strings.Split(entry.Name(), ".")
		if len(splitted) == 0 {
			continue
		}

		ext := splitted[len(splitted)-1]
		if ext != fileExt {
			continue
		}

		// Load data from json file
		filename := entry.Name()
		checkFilePath := filepath.Join(checkpointDirPath, filename)

		parts := strings.Split(filename, "_")
		if len(parts) != 2 {
			return nil, fmt.Errorf("incorrect filename format : %s", checkFilePath)
		}

		partFilename := parts[1]
		checkNumberStr := partFilename[:len(partFilename)-len(fileExt)-1]
		checkNumber, err := strconv.Atoi(checkNumberStr)
		if err != nil {
			return nil, fmt.Errorf("incorrect check number format : %s (%s)", checkNumberStr, checkFilePath)
		}

		data, err := os.ReadFile(checkFilePath)
		if err != nil {
			return nil, errors.Wrapf(err, "unable to read file <%s>", checkFilePath)
		}

		var stats []ProjectStats
		err = json.Unmarshal(data, &stats)
		if err != nil {
			return nil, errors.Wrapf(err, "unable to unmarshal data from file <%s>", checkFilePath)
		}

		// Process loaded data
		for _, projectStats := range stats {
			currentNumber, exists := statsChecks[projectStats.Path]
			if !exists {
				loadedStats[projectStats.Path] = projectStats
				statsChecks[projectStats.Path] = checkNumber
				continue
			}

			if currentNumber > checkNumber {
				loadedStats[projectStats.Path] = projectStats
				statsChecks[projectStats.Path] = checkNumber
			}
		}
	}

	return loadedStats, nil
}
