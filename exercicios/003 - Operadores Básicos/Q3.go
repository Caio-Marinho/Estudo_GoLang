/*
Comece com pontos 10, some 5 com atribuição composta, multiplique por 2 com composta, tire 4 e imprima.
*/

package main

import "fmt"

func main() {
	// Atualiza os pontos em etapas usando atribuição composta.
	pontos := 10
	pontos += 5
	pontos *= 2
	pontos -= 4

	// Exibe a pontuação depois das operações.
	fmt.Println("Valor final de pontos:", pontos) // Saída esperada: 26
}
