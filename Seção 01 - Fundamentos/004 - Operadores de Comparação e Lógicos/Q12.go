/*
Uma central calcula a prioridade como 2 + 3 * 4. Imprima a expressão e compare com 20; depois use parênteses em (2 + 3) * 4 e compare novamente. Registre em comentário por que os resultados mudam.
*/

package main

import "fmt"

func main() {
	var prioridade1 int = 2 + 3 * 4 // calcula a prioridade sem parênteses
	var prioridade2 int = (2 + 3) * 4 // calcula a prioridade com parênteses

	var comparacao1 bool = prioridade1 == 20 // compara a primeira prioridade com 20
	var comparacao2 bool = prioridade2 == 20 // compara a segunda prioridade com 20

	fmt.Println("Prioridade sem parênteses:", prioridade1) // Saida: 14
	fmt.Println("Comparação com 20:", comparacao1) // saida: false

	fmt.Println("Prioridade com parênteses:", prioridade2) // Saida: 20
	fmt.Println("Comparação com 20:", comparacao2) // saida: true

	// Os resultados mudam porque a ordem das operações é diferente. Sem parênteses, a multiplicação é feita antes da adição, resultando em 2 + (3 * 4) = 2 + 12 = 14. Com parênteses, a adição é feita primeiro, resultando em (2 + 3) * 4 = 5 * 4 = 20.
}