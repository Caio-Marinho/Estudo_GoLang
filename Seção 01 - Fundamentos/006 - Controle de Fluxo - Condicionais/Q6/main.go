package main

import "fmt"

func main() {
	// Seleciona a mensagem pelo valor do canal.
	canal := 3
	switch canal {
	case 1, 2:
		fmt.Println("Manutenção")
	case 3:
		fmt.Println("Pesquisa")
	default:
		fmt.Println("Desconhecido")
	}
}
