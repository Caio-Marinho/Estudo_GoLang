/*
Um depósito lunar tem limite constante de 40 kg. Calcule com + o peso de três caixas (12, 15 e 9 kg) e imprima se o carregamento ficou abaixo do limite e se alcançou exatamente 36 kg.
*/

package main

import "fmt"

func main() {
	const limite int = 40
	var pesoCaixa float64 = 12
	pesoCaixa += 15 // adiciona 15 ao peso da caixa
	pesoCaixa += 9 // adiciona 9 ao peso da caixa
	var atingiuLimite bool = pesoCaixa >= float64(limite) // compara o peso da caixa com o limite
	var atingiu36 bool = pesoCaixa >= 36 // compara o peso da caixa com 36

	fmt.Println("Peso final da caixa:", pesoCaixa) // Saida: 36
	fmt.Println("Atingiu o limite de 40?", atingiuLimite) // saida: false
	fmt.Println("Atingiu 36?", atingiu36) // saida: true
}