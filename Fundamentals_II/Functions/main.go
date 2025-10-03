package main

import (
	"fmt"
	"strconv"
)

func subtract(x, y int) int {
	return x - y
}

func getRectangleArea(width, length int) string {
	result := width * length
	if result < 50 {
		return "The area is " + strconv.Itoa(result) + ", which is less than 50"
	} else {
		return "The area is " + strconv.Itoa(result) + ", which es grater than or eaqual to 50"
	}

}
func main() {
	var result = subtract(76, 44)
	fmt.Println(result)
	fmt.Println(getRectangleArea(12, 7))
}
