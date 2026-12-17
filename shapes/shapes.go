package shapes

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (rectangle Rectangle) Area() float64 {
	return rectangle.Width * rectangle.Height
}
func (rectangle Rectangle) Perimeter() float64 {
	return 2 * (rectangle.Width + rectangle.Height)
}

type Circle struct {
	Radius float64
}

func (circle Circle) Area() float64 {
	return math.Pi * circle.Radius * circle.Radius
}
func (circle Circle) Perimeter() float64 {
	return 2 * math.Pi * circle.Radius
}

type Square struct {
	Side float64
}

func (square Square) Area() float64 {
	return square.Side * square.Side
}
func (square Square) Perimeter() float64 {
	return 4 * square.Side
}

type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (triangle Triangle) Area() float64 {
	s := (triangle.SideA + triangle.SideB + triangle.SideC) / 2
	return math.Sqrt(s * (s - triangle.SideA) * (s - triangle.SideB) * (s - triangle.SideC))
}
func (triangle Triangle) Perimeter() float64 {
	return triangle.SideA + triangle.SideB + triangle.SideC
}

func ShapeMenu() {
	shapes := []Shape{
		Rectangle{4, 3},
		Circle{1},
		Square{2},
		Triangle{3, 4, 5},
	}
	fmt.Println("Shape menu:")
	for _, shape := range shapes {
		fmt.Printf("%#v\n", shape) // didnt know how to print shape type so i asked ai
		fmt.Println("Area:", shape.Area())
		fmt.Println("Perimeter:", shape.Perimeter())
	}

}
