package main

import "fmt"

func generica(interf interface{}) {
	fmt.Println(interf)
}

func main() {
	generica(1)
	generica("STRING")
	generica(true)

	fmt.Println(1, "HI", false, float32(123))

}
