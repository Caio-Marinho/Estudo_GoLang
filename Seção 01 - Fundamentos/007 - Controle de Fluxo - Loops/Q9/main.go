package main

/*
Um scanner verifica compartimentos de 1 a 12. Use continue para ignorar os compartimentos múltiplos de 4; para os outros, imprima “Verificando compartimento X”.
*/

import "fmt"

func main() {
	for compartimento := 1; compartimento <= 12; compartimento++ {
		// O módulo identifica os compartimentos múltiplos de quatro.
		if compartimento%4 == 0 {
			continue
		}
		fmt.Printf("Verificando compartimento %d\n", compartimento)
	}
}
