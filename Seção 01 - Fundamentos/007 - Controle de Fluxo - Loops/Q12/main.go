package main

/*
A bateria começa com 4 unidades e recebe 3 por ciclo. Use um loop com condição para atualizar a carga; quando chegar a pelo menos 13, imprima a carga e use break. Imprima “Carga suficiente” depois do loop.
*/

import "fmt"

func main() {
	carga := 4

	for carga < 13 {
		carga += 3

		if carga >= 13 {
			fmt.Println(carga)
			// A carga chegou à meta; não é necessário continuar o loop.
			break
		}
	}

	fmt.Println("Carga suficiente")
}
