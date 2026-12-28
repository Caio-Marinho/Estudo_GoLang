/*
Leia o nível de oxigênio como float64 e uma bool indicando se a válvula está aberta. Calcule se o nível é maior ou igual a 18 e combine isso com a válvula usando &&; imprima a leitura com uma casa decimal e a decisão bool.
*/

package main

import "fmt"

func main() {
	var nivelOxigenio float64
	var valvulaAberta bool

	fmt.Print("Digite o nível de oxigênio: ")
	fmt.Scanln(&nivelOxigenio)

	fmt.Print("A válvula está aberta? (true/false): ")
	fmt.Scanln(&valvulaAberta)

	// Calculando se o nível de oxigênio é maior ou igual a 18 e combinando com a válvula
	decisao := (nivelOxigenio >= 18) && valvulaAberta

	fmt.Printf("Nível de oxigênio: %.1f\n", nivelOxigenio)
	fmt.Printf("Decisão (nível >= 18 e válvula aberta): %t\n", decisao)
}
