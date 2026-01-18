package main

import (
	"fmt"
)

func main() {

	usuario := map[string]string{
		"nome":      "pedro",
		"sobrenome": "silva",
	}

	usuario2 := map[int]string{
		1: "edson",
		2: "talita",
	}

	fmt.Println(usuario2[1])

	fmt.Println(usuario["nome"])

	usuario3 := map[string]map[string]string{
		"nome": {
			"primeiro": "joao",
			"segundo":  "maria",
		},
		"curso": {
			"nome":   "engenharia",
			"campus": "mackenzie consolacao",
		},
	}

	fmt.Println(usuario3)

	delete(usuario3, "nome")
	fmt.Println(usuario3)

	usuario3["signo"] = map[string]string{
		"gemeos": "janeiro",
	}

	fmt.Println(usuario3)

}
