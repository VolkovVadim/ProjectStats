package main

import (
	"fmt"
	"os"

	"ProjectStats/utils"
)

type ProjectStats struct {
}

func main() {
	fmt.Println("Application started")

	var dirPath string

	if len(os.Args) > 1 {
		dirPath = os.Args[1]
	} else {
		currentDir, err := os.Getwd()
		if err != nil {
			fmt.Printf("Error : unable to get current directory : %v\n", err)
			os.Exit(1)
		}
		dirPath = currentDir
	}

	fmt.Println("Root path:", dirPath)

	finder := utils.NewProjectFinder()
	projectPaths, err := finder.Find(dirPath)

	if err != nil {
		fmt.Printf("Error : unable to find projects : %v\n", err)
		os.Exit(2)
	}

	fmt.Printf("Projects finded : %d\n", len(projectPaths))

	for index, projectPath := range projectPaths {
		fmt.Printf("Project [%d] : %s\n", index, projectPath)
	}
}
