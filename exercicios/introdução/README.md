# Introdução ao Go — lista de exercícios

**Material de referência:** Coddy — *Go — Seção 1: Fundamentos*, Tópico 1: *Introdução ao Go*.

Esta pasta reúne exercícios e anotações baseados nesse tópico. Os enunciados foram organizados para este repositório, os arquivos `.go` contêm as práticas feitas aqui e os exercícios marcados como **extra** foram criados para continuar a fixação fora da plataforma.

## Ponto 1 — O que é Go?

Go é uma linguagem simples, rápida e compilada. Um programa executável começa com `package main` e tem uma função `main`.

```go
package main

import "fmt"

func main() {
	fmt.Println("Welcome to Go!")
}
```

### Desafio

Execute o programa já montado. Não é necessário alterar o código.

### Fixação 1.1

Troque a mensagem para `Welcome to Coddy!` e execute. Altere somente o texto entre aspas.

### Fixação extra 1.2

Troque a mensagem para `Bora aprender Go!` e execute. Altere somente o texto entre aspas.

## Ponto 2 — Hello, World!

`fmt.Println` mostra texto na tela. Go diferencia letras maiúsculas e minúsculas.

### Desafio

Escreva a impressão da saudação clássica `Hello, World!`. Use `fmt.Println`, com `P` maiúsculo.

### Fixação 2.1

Imprima `Hello, Caio!`, seguindo o mesmo modelo e trocando o texto.

### Fixação 2.2

Imprima `Estou aprendendo Go.`. Coloque o texto entre aspas duplas.

### Fixação extra 2.3

Imprima `Boa tarde, Recife!` com `fmt.Println`.

## Ponto 3 — Println

`Println` pode imprimir vários valores separados por espaços e termina a saída com uma quebra de linha.

### Desafio

Complete `fmt.Println(?, ?, ?)` para imprimir `Alex 25 coding`. Strings ficam entre aspas; o número fica sem aspas.

### Fixação 3.1

Complete `fmt.Println(?, ?, ?)` para imprimir `Caio 26 Recife`. Nome e cidade são strings; idade é número.

### Fixação 3.2

Imprima um nome e uma idade na mesma chamada de `fmt.Println`, usando dois argumentos separados por vírgula.

### Fixação extra 3.3

Complete `fmt.Println(?, ?, ?)` para imprimir `Go 2026 Recife`. Use texto, número e texto, separados por vírgulas.

## Ponto 4 — Comentários em Go

`//` inicia um comentário de uma linha. O Go ignora o comentário ao executar o programa.

### Desafio

Faça o programa imprimir somente `Hello, Go!`, comentando a linha de `Goodbye!` sem apagá-la. Coloque `//` no começo da linha.

### Fixação 4.1

Comente a linha que imprime `Bye!` para que o programa imprima somente `Hi!`.

### Fixação 4.2

Escreva, acima da instrução de impressão, um comentário explicando o que o código faz.

### Fixação extra 4.3

Comente a linha que imprime `Tchau!` para que o programa imprima somente `Oi, Go!`.

## Questão desafio do tópico

Sem consultar os exemplos acima, monte um programa do zero que apresente você à turma. Escreva um comentário no topo explicando o que o programa faz; imprima uma saudação com seu nome, depois sua cidade e, por fim, uma frase sobre o que quer aprender em Go. A saída deve ter três linhas, com uma informação em cada linha.

Confira a ordem das linhas, o uso de aspas nos textos e as letras maiúsculas e minúsculas antes de executar.

## Arquivos de prática

- [`desafio.go`](desafio.go): apresentação pessoal usando comentários e `fmt.Println`.
- `intro1.go` a `intro8.go`: exemplos e exercícios de introdução praticados neste módulo.
