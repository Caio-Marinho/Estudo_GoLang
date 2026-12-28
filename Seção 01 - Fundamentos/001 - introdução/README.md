# Go - Seção 1: Fundamentos

## Tópico 1: Introdução ao Go

### PONTO 1 - O QUE É GO?

Go é uma linguagem simples, rápida e compilada. Todo programa começa com package main e a função main.

```go
package main

import "fmt"

func main() {
    fmt.Println("Welcome to Go!")
}
```

#### DESAFIO

**Instruções:** execute o programa já montado.

**Dica:** não precisa mudar nada, só rodar.

#### FIXAÇÃO 1.1

**Instruções:** troque a mensagem para Welcome to Coddy! e execute.

**Dica:** mexa só no texto entre aspas.

```go
package main

import "fmt"

func main() {
    fmt.Println("Welcome to Go!")
}
```

### PONTO 2 - HELLO WORLD

fmt.Println mostra texto na tela. Go diferencia maiúsculas de minúsculas.

```go
package main

import "fmt"

func main() {
    // TODO: imprima Hello, World!
}
```

#### DESAFIO

**Instruções:** escreva a impressão da saudação clássica.

**Dica:** use fmt.Println com P maiúsculo.

#### FIXAÇÃO 2.1

**Instruções:** imprima Hello, Caio!

**Dica:** mesmo modelo, só muda o texto.

```go
package main

import "fmt"

func main() {
    // TODO: imprima Hello, Caio!
}
```

#### FIXAÇÃO 2.2

**Instruções:** imprima Estou aprendendo Go.

**Dica:** texto entre aspas duplas.

```go
package main

import "fmt"

func main() {
    // TODO: imprima a frase
}
```

### PONTO 3 - PRINTLN

Println imprime vários valores separados por espaço e pula linha.

```go
package main

import "fmt"

func main() {
    fmt.Println(?, ?, ?)
}
```

#### DESAFIO

**Instruções:** complete para sair Alex 25 coding.

**Dica:** texto entre aspas, número sem aspas, separados por vírgula.

#### FIXAÇÃO 3.1

**Instruções:** complete para sair Caio 26 Recife.

**Dica:** nome e cidade são strings, idade é número.

```go
package main

import "fmt"

func main() {
    fmt.Println(?, ?, ?)
}
```

#### FIXAÇÃO 3.2

**Instruções:** imprima nome e idade na mesma chamada.

**Dica:** dois argumentos separados por vírgula.

```go
package main

import "fmt"

func main() {
    fmt.Println(?, ?)
}
```

### PONTO 4 - COMENTÁRIOS EM GO

// comenta uma linha. O Go ignora comentário.

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go!")
    fmt.Println("Goodbye!")
}
```

#### DESAFIO

**Instruções:** faça só sair Hello, Go!, comentando a linha do Goodbye!, sem apagar linhas.

**Dica:** coloque // no começo da linha.

#### FIXAÇÃO 4.1

**Instruções:** comente a linha do Bye! para só sair Hi!

**Dica:** // no começo da linha que não deve sair.

```go
package main

import "fmt"

func main() {
    fmt.Println("Hi!")
    fmt.Println("Bye!")
}
```

#### FIXAÇÃO 4.2

**Instruções:** escreva um comentário acima do código explicando o que ele faz.

**Dica:** comentário começa com //.

```go
package main

import "fmt"

func main() {
    // TODO: seu comentário aqui
    fmt.Println("Go")
}
```

### FIXAÇÃO EXTRA - NÃO TEM NA PLATAFORMA

#### FIXAÇÃO 1.2

**Instruções:** troque a mensagem para Bora aprender Go! e execute.

**Dica:** só o texto entre aspas.

```go
package main

import "fmt"

func main() {
    fmt.Println("Welcome to Go!")
}
```

#### FIXAÇÃO 2.3

**Instruções:** imprima Boa tarde, Recife!

**Dica:** fmt.Println com o texto entre aspas.

```go
package main

import "fmt"

func main() {
    // TODO: imprima a frase
}
```

#### FIXAÇÃO 3.3

**Instruções:** complete para sair Go 2026 Recife.

**Dica:** texto, número, texto, separados por vírgula.

```go
package main

import "fmt"

func main() {
    fmt.Println(?, ?, ?)
}
```

#### FIXAÇÃO 4.3

**Instruções:** comente a linha do Tchau! para só sair Oi, Go!

**Dica:** // no começo da linha que não deve sair.

```go
package main

import "fmt"

func main() {
    fmt.Println("Oi, Go!")
    fmt.Println("Tchau!")
}
```

### QUESTÃO DESAFIO DO TÓPICO

**Instruções:** sem olhar os exemplos acima, monte o programa do zero que apresente você para a turma: comente no topo o que o programa faz, imprima uma saudação com seu nome, depois sua cidade e por fim uma frase dizendo o que você quer aprender em Go. Pense na ordem das linhas, no que é texto e no que precisa de aspas, e confira maiúsculas e minúsculas antes de rodar. Saída esperada em 3 linhas, uma informação por linha.

## Observação sobre execução dos arquivos

Cada exercício é um programa independente, então execute um por vez. A partir da pasta do tópico, use `go run ./nome-da-questao/main.go`; também pode entrar na pasta da questão e executar `go run main.go`. Também é possível executar o arquivo pelo botão Run do editor.

## Referências

- [What is Go? — Coddy](https://coddy.tech/learn/go/fundamentals/what_is_go)
- [Hello World — Coddy](https://coddy.tech/learn/go/fundamentals/hello_world)
- [Println — Coddy](https://coddy.tech/learn/go/fundamentals/println)
- [Go Comments — Coddy](https://coddy.tech/learn/go/fundamentals/go_comments)
