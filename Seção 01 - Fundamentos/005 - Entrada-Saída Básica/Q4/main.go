/*
Peça ao usuário um código curto de estação e a quantidade de sinais captados. Leia os dois valores com fmt.Scanln e imprima uma linha no formato "Estação <código> captou <quantidade> sinais.".
*/

package main

import "fmt"

func main() {
	var codigo string
	var quantidade int

	// Lendo o código da estação e a quantidade de sinais.
	fmt.Print("Digite o código da estação: ")
	fmt.Scanln(&codigo)

	fmt.Print("Digite a quantidade de sinais captados: ")
	fmt.Scanln(&quantidade)

	// Confirmando os dados recebidos em uma linha formatada.
	fmt.Printf("Estação %s captou %d sinais.\n", codigo, quantidade)
}
