/*
Comece com vidas 3, decremente uma vez, incremente duas e imprima, explicando no comentário por que o resultado é esse.
*/

package main

import "fmt"

func main() {
	// Aplica um decremento e dois incrementos às vidas.
	vidas := 3
	vidas--
	vidas++
	vidas++

	// Exibe o total e explica como chegou ao resultado.
	fmt.Println("Valor final de vidas:", vidas) // Saída esperada: 4; começa em 3, diminui para 2 e aumenta duas vezes até 4.
}
