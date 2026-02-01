package main

import (
	"fmt"
	"time"
)

func main() {
	go escrever("Hola, que tal?")
	escrever("Programando em Go")
}

func escrever(texto string) {
	for {
		fmt.Println(texto)
		time.Sleep(time.Second)
	}
}
