# Go — Seção 01: Fundamentos

Esta pasta reúne os tópicos da primeira seção da jornada de Go no Coddy. Cada tópico mantém seu próprio README, exemplos e exercícios, seguindo o modelo do tópico 003.

## Tópicos

| Tópico | Conteúdo |
| --- | --- |
| [001 — Introdução ao Go](001%20-%20introdu%C3%A7%C3%A3o/README.md) | `package main`, função `main`, `fmt.Println` e comentários. |
| [002 — Variáveis e tipos básicos](002%20-%20variaveis_e_tipo/README.md) | Declaração, inferência, tipos básicos, valores zero, constantes e nomes de variáveis. |
| [003 — Operadores básicos](003%20-%20Operadores%20B%C3%A1sicos/README.md) | Operações aritméticas, divisão, módulo, atribuições, incremento e decremento. |
| [004 — Operadores de comparação e lógicos](004%20-%20Operadores%20de%20Compara%C3%A7%C3%A3o%20e%20L%C3%B3gicos/README.md) | Igualdade e diferença (`==`, `!=`); ordem (`<`, `>`, `<=`, `>=`); AND (`&&`), OR (`||`), NOT (`!`); precedência, parênteses e recapitulação com expressões combinadas. |

### Conteúdo do tópico 004

O tópico 004 trabalha comparações e combinações de condições, sempre produzindo ou usando valores `bool` (`true` e `false`):

1. **Igualdade e diferença:** `==` verifica se valores são iguais; `!=` verifica se são diferentes.
2. **Comparação de ordem:** `<`, `>`, `<=` e `>=` comparam valores numéricos. As formas com `=` incluem o limite.
3. **AND (`&&`):** o resultado só é `true` quando as duas condições são verdadeiras.
4. **OR (`||`):** o resultado é `true` quando pelo menos uma condição é verdadeira.
5. **NOT (`!`):** inverte um valor booleano sem alterar a variável original.
6. **Precedência:** `*`, `/` e `%` vêm antes de `+` e `-`; comparações vêm depois; `&&` tem precedência sobre `||`. `!` atua sobre o booleano, e parênteses deixam o agrupamento explícito.
7. **Recapitulação:** combina comparações e operadores lógicos com contas, variáveis e expressões agrupadas.

O material completo do tópico tem exemplos, **7 fixações autorais** e **15 desafios autorais cumulativos**. Os desafios retomam impressão, comentários, tipos, variáveis, constantes e operadores dos tópicos 001–003. Veja as instruções e enunciados no [README completo do tópico 004](004%20-%20Operadores%20de%20Compara%C3%A7%C3%A3o%20e%20L%C3%B3gicos/README.md).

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
