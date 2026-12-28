/*
Na central de missão, leia o código da nave, dois inteiros de suprimentos, uma leitura decimal de energia, dois bool para a disponibilidade da antena principal e da antena reserva, e um bool para o alarme. Some os suprimentos, calcule a sobra em grupos de 5 com %, compare se há pelo menos 20 unidades e se a energia é maior ou igual a 15. Combine essas condições com (antenaPrincipal || antenaReserva) e !alarmeAtivo. Imprima valores, tipos e resultados com fmt.Printf e fmt.Println; inclua comentários nas etapas. Não use if nem laços.
*/

package main

import "fmt"

func main() {
	var codigoNave string
	var suprimentos1, suprimentos2 int
	var energia float64
	var antenaPrincipal, antenaReserva, alarmeAtivo bool

	// Leitura dos dados
	fmt.Print("Digite o código da nave: ")
	fmt.Scanln(&codigoNave)

	fmt.Print("Digite a quantidade de suprimentos 1: ")
	fmt.Scanln(&suprimentos1)

	fmt.Print("Digite a quantidade de suprimentos 2: ")
	fmt.Scanln(&suprimentos2)

	fmt.Print("Digite a leitura de energia: ")
	fmt.Scanln(&energia)

	fmt.Print("A antena principal está disponível? (true/false): ")
	fmt.Scanln(&antenaPrincipal)

	fmt.Print("A antena reserva está disponível? (true/false): ")
	fmt.Scanln(&antenaReserva)

	fmt.Print("O alarme está ativo? (true/false): ")
	fmt.Scanln(&alarmeAtivo)

	// Somando os suprimentos
	totalSuprimentos := suprimentos1 + suprimentos2

	// Calculando a sobra em grupos de 5
	sobra := totalSuprimentos % 5

	// Comparando se há pelo menos 20 unidades de suprimentos
	suprimentosSuficientes := totalSuprimentos >= 20

	// Comparando se a energia é maior ou igual a 15
	energiaSuficiente := energia >= 15

	// Combinando as condições das antenas e do alarme
	condicaoAntenas := antenaPrincipal || antenaReserva
	condicaoFinal := condicaoAntenas && !alarmeAtivo && suprimentosSuficientes && energiaSuficiente

	// Imprimindo os resultados
	fmt.Printf("Código da nave: %s\n", codigoNave)
	fmt.Printf("Total de suprimentos: %d\n", totalSuprimentos)
	fmt.Printf("Sobra em grupos de 5: %d\n", sobra)
	fmt.Printf("Suprimentos suficientes (>= 20): %t\n", suprimentosSuficientes)
	fmt.Printf("Energia suficiente (>= 15): %t\n", energiaSuficiente)
	fmt.Printf("Antena principal ou reserva disponível: %t\n", condicaoAntenas)
	fmt.Printf("Alarme ativo: %t\n", alarmeAtivo)
	fmt.Printf("Condição final para operação segura: %t\n", condicaoFinal)
}
