/*
Uma boia oceânica tem código "Maré-8", registrou 6 medições, temperatura 21.7 e está ativa. Guarde os dados em variáveis e imprima duas linhas formatadas com %s, %d, %.1f e %t, cada uma terminando em \n.
*/

package main

import "fmt"

func main() {
	// Preparando os dados e exibindo o resultado pedido no enunciado.
	var boia string = "Maré-8"
	var temperatura float64 = 21.7
	var medições int = 6
	var ativa bool = true

	fmt.Printf("Boia: %s\n", boia)                                                           // Imprime o código da boia
	fmt.Printf("Medições: %d, Temperatura: %.1f, Ativa: %t\n", medições, temperatura, ativa) // Imprime os valores formatados
}
