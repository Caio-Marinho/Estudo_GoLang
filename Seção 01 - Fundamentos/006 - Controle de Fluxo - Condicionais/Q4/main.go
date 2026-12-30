package main

import "fmt"

func main() {
	// O estado criado no if sombreia o estado externo só no bloco.
	estado := "aguardando"
	if estado := "aprovado"; estado == "aprovado" {
		fmt.Println("Dentro:", estado)
	}
	fmt.Println("Fora:", estado)
}
