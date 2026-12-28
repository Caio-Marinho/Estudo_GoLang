/*
Uma bateria tem fração de carga 0.836. Imprima o valor com %v, depois a carga como percentual com uma casa decimal e %% e, por fim, com duas casas decimais sem convertê-la em percentual.
*/

package main

import "fmt"

func main() {
	// Preparando os dados e exibindo o resultado pedido no enunciado.
	var carga float64 = 0.836

	fmt.Printf("Carga: %v\n", carga)                           // Imprime o valor da carga com %v
	fmt.Printf("Carga percentual: %.1f%%\n", carga*100)        // Imprime a carga como percentual com uma casa decimal e %%
	fmt.Printf("Carga com duas casas decimais: %.2f\n", carga) // Imprime a carga com duas casas decimais sem convertê-la em percentual
}
