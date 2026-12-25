/*
Divida 100 reais igualmente entre 3 pessoas usando float e imprima quanto cada uma recebe como número inteiro. Depois, calcule o resto inteiro de 100 por 3 com módulo e imprima.
*/

package main

import "fmt"

func main() {
	// Guarda o total e a quantidade de pessoas.
	total := 100.0
	pessoas := 3.0

	// Calcula a divisão decimal e o resto da divisão inteira.
	valorPorPessoa := total / pessoas
	resto := int(total) % int(pessoas)

	// Exibe a parte inteira por pessoa e o resto.
	fmt.Println("Cada pessoa recebe:", int(valorPorPessoa))      // A divisão resulta em 33,333..., então a parte inteira é 33.
	fmt.Println("Resto da divisão inteira de 100 por 3:", resto) // 3 * 33 = 99, então sobra 1.
}
