# Estudo GoLang

Repositório pessoal de estudos de **Go (Golang)**. Reúne material organizado por tópicos, exemplos e exercícios para acompanhar o aprendizado desde os fundamentos.

## Navegação

### Seção 1 — Fundamentos

| Tópico | Conteúdo |
| --- | --- |
| [001 — Introdução ao Go](exercicios/001%20-%20introdu%C3%A7%C3%A3o/README.md) | `package main`, função `main`, `fmt.Println` e comentários. |
| [002 — Variáveis e tipos básicos](exercicios/002%20-%20variaveis_e_tipo/README.md) | Declaração, inferência, tipos básicos, valores zero, constantes e nomes de variáveis. |
| [003 — Operadores básicos](exercicios/003%20-%20Operadores%20B%C3%A1sicos/README.md) | Operações aritméticas, divisão, módulo, atribuições, incremento e decremento. |

Cada tópico tem um README com explicações e instruções. Os arquivos `.go` guardam os exemplos e exercícios correspondentes.

## Créditos do material

Os tópicos e desafios de Go desta seção foram estudados a partir do curso interativo de [Go da Coddy](https://coddy.tech/landing/go). As anotações, exemplos e soluções deste repositório foram organizados e adaptados para meu estudo. A Coddy é a fonte do material de aprendizagem; este repositório é um registro pessoal e não é uma publicação oficial da plataforma.

## Instalar o Go

Escolha as instruções do seu sistema. Depois da instalação, abra um terminal novo e confira se o comando `go` está disponível.

### Windows

1. Acesse a [página oficial de downloads do Go](https://go.dev/dl/).
2. Baixe o instalador `.msi` para Windows e siga as instruções.
3. No PowerShell ou Prompt de Comando, confira a instalação:

```powershell
go version
```

### Linux — Snap

No Ubuntu, instale o Go pelo Snap:

```bash
sudo snap install go --classic
```

Confira a versão instalada:

```bash
go version
```

Para atualizar:

```bash
sudo snap refresh go
```

### macOS

1. Acesse a [página oficial de downloads do Go](https://go.dev/dl/).
2. Baixe o pacote `.pkg` para macOS e siga as instruções do instalador.
3. No Terminal, confira a instalação:

```bash
go version
```

## Conferir a configuração

Veja a versão e os caminhos usados pelo Go:

```bash
go version
go env GOPATH GOROOT
```

O Go guarda ferramentas instaladas com `go install` em `~/go/bin` no Linux e macOS, ou `%USERPROFILE%\go\bin` no Windows. Para executar essas ferramentas pelo nome, adicione a pasta correspondente ao `PATH`.

## Criar e executar um projeto

Crie uma pasta, inicialize um módulo e entre nela. Substitua `meu-projeto` pelo nome desejado:

```bash
mkdir meu-projeto
cd meu-projeto
go mod init meu-projeto
```

Crie `main.go`:

```go
package main

import "fmt"

func main() {
	fmt.Println("Olá, Go!")
}
```

Execute o programa:

```bash
go run .
```

Para gerar um executável:

```bash
go build
```

## Executar um exercício

Cada arquivo `.go` dentro de `exercicios` é um programa independente e tem seu próprio `package main` e `func main`. Execute um arquivo por vez, a partir da raiz do repositório.

No Linux ou macOS:

```bash
go run "./exercicios/001 - introdução/intro1.go"
```

No Windows PowerShell:

```powershell
go run ".\exercicios\001 - introdução\intro1.go"
```

Troque o caminho pelo arquivo que deseja estudar. As aspas são necessárias porque alguns nomes de pastas têm espaços. Não use `go run .` dentro de uma pasta de tópico: o Go tentaria compilar todos os arquivos daquela pasta juntos, e as várias funções `main` entrariam em conflito.

## Referências

- [Instalação oficial do Go](https://go.dev/doc/install)
- [Tutorial oficial: primeiros passos](https://go.dev/doc/tutorial/getting-started)
- [Referência da linguagem Go](https://go.dev/ref/spec)

---

Feito para aprender, praticar e registrar a jornada com Go. 🐹
