package main

import (
	"fmt"
	"strconv"
	"time"
)

func showInfo(names []string) {
	for index, value := range names {
		fmt.Println(strconv.Itoa(index)+":", value)
	}
}

func main() {
	start := time.Now()
	colorNames := []string{"red", "orange", "yellow", "green", "blue", "indigo", "violet"}
	colorCodes := []string{"#FF0000", "#FF7F00", "#FFFF00", "#00FF00", "#0000FF", "#4B0082", "#9400D3"}
	showInfo(colorNames)
	showInfo(colorCodes)
	duration := time.Since(start)
	fmt.Println("Duration: " + duration.String())
	time.Sleep(time.Second)
}
