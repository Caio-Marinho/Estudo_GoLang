package main

import "fmt"

func main() {
	// Testa as faixas da maior para a menor.
	pontos := 74
	if pontos >= 90 {
		fmt.Println("Faixa: ouro")
	} else if pontos >= 70 {
		fmt.Println("Faixa: prata")
	} else if pontos >= 40 {
		fmt.Println("Faixa: bronze")
	} else {
		fmt.Println("Faixa: revisar")
	}
}
