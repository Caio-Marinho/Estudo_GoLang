/*
Um sensor registra 18.5 °C em uma variável float32, conforme o tipo estudado. Compare a leitura com o limite 20.0 e combine com a condição de ventilação ligada usando &&; imprima o estado calculado.
*/

package main

import "fmt"

func main() {
	var temperatura float32 = 18.5 // define a temperatura registrada pelo sensor
	var limite float32 = 20.0 // define o limite de temperatura
	var ventilacaoLigada bool = true // define se a ventilação está ligada

	var estadoCalculado bool = (temperatura < limite) && ventilacaoLigada // combina as condições com &&

	fmt.Println("Temperatura registrada:", temperatura) // Saida: 18.5
	fmt.Println("Estado calculado:", estadoCalculado) // saida: true
}