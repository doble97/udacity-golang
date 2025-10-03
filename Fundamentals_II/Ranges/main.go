package main

import "fmt"

func reduce(elements []int) int {
	var acc = 0
	for _, value := range elements {
		acc = acc + value
	}
	return acc
}
func main() {
	fmt.Println(reduce([]int{0, 3, 4, 2, 5, 1, 11, 9}))
}
