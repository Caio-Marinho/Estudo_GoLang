/*Instruções: sem olhar os exemplos, monte o programa do zero que cadastre uma pessoa e mostre a ficha dela: saudação, nome, sobrenome, idade, altura e se ela está aprendendo Go. No meio do código, troque o nome por outro e só depois imprima tudo, cada informação em sua linha. Pense em quais variáveis são string, int, float e bool, quais declarar com var e quais com :=, e o que acontece se imprimir antes da troca. Saída esperada em 6 linhas, na ordem da ficha.*/
package main

import "fmt"

func main(){
	var saudacao string = "Olá"
	nome := "João"
	sobrenome := "Silva"
	idade := 30
	altura := 1.75
	var aprendendoGo bool = true

	// Imprime a ficha da pessoa
	fmt.Println(saudacao,nome,sobrenome,idade,altura,aprendendoGo)

	// Troca o nome por outro
	nome = "Maria"

	// Imprime a ficha da pessoa
	fmt.Println(saudacao)
	fmt.Println(nome)
	fmt.Println(sobrenome)
	fmt.Println(idade)
	fmt.Println(altura)
	fmt.Println(aprendendoGo)
}
