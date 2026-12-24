/*
Calcule (8 + 2) * 3 - 10 / 2 e imprima, considerando a ordem das operações e o efeito dos parênteses.
*/

package main

import "fmt"

func main() {
	soma := 8 + 2 // Os parênteses determinam que a soma seja feita primeiro.
	produto := soma * 3
	divisao := 10 / 2
	resultado := produto - divisao

	fmt.Println(resultado) // Saída esperada: 25
}
