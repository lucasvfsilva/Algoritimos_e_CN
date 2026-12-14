package main

import "errors"

type PQ interface {
	Add(value int)
	Poll() (int, error)
	Peek() (int, error)
	Size() int
}

type BinaryHeap struct {
	v []int
}

func (h *BinaryHeap) Add(value int) {
	h.v = append(h.v, value)
	h.up(len(h.v) - 1)
}

func (h *BinaryHeap) up(i int) {
	for i > 0 {
		p := (i - 1) / 2
		if h.v[p] <= h.v[i] {
			break
		}
		h.v[p], h.v[i] = h.v[i], h.v[p]
		i = p
	}
}

func (h *BinaryHeap) Peek() (int, error) {
	if len(h.v) == 0 {
		return 0, errors.New("heap vazia")
	}
	return h.v[0], nil
}

func (h *BinaryHeap) Poll() (int, error) {
	if len(h.v) == 0 {
		return 0, errors.New("heap vazia")
	}
	top := h.v[0]
	last := len(h.v) - 1
	h.v[0] = h.v[last]
	h.v = h.v[:last]
	h.down(0)
	return top, nil
}

func (h *BinaryHeap) down(i int) {
	n := len(h.v)
	for {
		menor := i
		l, r := 2*i+1, 2*i+2
		if l < n && h.v[l] < h.v[menor] {
			menor = l
		}
		if r < n && h.v[r] < h.v[menor] {
			menor = r
		}
		if menor == i {
			return
		}
		h.v[i], h.v[menor] = h.v[menor], h.v[i]
		i = menor
	}
}

func (h *BinaryHeap) RemoveValue(value int) bool {
	for i, x := range h.v {
		if x == value {
			last := len(h.v) - 1
			h.v[i] = h.v[last]
			h.v = h.v[:last]
			if i < len(h.v) {
				h.up(i)
				h.down(i)
			}
			return true
		}
	}
	return false
}

func (h *BinaryHeap) Size() int { return len(h.v) }

type MaxHeap struct {
	v []int
}

func (h *MaxHeap) Add(value int) {
	h.v = append(h.v, value)
	i := len(h.v) - 1
	for i > 0 {
		p := (i - 1) / 2
		if h.v[p] >= h.v[i] {
			break
		}
		h.v[p], h.v[i] = h.v[i], h.v[p]
		i = p
	}
}

func (h *MaxHeap) Poll() (int, error) {
	if len(h.v) == 0 {
		return 0, errors.New("heap vazia")
	}
	top := h.v[0]
	last := len(h.v) - 1
	h.v[0] = h.v[last]
	h.v = h.v[:last]
	i, n := 0, len(h.v)
	for {
		maior := i
		l, r := 2*i+1, 2*i+2
		if l < n && h.v[l] > h.v[maior] {
			maior = l
		}
		if r < n && h.v[r] > h.v[maior] {
			maior = r
		}
		if maior == i {
			return top, nil
		}
		h.v[i], h.v[maior] = h.v[maior], h.v[i]
		i = maior
	}
}
