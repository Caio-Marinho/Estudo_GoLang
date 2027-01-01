package main

/*
Uma estação possui 2 setores e 4 canais em cada setor. Use loops aninhados para imprimir “Setor X, canal Y”, deixando os canais de cada setor na mesma linha.
*/

import "fmt"

func main() {
	for setor := 1; setor <= 2; setor++ {
		for canal := 1; canal <= 4; canal++ {
			fmt.Printf("Setor %d, Canal %d\t", setor, canal)
		}
		// A nova linha separa os setores depois dos canais internos.
		fmt.Println()
	}
}
