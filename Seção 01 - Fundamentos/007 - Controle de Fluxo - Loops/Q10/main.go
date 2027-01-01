package main

/*
Uma grade de inspeção tem 3 fileiras e 2 posições em cada uma. Use dois loops aninhados para imprimir identificadores no formato “F1-P1”, deixando cada fileira em sua própria linha.
*/

import "fmt"

func main() {
	for fileira := 1; fileira <= 3; fileira++ {
		for posicao := 1; posicao <= 2; posicao++ {
			fmt.Printf("F%d-P%d ", fileira, posicao)
		}
		// Uma nova linha finaliza a grade de cada fileira.
		fmt.Println()
	}
}
