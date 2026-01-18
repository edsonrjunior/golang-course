package main

import (
	"fmt"
)

func main() {

	// i := 0

	// for i <= 10 {
	// 	i++
	// 	time.Sleep(time.Second)
	// 	fmt.Println(i)
	// }

	// for j := 0; j < 10; j += 2 { // ou j++ para de 1 em 1
	// 	fmt.Println(j)
	// }

	nomes := [3]string{"Edson", "Joao", "Maria"}

	for indice, nome := range nomes {
		fmt.Println(indice, nome)
	}

	for _, nome := range nomes {
		fmt.Println(nome)
	}

	for indice, palavra := range "PALAVRA" {
		fmt.Println(indice, string(palavra))
	}

	usuario := map[string]string{
		"nome":      "Leonardo",
		"sobrenome": "silva",
	}

	for chave, valor := range usuario {
		fmt.Println(chave, valor)
	}

	for {

	}

}
