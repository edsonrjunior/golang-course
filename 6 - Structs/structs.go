package main

import "fmt"

type usuario struct {
	nome     string
	idade    uint8
	endereco endereco
}

type endereco struct {
	logradouro string
	numero     uint8
}

func main() {
	fmt.Print("arquivo struct")

	var u usuario
	u.nome = "Edson"
	u.idade = 34

	fmt.Println(u)

	endereco1 := endereco{"Avenida Paulista", 150}

	usuario2 := usuario{"Luana", 35, endereco1}
	fmt.Println(usuario2)

	usuario3 := usuario{nome: "Talita"}
	fmt.Println(usuario3)

	usuario4 := usuario{idade: 15}
	fmt.Println(usuario4)
}
