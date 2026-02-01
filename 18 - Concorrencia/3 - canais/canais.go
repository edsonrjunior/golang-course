package main

import (
	"fmt"
	"time"
)

func main() {
	canal := make(chan string)        // canal de comunicação que envia e recebe dados do tipo String
	go escrever("Olá, mundo!", canal) // inicia executar o método

	fmt.Println("Depois da função escrever começar a ser executada.")

	for mensagem := range canal { //Enquanto o canal tiver mensagem e estiver aberto.
		fmt.Println(mensagem)
	}

	fmt.Println("Fim do programa")

}

func escrever(texto string, canal chan string) {
	for i := 0; i < 5; i++ {
		canal <- texto // passa o valor do texto para o canal. Seta em direção do canal
		time.Sleep(time.Second)
	}

	close(canal) // fecha o canal após 5 execuções
}
