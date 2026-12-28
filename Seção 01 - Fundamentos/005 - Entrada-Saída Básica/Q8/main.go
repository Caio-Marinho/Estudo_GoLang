/*
Leia a quantidade de cartões e a capacidade por pacote. Calcule pacotes completos com divisão inteira e sobras com módulo; imprima também se sobrou algum cartão usando != 0.
*/

package main

import "fmt"

func main() {
	var quantidadeCartoes int
	var capacidadePacote int

	fmt.Print("Digite a quantidade de cartões: ")
	fmt.Scanln(&quantidadeCartoes)

	fmt.Print("Digite a capacidade por pacote: ")
	fmt.Scanln(&capacidadePacote)

	// Calculando pacotes completos e sobras
	pacotesCompletos := quantidadeCartoes / capacidadePacote
	sobras := quantidadeCartoes % capacidadePacote

	// Verificando se sobrou algum cartão
	sobrouAlgum := sobras != 0

	fmt.Printf("Pacotes completos: %d\n", pacotesCompletos)
	fmt.Printf("Sobras: %d\n", sobras)
	fmt.Printf("Sobrou algum cartão: %t\n", sobrouAlgum)
}
