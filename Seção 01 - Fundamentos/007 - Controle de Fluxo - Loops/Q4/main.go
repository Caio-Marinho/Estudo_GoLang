package main

/*
Uma turbina testa estágios de 1 a 8. Calcule a pressão como `10 + estágio*3`; ao atingir 22, imprima o estágio e encerre com break. Depois do loop, imprima “Teste encerrado”.
*/

import "fmt"

func main() {
	for estagio := 1; estagio <= 8; estagio++ {
		pressao := 10 + estagio*3

		if pressao >= 22 {
			// break encerra o loop assim que a condição é atendida.
			fmt.Printf("Estágio: %d\n", estagio)
			break
		}
	}

	fmt.Println("Teste encerrado")
}
