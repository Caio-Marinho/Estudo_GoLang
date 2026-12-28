/*
Um carrinho autônomo pode avançar se o sensor frontal não detecta obstáculo ou se o operador ativou o controle manual, mas a carga precisa ser de pelo menos 30%. Calcule e imprima o resultado com parênteses explícitos.
*/

package main

import "fmt"

func main() {
	var sensorFrontal bool = false // sensor frontal não detecta obstáculo
	var controleManual bool = true // operador ativou o controle manual
	var carga float64 = 35 // carga do carrinho em porcentagem

	var podeAvancar bool = (sensorFrontal || controleManual) && (carga >= 30) // combina as condições com parênteses explícitos

	fmt.Println("Sensor frontal detecta obstáculo?", sensorFrontal) // Saida: false
	fmt.Println("Controle manual ativado?", controleManual) // saida: true
	fmt.Println("Carga do carrinho:", carga, "%") // saida: 35%
	fmt.Println("Pode avançar?", podeAvancar) // saida: true
}	