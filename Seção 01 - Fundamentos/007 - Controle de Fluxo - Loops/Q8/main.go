package main

/*
Uma calibração começa em 5 e aumenta 3 pontos por rodada. Use for somente com condição para imprimir os valores enquanto forem menores que 15; atualize o contador dentro do bloco.
*/

import "fmt"

func main() {
	calibracao := 5

	// O contador é atualizado dentro do loop para que a condição termine.
	for calibracao < 15 {
		fmt.Printf("Calibração: %d\n", calibracao)
		calibracao += 3
	}
}
