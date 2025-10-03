package main

import (
	"fmt"
	"strconv"
)

func fizzbuzz(n int) []string {
	var elements []string
	for i := 1; i < n; i++ {
		if i%3 == 0 && i%5 == 0 {
			elements = append(elements, "Fizzbuzz")
		} else if i%5 == 0 {
			elements = append(elements, "Fizz")
		} else if i%3 == 0 {
			elements = append(elements, "Fizz")
		} else {
			elements = append(elements, strconv.Itoa(i+1))
		}
	}
	return elements
}

func main() {
	fmt.Println(fizzbuzz(16))
}
