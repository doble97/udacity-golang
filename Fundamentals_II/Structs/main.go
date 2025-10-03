package main

import (
	"fmt"
	"strconv"
)

type Car struct {
	make string
	year uint16
	used bool
}

func (c Car) getInfo() string {
	return c.make + "--->" + strconv.Itoa(int(c.year))
}

// Ejercicio 2 de structs
type Student struct {
	id   uint16
	name string
}

type Classroom struct {
	id          uint16
	capacity    uint16
	subject     string
	studentList []Student
}

func main() {
	cartOne := Car{make: "Mustang", year: 1985, used: true}
	cartTwo := Car{make: "Honda", year: 2023, used: false}

	fmt.Println(cartOne)
	fmt.Println(cartTwo)
	fmt.Println(cartOne.getInfo())
	fmt.Println("#########################")
	c1 := Classroom{
		id: 1, capacity: 20, subject: "Maths", studentList: []Student{
			{id: 1, name: "Test One"},
			{id: 2, name: "Test Two"},
		},
	}
	c2 := new(Classroom)
	c2.id = 2
	c2.capacity = 15
	c2.subject = "Music"
	c2.studentList = []Student{{id: 1, name: "Test One"}, {id: 2, name: "Test Two"}}
	fmt.Println(c1)
	fmt.Println(c2)
}
