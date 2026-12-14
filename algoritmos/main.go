package main

import (
	"fmt"
	"strings"
)

func letras(v []int) string {
	s := make([]string, len(v))
	for i, x := range v {
		s[i] = string(rune(x))
	}
	return strings.Join(s, " ")
}

func main() {
	fmt.Println("=== AVL: inserir A..I (apostila 7) ===")
	var root *BstNode
	for _, ch := range "ABCDEFGHI" {
		if root == nil {
			root = NewNode(int(ch))
		} else {
			root = root.Add(int(ch))
		}
		fmt.Printf("insere %c -> %s   (é AVL? %v)\n", ch, root.String(true), root.IsAVL())
	}

	fmt.Println("\n=== AVL: remover A..E (apostila 7) ===")
	for _, ch := range "ABCDE" {
		root = root.Remove(int(ch))
		fmt.Printf("remove %c -> %s\n", ch, root.String(true))
	}

	fmt.Println("\n=== Questão 22 da lista: inserir 3 ===")
	q := NewNode(13)
	for _, v := range []int{10, 15, 5, 11, 16, 4, 8} {
		q = q.Add(v)
	}
	fmt.Println("antes :", q.String(false))
	q = q.Add(3)
	fmt.Println("depois:", q.String(false))

	fmt.Println("\n=== Rotação da apostila: D(B(A,C),E) ===")
	d := NewNode('D')
	for _, ch := range "BEAC" {
		d = d.Add(int(ch))
	}
	fmt.Println("antes       :", d.String(true))
	d = d.RotRight()
	fmt.Println("RotRight(D) :", d.String(true))
	d = d.RotLeft()
	fmt.Println("RotLeft(B)  :", d.String(true))

	fmt.Println("\n=== Hash (apostila 8): índice = matrícula % 10 ===")
	t := NewHashTable(10)
	alunos := []struct {
		mat  int
		nome string
	}{{472, "Rita, Botafogo"}, {267, "Yuri, Vasco"}, {799, "Fernandes, Flamengo"}}
	for _, a := range alunos {
		t.Put(a.mat, a.nome)
		fmt.Printf("Put(%d) -> bucket %d   fator de carga = %.1f\n", a.mat, a.mat%10, t.LoadFactor())
	}
	v, ok := t.Get(472)
	fmt.Println("Get(472) =", v, ok)

	fmt.Println("\n=== Endereçamento aberto, 15 buckets + Rafaela (4) ===")
	lin := NewHashTableLinear(15)
	for _, a := range append(alunos, struct {
		mat  int
		nome string
	}{4, "Rafaela, Fluminense"}) {
		j := lin.Put(a.mat, a.nome)
		fmt.Printf("%3d %% 15 = %2d  -> ficou no bucket %d\n", a.mat, a.mat%15, j)
	}

	fmt.Println("\n=== Heap de mínimo com E D U A R O L C N F ===")
	h := &BinaryHeap{}
	for _, ch := range "EDUAROLCNF" {
		h.Add(int(ch))
		fmt.Printf("Add %c -> %s\n", ch, letras(h.v))
	}
	h.Add('A')
	fmt.Println("Add A  ->", letras(h.v))
	x, _ := h.Poll()
	fmt.Printf("Poll   -> saiu %c, ficou %s\n", x, letras(h.v))
	h.RemoveValue('E')
	fmt.Println("Rem E  ->", letras(h.v))

	fmt.Println("\n=== Heap de máximo com as mesmas letras ===")
	mh := &MaxHeap{}
	for _, ch := range "EDUAROLCNF" {
		mh.Add(int(ch))
	}
	fmt.Println("final  ->", letras(mh.v))
	mh.Add('Z')
	fmt.Println("Add Z  ->", letras(mh.v))
	y, _ := mh.Poll()
	fmt.Printf("Poll   -> saiu %c, ficou %s\n", y, letras(mh.v))

	exemploCompleta()
}
