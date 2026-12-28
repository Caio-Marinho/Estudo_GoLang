/*
Um elevador de carga pode partir somente quando a massa calculada (7 + 8 + 9 kg) não passa de 25 kg e a trava de segurança está confirmada. Guarde as comparações em bool e combine com &&.
*/

package main

import "fmt"

func main() {
	var massaCalculada float64 = 7 + 8 + 9 // calcula a massa total
	var limite float64 = 25 // define o limite de massa
	var travaSeguranca bool = true // define se a trava de segurança está confirmada

	var podePartir bool = (massaCalculada <= limite) && travaSeguranca // combina as comparações com &&

	fmt.Println("Massa calculada:", massaCalculada) // Saida: 24
	fmt.Println("Pode partir?", podePartir) // saida: true
}