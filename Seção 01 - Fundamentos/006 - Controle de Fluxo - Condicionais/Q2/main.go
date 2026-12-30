package main

import "fmt"

func main() {
	// A condição escolhe uma das duas mensagens.
	portaFechada := true
	if portaFechada {
		fmt.Println("Ciclo protegido")
	} else {
		fmt.Println("Fechar a porta")
	}
}
