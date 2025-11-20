package main

import "fmt"

type pessoa struct {
	nome      string
	sobrenome string
	idade     uint8
	altura    uint8
}

type estudante struct {
	pessoa
	curso     string
	faculdade string
}

func main() {
	fmt.Println("Herança")

	pessoa1 := pessoa{"Edson", "Junior", 34, 175}
	estudante1 := estudante{pessoa1, "Sistemas de Informação", "Universidade Presbiteriana Mackenzie"}

	fmt.Println(estudante1)
}
