# Estudo GoLang

Repositório pessoal de estudos de **Go (Golang)**. Reúne material organizado por tópicos, exemplos e exercícios para acompanhar o aprendizado desde os fundamentos.

## Navegação

### Seção 01 — Fundamentos

O índice e os tópicos desta seção estão na pasta [Seção 01 - Fundamentos](Se%C3%A7%C3%A3o%2001%20-%20Fundamentos/README.md).

Cada tópico tem um README com explicações e instruções. Cada questão fica em sua própria pasta, com o código em `main.go`.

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

Execute o programa pelo arquivo:

```bash
go run main.go
```

Em um projeto configurado com módulos (`go.mod`), também dá para usar `go run .` dentro da pasta do programa.

Para gerar um executável:

```bash
go build
```

## Executar um exercício

Cada questão fica em uma pasta própria com um `main.go`. Execute uma questão por vez, apontando para o arquivo ou entrando na pasta da questão.

### Linux e macOS

A partir da raiz do repositório, passe o caminho do arquivo:

```bash
go run "Seção 01 - Fundamentos/001 - introdução/intro1/main.go"
```

Ou entre na pasta da questão e execute `main.go`:

```bash
cd "Seção 01 - Fundamentos/001 - introdução/intro1"
go run main.go
```

### Windows — PowerShell

A partir da raiz do repositório, passe o caminho do arquivo:

```powershell
go run ".\Seção 01 - Fundamentos\001 - introdução\intro1\main.go"
```

Ou entre na pasta da questão e execute `main.go`:

```powershell
Set-Location ".\Seção 01 - Fundamentos\001 - introdução\intro1"
go run main.go
```

`go run .` indica ao Go para executar o pacote da pasta atual. Use esse formato dentro da pasta da questão, onde está o `main.go`, e não na pasta do tópico. No modo padrão com módulos, é necessário haver um `go.mod`; este repositório ainda não tem esse arquivo. Por isso, os exemplos acima usam `go run main.go` ou o caminho completo do arquivo.

## Referências

- [Instalação oficial do Go](https://go.dev/doc/install)
- [Tutorial oficial: primeiros passos](https://go.dev/doc/tutorial/getting-started)
- [Referência da linguagem Go](https://go.dev/ref/spec)

---

Feito para aprender, praticar e registrar a jornada com Go. 🐹
