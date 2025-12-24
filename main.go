package main

import (
	"fmt"
	"os"

	"ProjectStats/utils"
)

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

	fmt.Println("Root path      : ", dirPath)

	collector := utils.NewProjectCollector()

	err := collector.Run(dirPath)
	if err != nil {
		fmt.Printf("Error : unable to collect stats : %v\n", err)
		os.Exit(2)
	}

	collector.Show()
}
