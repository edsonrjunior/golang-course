package main

import "fmt"

func main() {
	fmt.Println("Estruturas de controle")

	numero := 10

	if numero < 15 {
		fmt.Println("Menor ou igual que 15")
	} else {
		fmt.Println("Maior que 15")
	}

	if outroNumeto := numero; outroNumeto > 0 {
		fmt.Println("Numero é maior que zero")
	} else if outroNumeto < 10 {
		fmt.Println("Numero é menor que -10")
	} else {
		fmt.Println("Numero está entre 0 e -10")
	}
}
