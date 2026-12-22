# Estudo GoLang

Repositório de estudos e exercícios em **Go (Golang)**. Aqui ficam anotações, questões e exemplos práticos organizados para acompanhar minha evolução na linguagem.

## Conteúdo

- Fundamentos da linguagem
- Exercícios e soluções
- Exemplos de projetos Go

## Instalação do Go

Instale o Go para o seu sistema operacional e abra um terminal novo depois da instalação.

### Windows

1. Acesse a [página oficial de downloads do Go](https://go.dev/dl/).
2. Baixe o instalador `.msi` para Windows e siga as instruções.
3. Abra o PowerShell ou o Prompt de Comando e confira a instalação:

```powershell
go version
```

### Linux (Snap)

No Ubuntu, o Snap normalmente já vem instalado. Instale o Go com:

```bash
sudo snap install go --classic
```

Confira a instalação:

```bash
go version
```

Para atualizar o Go instalado pelo Snap:

```bash
sudo snap refresh go
```

### macOS

1. Acesse a [página oficial de downloads do Go](https://go.dev/dl/).
2. Baixe o pacote `.pkg` para macOS e siga o instalador.
3. Abra o Terminal e confira a instalação:

```bash
go version
```

## Conferir a configuração

O instalador configura o comando `go` no `PATH`. Confira a versão e os caminhos usados pelo Go:

```bash
go version
go env GOPATH GOROOT
```

No Windows, os mesmos comandos podem ser usados no PowerShell. Por padrão, o Go guarda ferramentas instaladas em `~/go/bin` no Linux e macOS, ou `%USERPROFILE%\go\bin` no Windows. Se instalar ferramentas com `go install` e quiser chamá-las pelo nome, adicione essa pasta ao `PATH`.

## Criar e executar um projeto

Crie uma pasta para o projeto e inicialize um módulo. Troque `meu-projeto` pelo nome desejado:

```bash
mkdir meu-projeto
cd meu-projeto
go mod init meu-projeto
```

Crie um arquivo chamado `main.go` com este conteúdo:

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

Para compilar um executável:

```bash
go build
```

## Links úteis

- [Instalação oficial do Go](https://go.dev/doc/install)
- [Tutorial oficial: primeiros passos](https://go.dev/doc/tutorial/getting-started)
- [Referência da linguagem](https://go.dev/ref/spec)

---

Feito para aprender, praticar e guardar a jornada com Go. 🐹
