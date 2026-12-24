/*
Comece com vidas 3, decremente uma vez, incremente duas e imprima, explicando no comentário por que o resultado é esse.
*/

package main

import "fmt"

func main() {
	vidas := 3
	vidas--
	vidas++
	vidas++

	fmt.Println("Valor final de vidas:", vidas) // Saída esperada: 4; começa em 3, diminui para 2 e aumenta duas vezes até 4.
}
