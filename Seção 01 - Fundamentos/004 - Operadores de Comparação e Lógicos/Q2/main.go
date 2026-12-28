/*
Uma sonda começa com carga inicial zero. Some 18 unidades captadas e subtraia 5 usadas no aquecimento. Imprima a carga final e se ela é maior ou igual à reserva de 12 unidades.
*/

package main

import "fmt"

func main(){
	var cargaInicial float64 // carga inicial é 0 portanto não precisa ser inicializada explicitamente
	var unidadesCaptadas float64 = 18
	var unidadesUsadas float64 = 5
	var reserva float64 = 12

	var cargaFinal float64 = cargaInicial + unidadesCaptadas - unidadesUsadas
	var atingiuReserva bool = cargaFinal >= reserva // compara a carga final com a reserva

	fmt.Println("Carga final da sonda:", cargaFinal) // Saida: 13
	fmt.Println("Atingiu a reserva de 12 unidades?", atingiuReserva) // saida: true
}