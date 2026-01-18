package main

import "fmt"

func soma(numeros ...int) int {
	total := 0
	for _, numero := range numeros {
		total += numero
	}
	return total
}

func escrever(texto string, numeros ...int) {
	for _, numero := range numeros {
		fmt.Println(texto, numero)
	}

}

func main() {
	total := soma(13, 12, 1990)
	fmt.Println(total)
	fmt.Println()

	escrever("Hello world", 1, 2, 3, 4, 5)

}
