# Go — Seção 01: Fundamentos

Esta pasta reúne os tópicos da primeira seção da jornada de Go no Coddy. Cada tópico tem seu próprio README, exemplos e exercícios.

## Tópicos

| Tópico | Conteúdo |
| --- | --- |
| [001 — Introdução ao Go](001%20-%20introdu%C3%A7%C3%A3o/README.md) | `package main`, função `main`, `fmt.Println` e comentários. |
| [002 — Variáveis e tipos básicos](002%20-%20variaveis_e_tipo/README.md) | Declaração, inferência, tipos básicos, valores zero, constantes e nomes de variáveis. |
| [003 — Operadores básicos](003%20-%20Operadores%20B%C3%A1sicos/README.md) | Operações aritméticas, divisão, módulo, atribuições, incremento e decremento. |
| [004 — Operadores de comparação e lógicos](004%20-%20Operadores%20de%20Compara%C3%A7%C3%A3o%20e%20L%C3%B3gicos/README.md) | Igualdade e diferença (`==`, `!=`); ordem (`<`, `>`, `<=`, `>=`); AND (`&&`), OR (<code>&#124;&#124;</code>), NOT (`!`); precedência, parênteses e recapitulação com expressões combinadas. |
| [005 — Entrada/Saída Básica](005%20-%20Entrada-Sa%C3%ADda%20B%C3%A1sica/README.md) | `fmt.Printf`, verbos de formato (`%v`, `%s`, `%d`, `%f`, `%t`, `%%`), impressão de tipos com `%T`, entrada com `fmt.Scan`/`fmt.Scanln` e recapitulação. |

## Executar um exercício

Cada arquivo `.go` é um programa independente, com seu próprio `package main` e `func main`. Execute um arquivo por vez, a partir da raiz do repositório.

Linux ou macOS:

```bash
go run "./Seção 01 - Fundamentos/001 - introdução/intro1.go"
```

Windows PowerShell:

```powershell
go run ".\Seção 01 - Fundamentos\001 - introdução\intro1.go"
```

Troque o caminho pelo arquivo que deseja executar. Não execute a pasta de um tópico inteira: os arquivos têm funções `main` independentes e entram em conflito quando compilados juntos.
