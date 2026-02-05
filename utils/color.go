package utils

import "fmt"

type Color string

const (
	Reset   Color = "\033[0m"
	Red     Color = "\033[31m"
	Green   Color = "\033[32m"
	Yellow  Color = "\033[33m"
	Blue    Color = "\033[34m"
	Magenta Color = "\033[35m"
	Cyan    Color = "\033[36m"
	Gray    Color = "\033[37m"
	White   Color = "\033[97m"
)

func ColorSprintf(color Color, format string, args ...interface{}) string {
	formatted := fmt.Sprintf(format, args...)
	return string(color) + formatted + string(Reset)
}

func ColorPrintln(color Color, message ...interface{}) {
	fmt.Print(color)
	fmt.Println(message...)
	fmt.Print(Reset)
}

func ColorPrintf(color Color, format string, message ...interface{}) {
	fmt.Print(color)
	fmt.Printf(format, message...)
	fmt.Print(Reset)
}
