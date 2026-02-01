package main

import (
	"fmt"
	"time"
)

func main() {
	canal := escrever("Meu nome é Edson")

	for i := 0; i < 10; i++ {
		fmt.Println(<-canal)
	}
}

func escrever(texto string) <-chan string {
	canal := make(chan string)

	go func() {

		for {
			canal <- fmt.Sprintf("Recebendo valor: %s ", texto)
			time.Sleep(time.Millisecond * 500)
		}

	}()

	return canal

}
