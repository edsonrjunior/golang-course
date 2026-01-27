package main

import "fmt"

type usuario struct {
	nome  string
	idade uint8
}

func (u usuario) salvar() {
	fmt.Printf("Salvando os dados do usuário %s no banco de dados\n", u.nome)
}

func (u usuario) isMaiorDeIdade() bool {
	return u.idade >= 18
}

func (u *usuario) incrementarIdade() {
	u.idade++
}

func main() {
	usuario1 := usuario{"edson", 35}
	usuario1.salvar()

	usuario2 := usuario{"Davi", 17}
	fmt.Println(usuario2.isMaiorDeIdade())

	fmt.Println(usuario2.idade)
	usuario2.incrementarIdade()
	fmt.Println(usuario2.idade)
}
