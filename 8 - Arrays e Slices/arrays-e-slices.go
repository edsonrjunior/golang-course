package main

import (
	"fmt"
	"reflect"
)

func main() {
	fmt.Println("Arrays e slices")

	var array1 [5]string
	array1[0] = "E"
	fmt.Println(array1)

	var array2 = [5]string{"Posicao 0", "Posicao 1", "Posicao 2", "Posicao 3", "Posicao 4"}
	fmt.Println(array2)

	var array3 = [...]string{"Edson", "Raimundo", "Junior"}
	fmt.Println(array3)

	var slice = []string{"Hoje", "estou", "estudando", "Golang"}
	fmt.Println(slice)

	fmt.Println(reflect.TypeOf(slice))
	fmt.Println(reflect.TypeOf(array3))

	slice = append(slice, "Java is the best") // O appende add o novo valor e retorna um novo slice
	fmt.Println(slice)

	var slice2 = array2[0:2]
	fmt.Println(slice2)

	fmt.Println("*-------------------*")

	//Arrays internos
	slice3 := make([]float32, 10, 11) //10 capacidade - 11 tamanho maximo
	fmt.Println(slice3)

	slice3 = append(slice3, 10)
	slice3 = append(slice3, 11)

	fmt.Println(len(slice3)) //tamanho do slice
	fmt.Println(cap(slice3)) //capacidade do slice

	slice4 := make([]float32, 5) // sem o tamanho, a capacidade máxima é igual ao tamanho
	fmt.Println(slice4)
	fmt.Println(len(slice4))
	fmt.Println(cap(slice4))

	slice4 = append(slice4, 11)
	fmt.Println(len(slice4))
	fmt.Println(cap(slice4))
}
