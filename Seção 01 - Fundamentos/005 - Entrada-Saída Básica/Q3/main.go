/*
Declare o nome de um rover, sua distância 1250, uma velocidade 4.25 e a condição de conexão true. Imprima o tipo de cada variável usando %T.
*/
package main

import "fmt"

func main() {
	// Declarando os dados do rover com tipos diferentes.
	var nome string = "Curiosity"
	var distancia int = 1250
	var velocidade float64 = 4.25
	var conectado bool = true

	// Exibindo o tipo de cada variável.

	fmt.Printf("Tipo de nome: %T\n", nome)
	fmt.Printf("Tipo de distancia: %T\n", distancia)
	fmt.Printf("Tipo de velocidade: %T\n", velocidade)
	fmt.Printf("Tipo de conectado: %T\n", conectado)
}
