package main

import (
	"fmt"
)

func main() {
	var variavel1 string = "variável 1"
	variavel2 := "variável 2"

	fmt.Println(variavel1)
	fmt.Println(variavel2)

	var (
		variavel3 string = "a"
		variavel4 string = "b"
	)

	fmt.Println(variavel3, variavel4)

	variavel5, variavel6 := "variavel5", "variável6"
	fmt.Println(variavel5, variavel6)

	const constante1 string = "constante1"

	variavel5, variavel6 = variavel6, variavel5
	fmt.Println(variavel5, variavel6)
}
