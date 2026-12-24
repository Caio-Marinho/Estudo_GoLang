/*
Comece com pontos 10, some 5 com atribuição composta, multiplique por 2 com composta, tire 4 e imprima.
*/

package main

import "fmt"

func main() {
	pontos := 10
	pontos += 5
	pontos *= 2
	pontos -= 4

	fmt.Println("Valor final de pontos:", pontos) // Saída esperada: 26
}
