/*
Leia a quantidade de sensores ativos e a capacidade total da estação (maior que zero). Calcule o percentual de ocupação usando float64, imprima com uma casa decimal e %%, e mostre se os sensores ativos não ultrapassam a capacidade.
*/

package main

import "fmt"

func main() {
	var sensoresAtivos int
	var capacidadeTotal int

	fmt.Print("Digite a quantidade de sensores ativos: ")
	fmt.Scanln(&sensoresAtivos)

	fmt.Print("Digite a capacidade total da estação (maior que zero): ")
	fmt.Scanln(&capacidadeTotal)

	// Calculando o percentual de ocupação
	percentualOcupacao := (float64(sensoresAtivos) / float64(capacidadeTotal)) * 100

	// Verificando se os sensores ativos não ultrapassam a capacidade
	ocupacaoValida := sensoresAtivos <= capacidadeTotal

	fmt.Printf("Percentual de ocupação: %.1f%%\n", percentualOcupacao)
	fmt.Printf("Sensores ativos não ultrapassam a capacidade: %t\n", ocupacaoValida)
}
