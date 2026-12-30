package main

import "fmt"

func main() {
	categoria := "urgente"
	switch categoria {
	case "urgente":
		fmt.Println("Fila prioritária")
		// Continua de propósito; fallthrough não testa o próximo valor do case.
		fallthrough
	case "atendimento":
		fmt.Println("Encaminhar à equipe")
	default:
		fmt.Println("Fila comum")
	}
}
