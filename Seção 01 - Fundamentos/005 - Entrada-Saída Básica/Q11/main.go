/*
Leia duas condições bool: sensorLivre e autorizacaoManual. Calcule sensorLivre || autorizacaoManual e também !sensorLivre. Imprima os estados com %t e uma frase curta com fmt.Println, sem uso de if.
*/

package main

import "fmt"

func main() {
	var sensorLivre bool
	var autorizacaoManual bool

	fmt.Print("Digite o estado do sensor (true/false): ")
	fmt.Scanln(&sensorLivre)

	fmt.Print("Digite o estado da autorização manual (true/false): ")
	fmt.Scanln(&autorizacaoManual)

	// Calculando as condições
	condicao1 := sensorLivre || autorizacaoManual
	condicao2 := !sensorLivre

	fmt.Printf("Resultado de sensorLivre || autorizacaoManual: %t\n", condicao1)
	fmt.Printf("Resultado de !sensorLivre: %t\n", condicao2)
	fmt.Println("O sensor está livre ou autorizado manualmente:", condicao1)
	fmt.Println("O sensor não está livre:", condicao2)
}
