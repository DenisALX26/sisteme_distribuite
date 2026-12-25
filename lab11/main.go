package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Ecuatie struct {
	A []float64
	B float64
}

type Muchie struct {
	U, V int
}

func citireInput() (int, []Ecuatie, []Muchie) {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)

	m := citesteInt(scanner)
	n := citesteInt(scanner)
	e := citesteInt(scanner)
	nrIteratii := citesteInt(scanner)

	ecuatii := make([]Ecuatie, m)
	for i := range ecuatii {
		ecuatii[i] = citesteEcuatie(scanner, n)
	}

	muchii := make([]Muchie, e)
	for i := range muchii {
		muchii[i] = Muchie{U: citesteInt(scanner), V: citesteInt(scanner)}
	}

	return nrIteratii, ecuatii, muchii
}

func citesteEcuatie(scanner *bufio.Scanner, n int) Ecuatie {
	a := make([]float64, n)
	for k := range a {
		a[k] = citesteFloat(scanner)
	}
	return Ecuatie{A: a, B: citesteFloat(scanner)}
}

func citesteCuvant(scanner *bufio.Scanner) string {
	if !scanner.Scan() {
		fmt.Println("input incomplet")
	}
	return scanner.Text()
}

func citesteInt(scanner *bufio.Scanner) int {
	val, err := strconv.Atoi(citesteCuvant(scanner))
	if err != nil {
		fmt.Println(err)
		return 0
	}
	return val
}

func citesteFloat(scanner *bufio.Scanner) float64 {
	val, err := strconv.ParseFloat(citesteCuvant(scanner), 64)
	if err != nil {
		fmt.Println(err)
		return 0
	}
	return val
}

func creeazaRetea(ecuatii []Ecuatie, muchii []Muchie) []*Nod {
	noduri := make([]*Nod, len(ecuatii))
	for i, ecuatie := range ecuatii {
		noduri[i] = NewNod(i, ecuatie.A, ecuatie.B)
	}
	for _, muchie := range muchii {
		conecteaza(noduri[muchie.U], noduri[muchie.V])
	}
	return noduri
}

func conecteaza(u, v *Nod) {
	canalUV := make(chan Message, 1)
	canalVU := make(chan Message, 1)
	u.adaugaVecin(canalUV, canalVU)
	v.adaugaVecin(canalVU, canalUV)
}

func ruleazaACP(noduri []*Nod, nrIteratii int) {
	var wg sync.WaitGroup
	for _, nod := range noduri {
		wg.Go(func() {
			nod.ruleaza(nrIteratii)
		})
	}
	wg.Wait()
}

func afiseazaEstimare(x []float64) {
	componente := make([]string, len(x))
	for k, valoare := range x {
		componente[k] = fmt.Sprintf("%.4f", valoare)
	}
	fmt.Println(strings.Join(componente, " "))
}

func main() {
	nrIteratii, ecuatii, muchii := citireInput()
	noduri := creeazaRetea(ecuatii, muchii)

	ruleazaACP(noduri, nrIteratii)

	for _, nod := range noduri {
		afiseazaEstimare(nod.x)
	}
}
