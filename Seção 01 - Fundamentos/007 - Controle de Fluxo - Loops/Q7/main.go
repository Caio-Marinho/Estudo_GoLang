package main

/*
Leia quatro quantidades de pacotes. Use um loop para somar os valores com += e, ao final, imprima o total usando fmt.Printf.
*/

import "fmt"

func main() {
	total := 0

	for i := 0; i < 4; i++ {
		var pacotes int
		fmt.Print("Digite a quantidade de pacotes: ")
		fmt.Scan(&pacotes)
		// Cada valor informado é acumulado no total.
		total += pacotes
	}

	fmt.Printf("Total de pacotes: %d\n", total)
}
