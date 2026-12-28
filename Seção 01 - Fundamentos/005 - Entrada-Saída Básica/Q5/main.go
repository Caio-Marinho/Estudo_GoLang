/*
Leia dois números inteiros representando pacotes previstos e recebidos. Calcule recebidos menos previstos, compare se o total recebido é pelo menos 12 e imprima os dois inteiros e o resultado bool.
*/

package main

import "fmt"

func main() {
	var pacotesPrevistos int
	var pacotesRecebidos int

	// Lendo as quantidades previstas e recebidas.
	fmt.Print("Digite o número de pacotes previstos: ")
	fmt.Scanln(&pacotesPrevistos)

	fmt.Print("Digite o número de pacotes recebidos: ")
	fmt.Scanln(&pacotesRecebidos)

	// Calculando a diferença e verificando o mínimo recebido.
	diferenca := pacotesRecebidos - pacotesPrevistos
	recebidoSuficiente := pacotesRecebidos >= 12

	fmt.Printf("Pacotes previstos: %d\n", pacotesPrevistos)
	fmt.Printf("Pacotes recebidos: %d\n", pacotesRecebidos)
	fmt.Printf("Diferença (recebidos - previstos): %d\n", diferenca)
	fmt.Printf("Recebido suficiente (>= 12): %t\n", recebidoSuficiente)
}
