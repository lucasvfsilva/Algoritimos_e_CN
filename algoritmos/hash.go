package main

type Map interface {
	Put(key int, value string)
	Get(key int) (string, bool)
	Remove(key int) bool
	Size() int
}

type Entry struct {
	key   int
	value string
	next  *Entry
}

type HashTable struct {
	buckets  []*Entry
	inserted int
}

func NewHashTable(size int) *HashTable {
	return &HashTable{buckets: make([]*Entry, size)}
}

func (t *HashTable) hash(key int) int {
	m := len(t.buckets)
	return (key%m + m) % m
}

func (t *HashTable) LoadFactor() float64 {
	return float64(t.inserted) / float64(len(t.buckets))
}

func (t *HashTable) Put(key int, value string) {
	i := t.hash(key)
	for e := t.buckets[i]; e != nil; e = e.next {
		if e.key == key {
			e.value = value
			return
		}
	}
	t.buckets[i] = &Entry{key, value, t.buckets[i]}
	t.inserted++
	if t.LoadFactor() > 0.75 {
		t.resize(2 * len(t.buckets))
	}
}

func (t *HashTable) Get(key int) (string, bool) {
	for e := t.buckets[t.hash(key)]; e != nil; e = e.next {
		if e.key == key {
			return e.value, true
		}
	}
	return "", false
}

func (t *HashTable) Remove(key int) bool {
	i := t.hash(key)
	var prev *Entry
	for e := t.buckets[i]; e != nil; prev, e = e, e.next {
		if e.key == key {
			if prev == nil {
				t.buckets[i] = e.next
			} else {
				prev.next = e.next
			}
			t.inserted--
			return true
		}
	}
	return false
}

func (t *HashTable) Size() int { return t.inserted }

func (t *HashTable) resize(newSize int) {
	old := t.buckets
	t.buckets = make([]*Entry, newSize)
	t.inserted = 0
	for _, e := range old {
		for ; e != nil; e = e.next {
			t.Put(e.key, e.value)
		}
	}
}

type Slot struct {
	key   int
	value string
	used  bool
}

type HashTableLinear struct {
	v        []Slot
	inserted int
}

func NewHashTableLinear(size int) *HashTableLinear {
	return &HashTableLinear{v: make([]Slot, size)}
}

func (t *HashTableLinear) Put(key int, value string) int {
	m := len(t.v)
	h := (key%m + m) % m
	for i := 0; i < m; i++ {
		j := (h + i) % m
		if !t.v[j].used || t.v[j].key == key {
			if !t.v[j].used {
				t.inserted++
			}
			t.v[j] = Slot{key, value, true}
			return j
		}
	}
	return -1
}

func (t *HashTableLinear) Get(key int) (string, bool) {
	m := len(t.v)
	h := (key%m + m) % m
	for i := 0; i < m; i++ {
		j := (h + i) % m
		if !t.v[j].used {
			return "", false
		}
		if t.v[j].key == key {
			return t.v[j].value, true
		}
	}
	return "", false
}
