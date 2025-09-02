package main

import (
	"fmt"
	"math"
)

// Shape interface with a method to calculate area
type Shape interface {
	Area() float64
}

// Rectangle struct implementing Shape interface
type Rectangle struct {
	Width  float64
	Height float64
}

// Area method for Rectangle
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Circle struct implementing Shape interface
type Circle struct {
	Radius float64
}

// Area method for Circle
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func main() {
	var s Shape

	// Assigning Rectangle to Shape interface
	s = Rectangle{Width: 10, Height: 5}
	fmt.Printf("Area of Rectangle: %.2f\n", s.Area())

	// Assigning Circle to Shape interface
	s = Circle{Radius: 7}
	fmt.Printf("Area of Circle: %.2f\n", s.Area())
}
