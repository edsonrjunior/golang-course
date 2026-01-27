package main

import "fmt"

func clousure() func() {
	texto := "Dentro da funcção closure."

	funcao := func() {
		fmt.Println(texto)
	}

	return funcao
}

func main() {
	fmt.Println("Dentro da função main")

	funcao := clousure()
	funcao()

}
