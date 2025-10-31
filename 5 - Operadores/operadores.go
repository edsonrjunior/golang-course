package main

import "fmt"

func main() {
	//Aritimeticos

	fmt.Println()

	soma := 1 + 2
	subtracao := 1 - 2
	divisao := 10 / 5
	multiplicacao := 8 * 8
	restoDaDivisao := 10 % 2

	fmt.Println(soma, subtracao, divisao, multiplicacao, restoDaDivisao)

	var numero1 int16 = 10
	// var numero2 int32 = 20
	var numero3 int16 = 20

	// nao permitido pois sao de tipos diferentes
	// soma2 := numero1 + int16(numero2)

	soma3 := numero1 + numero3
	fmt.Println(soma3)

	//Fim Aritimeticos

	//ATRIBUICAO
	var variavel1 string = "Hello"
	variavel2 := "Hello com inferencia de tipo"
	fmt.Println(variavel1, variavel2)

	//OPERADORES RELACIONAIS
	fmt.Println(1 > 2)
	fmt.Println(1 >= 2)
	fmt.Println(1 == 2)
	fmt.Println(1 <= 2)
	fmt.Println(1 > 2)
	fmt.Println(1 > 2)
	fmt.Println(1 != 2)
	//FIM OPERADORES RELACIONAIS

	//operadores logicos
	fmt.Println("---------------")
	verdadeiro, falso := true, false
	fmt.Println(verdadeiro && falso)
	fmt.Println(verdadeiro && falso)
	fmt.Println(verdadeiro || falso)
	fmt.Println(!verdadeiro || falso)
	//fim operadores logicos

	//operadorea unarios
	numero := 10
	numero++
	numero += 15 // numero = numero + 15

	fmt.Println(numero)

	numero--
	numero -= 20 // numero = numero - 20
	fmt.Println(numero)

	numero *= 3  // numero = numero * 3
	numero /= 10 // numero = numero / 10
	numero %= 3  // numero = numero / 10
	// FIM DOS OPERADORE UNIARIOS

	//NAO EXISTE OPERADOR TERNARIO EM GO

	var texto string
	if numero > 5 {
		texto = "Maior que 5"
	} else {
		texto = "Menor que 5"
	}

	fmt.Println(texto)

}
