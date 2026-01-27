package main

import "fmt"

func inverterNumero(numero int) int {
	return numero * -1
}

func inverterNumeroComPonteiro(numero *int) {
	*numero = *numero * -1

}

func main() {
	numero := 10
	numeroInvertido := inverterNumero(numero)
	fmt.Println(numeroInvertido)
	fmt.Println(numero)

	numero2 := 40
	fmt.Println(numero2)
	inverterNumeroComPonteiro(&numero2)
	fmt.Println(numero2)

}
