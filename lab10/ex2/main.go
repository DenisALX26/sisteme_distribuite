package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const Toleranta = 1e-4

func citireInput() (int, []float64, [][]int) {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)

	n := citesteInt(scanner)
	m := citesteInt(scanner)
	k := citesteInt(scanner)

	valori := make([]float64, n)
	for i := range valori {
		valori[i] = citesteFloat(scanner)
	}

	adj := make([][]int, n)
	for range m {
		u := citesteInt(scanner)
		v := citesteInt(scanner)
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	return k, valori, adj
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

func creeazaRetea(valori []float64, adj [][]int, coordonator chan Message) []*Nod {
	noduri := make([]*Nod, len(valori))
	for i := range noduri {
		noduri[i] = NewNod(i, valori[i], adj[i], coordonator)
	}
	for _, nod := range noduri {
		nod.setNoduri(noduri)
	}
	return noduri
}

func pornesteNoduri(noduri []*Nod, wg *sync.WaitGroup) {
	for _, nod := range noduri {
		wg.Go(nod.ruleaza)
	}
}

func opresteNoduri(noduri []*Nod, wg *sync.WaitGroup) {
	for _, nod := range noduri {
		close(nod.inbox)
	}
	wg.Wait()
}

func verificaConsens(valori []float64) bool {
	return slices.Max(valori)-slices.Min(valori) <= Toleranta
}

func calculeazaMedia(valori []float64) float64 {
	suma := 0.0
	for _, valoare := range valori {
		suma += valoare
	}
	return suma / float64(len(valori))
}

func afiseazaRezultat(valori []float64) {
	if verificaConsens(valori) {
		fmt.Printf("Consens: %.4f\n", calculeazaMedia(valori))
		return
	}

	rezultate := make([]string, len(valori))
	for i, valoare := range valori {
		rezultate[i] = fmt.Sprintf("%.4f", valoare)
	}
	fmt.Println(strings.Join(rezultate, " "))
}

func main() {
	k, valori, adj := citireInput()

	canalCoordonator := make(chan Message, 1)
	noduri := creeazaRetea(valori, adj, canalCoordonator)
	coordonator := NewCoordonator(canalCoordonator, noduri)

	var wg sync.WaitGroup
	pornesteNoduri(noduri, &wg)

	coordonator.AverageGossip(k)
	valoriFinale := coordonator.CitesteValori()

	opresteNoduri(noduri, &wg)

	afiseazaRezultat(valoriFinale)
}
