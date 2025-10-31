package main

import (
	"errors"
	"fmt"
)

func main() {
	var numero int = 1000000000000000000
	fmt.Println(numero)

	//uint unsigned int sem sinal
	var numero2 uint32 = 10000
	fmt.Println(numero2)

	//alias - rune é exatanente igual a int32
	var numero3 rune = 12334
	fmt.Println(numero3)

	//byte = uint8
	var numero4 byte = 200
	fmt.Println(numero4)

	// float32 e float34

	var numeroReal float32 = 123.00
	fmt.Println(numeroReal)

	var numeroReal2 float64 = 1230.00
	fmt.Println(numeroReal2)

	//Strings
	//Nao tem char

	var str string = "This is a string"
	fmt.Println(str)

	char := 'B' // irá representar o valor da tabela hexc
	fmt.Println(char)

	//fim strings

	//Em Go, todos tipo tem seu valor 0. Ex: int = 0 e string = espacos

	var numero0 int
	fmt.Println(numero0)

	var string0 string
	fmt.Println(string0)

	var booleano bool
	println(booleano)

	var erro error
	fmt.Println(erro)

	var erro2 error = errors.New("Erro interno")
	fmt.Println(erro2)

}
