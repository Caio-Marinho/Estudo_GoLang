# Go — Seção 01: Fundamentos

Esta pasta reúne os tópicos da primeira seção da jornada de Go no Coddy. Cada tópico tem seu próprio README, exemplos e exercícios.

## Executar uma questão

Cada questão fica em uma pasta própria com um `main.go`. Execute uma questão por vez.

### Linux e macOS

A partir da raiz do repositório:

```bash
go run "Seção 01 - Fundamentos/005 - Entrada-Saída Básica/Q1/main.go"
```

Ou entre na pasta da questão:

```bash
cd "Seção 01 - Fundamentos/005 - Entrada-Saída Básica/Q1"
go run main.go
```

### Windows — PowerShell

A partir da raiz do repositório:

```powershell
go run ".\Seção 01 - Fundamentos\005 - Entrada-Saída Básica\Q1\main.go"
```

Ou entre na pasta da questão:

```powershell
Set-Location ".\Seção 01 - Fundamentos\005 - Entrada-Saída Básica\Q1"
go run main.go
```

`go run .` executa o pacote da pasta atual. Use-o dentro da pasta da questão, onde está o `main.go`, nunca na pasta do tópico. No modo padrão com módulos, esse formato precisa de um `go.mod`; este repositório ainda não tem esse arquivo, então use os exemplos com `main.go` acima.

## Tópicos

| Tópico | Conteúdo |
| --- | --- |
| [001 — Introdução ao Go](001%20-%20introdu%C3%A7%C3%A3o/README.md) | `package main`, função `main`, `fmt.Println` e comentários. |
| [002 — Variáveis e tipos básicos](002%20-%20variaveis_e_tipo/README.md) | Declaração, inferência, tipos básicos, valores zero, constantes e nomes de variáveis. |
| [003 — Operadores básicos](003%20-%20Operadores%20B%C3%A1sicos/README.md) | Operações aritméticas, divisão, módulo, atribuições, incremento e decremento. |
| [004 — Operadores de comparação e lógicos](004%20-%20Operadores%20de%20Compara%C3%A7%C3%A3o%20e%20L%C3%B3gicos/README.md) | Igualdade e diferença (`==`, `!=`); ordem (`<`, `>`, `<=`, `>=`); AND (`&&`), OR (<code>&#124;&#124;</code>), NOT (`!`); precedência, parênteses e recapitulação com expressões combinadas. |
| [005 — Entrada/Saída Básica](005%20-%20Entrada-Sa%C3%ADda%20B%C3%A1sica/README.md) | `fmt.Printf`, verbos de formato (`%v`, `%s`, `%d`, `%f`, `%t`, `%%`), impressão de tipos com `%T`, entrada com `fmt.Scan`/`fmt.Scanln` e recapitulação. |
| [006 — Controle de fluxo: condicionais](006%20-%20Controle%20de%20Fluxo%20-%20Condicionais/README.md) | `if`, `else`, `else if`, escopo e inicialização em condicionais, `switch`, `fallthrough` e recapitulação. |
| [007 — Controle de fluxo: loops](007%20-%20Controle%20de%20Fluxo%20-%20Loops/README.md) | `for` básico, loop só com condição, `break`, `continue`, loops aninhados e recapitulação. |
