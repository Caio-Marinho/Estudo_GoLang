package main

import "fmt"

func main() {
	// Guarda a leitura e verifica o limite mínimo.
	umidade := 18
	if umidade >= 15 {
		fmt.Println("Umidade suficiente")
	}
	fmt.Println("Fim da leitura")
}
