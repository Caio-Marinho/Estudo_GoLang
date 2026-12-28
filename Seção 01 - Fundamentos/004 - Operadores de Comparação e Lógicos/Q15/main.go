/*
Na missão final, uma cápsula tem 23 kits para organizar em caixas de 5. Use uma constante para a capacidade, calcule caixas completas e sobras com / e %, atualize com += a quantidade de kits extras recebidos (2), e avalie se há sobra e se o estoque final é suficiente para uma equipe de 24 pessoas. Combine a disponibilidade com (antenaPrincipal || antenaReserva) e !alarmeAtivo; imprima todas as contas e condições com fmt.Println e explique as variáveis com comentários. Não use if nem laços.
*/

package main

import "fmt"

func main() {
	const capacidadeCaixa int = 5 // define a capacidade de cada caixa
	var kits int = 23 // define a quantidade inicial de kits
	var caixasCompletas int = kits / capacidadeCaixa // calcula o número de caixas completas
	var sobraKits int = kits % capacidadeCaixa // calcula a sobra de kits

	kits += 2 // atualiza a quantidade de kits com os extras recebidos
	caixasCompletas = kits / capacidadeCaixa // recalcula o número de caixas completas após receber os extras
	sobraKits = kits % capacidadeCaixa // recalcula a sobra de kits após receber os extras

	var equipe int = 24 // define o tamanho da equipe
	var estoqueSuficiente bool = kits >= equipe // verifica se o estoque final é suficiente para a equipe
	
	var antenaPrincipal bool = true // define se a antena principal está disponível
	var antenaReserva bool = false // define se a antena reserva está disponível
	var alarmeAtivo bool = false // define se o alarme está ativo

	var disponibilidade bool = (antenaPrincipal || antenaReserva) && !alarmeAtivo // combina a disponibilidade das antenas com o estado do alarme

	fmt.Println("Capacidade de cada caixa:", capacidadeCaixa) // Saida: 5
	fmt.Println("Quantidade inicial de kits:", 23) // Saida: 23
	fmt.Println("Caixas completas inicialmente:", 4) // Saida: 4
	fmt.Println("Sobra de kits inicialmente:", 3) // Saida: 3
	fmt.Println("Quantidade de kits após receber extras:", kits) // Saida: 25
	fmt.Println("Caixas completas após receber extras:", caixasCompletas) // Saida: 5
	fmt.Println("Sobra de kits após receber extras:", sobraKits) // Saida: 0
	fmt.Println("Estoque suficiente para a equipe de", equipe, "pessoas?", estoqueSuficiente) // Saida: true
	fmt.Println("Disponibilidade das antenas e alarme:", disponibilidade) // Saida: true
}