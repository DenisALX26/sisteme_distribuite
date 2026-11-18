package main

type Info struct {
	ID    int
	Value int
}

type Memory map[Info]struct{}

type Node struct {
	ID        int
	Neighbors []int
	M         Memory
	Activ     bool
}

func (m Memory) reuniune(other Memory) {
	for info := range other {
		m[info] = struct{}{}
	}
}

func (m Memory) sort() []Info {
	lista := make([]Info, 0, len(m))
	for info := range m {
		lista = append(lista, info)
	}

	for i := 0; i < len(lista); i++ {
		for j := i + 1; j < len(lista); j++ {
			if lista[i].ID < lista[j].ID {
				lista[i], lista[j] = lista[j], lista[i]
			}
		}
	}

	return lista
}
