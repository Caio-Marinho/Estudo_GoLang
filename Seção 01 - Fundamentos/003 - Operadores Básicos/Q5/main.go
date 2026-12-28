/*
Calcule (8 + 2) * 3 - 10 / 2 e imprima, considerando a ordem das operações e o efeito dos parênteses.
*/

package main

import "fmt"

func main() {
	// Resolve primeiro a soma entre parênteses e a divisão.
	soma := 8 + 2 // Os parênteses determinam que a soma seja feita primeiro.
	produto := soma * 3
	divisao := 10 / 2
	resultado := produto - divisao

	// Subtrai os resultados intermediários e mostra o valor final.
	fmt.Println(resultado) // Saída esperada: 25
}
