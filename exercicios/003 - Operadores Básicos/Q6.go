/*
área de um retângulo de base 12 e altura 7, e perímetro do mesmo retângulo, imprima os dois.
*/

package main

import "fmt"

func main() {
	var base int = 12
	var altura int = 7
	var area int = base * altura
	var perimetro int = 2 * (base + altura)
	fmt.Println("Área:", area)
	fmt.Println("Perímetro:", perimetro) // saída: Área: 84, Perímetro: 38
}
