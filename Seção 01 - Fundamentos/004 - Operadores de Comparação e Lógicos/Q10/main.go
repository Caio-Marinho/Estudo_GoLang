/*
Um robô de estufa só rega quando o tanque tem mais de 20 ml e (o solo está seco ou o modo de teste está ativo). Use variáveis, comparações e &&/||, então imprima o resultado para 25 ml, solo úmido e teste ativo.
*/

package main

import "fmt"

func main() {
	var tanque float64 = 25 // define a quantidade de água no tanque
	var soloSeco bool = false // define se o solo está seco
	var modoTeste bool = true // define se o modo de teste está ativo

	var podeRegar bool = (tanque > 20) && (soloSeco || modoTeste) // combina as comparações com && e ||

	fmt.Println("Quantidade de água no tanque:", tanque) // Saida: 25
	fmt.Println("Solo seco?", soloSeco) // saida: false
	fmt.Println("Modo de teste ativo?", modoTeste) // saida: true
	fmt.Println("Pode regar?", podeRegar) // saida: true
}