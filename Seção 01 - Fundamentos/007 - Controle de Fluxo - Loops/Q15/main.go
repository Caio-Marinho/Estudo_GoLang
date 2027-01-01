package main

/*
Leia um número inteiro que informa quantos registros serão processados. Depois, leia cada valor inteiro dentro de um loop. Ignore valores zero com continue, some os demais e use break assim que a soma alcançar pelo menos 30. No fim, imprima a soma e indique com if/else se a meta foi atingida. Não use outro tipo de loop.
*/

import "fmt"

func main() {
	var n int
	var soma int

	fmt.Print("Digite o número de registros: ")
	fmt.Scan(&n)

	for i := 1; i <= n; i++ {
		var valor int
		fmt.Printf("Digite o valor %d: ", i)
		fmt.Scan(&valor)

		if valor == 0 {
			// Zero não deve alterar a soma, então a iteração é ignorada.
			continue
		}

		soma += valor

		if soma >= 30 {
			// Ao atingir a meta, o processamento é encerrado antecipadamente.
			break
		}
	}

	fmt.Printf("Soma final: %d\n", soma)
	if soma >= 30 {

		fmt.Println("Meta atingida!")
	} else {
		fmt.Println("Meta não atingida.")
	}
}
