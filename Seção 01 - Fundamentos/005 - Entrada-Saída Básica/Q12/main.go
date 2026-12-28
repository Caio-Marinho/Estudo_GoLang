/*
Leia um código e uma contagem de mensagens. Aumente a contagem em 2 com +=, depois imprima o código, a contagem e se ela excede 10. Mostre também o tipo da contagem.
*/

package main

import "fmt"

func main() {
	var codigo string
	var contagem int

	fmt.Print("Digite o código: ")
	fmt.Scanln(&codigo)

	fmt.Print("Digite a contagem de mensagens: ")
	fmt.Scanln(&contagem)

	// Aumentando a contagem em 2 com +=
	contagem += 2

	// Verificando se a contagem excede 10
	excedeDez := contagem > 10

	fmt.Printf("Código: %s\n", codigo)
	fmt.Printf("Contagem: %d\n", contagem)
	fmt.Printf("Excede 10: %t\n", excedeDez)
	fmt.Printf("Tipo da contagem: %T\n", contagem)
}
