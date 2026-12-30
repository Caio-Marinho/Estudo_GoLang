package main

import "fmt"

func main() {
	// Inicializa a variável de resultado antes de preencher um dos caminhos.
	var acao string
	energia := 12
	if energia >= 10 {
		acao = "seguir"
	} else {
		acao = "recarregar"
	}
	fmt.Println(acao)
}
