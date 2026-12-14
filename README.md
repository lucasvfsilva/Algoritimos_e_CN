# Códigos de estudo: Cálculo Numérico e Algoritmos (UFRN, 2026.2)

Material que usei para estudar para as provas de duas disciplinas de Engenharia da Computação na UFRN, no semestre 2026.2.

**Os códigos foram gerados com ajuda de IA (Claude).** Eu usei esses códigos para estudar: rodei cada um, comparei com as contas feitas à mão e com as apostilas das disciplinas.

## Cálculo Numérico (Python)

| Arquivo | O que tem |
|---|---|
| `calculo-numerico/integracao.py` | Integração numérica: regra do trapézio, Simpson 1/3 e Simpson 3/8, e o número mínimo de intervalos pelo erro |
| `calculo-numerico/probabilidade_normal.py` | Aplicação: a probabilidade de uma nota com distribuição normal ficar entre 6 e 8, integrando a curva com Simpson 1/3 e 3/8 e comparando com o valor exato |
| `calculo-numerico/minimos-quadrados/` | Ajuste de curvas por mínimos quadrados: 8 modelos não lineares (como `y = a·e^(bx)` e `y = a·x^b`) resolvidos por linearização e sistema normal, com gráfico |

Para rodar: `python integracao.py`, `python probabilidade_normal.py` ou qualquer arquivo de `minimos-quadrados/` (precisa de NumPy e Matplotlib).

## Algoritmos e Estruturas de Dados (Go)

| Arquivo | O que tem |
|---|---|
| `algoritmos/avl.go` | Árvore AVL: rotações, rebalanceamento, inserção e remoção |
| `algoritmos/hash.go` | Tabela hash com encadeamento e com sondagem linear |
| `algoritmos/heap.go` | Heap binária de mínimo e de máximo (fila de prioridade) |
| `algoritmos/completa.go` | Árvore binária completa em array e com ponteiros |
| `algoritmos/main.go` | Roda os exemplos e imprime cada passo |

Para rodar, dentro de `algoritmos/`: `go run .` (Go 1.21+).
