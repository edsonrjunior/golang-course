package main

import "fmt"

func recupearExecucao() {
	if r := recover(); r != nil {
		fmt.Println("Execução recuperada com sucesso!")
	}

	fmt.Println("Tentativa de recuperar a execução")
}

func isAlunoAprovado(nota1, nota2 float32) bool {
	defer recupearExecucao()
	media := (nota1 + nota2) / 2

	if media > 6 {
		return true
	} else if media < 6 {
		return false
	}

	panic("A MÉDIA É EXATAMENTE IGUAL A 6")

}

func main() {
	fmt.Println(isAlunoAprovado(6, 6))
	fmt.Println("Pós execução")
}
