package main

/*
Leia três leituras inteiras de um sensor usando um loop. Conte quantas são maiores ou iguais a 20 e imprima essa contagem depois da última leitura.
*/

import "fmt"

func main() {
	contagem := 0

	for i := 1; i <= 3; i++ {
		var leitura int
		fmt.Printf("Digite a leitura %d: ", i)
		fmt.Scan(&leitura)

		if leitura >= 20 {
			// A leitura atende ao limite informado pelo exercício.
			contagem++
		}
	}

	fmt.Printf("Número de leituras maiores ou iguais a 20: %d\n", contagem)
}
