/*
Salário de 3000 com aumento de 10% usando atribuição composta; depois, tire 200 de imposto e imprima.
*/

package main

import "fmt"

func main() {
	// Calcula o aumento e atualiza o salário em seguida.
	salario := 3000.0
	aumento := salario * 0.10
	salario += aumento
	salario -= 200

	// Exibe o salário depois do aumento e do desconto do imposto.
	fmt.Println("Salário após aumento e imposto:", salario)
}
