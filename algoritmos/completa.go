package main

import (
	"errors"
	"fmt"
	"strings"
)

type ArvoreCompleta struct {
	v []int
}

func Pai(i int) int { return (i - 1) / 2 }
func Esq(i int) int { return 2*i + 1 }
func Dir(i int) int { return 2*i + 2 }

func (a *ArvoreCompleta) Add(value int) {
	a.v = append(a.v, value)
}

func (a *ArvoreCompleta) Remove() (int, error) {
	if len(a.v) == 0 {
		return 0, errors.New("árvore vazia")
	}
	last := len(a.v) - 1
	x := a.v[last]
	a.v = a.v[:last]
	return x, nil
}

func (a *ArvoreCompleta) Size() int { return len(a.v) }

func (a *ArvoreCompleta) Altura() int {
	h := -1
	for n := len(a.v); n > 0; n /= 2 {
		h++
	}
	return h
}

func (a *ArvoreCompleta) IsCheia() bool {
	n := len(a.v)
	return n > 0 && (n+1)&n == 0
}

func (a *ArvoreCompleta) Folhas() []int {
	return a.v[len(a.v)/2:]
}

func (a *ArvoreCompleta) PreOrdem(i int, out *[]int) {
	if i >= len(a.v) {
		return
	}
	*out = append(*out, a.v[i])
	a.PreOrdem(Esq(i), out)
	a.PreOrdem(Dir(i), out)
}

func (a *ArvoreCompleta) EmOrdem(i int, out *[]int) {
	if i >= len(a.v) {
		return
	}
	a.EmOrdem(Esq(i), out)
	*out = append(*out, a.v[i])
	a.EmOrdem(Dir(i), out)
}

func (a *ArvoreCompleta) PosOrdem(i int, out *[]int) {
	if i >= len(a.v) {
		return
	}
	a.PosOrdem(Esq(i), out)
	a.PosOrdem(Dir(i), out)
	*out = append(*out, a.v[i])
}

func (a *ArvoreCompleta) Niveis() string {
	var sb strings.Builder
	for ini, tam, k := 0, 1, 0; ini < len(a.v); ini, tam, k = ini+tam, tam*2, k+1 {
		fim := min(ini+tam, len(a.v))
		fmt.Fprintf(&sb, "  nível %d: %s\n", k, letras(a.v[ini:fim]))
	}
	return sb.String()
}

type NoArv struct {
	left  *NoArv
	value int
	right *NoArv
}

func (root *NoArv) AddCompleta(value int) *NoArv {
	novo := &NoArv{value: value}
	if root == nil {
		return novo
	}
	fila := []*NoArv{root}
	for len(fila) > 0 {
		no := fila[0]
		fila = fila[1:]
		if no.left == nil {
			no.left = novo
			return root
		}
		if no.right == nil {
			no.right = novo
			return root
		}
		fila = append(fila, no.left, no.right)
	}
	return root
}

func (root *NoArv) IsCompleta() bool {
	fila := []*NoArv{root}
	achouNil := false
	for len(fila) > 0 {
		no := fila[0]
		fila = fila[1:]
		if no == nil {
			achouNil = true
			continue
		}
		if achouNil {
			return false
		}
		fila = append(fila, no.left, no.right)
	}
	return true
}

func (root *NoArv) ParaArray() []int {
	var v []int
	if root == nil {
		return v
	}
	fila := []*NoArv{root}
	for len(fila) > 0 {
		no := fila[0]
		fila = fila[1:]
		v = append(v, no.value)
		if no.left != nil {
			fila = append(fila, no.left)
		}
		if no.right != nil {
			fila = append(fila, no.right)
		}
	}
	return v
}

func DeArray(v []int, i int) *NoArv {
	if i >= len(v) {
		return nil
	}
	return &NoArv{
		left:  DeArray(v, Esq(i)),
		value: v[i],
		right: DeArray(v, Dir(i)),
	}
}

func (root *NoArv) String() string {
	if root == nil {
		return "-"
	}
	v := string(rune(root.value))
	if root.left == nil && root.right == nil {
		return v
	}
	return v + "(" + root.left.String() + ", " + root.right.String() + ")"
}

func exemploCompleta() {
	fmt.Println("\n=== Árvore completa no ARRAY: inserir A..J ===")
	a := &ArvoreCompleta{}
	for _, ch := range "ABCDEFGHIJ" {
		a.Add(int(ch))
	}
	fmt.Println("array :", letras(a.v))
	fmt.Print(a.Niveis())
	fmt.Printf("n = %d   altura = %d   cheia? %v\n", a.Size(), a.Altura(), a.IsCheia())
	fmt.Println("folhas:", letras(a.Folhas()))
	i := 3
	fmt.Printf("índice %d (%c): pai = %c   esq = %c   dir = %c\n",
		i, a.v[i], a.v[Pai(i)], a.v[Esq(i)], a.v[Dir(i)])

	var pre, em, pos []int
	a.PreOrdem(0, &pre)
	a.EmOrdem(0, &em)
	a.PosOrdem(0, &pos)
	fmt.Println("pré-ordem:", letras(pre))
	fmt.Println("em-ordem :", letras(em))
	fmt.Println("pós-ordem:", letras(pos))

	fmt.Println("\n=== Remover até ficar CHEIA (n = 7) ===")
	for a.Size() > 7 {
		x, _ := a.Remove()
		fmt.Printf("remove %c -> %s   cheia? %v\n", x, letras(a.v), a.IsCheia())
	}

	fmt.Println("\n=== Árvore completa com PONTEIROS ===")
	var root *NoArv
	for _, ch := range "ABCDEF" {
		root = root.AddCompleta(int(ch))
		fmt.Printf("insere %c -> %s   completa? %v\n", ch, root, root.IsCompleta())
	}
	fmt.Println("para array:", letras(root.ParaArray()))
	fmt.Println("de array  :", DeArray(root.ParaArray(), 0))

	fmt.Println("\n=== Exemplos que NÃO são completos ===")
	buraco := &NoArv{value: 'A',
		left:  &NoArv{value: 'B', right: &NoArv{value: 'E'}},
		right: &NoArv{value: 'C'}}
	fmt.Printf("%-16s completa? %v\n", buraco, buraco.IsCompleta())
	direita := &NoArv{value: 'A',
		left:  &NoArv{value: 'B'},
		right: &NoArv{value: 'C', left: &NoArv{value: 'F'}}}
	fmt.Printf("%-16s completa? %v\n", direita, direita.IsCompleta())
}
