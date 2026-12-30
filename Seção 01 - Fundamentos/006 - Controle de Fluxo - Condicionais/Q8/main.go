package main

import "fmt"

func main() {
	// Cada case testa uma faixa de horário.
	hora := 22
	switch {
	case hora >= 5 && hora < 12:
		fmt.Println("Manhã")
	case hora >= 12 && hora < 18:
		fmt.Println("Tarde")
	default:
		fmt.Println("Noite")
	}
}
