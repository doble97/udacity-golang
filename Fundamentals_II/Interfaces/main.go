package main

import "fmt"

type Baseball struct {
	mass         int
	acceleration int
}
type Football struct {
}

type Force interface {
	getForce() int
}

func (b Baseball) getForce() int {
	return b.mass * b.acceleration
}

func (f Football) getForce() int {
	return 50
}

// func compareForce(a, b Baseball) bool {

//		return a.getForce() > b.getForce()
//	}

func compareForce(a, b Force) bool {

	return a.getForce() > b.getForce()
}

// Exercise

type Rectangle struct {
	length, width float64
}

type Square struct {
	side float64
}
type Perimeter interface {
	getPerimeter() float64
}

func (r Rectangle) rectanglePerimeter() float64 {
	return (2 * r.length) + (2 * r.width)
}

func (s Square) squarePerimeter() float64 {
	return s.side * 4
}

func (r Rectangle) getPerimeter() float64 {
	return (2 * r.length) + (2 * r.width)
}
func (s Square) getPerimeter() float64 {
	return s.side * 4
}
func main() {
	b1 := Baseball{mass: 2, acceleration: 30}
	b2 := Baseball{2, 40}
	fmt.Println(compareForce(b1, b2))
	fmt.Println("#############")
	rectangle := Rectangle{length: 2, width: 4}
	square := Square{side: 2}
	var perimeter Perimeter = rectangle
	fmt.Println("Rectangle perimeter: ", rectangle.rectanglePerimeter())
	fmt.Println("Square perimeter: ", square.squarePerimeter())

	fmt.Println("Rectangle interface: ", perimeter.getPerimeter())
	perimeter = square
	fmt.Println("Square interface: ", perimeter.getPerimeter())
}
