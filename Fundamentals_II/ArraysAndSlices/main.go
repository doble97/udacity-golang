package main

import "fmt"

func main() {
	var languages = []string{"JavaScript", "Ruby", "Python"}
	fmt.Println(languages)
	fmt.Println(len(languages))
	fmt.Println(languages[0])
	fmt.Println(languages[1:])
	languages = append(languages, "PHP")
	fmt.Println(languages)
	sum := 0
	i := 0
	for i < 5 {
		sum = sum + i
		i++
	}
	fmt.Println(sum)
}
