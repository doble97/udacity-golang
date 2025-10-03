package main

import (
	"fmt"
	"strings"
)

func exerciseTwo() map[uint16]string {
	var courses = map[uint16]string{
		1: "Calculus",
		2: "Biology",
		3: "Chemistry",
		4: "Computer Science",
		5: "Communications",
		6: "English",
		7: "Cantonese",
	}
	for _, value := range courses {
		if strings.HasPrefix(value, "C") {
			fmt.Println(value)
		}
	}
	return courses
}
func main() {
	var dictionary = map[string]string{}

	dictionary["GO"] = "LANGUAGE GO"
	dictionary["PYTHON"] = "LANGUAGE PYTHON"
	dictionary["JS"] = "LANGUAGE JS"
	for key, value := range dictionary {
		fmt.Println(key, ": ", value)
	}
	delete(dictionary, "PYTHON")
	fmt.Println(dictionary)
	fmt.Println("###################")
	courses := exerciseTwo()
	courses[4] = "Algorithms"
	courses[8] = "Spanish"
	delete(courses, 1)
	fmt.Println(courses)
}
