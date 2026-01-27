package main

import "fmt"

func main() {
	func() {
		fmt.Println("Hello world!")
	}()

	func(texto string) {
		fmt.Println(texto)
	}("Olá mundo!, eu sou uma função anônima.")

	retorno := func(texto string) string {
		return fmt.Sprintf("Recebido -> %s", texto)
	}("Olá mundo! de novo :)")

	fmt.Println(retorno)
}
