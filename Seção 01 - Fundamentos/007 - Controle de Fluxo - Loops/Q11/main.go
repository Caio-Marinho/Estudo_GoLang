package main

/*
Percorra os valores de 1 a 10. Com if/else, conte quantos são pares e quantos são ímpares usando o resto da divisão por 2. Imprima as duas contagens depois do loop.
*/

import "fmt"

func main() {
	pares := 0
	impares := 0

	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			pares++
		} else {
			// Caso contrário, o número é ímpar.
			impares++
		}
	}

	fmt.Printf("Pares: %d\n", pares)
	fmt.Printf("Ímpares: %d\n", impares)
}
