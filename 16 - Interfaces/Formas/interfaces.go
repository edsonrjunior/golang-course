package main

import (
	"fmt"
	"math"
)

type forma interface {
	area() float64
}

func escreverArea(f forma) {
	fmt.Printf("A forma da área é %0.2f\n", f.area())

}

type retangulo struct {
	largura float64
	altura  float64
}

func (c circulo) area() float64 {
	return math.Pi * (c.raio * c.raio)
}

func (r retangulo) area() float64 {
	return r.altura * r.largura
}

type circulo struct {
	raio float64
}

func main() {
	r := retangulo{13, 13}
	escreverArea(r)

	c := circulo{13}
	escreverArea(c)

}
