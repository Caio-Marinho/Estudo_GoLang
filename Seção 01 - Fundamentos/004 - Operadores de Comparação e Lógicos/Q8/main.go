/*
Uma bóia de emergência transmite se o sinal do satélite ou o rádio costeiro está disponível. Defina um deles como indisponível e o outro disponível, combine com || e imprima uma mensagem de estado.
*/

package main

import "fmt"

func main() {
	var sinalSatelite bool = false // sinal do satélite está indisponível
	var sinalRadio bool = true // sinal do rádio costeiro está disponível

	var transmissaoDisponivel bool = sinalSatelite || sinalRadio // combina os sinais com ||

	fmt.Println("Transmissão disponível?", transmissaoDisponivel) // saida: true
}